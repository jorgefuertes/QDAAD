package pack

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"slices"

	"github.com/jorgefuertes/QDAAD/internal/media"
)

// The pictures a qrun release carries, which are PNGs.
//
// Every other target here writes the format one machine's interpreter reads,
// and the machine decides: a Spectrum takes its screen unwoven, a TED takes
// hues and luminances in separate tables, a PC takes a palette and a byte a
// pixel. qrun's machine is a terminal, and a terminal draws a picture by being
// handed one — Bubble Tea sends it over sixel, kitty or iTerm2's protocol and
// picks between them itself. So the format is the one every one of those
// speaks and nothing here has to choose.
//
// It is also the first format in this packager that is not a machine's. That is
// the point of qrun having a release of its own rather than borrowing a
// machine's: a player on a terminal is a modern thing and there is no reason to
// make it read 1989's compression to show a drawing.
//
// # What it converts from
//
// Whatever the tree carries, which is not one thing. The art in this
// repository comes in six shapes and this reads the two that cover twelve of
// the nineteen trees:
//
//	6912 bytes   a Spectrum screen: a bit plane and an attribute a cell
//	a PCX        256 colours with its palette, which is what the 16-bit
//	             editions and the PC's own are kept as
//
//	16384 bytes  an Amstrad mode 1 screen, with its inks in the .pal beside it
//	9002 bytes   an Art Studio HiRes screen, which is both Commodores'
//	54279 bytes  an MSX2 screen 8 dump
//	a PCW one    four bytes of size and then one bit a pixel
//
// Six formats and nineteen trees, which is all of them. The four machine ones
// are in qrunmachines.go and every one of them is this packager's own
// arithmetic read backwards — nothing here is guessed at, and a file that is
// none of the six says what it is instead of coming out wrong.
const (
	// QRunPictureSuffix is what the files are called, which is the one thing
	// about this release that is a convention rather than somebody's format.
	QRunPictureSuffix = ".png"
	// QRunCoverName is the screen shown before the adventure starts. It is
	// named and not numbered because nothing asks for it by number: no condact
	// names it and the player shows it once, on the way in.
	QRunCoverName = "loading" + QRunPictureSuffix
	// QRunCharsetName is the adventure's own font, which is where the little
	// drawings a "#g" run prints come from. See internal/screen.
	QRunCharsetName = "charset.chr"
	// zxScreenSize is a Spectrum screen, and zxPixelPlane where its colours
	// start.
	zxScreenSize = 6912
	zxPixelPlane = 6144
)

// pngMagic is what a file already in the format starts with.
var pngMagic = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}

// zxPalette is the Spectrum's sixteen, as a modern screen shows them.
//
// The same table the ZX-Uno's pictures carry for the machine to render
// itself — see zxunoimages.go — written here as RGB because this is the end of
// the line: nothing downstream is going to look them up again.
var zxPalette = [16]color.RGBA{
	{0x00, 0x00, 0x00, 0xFF},
	{0x00, 0x00, 0xD7, 0xFF},
	{0xD7, 0x00, 0x00, 0xFF},
	{0xD7, 0x00, 0xD7, 0xFF},
	{0x00, 0xD7, 0x00, 0xFF},
	{0x00, 0xD7, 0xD7, 0xFF},
	{0xD7, 0xD7, 0x00, 0xFF},
	{0xD7, 0xD7, 0xD7, 0xFF},
	{0x00, 0x00, 0x00, 0xFF},
	{0x00, 0x00, 0xFF, 0xFF},
	{0xFF, 0x00, 0x00, 0xFF},
	{0xFF, 0x00, 0xFF, 0xFF},
	{0x00, 0xFF, 0x00, 0xFF},
	{0x00, 0xFF, 0xFF, 0xFF},
	{0xFF, 0xFF, 0x00, 0xFF},
	{0xFF, 0xFF, 0xFF, 0xFF},
}

// QRunPictureName is what a picture is called in the release.
func QRunPictureName(number int) string {
	return fmt.Sprintf("%03d%s", number, QRunPictureSuffix)
}

// QRunPicture turns whatever the tree carries into a PNG.
//
// The palette is the .pal beside the drawing, which only the Amstrad has and
// only the Amstrad reads: everywhere else it is ignored, because every other
// format carries its colours inside the picture or has none to carry.
//
// A drawing that is already a PNG comes back as it arrived rather than being
// decoded and encoded again: the compiler takes .png for this target, and a
// picture drawn for the console player has nothing to convert.
func QRunPicture(art, palette []byte) ([]byte, error) {
	return qrunPNG(art, palette, false)
}

