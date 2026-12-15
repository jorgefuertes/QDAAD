package pack

import (
	"fmt"
	"slices"
)

// The pictures a Commodore release carries, and the format is not written down
// anywhere: it was read out of internal/runtime/assets/c64/dc64ief3.prg, which
// loads at 0x0801, and then confirmed on a real interpreter.
//
// # The name
//
// 0x0AFF fills three decimal digits into the template at 0x0BC6, which reads
// "00064" and is five characters long. So a picture is called 00064, 00164 and
// so on, and the texts' two-digit template sits right behind it at 0x0BCB.
//
// # The file
//
//	'6' '4'   checked at 0x094E, which is how the interpreter decides a
//	          picture is there at all
//	height    in character rows. 0x0981 reads it and branches on it: non-zero
//	          is a HiRes screen, zero is multicolour and the real height is in
//	          the byte behind. The two self-modifying sites at 0x09D6 and
//	          0x0A05 are set to JMP for HiRes and BIT for multicolour, which is
//	          how the colour block and the background byte are skipped here.
//	bitmap    run-coded, eight bytes a cell, cells left to right then down
//	screen    run-coded, one byte a cell: the two inks, foreground in the high
//	          nibble
//
// 0x0B6B is not a decoder but a clear: it fills rows of forty bytes with one
// value, and the interpreter calls it before each block so that what the
// picture does not cover is blank.
//
// # The run coding
//
// 0x0B3A, and it is the simplest scheme that could work: the first byte of a
// block is the mark, and from there anything that is not the mark is itself.
// The mark is followed by a count and a value, and a count of zero ends the
// block.
//
// This is the same shape as msx2RLE and it is deliberately not shared with it.
// There is nothing on this machine to hold a choice of mark against — see
// below — so the two would be one function with a parameter that only ever has
// one caller each.
//
// # What SCRMAKER says, and why it is not followed
//
// work/additional_sources/SCRMAKER.PAS:1114-1125 documents this format as
// having two mark bytes, the second for a block-repeat coding, and a base
// address in front. The interpreter reads none of that: a second marker at
// offset 1 would be taken as a literal by 0x0B40 and shift the whole stream,
// and 0x0B3A writes through the pointer it is handed with nothing to resolve
// an address against. DAAD READY agrees — C64.BAT:81-93 calls SC2DAAD and
// never SCRMAKER — so that target is for something else or was never run.
//
// The reading here was settled by building a picture by hand and looking at
// it: a diagonal of solid cells, white on blue, drawn by dc64isf3.prg under
// VICE. It came out a diagonal, white on blue, in the top twelve rows.
//
// # And why there is no byte comparison
//
// The one tool that writes these is TOOLS\MALUVA\sc2daad.exe, a PE32 binary
// with no source. Nothing in this checkout runs an .exe and there is no .MS2
// or NNN64 file anywhere in work/ to diff against. So the mark this picks is
// ours and need not be anybody else's: the decoder does not care which byte it
// is, and every choice is a correct picture. What the test does instead is
// decode what this writes, with 0x0B3A ported into it.
const (
	c64Magic = "64"
	// c64Columns is the screen in cells, and c64Rows the most there can be.
	c64Columns = 40
	c64Rows    = 25
	// c64CellBytes is a cell of the bitmap: eight rows of eight pixels.
	c64CellBytes = 8
	// c64PictureSuffix is what the name ends with, after the three digits.
	c64PictureSuffix = "64"
)

// The sizes an Art Studio HiRes screen comes in. SCRMAKER.PAS:1128 takes the
// same three: 9000 bytes of picture, with a load address in front of it and a
// border and inks behind, and the tools disagree about how many of those they
// write.
const (
	c64ArtBitmap = c64Columns * c64Rows * c64CellBytes // 8000
	c64ArtScreen = c64Columns * c64Rows                // 1000
	c64ArtAt     = 2                                   // past the load address
)

var c64ArtSizes = []int{9002, 9003, 9009}

// c64PictureName is what the interpreter opens, built the same way 0x0AFF
// builds it.
func c64PictureName(n int) string {
	return fmt.Sprintf("%03d%s", n, c64PictureSuffix)
}

// c64Picture turns an Art Studio HiRes screen into a picture the interpreter
// draws.
//
// lines is how many pixel rows to carry, rounded up to a whole character row
// because that is the unit the format counts in. Zero carries the picture down
// to its own last row with a pixel in it, which is what every other machine
// here does when it is not told.
func c64Picture(art []byte, lines int) ([]byte, error) {
	if err := c64ArtSize(len(art)); err != nil {
		return nil, err
	}

	bitmap := art[c64ArtAt : c64ArtAt+c64ArtBitmap]
	screen := art[c64ArtAt+c64ArtBitmap : c64ArtAt+c64ArtBitmap+c64ArtScreen]

	rows := c64PictureRows(bitmap, lines)
	if rows == 0 {
		return nil, fmt.Errorf("the picture is blank")
	}

	out := make([]byte, 0, 3+len(bitmap)+len(screen))
	out = append(out, c64Magic...)
	out = append(out, byte(rows))
	out = append(out, c64RunCode(bitmap[:rows*c64Columns*c64CellBytes])...)

	return append(out, c64RunCode(screen[:rows*c64Columns])...), nil
}

// c64ArtSize says whether a file is one of the three an Art Studio screen
// comes in, and what it is if not.
func c64ArtSize(size int) error {
	if slices.Contains(c64ArtSizes, size) {
		return nil
	}

	return fmt.Errorf(
		"an Art Studio HiRes screen is %v bytes and this one is %d:"+
			" a Koala or multicolour picture is not built for this machine",
		c64ArtSizes, size)
}

// c64PictureRows is how many character rows of a picture to carry.
//
// The same answer cpcPictureRows gives for the Amstrad, in this machine's
// units: what was asked for if anything was, and otherwise the last row with a
// pixel in it.
func c64PictureRows(bitmap []byte, lines int) int {
	if lines > 0 {
		return min((lines+7)/8, c64Rows)
	}

	for row := c64Rows; row > 0; row-- {
		for _, b := range bitmap[(row-1)*c64Columns*c64CellBytes : row*c64Columns*c64CellBytes] {
			if b != 0 {
				return row
			}
		}
	}

	return 0
}

// c64RunCode compresses a block the way 0x0B3A reads one.
//
// A run of three or fewer is written out as itself, because coding it would
// take as many bytes or more. The mark has to be coded however short its run
// is, or the reader would take it for an escape.
func c64RunCode(data []byte) []byte {
	mark := c64Mark(data)

	out := make([]byte, 0, len(data)+2)
	out = append(out, mark)

	for at := 0; at < len(data); {
		value := data[at]

		run := 0
		for at+run < len(data) && data[at+run] == value {
			run++
		}

		if run > 3 || value == mark {
			run = min(run, 255)
			out = append(out, mark, byte(run), value)
			at += run

			continue
		}

		out = append(out, value)
		at++
	}

	return append(out, mark, 0)
}

// c64Mark picks the escape byte: a value that does not occur at all where
// there is one, because then nothing has to be coded for its own sake, and
// otherwise the rarest.
//
// Nothing holds this against another tool — see the note at the top — so the
// only thing it has to be is a value the decoder will not mistake, and the
// shortest stream is the one worth writing.
func c64Mark(data []byte) byte {
	var count [256]int

	for _, b := range data {
		count[b]++
	}

	mark, least := 0, count[0]

	for value := 1; value < 256; value++ {
		if count[value] < least {
			mark, least = value, count[value]
		}

		if least == 0 {
			break
		}
	}

	return byte(mark)
}
