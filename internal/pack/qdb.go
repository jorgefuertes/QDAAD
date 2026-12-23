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
)

// A .qdb is an adventure in one file: a header that says what it is, a line
// that says the header has ended, and behind it the release as a gzipped tar.
//
//	QDAAD Adventure Authoring System
//	BUILD TIMESTAMP: 1798025370
//	COMPILER: 1.0.18
//	TITLE: La Aventura Original I: La Búsqueda
//	PART: 1
//	AUTHOR: Andrés Samudio
//	COMPANY: Aventuras AD
//	COPYRIGHT: (C) 1989 Aventuras AD, S.L.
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
	// Part is which part of the adventure this is, counting from one.
	Part int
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

	for _, field := range []struct{ name, value string }{
		{"BUILD TIMESTAMP", built},
		{"COMPILER", about.Compiler},
		{"TITLE", about.Title},
		{"PART", partOf(about.Part)},
		{"AUTHOR", about.Author},
		{"COMPANY", about.Company},
		{"COPYRIGHT", about.Copyright},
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
	if !bytes.HasPrefix(file, []byte(QDBMagic)) {
		return QDBAbout{}, nil, ErrNotQDB
	}

	// The header ends at a line of three hyphens. The first one is the one
	// that counts: nothing in the header can hold a newline, so a line that is
	// only "---" cannot be anything else.
	end := bytes.Index(file, []byte("\n"+QDBSeparator+"\n"))
	if end < 0 {
		return QDBAbout{}, nil, fmt.Errorf(
			"%w: the header has no %q line to end it", ErrNotQDB, QDBSeparator)
	}

	about := readQDBHead(file[:end])
	at := end + len(QDBSeparator) + 2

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

// QDBHead is the header of a file, as it was written, and nothing else read.
//
// For saying what an adventure file is without opening the archive behind it,
// which is what "qrun --info" does: the point of the header is that a reader
// does not have to unpack a thing to find out what it has.
func QDBHead(file []byte) (string, error) {
	if !bytes.HasPrefix(file, []byte(QDBMagic)) {
		return "", ErrNotQDB
	}

	end := bytes.Index(file, []byte("\n"+QDBSeparator+"\n"))
	if end < 0 {
		return "", fmt.Errorf("%w: the header has no %q line to end it", ErrNotQDB, QDBSeparator)
	}

	return string(file[:end]), nil
}

// readQDBHead takes the fields back out of the block, which is everything
// before the separator.
//
// A line it does not know is skipped rather than refused. The header is for
// people as much as for us, and a version of these tools that writes a field
// this one has never heard of should still be playable.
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
		case "TITLE":
			about.Title = value
		case "PART":
			about.Part, _ = strconv.Atoi(value)
		case "AUTHOR":
			about.Author = value
		case "COMPANY":
			about.Company = value
		case "COPYRIGHT":
			about.Copyright = value
		}
	}

	return about
}
