package pack

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
)

// A .qdb is an adventure in one file: a header that says what it is, a line
// that says the header has ended, and behind it the release as a gzipped tar.
//
//	QDAAD Adventure Authoring System
//	BUILD TIMESTAMP: 1798025370
//	COMPILER: 1.0.18
//	WORK: la-aventura-original
//	TITLE: La Aventura Original I: La Búsqueda
//	PART: 1
//	PARTS: 2
//	AUTHOR: Andrés Samudio
//	COMPANY: Aventuras AD
//	COPYRIGHT: (C) 1989 Aventuras AD, S.L.
//	LANGUAGE: spanish
//	MACHINE: zx
//	SUBTARGET: +3
//	---
//	<gzip>
//
// # Why a tar at all
//
// Because the release already is a handful of named files and a tar is the
// plainest way to carry a handful of named files. Nothing is gained by
// inventing a directory format here, and quite a lot is lost: a tar can be
// listed and extracted by anything, which matters the day this tool is not
// around any more.
//
// # Why it does not look like one
//
// Because it is not one. A file whose first bytes say "QDAAD" is a file that
// can say what it holds before anything opens it — the title, who wrote it,
// which part it is, which version of the tools built it — and a bare .tar.gz
// says none of that until it has been unpacked. The header is plain text for
// the same reason the manifest beside a build is: a person who finds one of
// these in ten years should be able to read it with anything.
//
// # Where the header ends
//
// At a line that is nothing but three hyphens, and nowhere else. The block has
// no declared length and no padding: a reader looks for that line and the gzip
// begins on the byte after it.
//
// A fixed block was the first answer and it was the wrong one. Its length was
// a constant in this file and nothing in the file said it, so the day it
// changed every .qdb written before would have stopped opening — and the
// symptom would have been a confusing error out of gzip rather than "this is
// from another version". A separator cannot go out of date.
//
// None of the values can hold a newline — see oneLine, which is what keeps a
// title from becoming two fields — so the first line that is "---" is the one
// that ends the header, and anything in the compressed bytes that happens to
// look like it is behind the one that counts.
//
// # And it is still a tar
//
// Nothing is encrypted and nothing is obfuscated. The point of the header is
// to say what the file is, not to stop anybody opening it: "qrun --info" reads
// it out, and by hand it is
//
//	tail -c +$(($(grep -abm1 '^---$' GAME.qdb | cut -d: -f1) + 5)) GAME.qdb | tar xzf -
const (
	// QDBMagic is the first line, and the thing to look for.
	QDBMagic = "QDAAD Adventure Authoring System"
	// QDBSuffix is what one is called.
	QDBSuffix = ".qdb"
	// QDBSeparator is the line the header ends at, alone on its own line.
	QDBSeparator = "---"
)

// QDBAbout is what the header says, beyond what the packager knows for itself.
//
// Every field is optional and an empty one is left out of the header rather
// than written blank: a line that reads "Author:" with nothing after it tells
// a reader less than no line at all.
type QDBAbout struct {
	Title     string
	Author    string
	Company   string
	Copyright string
	// Work is which adventure this is, as against which part of it and which
	// machine it was built for.
	//
	// The two parts of La Aventura Original are titled "La Búsqueda" and "El
	// Encuentro": their titles say they are two things and nothing says they
	// are one. And the same part built for a Spectrum and for an Amiga has the
	// same title and is the same work twice. So a reader holding a directory
	// of these cannot group them by title, and this is what it groups them by.
	//
	// Written the way a filename is — la-aventura-original — because it is for
	// matching and the title is for reading.
	Work string
	// Part is which part of the adventure this is, counting from one.
	Part int
	// Parts is how many the whole work has, which a part cannot count by
	// looking at itself.
	Parts int
	// What the part was built for, which until now was thrown away here.
	//
	// The machine and the language are in byte 1 of the database and can be
	// had back by unpacking the archive and reading it — see ddbfile.Reader —
	// but that is half a megabyte of gzip to answer a question the inlay
	// should answer, and a reader choosing between three hundred adventures
	// would do it three hundred times.
	//
	// The subtarget is not recoverable at all: a 48K Spectrum, a +3, a Next
	// and an esxDOS build all write ZX in that byte and want different
	// interpreters. Before this it was said in build.toml and lost at
	// packaging, so two releases that differ only by it looked identical.
	Language language.Language
	Machine  arch.Machine
	// HasMachine says whether the header named one, which is not the same
	// question as Machine being nought.
	//
	// The PC's identifier in a DDB header is 0x00, so arch.PC is the zero
	// value of arch.Machine and a release for one reads the same as a header
	// that never said. It is the trap parseManifest documents and answers with
	// its own `said`, and the answer here is the same.
	HasMachine bool
	Subtarget  string
	// Compiler is the version of these tools that wrote the file, which is
	// what says which player can read it back.
	Compiler string
	// Built is when, as the clock said. It is the one thing in a release that
	// is not the same twice — see media.Epoch for why everything else is — and
	// it is here because a file handed to somebody should say when it was
	// made.
	Built time.Time
}

