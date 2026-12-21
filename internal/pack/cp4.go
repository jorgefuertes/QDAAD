package pack

import (
	"fmt"
	"sort"

	"github.com/jorgefuertes/QDAAD/internal/back"
	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/runtime"
)

// A Plus/4 release is files on a 1541 disk, and the disk is one we are given.
//
// It is the Commodore's release with four things renamed, and that is not a
// shortcut: the interpreter is dc64isf3.prg assembled at another address — see
// cp4images.go, where the two are held side by side — so the shape of a
// release follows. DAAD READY starts from its own CP4_<LANG>.D64 and writes
// into it with VICE's c1541 (CP4.BAT:49 and :101-108), because that image
// carries the boot loader the player types LOAD"DAAD",8 for and the loader
// hardcodes the names it pulls in. The template holds that one file and
// nothing else; everything here is written into the free blocks behind it.
//
// What a player does: LOAD"DAAD",8 then RUN. DAAD brings in APART1, which is
// the character set and the code for it; APART1 brings in EDIPLUS4 or
// SDIPLUS4, which is the interpreter; and the interpreter opens BPART1, which
// is the adventure.
const (
	// cp4Code is the font and the part-one code, under the name the loader
	// opens. The names are the Commodore's own — c1541 writes what it is
	// handed in upper case, and the loader inside the template holds APART1
	// and BPART1 as literals.
	cp4Code     = "APART1"
	cp4Database = "BPART1"
	// The interpreter, under the name CP4.BAT:27-29 gives it. Not the name of
	// the file it comes out of, which is dcp4isf3.prg.
	cp4PlayerEnglish = "EDIPLUS4"
	cp4PlayerSpanish = "SDIPLUS4"
)

// CP4Release gathers a Plus/4 build: the code with the font in it, the
// adventure, the interpreter, the pictures and the texts the processes read
// off the disk.
//
// The order matters and is the kit's. A 1541 allocates from wherever the last
// file left off, so the order files are handed over IS the layout of the disk.
func CP4Release(database []byte, opts Options) (*Release, error) {
	_, interpreter, err := runtime.Interpreter(runtime.CP4, opts.Language)
	if err != nil {
		return nil, err
	}

	companions, err := runtime.Companions(runtime.CP4)
	if err != nil {
		return nil, err
	}

	code, err := cp4Charset(opts.Charset, companions)
	if err != nil {
		return nil, err
	}

	player := cp4PlayerSpanish
	if opts.Language == language.LanguageEnglish {
		player = cp4PlayerEnglish
	}

	// No cover and no loader of our own, which is where this parts company
	// with the Commodore. There, the bitmap lives at 0xE000 and nothing the
	// adventure loads reaches it, so a picture put up first survives the
	// eighty seconds of loading; a TED keeps its bitmap at 0x2000, which is
	// exactly where the first thing a picture does is land. See the tree's
	// README.
	release := NewRelease(File{
		Name: cp4Code,
		Body: code,
		Note: "the character set and the code that puts it where the TED can see it",
	})

	release.Add(cp4Database, "the adventure, behind its load address", cp4Header(database))
	release.Add(player, "the interpreter, under the name the boot loader loads", interpreter)

	// The pictures, ascending, which is the order DAAD READY writes them in
	// and therefore the order they lie on the disk.
	numbers := make([]int, 0, len(opts.Images))
	for n := range opts.Images {
		numbers = append(numbers, n)
	}

	sort.Ints(numbers)

	for i, n := range numbers {
		opts.Progress.at(i+1, len(numbers), fmt.Sprintf("picture %d", n))

		picture, err := cp4Picture(opts.Images[n], opts.Lines)
		if err != nil {
			return nil, fmt.Errorf("picture %d: %w", n, err)
		}

		release.Add(cp4PictureName(n), fmt.Sprintf("picture %d", n), picture)
	}

	texts, err := cp4XMessageFiles(opts)
	if err != nil {
		return nil, err
	}

	for _, f := range texts {
		release.Add(f.Name, f.Note, f.Body)
	}

	// What a rebuild clears. A picture left behind from a build that had it is
	// opened as readily as a fresh one, and the saved games beside it are not
	// ours to remove.
	release.Owns("*"+cp4PictureSuffix, cp4Code, cp4Database,
		cp4PlayerEnglish, cp4PlayerSpanish)

	return release, nil
}

// cp4Header puts the two bytes in front of the database that say where it
// loads.
//
// This is DRB's -ch, which DAAD READY passes for this machine and the
// Commodore and for nothing else: drb.php:1319 calls it the Commodore header
// and :1493-1509 writes the base address low byte first and nothing more. The
// address is taken from arch, which is where drb.php takes it from too — and
// here that is 0x7080 and not the Commodore's 0x3880, which is the one number
// in this file that could be copied across by mistake and would not be caught
// by anything until the machine was asked to run it.
//
// It is the packager's and not the compiler's because it is not part of the
// database: every pointer inside is already relative to that base. See
// script/compare-drb.sh, which runs this machine without -ch.
func cp4Header(database []byte) []byte {
	base := arch.CP4.BaseAddress("")

	out := make([]byte, 0, len(database)+2)
	out = append(out, byte(base), byte(base>>8))

	return append(out, database...)
}

// cp4XMessageFiles cuts the texts into the files the interpreter opens, which
// are named by number with no extension.
//
// The Commodore's arithmetic, from the same interpreter: CP4.BAT:107-108
// writes 0 to 32 and the names are two digits, which is as far as both the
// name and a two-byte offset reach.
func cp4XMessageFiles(opts Options) ([]File, error) {
	if len(opts.XMessages) == 0 {
		return nil, nil
	}

	slot := back.XMessageSlot(arch.CP4, "")
	if slot <= 0 {
		return nil, fmt.Errorf("the Plus/4 has no size for an xmessage file")
	}

	const mostFiles = 33

	files := make([]File, 0, (len(opts.XMessages)+slot-1)/slot)

	for at := 0; at < len(opts.XMessages); at += slot {
		number := at / slot
		if number >= mostFiles {
			return nil, fmt.Errorf(
				"the texts outside the database come to %d bytes, which is more than the "+
					"%d files of %d the interpreter can reach",
				len(opts.XMessages), mostFiles, slot)
		}

		files = append(files, File{
			Name: fmt.Sprintf("%02d", number),
			Body: opts.XMessages[at:min(at+slot, len(opts.XMessages))],
			Note: fmt.Sprintf("texts the processes read from disk, offsets %d to %d",
				at, min(at+slot, len(opts.XMessages))-1),
		})
	}

	return files, nil
}

// CP4Disk writes a Plus/4 release onto a 1541 floppy.
func CP4Disk(database []byte, opts Options) ([]byte, error) {
	release, err := CP4Release(database, opts)
	if err != nil {
		return nil, err
	}

	name, template, err := runtime.Template(runtime.CP4, opts.Language)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	return release.AsD64(template)
}