// QRunCover is the same for the screen shown before the adventure starts.
//
// The difference is the one thing that makes a cover a cover: it is the whole
// screen and not a drawing on part of one, so it is not cut down to its last
// row with something in it. A cover that ends in black ends in black on
// purpose, and trimmed it would come back shorter than the screen it was drawn
// for and be stretched to fill it.
func QRunCover(art, palette []byte) ([]byte, error) {
	return qrunPNG(art, palette, true)
}

func qrunPNG(art, palette []byte, whole bool) ([]byte, error) {
	if bytes.HasPrefix(art, pngMagic) {
		return art, nil
	}

	picture, err := qrunDecode(art, palette, whole)
	if err != nil {
		return nil, err
	}

	var out bytes.Buffer
	if err := png.Encode(&out, picture); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}

// qrunDecode works out what it has been handed and draws it.
//
// By length, which is what tells five of the six apart: each machine's screen
// is exactly as long as its video memory and no two are the same size. Only
// the PCX has a mark to go on, and only the PCW's has neither — it is what is
// left, and pcwMeasure refuses it if the four bytes in front do not describe
// what follows them.
func qrunDecode(art, palette []byte, whole bool) (image.Image, error) {
	switch {
	case len(art) == zxScreenSize:
		return zxScreenImage(art, whole), nil
	case len(art) == cpcPackScreen:
		return cpcScreenImage(art, palette, whole)
	case len(art) == msx2PictureFile:
		return msx2ScreenImage(art, whole)
	case slices.Contains(c64ArtSizes, len(art)):
		return c64ArtImage(art, whole)
	case len(art) > 0 && art[0] == 0x0A:
		return pcxImage(art, whole)
	}

	return pcwBitmapImage(art)
}

// zxScreenImage draws a Spectrum screen.
//
// The interleaving is the same one every Spectrum target here has to undo —
// the eight scanlines of a character row sit 256 bytes apart — and the colour
// is one attribute a cell of eight by eight, with bit 6 choosing between the
// dim eight and the bright eight. Flash is ignored: a drawing does not use it
// and a still picture cannot show it.
//
// As tall as the drawing and not as tall as the screen, through the same
// pictureLines the Spectrum packagers carry each picture by. A room of La
// Aventura Original paints 96 of the 192 rows, and the rest is the canvas: a
// terminal fits the whole image into its box, so a drawing padded to twice its
// height is a drawing shown at half the size the box had for it.
func zxScreenImage(screen []byte, whole bool) image.Image {
	const (
		width = 256
		cells = 32
		full  = 192
	)

	height := pictureLines(screen)
	if whole {
		height = full
	}

	out := image.NewRGBA(image.Rect(0, 0, width, height))

	for y := range height {
		at := (y>>6)*2048 + (y&7)*256 + ((y>>3)&7)*cells
		attributes := zxPixelPlane + (y/8)*cells

		for x := range width {
			bits := screen[at+x/8]
			attribute := screen[attributes+x/8]

			bright := 0
			if attribute&0x40 != 0 {
				bright = 8
			}

			ink := zxPalette[int(attribute&7)+bright]
			paper := zxPalette[int((attribute>>3)&7)+bright]

			if bits&(0x80>>(x%8)) != 0 {
				out.Set(x, y, ink)
			} else {
				out.Set(x, y, paper)
			}
		}
	}

	return out
}

// pcxImage draws a 256-colour PCX through the reader every other target uses.
//
// Cut down to its own last drawn row, which is desktopTrim by another name and
// matters more here. The trees that borrow the 68000 machines’ drawings keep
// them as whole 320 by 200 screens placed where the edition’s index put them,
// so a room of La Aventura Original is 96 rows of picture and a hundred of
// background. There it costs build time; here it would cost the drawing — a
// terminal fits the whole image into its box, so a room padded to twice its
// height is a room shown at half the size the box had for it.
func pcxImage(file []byte, whole bool) (image.Image, error) {
	read, err := media.ReadPCX(file)
	if err != nil {
		return nil, err
	}

	height := read.Height
	if !whole {
		height = drawnRows(read)
	}

	out := image.NewRGBA(image.Rect(0, 0, read.Width, height))

	for y := range height {
		for x := range read.Width {
			at := int(read.Pixels[y*read.Width+x]) * 3

			out.Set(x, y, color.RGBA{
				R: read.Palette[at], G: read.Palette[at+1], B: read.Palette[at+2], A: 0xFF,
			})
		}
	}

	return out, nil
}

// drawnRows is how tall a PCX really is, which is not what its header says.
//
// The background is entry zero, which is what DAAD’s own DOS tooling writes a
// picture on and what the desktop packager trims against. A drawing with
// nothing in it keeps one row rather than none, because an image of no height
// is not an image.
func drawnRows(read *media.PCX) int {
	last := 1

	for y := range read.Height {
		for _, p := range read.Pixels[y*read.Width:][:read.Width] {
			if p != 0 {
				last = y + 1

				break
			}
		}
	}

	return last
}
