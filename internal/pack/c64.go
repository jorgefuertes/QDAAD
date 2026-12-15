package pack

import (
	"fmt"
	"sort"

	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/runtime"
)

// A Commodore release is files on a 1541 disk, and the disk is one we are
// given.
//
// DAAD READY starts from its own C64_<LANG>.D64 and writes into it with VICE's
// c1541 — C64.BAT:49 and :113-120 — and the reason is not laziness: that image
// already carries the 214-byte boot loader the player types LOAD"DAAD",8 for,
// and the loader hardcodes the names it pulls in. So the release is three files
// and the pictures, under the names the loader and the interpreter open, and
// the machine takes it from there. See runtime.Template.
//
// What a player does: LOAD"DAAD",8 then RUN. DAAD brings in APART1, which is
// the character set and the code for it; APART1 brings in EDI or SDI, which is
// the interpreter; and the interpreter opens BPART1, which is the adventure.
const (
	// c64Code is the font and the part-one code, which the loader names.
	c64Code = "APART1"
	// c64Database is the adventure. The name is the loader's and not a choice:
	// there is an APART1 and a BPART1 because a two-part release was meant to
	// be two of each, which is work nothing here does yet.
	c64Database = "BPART1"
	// The interpreter, under the name the loader ends with. Not the name of the
	// file it comes out of, which is dc64ief3.prg.
	c64PlayerEnglish = "EDI"
	c64PlayerSpanish = "SDI"
)

// C64Release gathers a Commodore build: the code with the font in it, the
// adventure, the interpreter, and the texts the processes read off the disk.
//
// The order matters and is the kit's. A 1541 allocates from wherever the last
// file left off, so the order files are handed over IS the layout of the disk:
// the same release written in another order is another disk, and the one that
// can be held against DAAD READY's is this one.
func C64Release(database []byte, opts Options) (*Release, error) {
	_, interpreter, err := runtime.Interpreter(runtime.C64, opts.Language)
	if err != nil {
		return nil, err
	}

	companions, err := runtime.Companions(runtime.C64)
	if err != nil {
		return nil, err
	}

	code, err := c64Charset(opts.Charset, companions)
	if err != nil {
		return nil, err
	}

	player := c64PlayerSpanish
	if opts.Language == language.LanguageEnglish {
		player = c64PlayerEnglish
	}

	release := NewRelease(
		File{
			Name: c64Code, Body: code,
			Note: "the character set and the code that puts it where the VIC can see it",
		},
		File{
			Name: c64Database, Body: c64Header(database),
			Note: "the adventure, behind its load address",
		},
		File{
			Name: player, Body: interpreter,
			Note: "the interpreter, under the name the boot loader loads",
		},
	)

	// This machine shows nothing while it loads. DAAD READY converts a cover
	// for every target that has one and has no step for this one at all — no
	// DAAD.ART anywhere in C64.BAT, where PC.BAT:127 converts its DAAD.PCX —
	// and the boot loader goes straight from LOAD to APART1. Said rather than
	// dropped: a tree that declares a loading screen and gets no warning is a
	// tree whose author thinks it has one.
	if len(opts.Loading) > 0 {
		opts.Note.say(NoticeLeftOut,
			"the loading screen is left out: this machine's loader shows nothing"+
				" before the adventure, and DAAD READY converts no cover for it")
	}

	// The pictures, ascending, which is the order DAAD READY writes them in
	// and therefore the order they lie on the disk.
	numbers := make([]int, 0, len(opts.Images))
	for n := range opts.Images {
		numbers = append(numbers, n)
	}

	sort.Ints(numbers)

	for _, n := range numbers {
		picture, err := c64Picture(opts.Images[n], opts.Lines)
		if err != nil {
			return nil, fmt.Errorf("picture %d: %w", n, err)
		}

		release.Add(c64PictureName(n), fmt.Sprintf("picture %d", n), picture)
	}

	texts, err := c64XMessageFiles(opts)
	if err != nil {
		return nil, err
	}

	for _, f := range texts {
		release.Add(f.Name, f.Note, f.Body)
	}

	// What a rebuild clears. A picture left behind from a build that had it is
	// opened as readily as a fresh one, and the saved games beside it are not
	// ours to remove.
	release.Owns("*"+c64PictureSuffix, c64Code, c64Database,
		c64PlayerEnglish, c64PlayerSpanish)

	return release, nil
}

// c64Header puts the two bytes in front of the database that say where it
// loads.
//
// This is DRB's -ch, which DAAD READY passes for this machine and the Plus/4 and
// for nothing else: drb.php:1328 calls it the Commodore header and :1493-1509
// writes the base address low byte first and nothing more. The address is taken
// from arch rather than written out here, which is where drb.php takes it from
// too.
//
// It is the packager's and not the compiler's because it is not part of the
// database: every pointer inside is already relative to that base, and a
// comparison against DRB's own output is a comparison of the bytes behind these
// two. See script/compare-drb.sh, which runs this machine without -ch.
func c64Header(database []byte) []byte {
	base := arch.C64.BaseAddress("")

	out := make([]byte, 0, len(database)+2)
	out = append(out, byte(base), byte(base>>8))

	return append(out, database...)
}

// C64Disk writes a Commodore release onto a 1541 floppy.
func C64Disk(database []byte, opts Options) ([]byte, error) {
	release, err := C64Release(database, opts)
	if err != nil {
		return nil, err
	}

	name, template, err := runtime.Template(runtime.C64, opts.Language)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	disk, err := release.AsD64(template)
	if err != nil {
		return nil, err
	}

	return disk, nil
}
