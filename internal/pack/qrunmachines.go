package pack

import (
	"fmt"
	"image"
	"image/color"
)

// The four machines whose drawings are not a Spectrum screen or a PCX.
//
// Each is a decoder and nothing else: the layouts are already written down in
// this packager, because writing a picture for one of these machines means
// knowing exactly where every pixel goes. What is here is the same arithmetic
// read backwards, with the palette the machine showed it in.
//
// There is no guessing in any of them, and none was needed. A format whose
// layout was not already established would be refused the way qrunDecode
// refuses what it does not know, because a picture drawn from a format guessed
// at is worse than a picture refused.

// cpcScreenImage draws an Amstrad mode 1 screen.
//
// Sixteen kilobytes in eight interleaved bands — band b holds one scan line out
// of every character row, 0x800 apart — and two bits a pixel in a layout that
// is its own: the low bit of a pen is in the high nibble of the byte and the
// high bit in the low one, four bits apart. See cpcimages.go, which writes
// exactly this, and cpcScreen.scr in the decompiler, which built it.
//
// The inks come from the .pal beside the picture, which is this project's own
// file and not OCP Art Studio's: sixteen bytes, one firmware ink number a pen,
// so that a build does not have to carry the colours inside the screen. Without
// one the pens are the firmware's own defaults for mode 1 — blue, yellow, cyan,
// red — which is what an Amstrad shows a picture whose palette was lost.
func cpcScreenImage(screen, palette []byte, whole bool) (image.Image, error) {
	const (
		width  = 320
		height = 200
		bytes  = width / 4 // four pixels to a byte in mode 1
		bands  = 8
		band   = 0x800
		rows   = 25
		cell   = 8
	)

	if len(screen) != bands*band {
		return nil, fmt.Errorf("a mode 1 screen is %d bytes and this one is %d",
			bands*band, len(screen))
	}

	inks := cpcDefaultInks
	for pen := range min(len(palette), len(inks)) {
		inks[pen] = int(palette[pen])
	}

	drawn := cpcDrawnRows(screen)
	if whole {
		drawn = rows
	}

	out := image.NewRGBA(image.Rect(0, 0, width, drawn*cell))

	for row := range rows {
		for line := range cell {
			y := row*cell + line
			if y >= out.Bounds().Dy() {
				break
			}

			at := line*band + row*bytes

			for x := range width {
				b := screen[at+x/4]
				in := x % 4

				pen := 0
				if b&(0x80>>in) != 0 {
					pen |= 1
				}

				if b&(0x08>>in) != 0 {
					pen |= 2
				}

				out.Set(x, y, cpcInk(inks[pen]))
			}
		}
	}

	return out, nil
}

// cpcDefaultInks is what mode 1 starts in: the firmware's blue, bright yellow,
// bright cyan and bright red.
var cpcDefaultInks = [4]int{1, 24, 20, 6}

// cpcDrawnRows is how many character rows of a screen have anything in them,
// which is cpcPictureRows asked with no height.
func cpcDrawnRows(screen []byte) int { return cpcPictureRows(screen, 0) }

// cpcInk is the colour of one of the Amstrad's twenty-seven.
//
// They are not a list: each gun is one of three levels and the number counts
// through them, green slowest and blue fastest. Ink 11 comes out the sky blue
// it is called and ink 26 white. The same formula as cpcInkColour in the
// decompiler, which is where it was worked out.
func cpcInk(ink int) color.RGBA {
	const inks = 27

	if ink < 0 || ink >= inks {
		return color.RGBA{A: 0xFF}
	}

	levels := [3]uint8{0x00, 0x80, 0xFF}

	return color.RGBA{
		R: levels[(ink/3)%3], G: levels[ink/9], B: levels[ink%3], A: 0xFF,
	}
}

