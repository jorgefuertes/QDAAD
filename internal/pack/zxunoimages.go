package pack

import "fmt"

// The pictures of a ZX-Uno build, which are files on the card like esxDOS's and
// carry their colour a scanline at a time instead of a cell at a time.
//
// The format is SCRMAKER.PAS:380-432, the converter DAAD READY's ZXUNO target
// runs, and so what a release here is held against:
//
//	0    width in 8x8 characters
//	1    height in 8x8 characters
//	2    width in 6x8 columns, which is the text font
//	3    palette limits, lower
//	4    palette limits, upper
//	5    fixed X, in characters
//	6    fixed Y, in characters
//	7-8  the size of each of the two blocks that follow
//	9-72 the ULAplus palette, always, whether the limits apply it or not
//	73-  the pixels, and then the attributes, both unwoven
//
// The comment over that procedure is wrong from byte 02 on — it has the lower
// palette limit there and omits the width in columns entirely — and it is the
// third stale header comment in this kit. See zxplus3images.go and
// zxesxdosimages.go, where the same thing cost four attempts and two attempts.
// The code above is what the code writes.
//
// Neither block is a screen dump. A Spectrum interleaves its pixel rows — the
// eight scanlines of a character row sit 256 bytes apart — and both blocks here
// undo it: for each character row, its eight scanlines one after another.
//
// The second block is the colours, and what it is depends on the mode the
// interpreter has put the machine in. It puts the SCLD into Timex hicolour,
// where the second display file stops holding an attribute per cell and holds
// one per scanline instead, so a drawing may change ink and paper every line
// down the screen as well as every eight pixels across.
//
// Our drawings cannot. Every one of them is traced from the vectors of 1989 and
// carries a cell's worth of colour and no more, so the eight scanlines of a
// character row are all given that cell's attribute and the screen comes out
// pixel for pixel what a plain Spectrum would show — which is the point of the
// palette below, and is worth being plain about, because the mode's headroom is
// real and this art does not reach it. Nothing here is lost either: the clash
// in a drawing was baked into its cell attributes long before this, and a plane
// that repeats them repeats it. Art drawn for the mode would get the rest.
const (
	// zxunoPictureSuffix is the extension in the mould the interpreter builds
	// its filenames from: "UTO.ZXU" at 0x05D0 of DSZXUNOE3.BIN, with the three
	// digits written over the three letters.
	zxunoPictureSuffix = ".ZXU"
	// zxunoPictureHeader is the geometry in front of the palette: the seven
	// bytes above and the size of a block.
	zxunoPictureHeader = 9
	// zxunoPaletteSize is the ULAplus palette, which is in every one of these
	// files whatever the limits say.
	zxunoPaletteSize = 64
	// zxunoTopOfScreen is the Y every picture is pinned to, for the reason
	// plus3TopOfScreen gives: a floating picture lands wherever the window
	// happens to be, which by the time a PICTURE runs is under the text.
	//
	// SCRMAKER's own default here is 248, which divided by eight is row 31 and
	// means float. ZXUNO.BAT overrides it to 0,0 and so does this.
	zxunoTopOfScreen = 0
	// The entries the file asks to have written, which are ZXUNO.BAT's own
	// 16-63: leave 0 to 15 alone. Those sixteen are CLUT0, which is what the
	// interpreter prints its text with, so an adventure that recoloured them
	// would recolour its own prose.
	//
	// With the palette below it makes no difference either way — writing the
	// interpreter's own table back over itself changes nothing — but the limits
	// are what would protect the text if the table ever stopped being its own,
	// and the reference's answer is the one to keep.
	zxunoPaletteFirst = 16
	zxunoPaletteLast  = 63
)

