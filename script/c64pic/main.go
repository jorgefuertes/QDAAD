// c64pic turns the Amstrad edition's illustrations into a Commodore tree's.
//
//	go run ./script/c64pic examples/AO/Amstrad/CPC/part1/gfx/scr examples/AO/Commodore/64/part1/gfx/scr
//	go run ./script/c64pic examples/AO/Amstrad/CPC/part1/gfx/loading.scr examples/AO/Commodore/64/part1/gfx/loading.scr
//
// La Aventura Original was never released for a Commodore 64, so its tree has
// to take its drawings from somewhere, and the Amstrad's are the ones to take.
// Not because they are the prettiest — the 68000 editions have sixteen colours
// where these have four — but because a tree's drawings and its sources are a
// pair. The Commodore tree is the Amstrad's: forty columns, the same windows,
// the same PRINTAT columns. Those sources ask for drawing 26 and 44, which the
// sixteen-bit sets do not have, and a PICTURE that finds nothing is a condition
// that fails and takes the rest of its entry with it. Taking the prettier set
// would mean the padlock at the cave door buried under the generic and the
// title screen printing none of its ten credits.
//
// Both machines draw 320 by 200, so nothing is scaled and no pixel moves. What
// changes is the colour. A mode 1 screen is four inks anywhere on it; a
// Commodore high resolution screen is two to a cell of eight by eight, which is
// the Spectrum's constraint on a wider screen. Measured over the twenty-eight
// drawings of part one: 8755 cells have any detail in them at all, and 1392 of
// those — 16% — hold more than two inks and lose their third.
//
// There is no better answer on this machine. The multicolour mode trades half
// the horizontal resolution for a third and fourth colour and is a release-wide
// decision DAAD stopped defaulting to; see internal/pack/c64images.go.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The shape of a mode 1 display, which internal/pack/cpcimages.go explains:
// eighty bytes to a row, eight interleaved bands 0x800 apart, one scan line of
// every character row in each.
const (
	cpcBands    = 8
	cpcBandSize = 0x800
	cpcBytesRow = 80
	cpcRows     = 25
	cpcScreen   = cpcBands * cpcBandSize
)

// And of a Commodore high resolution screen, which is the same 320 by 200.
const (
	width     = 320
	height    = 200
	columns   = 40
	rows      = 25
	cellBytes = 8
	// artLoad is where Art Studio's own files say they load. Nothing reads it
	// here — internal/pack/c64images.go skips the two bytes — and it is written
	// because a file without it is not one of the sizes that tool accepts.
	artLoad = 0x2000
	artSize = 2 + columns*rows*cellBytes + columns*rows
)

// The Amstrad firmware's twenty-seven colours. Every component is off, half or
// full, which is the whole of the CPC's palette: three levels of three guns.
var cpcInks = [27][3]uint8{
	{0, 0, 0},
	{0, 0, 128},
	{0, 0, 255},
	{128, 0, 0},
	{128, 0, 128},
	{128, 0, 255},
	{255, 0, 0},
	{255, 0, 128},
	{255, 0, 255},
	{0, 128, 0},
	{0, 128, 128},
	{0, 128, 255},
	{128, 128, 0},
	{128, 128, 128},
	{128, 128, 255},
	{255, 128, 0},
	{255, 128, 128},
	{255, 128, 255},
	{0, 255, 0},
	{0, 255, 128},
	{0, 255, 255},
	{128, 255, 0},
	{128, 255, 128},
	{128, 255, 255},
	{255, 255, 0},
	{255, 255, 128},
	{255, 255, 255},
}

// The Commodore's sixteen, as Philip Timmermann measured them off a PAL
// machine — the palette every emulator and every modern tool uses, because the
// VIC-II's colours are a property of the chip and not a table anybody wrote
// down.
var c64Inks = [16][3]uint8{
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

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr,
			"usage: c64pic <source .scr or directory> <destination .scr or directory>")
		os.Exit(2)
	}

	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "c64pic:", err)
		os.Exit(1)
	}
}

func run(source, destination string) error {
	info, err := os.Stat(source)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		return convert(source, destination)
	}

	names, err := filepath.Glob(filepath.Join(source, "*.scr"))
	if err != nil {
		return err
	}

	if len(names) == 0 {
		return fmt.Errorf("%s holds no .scr", source)
	}

	if err := os.MkdirAll(destination, 0o755); err != nil {
		return err
	}

	for _, name := range names {
		base := filepath.Base(name)
		if err := convert(name, filepath.Join(destination, base)); err != nil {
			return err
		}
	}

	fmt.Printf("%d drawings converted\n", len(names))

	return nil
}

func convert(source, destination string) error {
	screen, err := os.ReadFile(source)
	if err != nil {
		return err
	}

	inks, err := readPalette(source)
	if err != nil {
		return err
	}

	art, err := toArt(screen, inks)
	if err != nil {
		return fmt.Errorf("%s: %w", source, err)
	}

	return os.WriteFile(destination, art, 0o644)
}

