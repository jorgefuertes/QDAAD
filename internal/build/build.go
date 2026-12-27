// Package build is what the compiler hands to the packager.
//
// The two steps used to be one command, and the seam between them was a
// function call. Pulling them apart needs the seam written down: qdaad
// compiles and writes a directory, qpack reads directories and writes the tape
// or the disk. A directory rather than a file, because a compiled part is more
// than its database — and because an adventure of two parts is two of these.
//
// What goes in it is everything the packager cannot work out for itself:
//
//   - The database. The packager could read the machine and the language out
//     of its byte 1, and does check them, but it has to be told the rest.
//   - The subtarget, which is nowhere in the database. A 48K Spectrum, a +3, a
//     Next and an esxDOS build all write ZX in that byte, and they want
//     different interpreters and different containers.
//   - The character set, when the adventure has one of its own. It travels in
//     a comment in the source, which the packager never sees — and an
//     adventure built with somebody else's font is one that plays with the
//     little icons beside its objects turned into letters.
//   - Which part this is, because a two-part release names its files by part
//     and nothing else says whether this is the first or the second.
package build

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
)

// The names inside a build directory. They are plain on purpose: somebody
// looking at one should be able to tell what it holds without a tool.
const (
	manifestFile = "build.toml"
	databaseFile = "database.ddb"
	charsetFile  = "charset.chr"
	// loadingFile is the picture the machine shows while the rest goes in. It
	// is one screen in the target's own format, which on a Spectrum is the
	// 6912 bytes of video memory, so a packager can send it to the screen and
	// have nothing to work out.
	loadingFile = "loading.scr"
	// xmessagesFile is the texts that live outside the database, read off disk
	// as a condact asks for them. The interpreter opens it as "0.XMB" and the
	// packager is what renames it: in here it says what it is.
	xmessagesFile = "xmessages.xmb"
	// imagesDir holds the pictures, one file per picture, named by the number
	// a PICTURE names it with. What is in them is whatever the target machine
	// takes — a Spectrum screen for a Spectrum — because converting between
	// machines is the compiler's business and not the packager's.
	imagesDir = "images"
)

// Build is one compiled part, ready to be packaged.
type Build struct {
	Machine   arch.Machine
	Subtarget string
	Language  language.Language
	Version   uint8
	// Part is which part of the adventure this is, counting from one. An
	// adventure of one part is part one.
	Part int
	// Tokens is how many entries the compression table has. It is the linker's
	// own count and is nowhere in the database — the table's end is not in any
	// header pointer — so a reader has to deduce it or be told. See
	// internal/pack/qrun.go, which is what being told is for.
	Tokens int

	// About is what the adventure is called and who wrote it, which nothing in
	// a database says. See legacy.Settings for where it comes from and
	// pack.QDB for what reads it.
	About About

	Database []byte
	// Charset is the adventure's own font, or empty to use the built-in one.
	Charset []byte
	// Loading is the picture shown while the rest loads, or empty for none.
	Loading []byte
	// XMessages is the .XMB, or empty for an adventure that has none. It is
	// not optional where it exists: the processes carry offsets into it, so a
	// release without it prints rubbish rather than nothing.
	XMessages []byte
	// Images are the pictures, by the number that shows them. A build with
	// none is the usual case: most of the corpus illustrates with nothing, or
	// with vectors that version 3 cannot draw.
	Images map[int][]byte
	// Palettes are the colours each picture is read through, for the machines
	// whose pictures do not carry their own.
	//
	// Only the Amstrad has them so far, and it needs them: a mode 1 screen is
	// two bits to the pixel and says nothing about what those two bits are
	// worth, so the drawing and its four inks are two files and travel as two.
	// A Spectrum screen carries its attributes and leaves this empty.
	Palettes map[int][]byte
	// Sounds are the samples, by the slot a PICTURE names them with. Only the
	// archive ADP reads carries them, and they share the drawings' numbering
	// because the interpreter does.
	Sounds map[int][]byte
}

// About is the adventure's own name and credits, carried from the source to
// the file a release is handed over as.
//
// Empty fields are the usual case and not a problem: every source written
// before this existed has none, and what reads them leaves out the lines it
// has nothing for.
type About struct {
	Title     string
	Author    string
	Company   string
	Copyright string
	// Work is which adventure this is, as against which part of it or which
	// machine it was built for: the two parts of La Aventura Original have
	// different titles and are one work. Written the way a filename is, and
	// the only field here that is not prose. See legacy.Settings.
	Work string
	// Parts is how many parts the whole work has, which a part cannot count by
	// looking at itself.
	Parts int
}

// Write lays the build out in a directory, making it if it is not there.
func (b Build) Write(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	if err := os.WriteFile(filepath.Join(dir, manifestFile), []byte(b.manifest()), 0o644); err != nil {
		return err
	}

	if err := os.WriteFile(filepath.Join(dir, databaseFile), b.Database, 0o644); err != nil {
		return err
	}

	if err := replaceFile(filepath.Join(dir, charsetFile), b.Charset); err != nil {
		return err
	}

	if err := replaceFile(filepath.Join(dir, loadingFile), b.Loading); err != nil {
		return err
	}

	if err := replaceFile(filepath.Join(dir, xmessagesFile), b.XMessages); err != nil {
		return err
	}

	return b.writeImages(dir)
}

