package catalogue

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jorgefuertes/QDAAD/internal/pack"
	"github.com/jorgefuertes/QDAAD/internal/session"
)

// DefaultLimit is how big a file may be and still be catalogued.
//
// Sixteen mebibytes against a largest-in-the-tree of under half of one, which
// is room for an adventure nobody has written yet and a wall against the
// thing this turns into when the directory is not curated: OpenQDB inflates
// and untars into memory with no ceiling of its own, so one fifty-megabyte
// file is fifty megabytes per player who picks it.
const DefaultLimit = 16 << 20

// Problem is a file that looked like an adventure and would not open.
//
// They are collected rather than returned, because one unreadable file in a
// directory of three hundred is not a reason to refuse to serve the other two
// hundred and ninety-nine — and it is not a reason to say nothing either. The
// caller prints them.
type Problem struct {
	Path string
	Err  error
}

func (p Problem) Error() string { return p.Path + ": " + p.Err.Error() }

// Scan reads every adventure under a directory, headers first.
//
// Two passes, and the second one usually does nothing. The first reads the
// front of every .qdb and is cheap; the second opens the archive of the ones
// whose header did not say what they were built for, which is a file from an
// older qpack. See deduce.go.
//
// The limit is the biggest file it will look at, in bytes; nought means
// DefaultLimit.
func Scan(root string, limit int64) (*Catalogue, []Problem, error) {
	if limit <= 0 {
		limit = DefaultLimit
	}

	found, problems, err := walk(root, limit)
	if err != nil {
		return nil, problems, err
	}

	// Before the tree is built, not after: the language is what the menu asks
	// first and the machine is what it groups by, so both have to be right
	// before anything is filed under them.
	for _, e := range found {
		if !e.Deduced.Machine {
			continue
		}

		if err := deduceFromDatabase(e); err != nil {
			// It opened as a header and will not open as an archive, which
			// makes it a file to report rather than an adventure to offer: a
			// player who picked it would get the same failure at the point of
			// playing, where there is nobody to tell.
			problems = append(problems, Problem{Path: e.Path, Err: err})
			e.skip = true
		}
	}

	cat := &Catalogue{}

	for _, e := range found {
		if !e.skip {
			cat.add(e)
		}
	}

	fill(cat)

	return cat, problems, nil
}

// Report is what a scan cost and what it had to work out, for the one line a
// server logs after it.
type Report struct {
	Files   int
	Works   int
	Opened  int
	Elapsed time.Duration
}

func (r Report) String() string {
	out := fmt.Sprintf("%s in %s, read in %s",
		plural(r.Files, "adventure"), plural(r.Works, "work"),
		r.Elapsed.Round(time.Millisecond))

	if r.Opened > 0 {
		out += fmt.Sprintf("; %s did not say what it was built for and was opened to find out",
			plural(r.Opened, "adventure"))
	}

	return out
}

// plural saves the reports from "1 works". Only the nouns this file uses, all
// of which take an s.
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}

	return fmt.Sprintf("%d %ss", n, noun)
}

// ScanWithReport is Scan and what it cost.
func ScanWithReport(root string, limit int64) (*Catalogue, []Problem, Report, error) {
	started := time.Now()

	cat, problems, err := Scan(root, limit)
	if err != nil {
		return nil, problems, Report{}, err
	}

	report := Report{Files: cat.Len(), Elapsed: time.Since(started)}
	for _, l := range cat.Languages() {
		report.Works += len(cat.Works(l))
	}

	for _, e := range cat.All() {
		if e.Deduced.Machine || e.Deduced.Language {
			report.Opened++
		}
	}

	return cat, problems, report, nil
}

