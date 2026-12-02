package pack

import (
	"encoding/binary"
	"fmt"
)

// The loader: a program that puts the cover up, waits for a key, and runs the
// interpreter in its place.
//
// It exists because ADP does not do it. The Atari's own interpreter shows a
// cover before anything else — the edition of 1989 carries a PART1.SCR and that
// is what it is for — and ADP's Atari build opens only .dat, .FNT and .ch0
// beside the database (src-atarist/video.cpp:767-870), so with ADP a cover is a
// file nobody looks at. This is the program that looks at it.
//
// What it does, in order: give back the memory it is not using, so that Pexec
// has somewhere to load the interpreter; set the 320x200 screen; set the
// palette; copy the picture to where Physbase says the screen is; wait for a
// key read raw, so that nothing is echoed over the picture; and Pexec the
// interpreter, which takes its place and never comes back.
//
// The source is script/stloader/loader.s and the bytes below are what the
// assembler made of it. They are written out here rather than assembled at
// build time for the reason the Spectrum's and the Amstrad's loaders are: a
// release has to build on a checkout with nothing installed, and a cross
// assembler is not nothing. script/stloader/build.sh reassembles the source and
// holds the result against this.
//
// Every instruction is PC-relative, so the program carries no relocation table
// and loads anywhere. The cover travels inside it, palette and pixels both,
// which is why there is no file to open and no path to get wrong.
var stLoaderCode = []byte{
	0x2A, 0x6F, 0x00, 0x04, 0x20, 0x2D, 0x00, 0x0C, 0xD0, 0xAD, 0x00, 0x14,
	0xD0, 0xAD, 0x00, 0x1C, 0x06, 0x80, 0x00, 0x00, 0x01, 0x00, 0x2F, 0x00,
	0x2F, 0x0D, 0x42, 0x67, 0x3F, 0x3C, 0x00, 0x4A, 0x4E, 0x41, 0x4F, 0xEF,
	0x00, 0x0C, 0x42, 0x67, 0x2F, 0x3C, 0xFF, 0xFF, 0xFF, 0xFF, 0x2F, 0x3C,
	0xFF, 0xFF, 0xFF, 0xFF, 0x3F, 0x3C, 0x00, 0x05, 0x4E, 0x4E, 0x4F, 0xEF,
	0x00, 0x0C, 0x48, 0x7A, 0x00, 0x4E, 0x3F, 0x3C, 0x00, 0x06, 0x4E, 0x4E,
	0x5C, 0x8F, 0x3F, 0x3C, 0x00, 0x02, 0x4E, 0x4E, 0x54, 0x8F, 0x22, 0x40,
	0x41, 0xFA, 0x00, 0x58, 0x30, 0x3C, 0x1F, 0x3F, 0x22, 0xD8, 0x51, 0xC8,
	0xFF, 0xFC, 0x3F, 0x3C, 0x00, 0x07, 0x4E, 0x41, 0x54, 0x8F, 0x42, 0xA7,
	0x48, 0x7A, 0x00, 0x1E, 0x48, 0x7A, 0x00, 0x12, 0x42, 0x67, 0x3F, 0x3C,
	0x00, 0x4B, 0x4E, 0x41, 0x4F, 0xEF, 0x00, 0x10, 0x42, 0x67, 0x4E, 0x41,
	0x41, 0x44, 0x50, 0x2E, 0x50, 0x52, 0x47, 0x00, 0x00, 0x00,
}

// Where the cover goes inside it, and what the program is called that it runs.
//
// The two offsets are the assembler's, read off the object file rather than
// counted by hand: palette is at 0x8E and pixels at 0xAE, which is the end of
// the code with "ADP.PRG" and an empty command line behind it.
const (
	stLoaderPalette = 0x8E
	stLoaderPixels  = 0xAE
	// stInterpreter is the name the loader runs, and so the name the
	// interpreter goes out under when a release has a cover. Without one there
	// is nothing to run first and the interpreter takes the adventure's own
	// name, which is what somebody looking at a directory wants to see.
	stInterpreter = "ADP.PRG"
)

// A GEMDOS program: a header of 28 bytes, the code, and a relocation table.
//
//	2  0x601A, which is what says this is a program
//	4  how long the text is
//	4  the data
//	4  the bss
//	4  the symbol table
//	4  reserved
//	4  flags
//	2  the absolute flag
//
// The relocation table is one long of zero, which is how a program with nothing
// to relocate says so. Setting the absolute flag instead would say the same
// thing and is the older way; TOS reads both, and four zero bytes are harder to
// get wrong than a flag whose sense is inverted.
const stProgramHeader = 28

// stLoader builds the loader with a cover inside it.
//
// cover is a DEGAS screen as stDegas writes it: a word of resolution, the
// palette, the pixels and the colour cycling. The resolution and the cycling
// stay behind — the program sets the screen itself and has nothing to animate.
func stLoader(cover []byte) ([]byte, error) {
	if len(cover) != stDegasSize {
		return nil, fmt.Errorf("a cover is %d bytes and this one is %d",
			stDegasSize, len(cover))
	}

	text := make([]byte, stLoaderPixels+stDegasScreen)

	copy(text, stLoaderCode)
	copy(text[stLoaderPalette:], cover[2:2+stDegasPalette])
	copy(text[stLoaderPixels:], cover[2+stDegasPalette:2+stDegasPalette+stDegasScreen])

	out := make([]byte, stProgramHeader, stProgramHeader+len(text)+4)

	binary.BigEndian.PutUint16(out[0:], 0x601A)
	binary.BigEndian.PutUint32(out[2:], uint32(len(text)))

	out = append(out, text...)

	// No fixups.
	return append(out, 0, 0, 0, 0), nil
}
