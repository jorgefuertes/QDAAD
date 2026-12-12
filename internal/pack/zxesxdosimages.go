package pack

import "fmt"

// The pictures of an esxDOS build, which are files on the card and travel
// uncompressed.
//
// The format is SCRMAKER.PAS:951-1042, the converter DAAD READY's ESXDOS target
// runs, and so what a release here is held against:
//
//	0    width in 8x8 characters
//	1    height in 8x8 characters
//	2    width in 6x8 columns, which is the text font
//	3    fixed X, in characters
//	4    fixed Y, in characters
//	5-6  how many attributes follow: the width by the height
//	7-   the attributes, row by row, and then the pixels
//
// The comment over that procedure describes a different header — a cache bit
// and the line count in byte 0, the width in byte 1 — and it is wrong the same
// way the .128's comment is wrong: the code writes the width first, and the kit
// ships this converter for this interpreter. See zxplus3images.go, where the
// same pair of stale comments cost four attempts.
//
// What goes in the file is not a screen dump. A Spectrum interleaves its pixel
// rows — the eight scanlines of a character row sit 256 bytes apart — and this
// undoes it: for each character row, its eight scanlines one after another. The
// interpreter reads the file forwards and puts the interleaving back.
//
// Nothing is compressed, and that is the difference from the +3 rather than an
// omission. The +3 reads a floppy and pays for every sector; a DivMMC reads a
// card, and DAAD READY's own note on this target is that "SD card is so fast
// that you won't even notice".
const (
	// esxdosPictureSuffix is the extension in the mould the interpreter builds
	// its filenames from: "UTO.ZX" at 0x03AA of DSESXDOSE3.BIN, with the three
	// digits written over the three letters.
	esxdosPictureSuffix = ".ZX"
	// esxdosPictureHeader is the geometry in front of the data: the five bytes
	// the +3 has, and then the size of the attribute block, which is the one
	// field a file read forwards needs and a compressed one does not.
	esxdosPictureHeader = 7
	// esxdosTopOfScreen is the Y every picture is pinned to, for the reason
	// plus3TopOfScreen gives: a floating picture lands wherever the window
	// happens to be, which by the time a PICTURE runs is under the text.
	esxdosTopOfScreen = 0
)

// esxdosPicture turns a Spectrum screen into the file the esxDOS interpreter
// opens from the card.
//
// lines is how much of the screen the drawing occupies, or zero to take it down
// to its own last row with a pixel in it. Zero is the useful answer and the
// reference has no way of giving it — SCRMAKER crops every drawing in a build
// to one height — so it is what pcPicture does and for the same reasons. See
// pictureLines.
func esxdosPicture(screen []byte, lines int) ([]byte, error) {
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
	attributes := rows * bytesWide

	out := make([]byte, 0, esxdosPictureHeader+attributes*(cellSize+1))

	out = append(out,
		canvasWidth/8,       // width in 8x8 characters
		byte(rows),          // height in 8x8 characters
		canvasWidth/6,       // width in 6x8 columns, which is the text font
		0,                   // fixed X: every picture is as wide as the screen
		esxdosTopOfScreen,   // pinned to the top, with the text below it
		byte(attributes),    // and how many attributes there are, which is
		byte(attributes>>8), // the width by the height
	)

	for row := range rows {
		at := screenSize - scrAttributes + row*bytesWide
		out = append(out, screen[at:at+bytesWide]...)
	}

	for row := range rows {
		for y := row * cellSize; y < (row+1)*cellSize; y++ {
			at := (y>>6)*2048 + (y&7)*256 + ((y>>3)&7)*bytesWide
			out = append(out, screen[at:at+bytesWide]...)
		}
	}

	return out, nil
}

// esxdosPictureName is what a picture is called on the card.
func esxdosPictureName(number int) string {
	return fmt.Sprintf("%03d%s", number, esxdosPictureSuffix)
}