// zxunoPalette is the ULAplus palette every picture carries.
//
// It is the interpreter's own, read out of it rather than invented: 64 bytes at
// 0x0577 of DSZXUNOE3.BIN and of DSZXUNOS3.BIN, identical in the two, which the
// interpreter loads into the ULAplus registers at start-up — ld hl,$6577 / ld
// e,0 / ld b,$40, at 0x6159, into the writer at 0x6561.
//
// Under ULAplus the top two bits of an attribute pick one of four CLUTs, and
// this table is built so that the two a DAAD drawing can reach render exactly
// as a plain Spectrum would render them: CLUT0 is the eight ordinary colours
// twice, once as inks and once as papers, and CLUT1 is the eight bright ones
// the same way. So BRIGHT is CLUT1 and nothing needs recolouring. The two
// CLUTs above are the same sixteen reversed, which is what FLASH reaches and
// which no drawing of ours sets.
//
// Not SCRMAKER's StandardZXPaletteForZXUNO (SCRMAKER.PAS:62): that one is
// sixteen entries of the sixty-four, it is only ever read to answer a palette
// swap this does not ask for, and it disagrees about two of them — A4 A6 for
// yellow and white where the interpreter has B4 B6. The interpreter is the
// thing that will be running.
var zxunoPalette = [zxunoPaletteSize]byte{
	0x00, 0x02, 0x14, 0x16, 0xA0, 0xA2, 0xB4, 0xB6, // CLUT0 inks
	0x00, 0x02, 0x14, 0x16, 0xA0, 0xA2, 0xB4, 0xB6, // CLUT0 papers
	0x00, 0x03, 0x1C, 0x1F, 0xE0, 0xE3, 0xFC, 0xFF, // CLUT1 inks, the bright eight
	0x00, 0x03, 0x1C, 0x1F, 0xE0, 0xE3, 0xFC, 0xFF, // CLUT1 papers
	0xB6, 0xB4, 0xA2, 0xA0, 0x16, 0x14, 0x02, 0x00, // CLUT2, the ordinary eight reversed
	0xB6, 0xB4, 0xA2, 0xA0, 0x16, 0x14, 0x02, 0x00,
	0xFF, 0xFC, 0xE3, 0xE0, 0x1F, 0x1C, 0x03, 0x00, // CLUT3, the bright eight reversed
	0xFF, 0xFC, 0xE3, 0xE0, 0x1F, 0x1C, 0x03, 0x00,
}

// zxunoPicture turns a Spectrum screen into the file the ZX-Uno interpreter
// opens from the card.
//
// lines is how much of the screen the drawing occupies, or zero to take it down
// to its own last row with a pixel in it. Zero is the useful answer and the
// reference has no way of giving it — SCRMAKER crops every drawing in a build
// to one height — so it is what esxdosPicture does and for the same reasons.
// See pictureLines.
func zxunoPicture(screen []byte, lines int) ([]byte, error) {
	if len(screen) != screenSize {
		return nil, fmt.Errorf("a Spectrum screen is %d bytes, not %d", screenSize, len(screen))
	}

	if lines == 0 {
		lines = pictureLines(screen)
	}

	if lines < 8 || lines > 192 || lines%8 != 0 {
		return nil, fmt.Errorf("a picture is 8 to 192 lines and a multiple of 8, not %d", lines)
	}

	const cellSize = 8

	rows := lines / cellSize
	block := rows * cellSize * bytesWide

	out := make([]byte, 0, zxunoPictureHeader+zxunoPaletteSize+block*2)

	out = append(out,
		canvasWidth/8,     // width in 8x8 characters
		byte(rows),        // height in 8x8 characters
		canvasWidth/6,     // width in 6x8 columns, which is the text font
		zxunoPaletteFirst, // the entries to write, leaving the text's own alone
		zxunoPaletteLast,
		0,                // fixed X: every picture is as wide as the screen
		zxunoTopOfScreen, // pinned to the top, with the text below it
		byte(block),      // and how long each of the two blocks is, which is
		byte(block>>8),   // the width by the height by the eight scanlines
	)

	out = append(out, zxunoPalette[:]...)

	for row := range rows {
		for y := row * cellSize; y < (row+1)*cellSize; y++ {
			at := (y>>6)*2048 + (y&7)*256 + ((y>>3)&7)*bytesWide
			out = append(out, screen[at:at+bytesWide]...)
		}
	}

	// The attributes, one scanline at a time, which is how a cell-coloured
	// drawing is said in a mode that asks per line: the eight scanlines of a
	// character row all take the colour of the row they are in. It is exact
	// rather than a guess at what the art meant, because the art only ever had
	// the one colour there.
	for row := range rows {
		at := screenSize - scrAttributes + row*bytesWide

		for range cellSize {
			out = append(out, screen[at:at+bytesWide]...)
		}
	}

	return out, nil
}

// zxunoPictureName is what a picture is called on the card.
func zxunoPictureName(number int) string {
	return fmt.Sprintf("%03d%s", number, zxunoPictureSuffix)
}