// QDB wraps a release as one file.
//
// The folder is what the archive unpacks into for somebody who opens it by
// hand; a player never sees it, because OpenQDB reads the files by the names
// the release gave them.
func QDB(release *Release, folder string, about QDBAbout) ([]byte, error) {
	body, err := release.AsTarGz(folder)
	if err != nil {
		return nil, err
	}

	return append(qdbHead(about), body...), nil
}

// qdbHead builds the block in front, separator and all.
func qdbHead(about QDBAbout) []byte {
	var sb strings.Builder

	sb.WriteString(QDBMagic + "\n")

	// A clock that was never read is left out rather than written as the year
	// one: a header says what is known about the file and nothing else.
	built := ""
	if !about.Built.IsZero() {
		built = strconv.FormatInt(about.Built.Unix(), 10)
	}

	// WORK in front of TITLE because it names the thing the title is the title
	// of; PARTS against PART; and what it was built for at the end, because
	// somebody reading a header reads the credits first.
	for _, field := range []struct{ name, value string }{
		{"BUILD TIMESTAMP", built},
		{"COMPILER", about.Compiler},
		{"WORK", about.Work},
		{"TITLE", about.Title},
		{"PART", partOf(about.Part)},
		{"PARTS", partOf(about.Parts)},
		{"AUTHOR", about.Author},
		{"COMPANY", about.Company},
		{"COPYRIGHT", about.Copyright},
		{"LANGUAGE", strings.ToLower(about.Language.String())},
		{"MACHINE", machineOf(about.Machine, about.HasMachine)},
		{"SUBTARGET", about.Subtarget},
	} {
		if field.value == "" {
			continue
		}

		// A newline in one of these would end the field and start something
		// that looks like another, and a value that was "---" on a line of its
		// own would end the header: the values cannot have lines in them.
		fmt.Fprintf(&sb, "%s: %s\n", field.name, oneLine(field.value))
	}

	sb.WriteString(QDBSeparator + "\n")

	return []byte(sb.String())
}

func partOf(part int) string {
	if part <= 0 {
		return ""
	}

	return strconv.Itoa(part)
}

// The build fields are written in lower case, because they are identifiers
// something filters on rather than prose for reading, and because both of the
// parsers that take them back are insensitive to it anyway.
//
// LANGUAGE has no helper and is never left out: there are two languages and no
// third state for "not said", so every header written from here says one. A
// file from before the field existed does not, and reads back as Spanish,
// which is what the zero value means. See internal/definitions/language.

// machineOf leaves the line out where the header has nothing to say, which is
// the question HasMachine exists to answer: arch.PC is nought.
func machineOf(m arch.Machine, said bool) string {
	if !said {
		return ""
	}

	return strings.ToLower(m.String())
}

func oneLine(value string) string {
	return strings.TrimSpace(strings.NewReplacer("\n", " ", "\r", " ").Replace(value))
}

// ErrNotQDB is a file that does not begin the way one of these does.
var ErrNotQDB = errors.New("not a QDAAD adventure file")

// OpenQDB reads one back: what the header says, and the files behind it.
//
// Everything in memory, which is what the sizes allow — the largest release in
// the example trees is under half a megabyte — and what lets a player open an
// adventure without writing anything to disk.
func OpenQDB(file []byte) (QDBAbout, map[string][]byte, error) {
	head, err := qdbHeadIn(file)
	if err != nil {
		return QDBAbout{}, nil, err
	}

	about := readQDBHead([]byte(head))
	at := len(head) + len(QDBSeparator) + 2

	zipped, err := gzip.NewReader(bytes.NewReader(file[at:]))
	if err != nil {
		return QDBAbout{}, nil, fmt.Errorf("%s: the archive behind the header: %w", QDBSuffix, err)
	}

	defer func() { _ = zipped.Close() }()

	out := map[string][]byte{}
	archive := tar.NewReader(zipped)

	for {
		entry, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return QDBAbout{}, nil, err
		}

		if entry.Typeflag != tar.TypeReg {
			continue
		}

		body, err := io.ReadAll(archive)
		if err != nil {
			return QDBAbout{}, nil, err
		}

		// Without the folder it was packed under: what a player wants is the
		// names the release gave its files.
		out[entry.Name[strings.LastIndex(entry.Name, "/")+1:]] = body
	}

	return about, out, nil
}

