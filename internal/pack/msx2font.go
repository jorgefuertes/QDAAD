package pack

import "fmt"

// The character set of an MSX2 release, which is a picture and not a font.
//
// The engine draws text by copying glyphs out of video memory, so the
// character set has to get there the way a drawing does: as an .IM8, through
// the same chunks and the same chip command. That is why a release carries
// FONT.IM8 and not the .CHR every other machine here takes.
//
// It goes in two halves, and the reason is the screen. A screen 8 is 212 rows
// tall and the font is 72, so the engine keeps it off the bottom of the
// display where nothing can overwrite it — but the first half will not fit
// there either, so the first thirty-two rows go to the top of video memory and
// the other forty to y=256, which is below everything the screen can show.
// GLUE.IM8 is what moves the second half down: thirteen bytes, of which nine
// are a chunk that sets an offset and carries no pixels at all.
//
// The whole of this is DAAD READY's own pipeline — chr2png.php, scrconv.php
// and two runs of imgwizard, joined — reproduced rather than shelled out to.
// Its three tools are in work/ and two of them no longer run: scrconv is of
// the PHP 5 era and stops at a static call into a class that is not static.
// What is checked instead is each half against imgwizard, which is the step
// that matters and the one compare-imgwizard already covers.
const (
	// msx2FontWidth and msx2FontHeight are the bitmap the glyphs are drawn
	// into. 72 is what chr2png works out from the file — a 2048-byte set is 64
	// rows of pixels, and eight more because the rotation below pushes the
	// last block down by one row of characters.
	msx2FontWidth  = 256
	msx2FontHeight = 72
	// msx2FontFirst and msx2FontSecond are where the halves are cut, and they
	// are the heights the kit converts: the first thirty-two rows and then the
	// last forty.
	msx2FontFirst  = 32
	msx2FontSecond = 40
	// msx2FontBelowScreen is where the second half is parked, which is past
	// the 212 rows a screen 8 shows.
	msx2FontBelowScreen = 256
	// msx2GlueName is the chunk that does the parking, as the kit ships it.
	msx2GlueName = "GLUE.IM8"
)

// msx2Charset builds FONT.IM8 out of a .CHR.
//
// charset is the one the source asked for, or empty for the stock AD8x6.CHR
// that every DAAD build of every machine uses — the same file the Spectrum
// writes over its graphics stub, and the one DAAD READY's MSX2 target passes
// as FONT6.
func msx2Charset(charset []byte, companions map[string][]byte) ([]byte, error) {
	if len(charset) == 0 {
		stock, carried := companions["AD8x6.CHR"]
		if !carried {
			return nil, fmt.Errorf("the built-in character set is missing")
		}

		charset = stock
	}

	glyphs, err := charsetGlyphs(charset)
	if err != nil {
		return nil, err
	}

	bitmap := msx2FontBitmap(glyphs)

	out := []byte(msx2Magic)

	first, err := msx2FontHalf(bitmap[:msx2FontFirst*msx2FontWidth], msx2FontFirst)
	if err != nil {
		return nil, err
	}

	out = append(out, first...)

	// The glue, which is a chunk and not a file: joining images keeps the
	// first file's four bytes of magic and strips everybody else's, so what
	// GLUE.IM8 contributes is the nine bytes after its own.
	//
	// It is written here rather than taken from the kit, the way the +3's
	// loader is written rather than borrowed, and a test holds the nine bytes
	// against the thirteen DAAD READY ships.
	out = append(out, msx2FixedImage(msx2FontBelowScreen)...)

	second, err := msx2FontHalf(bitmap[msx2FontFirst*msx2FontWidth:], msx2FontSecond)
	if err != nil {
		return nil, err
	}

	return append(out, second...), nil
}

// msx2FontHalf converts one half of the bitmap, as a picture and without the
// chunk that says how big it is.
//
// No INFO chunk, which is what the kit's "d FONT.IM8 1" takes off each half
// before joining them: there would be three of them in one file otherwise,
// each claiming to describe the whole, and the count of chunks in the first
// would be wrong the moment the second was appended.
//
// And no FIXEDIMG either. The first half goes where the command puts it and
// the second is moved by the glue, which is a chunk of the same kind doing the
// same job for both of them.
func msx2FontHalf(pixels []byte, lines int) ([]byte, error) {
	command, data, err := msx2Sequence(pixels, lines)
	if err != nil {
		return nil, err
	}

	out := command
	for _, chunk := range data {
		out = append(out, chunk...)
	}

	return out, nil
}

// msx2FontBitmap draws the glyphs, one byte to the pixel, white on black.
//
// White is 0xFF and black is 0x00, which is not a choice: a screen 8 byte is
// three bits of green, three of red and two of blue, so all of them lit is
// white and none is black.
//
// Two things happen here that a person drawing a character set would not do,
// and both are the kit's:
//
// The first sixteen glyphs are left out. They are the control codes, which no
// adventure prints, and the room they would take is what lets the rest be
// moved.
//
// And the two halves are rotated sixteen places in opposite directions — the
// first back, the second on — each wrapping into the row above or below. What
// it buys is that the glyph the engine wants at a given place is at that
// place: it addresses the font by character code with the first sixteen gone,
// so the shift is the gap being closed. Read chr2png.php for the original; it
// is written as two nested wraps and this follows it position for position.
func msx2FontBitmap(glyphs []byte) []byte {
	const (
		cell    = 8
		skip    = 16 * cell // the control codes, in bytes
		rotate  = 16 * cell // sixteen glyphs, in pixels
		halfway = 1024      // where the rotation turns round
	)

	out := make([]byte, msx2FontWidth*msx2FontHeight)

	at := 0

	for row := 0; at < len(glyphs); row += cell {
		for x := 0; x < msx2FontWidth; x += cell {
			for y := range cell {
				value := glyphs[at]
				at++

				if at-1 < skip {
					continue
				}

				for bit := range cell {
					wantX, wantY := x+bit, row+y

					if at-1 < halfway {
						wantX -= rotate
						if wantX < 0 {
							wantX += msx2FontWidth
							wantY -= cell
						}
					} else {
						wantX += rotate
						if wantX >= msx2FontWidth {
							wantX -= msx2FontWidth
							wantY += cell
						}
					}

					if wantY < 0 || wantY >= msx2FontHeight {
						continue
					}

					if value&(1<<(7-bit)) != 0 {
						out[wantY*msx2FontWidth+wantX] = 0xFF
					}
				}
			}
		}
	}

	return out
}
