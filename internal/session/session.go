// Package session is what qrun and qtest both need before either can play.
//
// The two commands are one job split in half — a person at a console, and a
// script with an exit code — and what they share is everything underneath:
// finding the database and the texts beside it, working out which drawings a
// release carries, and opening the trace. None of that belongs to either of
// them, and leaving it in one for the other to reach into is how two commands
// become one again.
package session

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/ddbfile"
	"github.com/jorgefuertes/QDAAD/internal/vm"
)

// Load reads a database, and the .XMB beside it when there is one.
//
// A database does not say whether it has one or where it is: an XMES carries an
// offset into a file whose name is each machine's own business, "0.XMB" on a +3.
// Here the convention is the compiler's — qdaad leaves the file next to the
// database with the same name and an .xmb extension — and a missing one is not
// an error, because most adventures have none. What happens if one was needed
// is that the XMES says so when it runs.
//
// A directory is a release rather than a database, and the database is the one
// .qrun file in it. That is what makes a release one path: the texts and the
// drawings are beside it under names this already knows, so a player types
// where the adventure is and not which three of its files to open.
func Load(path string) (*ddbfile.Reader, []byte, error) {
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		if path, err = database(path); err != nil {
			return nil, nil, err
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}

	db, err := open(data)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}

	beside := strings.TrimSuffix(path, filepath.Ext(path)) + ".xmb"

	xmb, err := os.ReadFile(beside)
	if err != nil && !os.IsNotExist(err) {
		return nil, nil, fmt.Errorf("%s: %w", beside, err)
	}

	return db, xmb, nil
}

// database is the one qpack -f qrun wrote into a release folder.
//
// It refuses rather than picking when there is more than one, because two
// databases in a folder is a folder with two parts of an adventure in it and
// nothing here can know which one was meant.
func database(dir string) (string, error) {
	found, err := filepath.Glob(filepath.Join(dir, "*.qrun"))
	if err != nil {
		return "", err
	}

	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return "", fmt.Errorf(
			"%s holds no .qrun database: a release for this player is what "+
				"qpack -f qrun writes", dir)
	}

	sort.Strings(found)

	return "", fmt.Errorf("%s holds %d databases and nothing says which: %s",
		dir, len(found), strings.Join(found, ", "))
}

// Pictures is which illustrations a directory holds, by the number a
// PICTURE names them with.
//
// The number is the first three digits of the name and the rest is ignored,
// because every machine spells the rest differently: 046.scr on a Spectrum,
// 046.pcx on a PC, 04664 on a Commodore. What they agree on is the three
// digits, which is what the packagers write and what a condact carries.
//
// A directory with no numbered file in it is not an error. It is a release
// that carries no drawings, and then every PICTURE fails — which is exactly
// what happens on the machine.
func Pictures(dir string) ([]int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("the illustrations: %w", err)
	}

	seen := map[int]bool{}

	var numbers []int

	for _, e := range entries {
		if e.IsDir() || len(e.Name()) < 3 {
			continue
		}

		n, err := strconv.Atoi(e.Name()[:3])
		if err != nil || seen[n] {
			continue
		}

		seen[n] = true
		numbers = append(numbers, n)
	}

	return numbers, nil
}

// TranscriptTo opens where everything the adventure said is to be kept.
func TranscriptTo(path string) (io.Writer, func(), error) {
	if path == "" {
		return nil, func() {}, nil
	}

	f, err := os.Create(path)
	if err != nil {
		return nil, nil, err
	}

	return f, func() { _ = f.Close() }, nil
}

// open reads the database.
//
// Our own container first, because it is the one that states where everything
// is instead of leaving it to be worked out. Anything else is tried the old
// way, which is what makes an original tape from 1989 playable too — it just
// cannot promise as much.
func open(data []byte) (*ddbfile.Reader, error) {
	db, err := ddbfile.OpenQRun(data)
	if err == nil {
		return db, nil
	}

	db, ok := ddbfile.At(data, 0)
	if !ok {
		return nil, fmt.Errorf("neither ours (%w) nor one we can work out", err)
	}

	return db, nil
}

// DefaultTraceDir is where a trace goes when only a name is given.
//
// It is a second disk rather than a directory under the project on purpose.
// A trace is bounded now, but it is still the largest thing this writes, and
// the boot volume is the one whose filling up stops everything — the editor,
// the compiler, and the very commands you would reach for to clear it.
const DefaultTraceDir = "/Volumes/QueruData/qdaad-trace"

// Tracer builds the watcher the --trace flag asks for.
//
// The names of the condacts are not given here and cannot be: this runs off the
// flags, before there is a database to ask, and with -T there is one database
// per script. vm.New hands them over when it has both — see vm.CondactNamer —
// so a trace says MESSAGE where it used to say op38.
func Tracer(to, dir string, limit int64) (vm.Watcher, func(), error) {
	switch to {
	case "":
		return vm.NoWatcher{}, func() {}, nil
	case "-":
		// Standard error cannot be rewound, so the limit does not apply: what
		// is on a terminal has already been read by the time it scrolls away.
		return vm.NewTrace(os.Stderr, nil, 0), func() {}, nil
	}

	path, err := tracePath(to, dir)
	if err != nil {
		return nil, nil, err
	}

	f, err := os.Create(path)
	if err != nil {
		return nil, nil, err
	}

	return vm.NewTrace(f, nil, limit), func() { _ = f.Close() }, nil
}

// tracePath works out where the trace is written, and refuses rather than
// falling back.
//
// A name with a directory in it is taken as given: whoever typed a path meant
// it. A bare name goes into the trace directory, and if that directory cannot
// be had — the usual reason being that the disk is not plugged in — this says
// so. Quietly writing to the working directory instead would put the trace on
// exactly the volume it was moved off, and on the day that matters that volume
// is already full.
func tracePath(name, dir string) (string, error) {
	if filepath.Base(name) != name {
		return name, nil
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("no trace directory at %s, so %q has nowhere to go: %w\n"+
			"\tgive --trace a path with a directory in it to write somewhere else",
			dir, name, err)
	}

	return filepath.Join(dir, name), nil
}