// QDBHeadMax is the most of a file that is read looking for the end of its
// header.
//
// A header has no declared length — that is the point of the separator — so a
// reader of one has to stop somewhere. Sixty-four kibibytes is far more than
// an honest header needs: the longest the example trees build is under four
// hundred bytes, and a hundred and sixty times that leaves room for a title
// nobody would write.
//
// It is small enough to matter at the other end. A server scanning a
// directory of adventures reads the front of every file it finds, and without
// a ceiling a fifty-megabyte file that happens to begin with the magic would
// be read into memory to find out it is not one.
const QDBHeadMax = 64 << 10

// ErrHeaderTooLong is a file that begins like one of these and does not end
// its header inside QDBHeadMax.
//
// A separate error from ErrNotQDB on purpose. "This is not an adventure file"
// and "this is one and something is wrong with it" want different answers from
// whoever is reading: the first is a file to pass over and the second is one
// to look at.
var ErrHeaderTooLong = errors.New("the header does not end")

// ReadQDBHead reads the header of an adventure file and nothing behind it.
//
// Bounded, and from a stream rather than from bytes, which is what a
// catalogue of hundreds of these needs: QDBHead and session.Head read a whole
// file into memory to answer a question its first four hundred bytes answer.
//
// It gives back the fields and the block as it was written, because both are
// wanted and neither can be had from the other: a menu filters on the fields,
// and "qrun --info" prints the block exactly as somebody typed it.
func ReadQDBHead(r io.Reader) (QDBAbout, string, error) {
	head, err := io.ReadAll(io.LimitReader(r, QDBHeadMax))
	if err != nil {
		return QDBAbout{}, "", err
	}

	text, err := qdbHeadIn(head)
	if err != nil {
		return QDBAbout{}, "", err
	}

	return readQDBHead([]byte(text)), text, nil
}

// qdbHeadIn is the one place that decides where a header ends. Everything that
// reads one goes through here, so there is a single answer to that question
// and not three that could drift apart.
func qdbHeadIn(file []byte) (string, error) {
	if !bytes.HasPrefix(file, []byte(QDBMagic)) {
		// A file shorter than the magic cannot be said to begin with it, and is
		// not one of these either way.
		return "", ErrNotQDB
	}

	// The header ends at a line of three hyphens. The first one is the one
	// that counts: nothing in the header can hold a newline, so a line that is
	// only "---" cannot be anything else.
	head, _, found := bytes.Cut(file, []byte("\n"+QDBSeparator+"\n"))
	if !found {
		// Whether that is because the file is not one of these or because its
		// header outgrew what anybody reads is the difference between the two
		// errors, and a reader that has only part of the file cannot tell
		// which from the part it has.
		if len(file) >= QDBHeadMax {
			return "", fmt.Errorf("%w inside %d bytes", ErrHeaderTooLong, QDBHeadMax)
		}

		return "", fmt.Errorf("%w: the header has no %q line to end it", ErrNotQDB, QDBSeparator)
	}

	return string(head), nil
}

// QDBHead is the header of a file, as it was written, and nothing else read.
//
// For saying what an adventure file is without opening the archive behind it,
// which is what "qrun --info" does: the point of the header is that a reader
// does not have to unpack a thing to find out what it has.
func QDBHead(file []byte) (string, error) {
	return qdbHeadIn(file)
}

// readQDBHead takes the fields back out of the block, which is everything
// before the separator.
//
// A line it does not know is skipped rather than refused. The header is for
// people as much as for us, and a version of these tools that writes a field
// this one has never heard of should still be playable.
//
// A value it cannot read is the other half of that and gets the same answer:
// the field is left unsaid rather than guessed at. "MACHINE: zx128" is a
// machine we have never heard of, and an adventure whose header is wrong about
// one thing is still an adventure.
func readQDBHead(head []byte) QDBAbout {
	var about QDBAbout

	for line := range strings.SplitSeq(string(head), "\n") {
		name, value, ok := strings.Cut(line, ": ")
		if !ok {
			continue
		}

		value = strings.TrimSpace(value)

		switch strings.TrimSpace(name) {
		case "BUILD TIMESTAMP":
			if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
				about.Built = time.Unix(seconds, 0)
			}
		case "COMPILER":
			about.Compiler = value
		case "WORK":
			about.Work = value
		case "TITLE":
			about.Title = value
		case "PART":
			about.Part, _ = strconv.Atoi(value)
		case "PARTS":
			about.Parts, _ = strconv.Atoi(value)
		case "AUTHOR":
			about.Author = value
		case "COMPANY":
			about.Company = value
		case "COPYRIGHT":
			about.Copyright = value

		case "LANGUAGE":
			// A name we do not know leaves the field at its zero value, which
			// is Spanish, rather than being refused: the header of an
			// adventure is not the place to be strict about a word.
			if l, err := language.Parse(value); err == nil {
				about.Language = l
			}

		case "MACHINE":
			if m, err := arch.Parse(value); err == nil {
				about.Machine, about.HasMachine = m, true
			}

		case "SUBTARGET":
			about.Subtarget = value
		}
	}

	return about
}
