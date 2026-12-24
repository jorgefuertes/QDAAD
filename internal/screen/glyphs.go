package screen

import (
	"image"
	"image/color"

	"github.com/jorgefuertes/QDAAD/internal/vm"
)

// The little drawings an adventure puts in the middle of a sentence.
//
// "Una llave#g,-#t" is a key, drawn across the two cells the comma and the
// hyphen stand for: the run is not punctuation, it is two slots of the font.
// On a machine they come out of the top half of the character set and are
// letters as far as the interpreter is concerned, which is why they cost one
// cell each and why the line they are on is as long as the author measured it.
//
// # Where they come from
//
// The adventure's own .chr, which the release carries. Eight bytes a glyph,
// one bit a pixel, the high bit on the left; the slot is the character's code
// plus 128, because the half a text prints from is the second one.
//
// Measured rather than assumed: the sixteen La Aventura Original uses are at
// 128 and up, and the first bottle and the one with water are the same drawing
// hollow and filled, which is what its two object texts say they are.
//
// # How wide one is
//
// As wide as a character of that machine, which is the screen in pixels over
// the columns it holds: six on a Spectrum and an MSX, eight on an Amstrad, a
// Commodore and a PCW. The glyphs of La Aventura Original use six bits and
// never the two lowest, the same as its letters — so drawn eight wide they
// would sit against the left of their cell with a gap after them.
//
// # And where there is nowhere to draw
//
// A terminal with no image protocol draws a picture with half-blocks, which
// for one cell is two coloured dots and says nothing. There the cell keeps the
// box the canvas put in it: a drawing nobody can see, in the one cell it would
// have taken, which still leaves every word after it where the author put it.
// See model.images.
type glyphs struct {
	font []byte
	// width is how many of the eight bits of a row are the character.
	width int

	// drawn are the ones already built, by slot and by the colours they were
	// wanted in: an adventure that prints the same key twice draws it once.
	drawn map[glyphKey]image.Image
}

// glyphKey is one glyph in one pair of colours.
//
// The colours are part of it because a glyph is text: it is printed in the
// window's ink on its paper, the way a letter is, so the same key in a
// different window is a different picture.
type glyphKey struct {
	slot       byte
	ink, paper byte
}

const (
	// glyphRows is how tall a character is, which is eight on every machine
	// DAAD targets. See arch.MachineData.
	glyphRows = 8
	// graphicsHalf is where the drawings start: a text prints them from the
	// second half of the font.
	graphicsHalf = 128
)

// newGlyphs takes the font a release carries. A release without one draws
// nothing, which is the usual case for an adventure that illustrates nothing.
func newGlyphs(font []byte, width int) *glyphs {
	if len(font) == 0 || width <= 0 {
		return nil
	}

	return &glyphs{font: font, width: width, drawn: map[glyphKey]image.Image{}}
}

// at is the picture of one slot, in one pair of colours, or nothing where the
// font has no such glyph.
func (g *glyphs) at(slot, ink, paper byte) image.Image {
	if g == nil {
		return nil
	}

	key := glyphKey{slot: slot, ink: ink, paper: paper}
	if drawn, built := g.drawn[key]; built {
		return drawn
	}

	// The second half of the font, which is where a text's drawings are.
	from := (int(slot) + graphicsHalf) * glyphRows
	if from+glyphRows > len(g.font) {
		return nil
	}

	out := image.NewRGBA(image.Rect(0, 0, g.width, glyphRows))

	on, off := zxPalette(ink), zxPalette(paper)

	for y := range glyphRows {
		row := g.font[from+y]

		for x := range g.width {
			if row&(0x80>>x) != 0 {
				out.Set(x, y, on)
			} else {
				out.Set(x, y, off)
			}
		}
	}

	g.drawn[key] = out

	return out
}

// zxPalette is one of the sixteen a cell is written in, as a modern screen
// shows them.
//
// The same table and the same order the canvas renders text with — see
// foreground — because a glyph is text: it has to come out in the colours the
// letters beside it did, or it reads as something pasted in.
func zxPalette(n byte) color.RGBA {
	inks := [16][3]uint8{
		{0x00, 0x00, 0x00},
		{0xCC, 0x00, 0x00},
		{0x00, 0xCC, 0x00},
		{0xCC, 0xCC, 0x00},
		{0x00, 0x00, 0xCC},
		{0xCC, 0x00, 0xCC},
		{0x00, 0xCC, 0xCC},
		{0xCC, 0xCC, 0xCC},
		{0x66, 0x66, 0x66},
		{0xFF, 0x33, 0x33},
		{0x33, 0xFF, 0x33},
		{0xFF, 0xFF, 0x33},
		{0x33, 0x33, 0xFF},
		{0xFF, 0x33, 0xFF},
		{0x33, 0xFF, 0xFF},
		{0xFF, 0xFF, 0xFF},
	}

	at := inks[n&15]

	return color.RGBA{R: at[0], G: at[1], B: at[2], A: 0xFF}
}

// glyphAt is the slot a cell holds, and whether it holds one.
func glyphAt(c cell) (byte, bool) { return vm.GlyphOf(c.ch) }