// readPalette reads the four inks a mode 1 screen is drawn through, which do
// not travel in the file: qundaad writes them beside it as sixteen firmware
// numbers, one per pen, of which this mode uses four.
func readPalette(source string) ([4]uint8, error) {
	var inks [4]uint8

	name := strings.TrimSuffix(source, filepath.Ext(source)) + ".pal"

	raw, err := os.ReadFile(name)
	if err != nil {
		return inks, fmt.Errorf(
			"%s: a mode 1 screen says nothing about its own colours, so the"+
				" .pal beside it is not optional: %w", source, err)
	}

	if len(raw) < 4 {
		return inks, fmt.Errorf("%s: %d inks, and mode 1 uses four", name, len(raw))
	}

	for i := range inks {
		if int(raw[i]) >= len(cpcInks) {
			return inks, fmt.Errorf("%s: ink %d is %d and the firmware has %d",
				name, i, raw[i], len(cpcInks))
		}

		inks[i] = raw[i]
	}

	return inks, nil
}

// toArt converts one screen.
func toArt(screen []byte, inks [4]uint8) ([]byte, error) {
	if len(screen) > cpcScreen {
		return nil, fmt.Errorf("a mode 1 screen is at most %d bytes and this is %d",
			cpcScreen, len(screen))
	}

	// A drawing shorter than the screen is one that was cut to its last row
	// with a pixel in it. What is missing is blank.
	if len(screen) < cpcScreen {
		full := make([]byte, cpcScreen)
		copy(full, screen)
		screen = full
	}

	pixels := unpack(screen)

	art := make([]byte, artSize)
	art[0], art[1] = byte(artLoad&0xFF), byte(artLoad>>8)

	bitmap := art[2 : 2+columns*rows*cellBytes]
	attrs := art[2+columns*rows*cellBytes:]

	for row := range rows {
		for column := range columns {
			cell(pixels, row, column, inks,
				bitmap[(row*columns+column)*cellBytes:(row*columns+column)*cellBytes+cellBytes],
				attrs[row*columns+column:])
		}
	}

	return art, nil
}

// unpack turns a mode 1 screen into one ink index per pixel.
//
// Four pixels to a byte, and the two bits of each are not next to each other:
// the first pixel is bit 7 and bit 3, the second bit 6 and bit 2, and so on.
func unpack(screen []byte) []uint8 {
	out := make([]uint8, width*height)

	for row := range cpcRows {
		for band := range cpcBands {
			y := row*cpcBands + band
			at := band*cpcBandSize + row*cpcBytesRow

			for x := range cpcBytesRow {
				b := screen[at+x]

				for n := range 4 {
					low := b >> (7 - n) & 1
					high := b >> (3 - n) & 1
					out[y*width+x*4+n] = low | high<<1
				}
			}
		}
	}

	return out
}

// cell reduces one eight by eight square to the two inks it is allowed.
//
// The two commonest win and everything else goes to whichever of them it is
// nearer in colour, which is the only reduction available: there is no third
// ink to spend and no dithering that would survive a drawing made of
// single-pixel outlines.
//
// The commoner of the two is the background, so that a flat area is a cell of
// zero bits and the outlines drawn over it are the ones that set bits. It makes
// no difference to the screen and it makes the bitmap compress.
func cell(pixels []uint8, row, column int, inks [4]uint8, bitmap, attrs []byte) {
	var count [4]int

	for y := range cellBytes {
		for x := range cellBytes {
			count[pixels[(row*cellBytes+y)*width+column*cellBytes+x]]++
		}
	}

	background, foreground := twoCommonest(count)

	// Which of the four goes to which of the two.
	var toForeground [4]bool

	for ink := range 4 {
		if count[ink] == 0 || ink == background {
			continue
		}

		toForeground[ink] = ink == foreground ||
			distance(cpcInks[inks[ink]], cpcInks[inks[foreground]]) <=
				distance(cpcInks[inks[ink]], cpcInks[inks[background]])
	}

	for y := range cellBytes {
		var bits byte

		for x := range cellBytes {
			if toForeground[pixels[(row*cellBytes+y)*width+column*cellBytes+x]] {
				bits |= 1 << (7 - x)
			}
		}

		bitmap[y] = bits
	}

	attrs[0] = nearest(cpcInks[inks[foreground]])<<4 | nearest(cpcInks[inks[background]])
}

// twoCommonest picks the background and the foreground: the two inks with the
// most pixels, the commoner first. Ties go to the lower index, so that a cell
// of one flat colour always gives the same answer.
func twoCommonest(count [4]int) (background, foreground int) {
	background, foreground = 0, -1

	for ink := 1; ink < 4; ink++ {
		if count[ink] > count[background] {
			background = ink
		}
	}

	for ink := range 4 {
		if ink == background {
			continue
		}

		if foreground < 0 || count[ink] > count[foreground] {
			foreground = ink
		}
	}

	return background, foreground
}

// nearest is the Commodore colour closest to one of the Amstrad's.
func nearest(want [3]uint8) byte {
	best, least := 0, distance(want, c64Inks[0])

	for ink := 1; ink < len(c64Inks); ink++ {
		if d := distance(want, c64Inks[ink]); d < least {
			best, least = ink, d
		}
	}

	return byte(best)
}

// distance is the square of the distance between two colours, weighted the way
// an eye weighs them: green counts for most and blue for least. Rec. 601's
// coefficients, scaled to integers so that two runs of this cannot disagree.
func distance(a, b [3]uint8) int {
	red := int(a[0]) - int(b[0])
	green := int(a[1]) - int(b[1])
	blue := int(a[2]) - int(b[2])

	return 299*red*red + 587*green*green + 114*blue*blue
}
