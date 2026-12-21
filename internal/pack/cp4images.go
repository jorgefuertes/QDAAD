package pack

import "fmt"

// The pictures a Plus/4 release carries, and the format is not written down
// anywhere: it was read out of internal/runtime/assets/cp4/dcp4isf3.prg, which
// loads at 0x4001.
//
// # The machine is the Commodore's twin
//
// That interpreter is dc64isf3.prg assembled somewhere else, and the routine
// that proves it is the one that builds a picture's name. The Commodore's at
// 0x0AFF and the Plus/4's at 0x42A5 are the same instructions in the same
// order, and they differ in one operand:
//
//	C64     ldx #$C6 / ldy #$0B / lda #$05    "00064", five characters
//	Plus/4  ldx #$5A / ldy #$45 / lda #$04    "0004",  four
//
// The run coding is the same too. 0x432A here and 0x0B3A there decode byte for
// byte alike, so c64RunCode writes for both and there is one of it.
//
// # The file
//
//	'0' '4'   checked at 0x414D and 0x4154, where the Commodore checks '6','4'
//	height    in character rows, read at 0x4189
//	bitmap    run-coded, eight bytes a cell          → VRAM 0x2000
//	colour    run-coded, one byte a cell, ink high   → VRAM 0x0C00
//	luminance run-coded, one byte a cell, ink LOW    → VRAM 0x0800
//	background one byte, written straight to $FF15
//
// Three blocks where the Commodore has two, and that is the TED rather than a
// different design: a Plus/4 keeps the hue of a cell in one thousand bytes and
// its luminance in another, so what the C64 says in one colour nibble this
// machine says in two. The loader is 0x4175 and it is plain about it — the
// pointer is set to 0x2000, 0x0C00 and 0x0800 in that order and 0x432A is
// called after each.
//
// # The two colour blocks, which cost three runs on the machine
//
// Neither of the things worth knowing about them is deducible, and both were
// found by building a disk and looking at it in xplus4.
//
// **Which is which.** In bitmap mode a TED reads the hues out of its video
// matrix at 0x0C00 and the luminances out of the colour memory at 0x0800, so
// the hues travel first. Written the other way round the picture draws whole
// and comes up purple, because every cell is then handed a luminance for a
// hue.
//
// **And the nibbles are not packed the same way.** In the colour block the ink
// is in the high nibble, as it is on the Commodore; in the luminance block it
// is in the LOW one. Written both the same way the hues are right and every
// foreground comes out at luminance zero — which, over art whose paper is
// black, is a picture drawn correctly in the dark. The way it was settled was
// to fill the luminance block with 0x77 and watch the whole screen brighten,
// which said the block arrives and is read, and then to swap the halves.
//
// 0x4310 is not a decoder but a clear, like the Commodore's 0x0B6B: it fills
// rows of forty bytes with one value and runs over all three areas first, so
// that what the picture does not cover is blank.
//
// # And why there is no byte comparison
//
// The same position the Commodore is in, for the same reason: the one tool
// that writes these is TOOLS\MALUVA\sc2daad.exe, a PE32 binary with no source,
// and SCRMAKER has no CP4 target — its list is SPECTRUM, SPECTRUM128, C64,
// SPECNEXT, ZXUNO, CPC, PC and SAM. There is no NNN4 file anywhere in work/
// either. So the test decodes what this writes with 0x432A's own arithmetic
// and the rest was settled by looking at it in xplus4. See c64images.go, where
// the same thing is said about the machine this one is a copy of.
const (
	cp4Magic = "04"
	// cp4PictureSuffix is what the name ends with, after the three digits: the
	// Commodore's "64" with the six gone, which is 0x42A5's lda #$04.
	cp4PictureSuffix = "4"
	// cp4Background is the byte that goes to $FF15 at 0x41E6, in the TED's own
	// packing: luminance in bits 4-6 and hue in 0-3. Black, which is what the
	// paper of every drawing here is — see the counts in the tree's README —
	// and the one value that cannot be wrong behind art that does not use it.
	cp4Background = 0x00
)

// The TED's two halves of a colour, by the Commodore index the art is drawn in.
//
// A C64 has sixteen colours and a Plus/4 has fifteen hues with eight
// luminances over each, so a drawing made for one has to be said again for the
// other. This table is not a guess: it is every C64 colour matched to the
// nearest of the TED's 128 by distance in RGB, over VICE's own Colodore
// palettes for both machines — share/vice/C64/colodore.vpl and
// share/vice/PLUS4/colodore_ted.vpl. No two Commodore colours land on the same
// pair, which cp4images_test.go asks for: a table that merged any of the
// twelve the drawings use would lose a colour of the art silently.
//
// It was written by eye first and the greys and the blue came out a notch too
// dark — the TED's luminance scale is not linear and four of eight is dimmer
// than it reads. The arithmetic is here because it can be rerun.
var cp4Palette = [16]struct{ hue, luminance byte }{
	{0, 0}, // black
	{1, 7}, // white
	{2, 3}, // red
	{3, 5}, // cyan
	{4, 4}, // purple
	{5, 4}, // green
	{6, 3}, // blue
	{7, 6}, // yellow
	{8, 3}, // orange
	{9, 2}, // brown
	{2, 4}, // light red, which is red with the luminance up
	{1, 3}, // dark grey, which on a TED is white held down
	{1, 4}, // grey
	{5, 6}, // light green
	{6, 4}, // light blue
	{1, 5}, // light grey
}

// cp4PictureName is what the interpreter opens, built the same way 0x42A5
// builds it.
func cp4PictureName(n int) string {
	return fmt.Sprintf("%03d%s", n, cp4PictureSuffix)
}

// cp4Picture turns an Art Studio HiRes screen into a picture the interpreter
// draws.
//
// The input is the Commodore's own: the same 9002-byte files the C64 tree
// carries, made by script/c64pic out of the Amstrad's drawings. Both machines
// are forty cells across with two inks to a cell, so there is one set of art
// and no second conversion — what differs is only how the colour is said.
//
// lines is how many pixel rows to carry, rounded up to a whole character row
// because that is the unit the format counts in. Zero carries the picture down
// to its own last row with a pixel in it.
func cp4Picture(art []byte, lines int) ([]byte, error) {
	if err := c64ArtSize(len(art)); err != nil {
		return nil, err
	}

	bitmap := art[c64ArtAt : c64ArtAt+c64ArtBitmap]
	screen := art[c64ArtAt+c64ArtBitmap : c64ArtAt+c64ArtBitmap+c64ArtScreen]

	rows := c64PictureRows(bitmap, lines)
	if rows == 0 {
		return nil, fmt.Errorf("the picture is blank")
	}

	cells := rows * c64Columns

	luminance := make([]byte, cells)
	colour := make([]byte, cells)

	for i, pair := range screen[:cells] {
		ink, paper := cp4Palette[pair>>4], cp4Palette[pair&0x0F]

		// The ink is in the LOW nibble here and in the high one above, and
		// that is not a slip. See the note on the two blocks.
		luminance[i] = paper.luminance<<4 | ink.luminance
		colour[i] = ink.hue<<4 | paper.hue
	}

	out := make([]byte, 0, 4+len(bitmap)+cells*2)
	out = append(out, cp4Magic...)
	out = append(out, byte(rows))
	out = append(out, c64RunCode(bitmap[:cells*c64CellBytes])...)
	out = append(out, c64RunCode(colour)...)
	out = append(out, c64RunCode(luminance)...)

	// The background, which 0x41E3 reads as the one byte after the three
	// blocks and hands straight to the TED.
	return append(out, cp4Background), nil
}