// replaceFile writes a file, or takes away the one that is there when there is
// nothing to write.
//
// The taking away is the point. A build directory is written over rather than
// made afresh, so anything the last build left behind is still in it, and what
// a packager reads is the directory and not the source. Drop a picture from an
// adventure and it would go on being packaged — which is what happened: a
// Spectrum +3 disk carried a drawing the source had stopped carrying, and the
// game went on showing it.
func replaceFile(path string, body []byte) error {
	if len(body) == 0 {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}

		return nil
	}

	return os.WriteFile(path, body, 0o644)
}

// writeImages puts the pictures in a directory of their own, one file each,
// named by number so that the directory reads like the index it becomes.
//
// The directory goes first, for the reason in replaceFile: what is not in this
// build has no business surviving into it.
func (b Build) writeImages(dir string) error {
	into := filepath.Join(dir, imagesDir)
	if err := os.RemoveAll(into); err != nil {
		return err
	}

	if len(b.Images) == 0 {
		return nil
	}

	if err := os.MkdirAll(into, 0o755); err != nil {
		return err
	}

	for number, body := range b.Images {
		name := fmt.Sprintf("%03d.scr", number)
		if err := os.WriteFile(filepath.Join(into, name), body, 0o644); err != nil {
			return err
		}
	}

	// The inks go beside the picture they belong to rather than inside it, so
	// that each file is still the one thing its name says it is.
	for number, body := range b.Palettes {
		name := fmt.Sprintf("%03d.pal", number)
		if err := os.WriteFile(filepath.Join(into, name), body, 0o644); err != nil {
			return err
		}
	}

	// And the samples, under the same numbering and in the same directory: a
	// slot holds a drawing or a sound and never both, so one folder is one
	// numbering.
	for number, body := range b.Sounds {
		name := fmt.Sprintf("%03d.wav", number)
		if err := os.WriteFile(filepath.Join(into, name), body, 0o644); err != nil {
			return err
		}
	}

	return nil
}

// readImages takes them back out. A directory that is not there is a build
// with no pictures, which is not a problem.
func readImages(dir, extension string) (map[int][]byte, error) {
	names, err := filepath.Glob(filepath.Join(dir, imagesDir, "*"+extension))
	if err != nil || len(names) == 0 {
		return nil, err
	}

	out := make(map[int][]byte, len(names))

	for _, name := range names {
		number, err := strconv.Atoi(strings.TrimSuffix(filepath.Base(name), extension))
		if err != nil {
			return nil, fmt.Errorf("%s: a picture is named by its number: %w", name, err)
		}

		if out[number], err = os.ReadFile(name); err != nil {
			return nil, err
		}
	}

	return out, nil
}

// manifest is the file written beside the database, saying what it was built
// for.
//
// It is TOML, in the sense that TOML would read it. Nothing reads it but us
// and it holds a dozen keys of one line each, so it is written and read here
// rather than by a library — the same choice as the header comments a source
// carries, and for the same reason.
func (b Build) manifest() string {
	var sb strings.Builder

	sb.WriteString("# Written by qdaad. This says what the database beside it was\n")
	sb.WriteString("# built for, which is what qpack cannot work out on its own.\n\n")

	fmt.Fprintf(&sb, "machine   = %q\n", strings.ToLower(b.Machine.String()))
	fmt.Fprintf(&sb, "subtarget = %q\n", b.Subtarget)
	fmt.Fprintf(&sb, "language  = %q\n", b.Language.String())
	fmt.Fprintf(&sb, "version   = %d\n", b.Version)
	fmt.Fprintf(&sb, "part      = %d\n", b.Part)
	fmt.Fprintf(&sb, "tokens    = %d\n", b.Tokens)

	// And what the adventure is, which is not what it was built for but
	// travels with it: the file a release is handed over as puts it in its
	// header. Written only where there is something to write, so a manifest
	// stays as short as the adventure said.
	for _, field := range []struct{ name, value string }{
		{"title", b.About.Title},
		{"author", b.About.Author},
		{"company", b.About.Company},
		{"copyright", b.About.Copyright},
		{"work", b.About.Work},
	} {
		if field.value != "" {
			fmt.Fprintf(&sb, "%-9s = %q\n", field.name, field.value)
		}
	}

	// Parts is a count and not a name, so it is left out the way part is
	// written: nought parts is not a number of parts, it is nothing said.
	if b.About.Parts > 0 {
		fmt.Fprintf(&sb, "parts     = %d\n", b.About.Parts)
	}

	return sb.String()
}