// c64ArtImage draws an Art Studio HiRes screen, which is what both Commodores
// in this repository keep their drawings as.
//
// A load address, eight thousand bytes of bitmap in character cells, and a
// thousand bytes of screen RAM holding two colours a cell: the ink in the high
// nibble and the paper in the low one. c64images.go reads the same three
// pieces at the same offsets to pack them.
//
// The colours are the VIC-II's sixteen on both machines, and on the Plus/4
// that is this console's own answer rather than the machine's. A TED has 121
// colours and these files address sixteen, because the drawings were made on a
// 64 and reassembled for the 4 — see cp4images.go. Showing them in the
// Commodore colours they were drawn in is closer than any mapping into the
// TED's would be.
func c64ArtImage(art []byte, whole bool) (image.Image, error) {
	if err := c64ArtSize(len(art)); err != nil {
		return nil, err
	}

	bitmap := art[c64ArtAt : c64ArtAt+c64ArtBitmap]
	screen := art[c64ArtAt+c64ArtBitmap : c64ArtAt+c64ArtBitmap+c64ArtScreen]

	const cell = 8

	rows := c64PictureRows(bitmap, 0)
	if whole {
		rows = c64Rows
	}
	out := image.NewRGBA(image.Rect(0, 0, c64Columns*cell, rows*cell))

	for row := range rows {
		for col := range c64Columns {
			colours := screen[row*c64Columns+col]
			ink := c64Ink(colours >> 4)
			paper := c64Ink(colours & 15)

			for line := range cell {
				b := bitmap[(row*c64Columns+col)*cell+line]

				for x := range cell {
					at := paper
					if b&(0x80>>x) != 0 {
						at = ink
					}

					out.Set(col*cell+x, row*cell+line, at)
				}
			}
		}
	}

	return out, nil
}

// c64Ink is one of the Commodore's sixteen, as Philip Timmermann measured them
// off a PAL machine: the palette every emulator uses, because the VIC-II's
// colours are a property of the chip and not a table anybody wrote down. The
// same sixteen script/c64pic draws with.
func c64Ink(n byte) color.RGBA {
	inks := [16][3]uint8{
		{0, 0, 0},
		{255, 255, 255},
		{136, 57, 50},
		{103, 182, 189},
		{139, 63, 150},
		{85, 160, 73},
		{64, 49, 141},
		{191, 206, 114},
		{139, 84, 41},
		{87, 66, 0},
		{184, 105, 98},
		{80, 80, 80},
		{120, 120, 120},
		{148, 224, 137},
		{120, 105, 196},
		{159, 159, 159},
	}

	at := inks[n&15]

	return color.RGBA{R: at[0], G: at[1], B: at[2], A: 0xFF}
}

// msx2ScreenImage draws a screen 8 dump.
//
// The easiest of the four and the only one with no palette anywhere: screen 8
// packs the colour into the byte itself, three bits of green, three of red and
// two of blue. Seven bytes of BSAVE header in front, which is what an MSX puts
// before anything saved out of memory, and then a byte a pixel.
func msx2ScreenImage(file []byte, whole bool) (image.Image, error) {
	if len(file) != msx2PictureFile {
		return nil, fmt.Errorf(
			"a screen 8 dump is %d bytes — seven of header and a %dx%d screen — and this one is %d",
			msx2PictureFile, msx2Width, msx2Height, len(file))
	}

	screen := file[msx2BSaveHeader:]

	height := msx2Lines(screen)
	if whole {
		height = msx2Height
	}

	out := image.NewRGBA(image.Rect(0, 0, msx2Width, height))

	for y := range height {
		for x := range msx2Width {
			out.Set(x, y, msx2Ink(screen[y*msx2Width+x]))
		}
	}

	return out, nil
}

// msx2Ink spreads a screen 8 byte back over the three guns.
//
// Three bits of green and of red and two of blue, each scaled to the whole
// range rather than shifted up — so seven of seven is white and not 224.
func msx2Ink(b byte) color.RGBA {
	const (
		three = 7
		two   = 3
	)

	return color.RGBA{
		R: uint8(int(b>>2&three) * 255 / three),
		G: uint8(int(b>>5&three) * 255 / three),
		B: uint8(int(b&two) * 255 / two),
		A: 0xFF,
	}
}

// pcwBitmapImage draws an Amstrad PCW picture.
//
// Four bytes saying how wide and how tall, and then one bit a pixel with the
// high bit of a byte at the left. pcwMeasure reads the same four and checks the
// same arithmetic, which is why this is three lines of its own.
//
// Black and white and not green and black. The screen of a PCW is green on
// black and every photograph of one says so, but the drawings were made as
// black and white and a terminal is not a monitor: tinting them here would be
// this console deciding what the machine looked like.
func pcwBitmapImage(file []byte) (image.Image, error) {
	bitmap, width, height, err := pcwMeasure(file)
	if err != nil {
		return nil, err
	}

	out := image.NewRGBA(image.Rect(0, 0, width, height))

	white := color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	black := color.RGBA{0x00, 0x00, 0x00, 0xFF}

	for y := range height {
		for x := range width {
			if bitmap[y*width/8+x/8]&(0x80>>(x%8)) != 0 {
				out.Set(x, y, white)
			} else {
				out.Set(x, y, black)
			}
		}
	}

	return out, nil
}