// walk finds the files and reads their headers.
//
// By name, which is a departure from session.Open's rule that the first bytes
// decide and the name does not. That rule is right for a file somebody handed
// you and wrong here: a catalogue is a directory curated for this, and opening
// every PNG and every tarball under it to find out it is not an adventure
// takes minutes to learn nothing. A file called .qdb that is not one is a
// Problem rather than a silence, which is the part of the rule worth keeping.
func walk(root string, limit int64) ([]*Entry, []Problem, error) {
	var (
		found    []*Entry
		problems []Problem
	)

	// The root is checked before anything is walked, because a root that is
	// not there is a different kind of wrong from a directory inside it that
	// cannot be read. The first is a mistyped flag and should stop a server
	// from starting; the second is one unreadable corner of a tree that is
	// otherwise a catalogue, and is a Problem to report.
	//
	// WalkDir does not make that distinction — it hands both to the callback —
	// so it is made here.
	info, err := os.Stat(root)
	if err != nil {
		return nil, nil, err
	}

	if !info.IsDir() {
		return nil, nil, fmt.Errorf("%s is not a directory, and this reads a directory of adventures", root)
	}

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// A directory we cannot read is a problem to report and not a
			// reason to stop: the rest of the tree is still a catalogue.
			problems = append(problems, Problem{Path: path, Err: err})

			if d != nil && d.IsDir() {
				return fs.SkipDir
			}

			return nil
		}

		if d.IsDir() {
			// Anything beginning with a dot. A .git full of loose objects is
			// the case that matters, and no adventure is kept in one.
			if path != root && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}

			return nil
		}

		if !strings.EqualFold(filepath.Ext(path), pack.QDBSuffix) {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			problems = append(problems, Problem{Path: path, Err: err})

			return nil
		}

		if info.Size() > limit {
			problems = append(problems, Problem{Path: path, Err: fmt.Errorf(
				"%s is bigger than the %s this will read", humanBytes(info.Size()), humanBytes(limit))})

			return nil
		}

		about, err := session.Peek(path)
		if err != nil {
			problems = append(problems, Problem{Path: path, Err: err})

			return nil
		}

		found = append(found, entryOf(path, info.Size(), about))

		return nil
	})

	if err != nil && !errors.Is(err, fs.SkipAll) {
		return found, problems, err
	}

	return found, problems, nil
}

// entryOf is a header as a catalogue entry, with what it did not say marked
// rather than filled in. Filling in is fill's and deduce's.
func entryOf(path string, size int64, about pack.QDBAbout) *Entry {
	e := &Entry{
		Path:      path,
		Size:      size,
		Work:      about.Work,
		Title:     about.Title,
		Author:    about.Author,
		Part:      about.Part,
		Parts:     about.Parts,
		Language:  about.Language,
		Machine:   about.Machine,
		Subtarget: about.Subtarget,
	}

	// A header that never said which part this is is a one-part adventure, or
	// an adventure whose author did not think of it as having parts. Either
	// way it is part one, and nothing is deduced by saying so: there is no
	// other part for it to be.
	if e.Part < 1 {
		e.Part = 1
	}

	if e.Work == "" {
		e.Work = workFromTitle(about.Title, path)
		e.Deduced.Work = true
	}

	// The machine is the one field where "not said" and "nought" are different
	// questions, because arch.PC is nought. The language is not: there are two
	// and the zero value is one of them, so a header that did not say reads as
	// Spanish and is right about as often as the corpus is Spanish.
	e.Deduced.Machine = !about.HasMachine

	return e
}

// fill works out the things that can only be known once every file has been
// read, which is how many parts a work turned out to have.
func fill(cat *Catalogue) {
	for _, e := range cat.all {
		if e.Parts > 0 {
			continue
		}

		node := cat.tree[e.Language][e.Work]
		if node == nil {
			continue
		}

		e.Parts = node.parts
		e.Deduced.Parts = true
	}
}

// humanBytes is the sizes this reports, which are always whole megabytes or
// near enough. internal/util has a fuller one and importing it here for two
// calls would be the wrong way round.
func humanBytes(n int64) string {
	const mib = 1 << 20

	if n < mib {
		return fmt.Sprintf("%d KiB", n>>10)
	}

	return fmt.Sprintf("%d MiB", n/mib)
}