// Read takes a build back out of a directory.
func Read(dir string) (Build, error) {
	manifest, err := os.ReadFile(filepath.Join(dir, manifestFile))
	if err != nil {
		return Build{}, fmt.Errorf("%s is not a build directory: %w", dir, err)
	}

	out, err := parseManifest(string(manifest))
	if err != nil {
		return Build{}, fmt.Errorf("%s: %w", filepath.Join(dir, manifestFile), err)
	}

	if out.Database, err = os.ReadFile(filepath.Join(dir, databaseFile)); err != nil {
		return Build{}, err
	}

	// A build with no font of its own is the usual case, so a missing one is
	// not a problem. Anything else going wrong with it is.
	charset, err := os.ReadFile(filepath.Join(dir, charsetFile))
	if err == nil {
		out.Charset = charset
	} else if !os.IsNotExist(err) {
		return Build{}, err
	}

	// Same for the loading picture: most builds have none.
	loading, err := os.ReadFile(filepath.Join(dir, loadingFile))
	if err == nil {
		out.Loading = loading
	} else if !os.IsNotExist(err) {
		return Build{}, err
	}

	// And the xmessages, which most adventures do not have either.
	xmessages, err := os.ReadFile(filepath.Join(dir, xmessagesFile))
	if err == nil {
		out.XMessages = xmessages
	} else if !os.IsNotExist(err) {
		return Build{}, err
	}

	if out.Palettes, err = readImages(dir, ".pal"); err != nil {
		return out, err
	}

	if out.Sounds, err = readImages(dir, ".wav"); err != nil {
		return out, err
	}

	if out.Images, err = readImages(dir, ".scr"); err != nil {
		return Build{}, err
	}

	return out, nil
}

func parseManifest(text string) (Build, error) {
	var out Build

	// Whether the manifest said, rather than whether the field is still zero.
	//
	// Those are not the same question and the difference is a machine: the
	// PC's identifier in a DDB header is 0x00, so arch.PC is the zero value of
	// arch.Machine and a build for one read as "nothing said" — which it did,
	// until a PC release was first asked for.
	var said bool

	for n, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return Build{}, fmt.Errorf("line %d: %q is not key = value", n+1, line)
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"`)

		if err := out.set(key, value); err != nil {
			return Build{}, fmt.Errorf("line %d: %w", n+1, err)
		}

		if key == "machine" {
			said = true
		}
	}

	if !said {
		return Build{}, fmt.Errorf("no machine: a build has to say what it is for")
	}

	return out, nil
}

func (b *Build) set(key, value string) error {
	switch key {
	case "machine":
		machine, err := arch.Parse(value)
		if err != nil {
			return err
		}

		b.Machine = machine

	case "subtarget":
		b.Subtarget = value

	case "language":
		lang, err := language.Parse(value)
		if err != nil {
			return err
		}

		b.Language = lang

	case "version", "part", "tokens":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}

		switch key {
		case "version":
			b.Version = uint8(n)
		case "part":
			b.Part = n
		default:
			b.Tokens = n
		}

	case "title":
		b.About.Title = value
	case "author":
		b.About.Author = value
	case "company":
		b.About.Company = value
	case "copyright":
		b.About.Copyright = value
	case "work":
		b.About.Work = value

	case "parts":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("parts: %w", err)
		}

		b.About.Parts = n

	default:
		return fmt.Errorf("%q is not something a build says about itself", key)
	}

	return nil
}

// SameAdventure reports whether these builds belong together, and says what is
// wrong when they do not.
//
// Packaging two parts means putting two databases on one disk for one
// interpreter, so they have to agree about the machine, the variant of it and
// the language. Two parts that disagree is the kind of mistake that produces a
// disk rather than an error — one that boots, loads part one, and does
// something unaccountable when the player asks for part two.
//
// The work and the number of them are checked too, where the sources said
// them. Those catch the other half of the mistake: not two parts built for
// different machines, but two parts of different adventures, or the same part
// handed over twice.
func SameAdventure(parts []Build) error {
	if len(parts) < 2 {
		return nil
	}

	first := parts[0]

	// Numbered parts only. Nought is "not said" everywhere else here — see
	// pack.partOf — and two parts that never said which they are do not
	// collide, they are just two parts nobody numbered.
	seen := map[int]bool{}
	if first.Part > 0 {
		seen[first.Part] = true
	}

	for _, p := range parts[1:] {
		switch {
		case p.Machine != first.Machine:
			return fmt.Errorf("one part is for a %s and another for a %s", first.Machine, p.Machine)
		case !strings.EqualFold(p.Subtarget, first.Subtarget):
			return fmt.Errorf("one part is for a %s %q and another for a %q",
				first.Machine, first.Subtarget, p.Subtarget)
		case p.Language != first.Language:
			return fmt.Errorf("one part speaks %s and another %s", first.Language, p.Language)

		// Only where both said, because a source written before this existed
		// says neither, and a build of one of those is not a mistake.
		case first.About.Work != "" && p.About.Work != "" && p.About.Work != first.About.Work:
			return fmt.Errorf("one part is of %q and another of %q", first.About.Work, p.About.Work)
		case first.About.Parts > 0 && p.About.Parts > 0 && p.About.Parts != first.About.Parts:
			return fmt.Errorf("one part says the work has %d parts and another says %d",
				first.About.Parts, p.About.Parts)

		case p.Part > 0 && seen[p.Part]:
			return fmt.Errorf("part %d is here twice", p.Part)
		}

		if p.Part > 0 {
			seen[p.Part] = true
		}
	}

	return nil
}
