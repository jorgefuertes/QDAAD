package pack

import "fmt"

// The pictures an MSX release carries, and the format is not written down
// anywhere: it was read out of internal/runtime/assets/msx1/DMSXIEF3.BIN, which
// msxdaad.com loads at 0xB000.
//
// # The name
//
// 0xB3D9 writes three ASCII digits over the FCB at 0xB446, which holds
// "000     MS2". So a picture is 000.MS2, 001.MS2 and so on, and the xmessages'
// "0       XMB" sits behind it at 0xB451.
//
// # The file
//
//	0     height in pixels. 0xB1DC reads it and 0xB1DF shifts it right three
//	      times, so what the interpreter wants is character rows and what the
//	      file carries is the eight times that. The kit passes IMGLINES here —
//	      MSX1.BAT:85-88 hands SC2DAAD that argument and nothing else.
//	1-    the pattern table, rows × 256 bytes, straight into VRAM 0x0000
//	      the colour table,  rows × 256 bytes, straight into VRAM 0x2000
//
// There is no width, no position and no palette, and none of the three is
// missing: a SCREEN 2 is always thirty-two cells across, a picture is always at
// the top, and the colours are in the second table rather than in a palette.
//
// # How it is read
//
// 0xB417 is the whole of the loader and it is barely a loader: set the VDP
// write address, then repeat `rows` times a 256-byte random block read followed
// by an OUTI loop into port 0x98. A character row of a SCREEN 2 table is
// thirty-two cells of eight bytes, which is 256 — so one block is one row, and
// nothing in the file is coded, counted or compressed.
//
// 0xB3F0 runs first and is the same loop over a buffer it has just zeroed: it
// blanks `rows` rows of the colour table before the pattern goes in, so that
// the picture draws against nothing rather than against the last one's colours.
//
// # Two things this does not have to do
//
// **No de-interleaving.** A Spectrum keeps the eight scanlines of a character
// row 256 bytes apart and every format in this packager has to undo it. A
// SCREEN 2 pattern table is already cell by cell, eight bytes each, so the
// loop here reads the screen out of order and writes it in order, which is the
// same work the other way round.
//
// **No loss of colour.** A SCREEN 2 carries an ink and a paper for every
// scanline where a Spectrum carries them for every cell of eight, so our
// drawings — traced from the vectors of 1989, one colour to a cell — are said
// here exactly, with the cell's pair repeated down its eight rows. The headroom
// is real and this art does not reach it, which is the ZX-Uno's story again.
//
// # And why there is no byte comparison
//
// The one tool that writes these is TOOLS\MALUVA\sc2daad.exe, a PE32 binary
// with no source, and SCRMAKER — which replaces it for the machines whose
// interpreters came from DAAD's own source — has no MSX target at all: its
// list is SPECTRUM, SPECTRUM128, C64, SPECNEXT, ZXUNO, CPC, PC and SAM, and
// MSX1.BAT calls SC2DAAD for that reason. There is no .MS2 anywhere in work/
// to diff against either. This is the Commodore's position exactly — see
// c64images.go — and it is settled the same way: the format is read out of the
// interpreter, the test decodes what this writes with 0xB417's own arithmetic,
// and the result is looked at on the machine.
const (
	// msx1PictureSuffix is the extension in the FCB the interpreter fills in.
	msx1PictureSuffix = ".MS2"
	// msx1PictureHeader is the whole header: one byte of height.
	msx1PictureHeader = 1
	// msx1CellBytes is how much of either table one cell takes, which is also
	// how many scanlines a cell has.
	msx1CellBytes = 8
	// msx1RowBytes is one character row of either table: thirty-two cells of
	// eight bytes, which is the 256 the loader reads at a time.
	msx1RowBytes = bytesWide * msx1CellBytes
)

// msx1Colour turns a Spectrum attribute into a SCREEN 2 colour byte: the ink in
// the high nibble and the paper in the low one, which is the order 0xB417 blows
// into the colour table and the VDP reads out of it.
//
// The mapping is ours and there is nothing to hold it against. A TMS9918 has
// fifteen colours and a Spectrum eight-and-bright, and the two sets are not the
// same set: the MSX has two greens and two reds where the Spectrum has one of
// each and a BRIGHT bit over all of them, and it has a grey the Spectrum has
// not. So the bright eight take the MSX's light colours and the plain eight its
// dark ones, with two choices worth naming — plain white becomes grey, which is
// what leaves bright white somewhere to be, and plain black and bright black
// are both black, because the MSX has only the one and colour 0 is transparent
// rather than a ninth.
//
// Settled by looking at it, which is the only way it could be: see
// examples/AO/MSX/MSX1/README.md.
func msx1Colour(attribute byte) byte {
	plain := [8]byte{
		1,  // black
		4,  // dark blue
		6,  // dark red
		13, // magenta
		12, // dark green
		7,  // cyan
		10, // dark yellow
		14, // grey, so that bright white has somewhere of its own
	}

	bright := [8]byte{
		1,  // black, which the MSX has only one of
		5,  // light blue
		8,  // medium red
		13, // magenta
		3,  // light green
		7,  // cyan
		11, // light yellow
		15, // white
	}

	table := &plain
	if attribute&0x40 != 0 {
		table = &bright
	}

	ink := table[attribute&7]
	paper := table[(attribute>>3)&7]

	return ink<<4 | paper
}

// msx1Picture turns a Spectrum screen into the file the MSX interpreter opens
// from the disk.
//
// lines is how much of the screen the drawing occupies, or zero to take it down
// to its own last row with a pixel in it. Zero is the useful answer and the
// reference has no way of giving it — SC2DAAD crops every drawing in a build to
// the one IMGLINES — so it is what every other target here does. See
// pictureLines.
func msx1Picture(screen []byte, lines int) ([]byte, error) {
	if len(screen) != screenSize {
		return nil, fmt.Errorf("a Spectrum screen is %d bytes, not %d", screenSize, len(screen))
	}

	if lines == 0 {
		lines = pictureLines(screen)
	}

	if lines < 8 || lines > 192 || lines%8 != 0 {
		return nil, fmt.Errorf("a picture is 8 to 192 lines and a multiple of 8, not %d", lines)
	}

	rows := lines / msx1CellBytes

	out := make([]byte, 0, msx1PictureHeader+rows*msx1RowBytes*2)

	// In pixels and not in rows: 0xB1DF divides by eight and it is the kit's
	// IMGLINES that goes in here.
	out = append(out, byte(lines))

	// The patterns, cell by cell, which is what the table wants and what a
	// Spectrum screen is not.
	for row := range rows {
		for x := range bytesWide {
			for line := range msx1CellBytes {
				y := row*msx1CellBytes + line
				at := (y>>6)*2048 + (y&7)*256 + ((y>>3)&7)*bytesWide

				out = append(out, screen[at+x])
			}
		}
	}

	// And the colours, laid out the same way: a byte for every scanline, all
	// eight of a cell carrying that cell's own pair.
	for row := range rows {
		for x := range bytesWide {
			colour := msx1Colour(screen[screenSize-scrAttributes+row*bytesWide+x])

			for range msx1CellBytes {
				out = append(out, colour)
			}
		}
	}

	return out, nil
}

// msx1PictureName is what a picture is called on the disk.
func msx1PictureName(number int) string {
	return fmt.Sprintf("%03d%s", number, msx1PictureSuffix)
}
