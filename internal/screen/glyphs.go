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

	// terminal is what the terminal writes in, asked of it rather than
	// chosen here. See at.
	terminal color.Color

	// drawn are the ones already built, by slot and by the colours they were
	// wanted in: an adventure that prints the same key twice draws it once.
	drawn map[glyphKey]image.Image
}

// glyphKey is one glyph in one colour.
//
// The ink is part of it because a glyph is text: it is printed in the window's
// ink the way a letter is, so the same key in a different window is a
// different picture. The paper is not, because a glyph has none — see at.
type glyphKey struct {
	slot, ink byte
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

// at is the picture of one slot, in one ink, or nothing where it cannot be
// drawn without choosing a colour nobody asked for.
//
// # The paper
//
// Transparent, and not a colour of ours. The paper of a cell is written as an
// ANSI colour and what that looks like is the terminal's to decide: colour 0
// is "black" and almost every theme paints it a dark grey. Filled in here with
// the black of the table below, a glyph came out as a black stamp on a grey
// line — the one thing about it that had to match was the one thing that could
// not be known. Left transparent, the cell the console already painted shows
// through. Bubble Tea sends the picture as a PNG with its alpha for kitty and
// iTerm2, and sixel has a transparent colour of its own.
//
// # The ink
//
// The same question and the same answer. Where the adventure has chosen an
// ink — anything but the one every window starts in — that choice is honoured
// out of the table below, because a drawing printed in red is the adventure
// saying red. Where it has not, the colour is the terminal's own, asked of it
// with tea.RequestForegroundColor rather than guessed at: the letters beside
// the drawing are in that colour and nothing here can know what it is.
//
// And where the terminal never answered, the drawing is made in the colour
// the table gives that ink, which is the white the letters beside it are
// already being written in.
//
// That used to be a refusal: nothing was drawn, on the grounds that a glyph in
// a colour this console picked belongs to neither the adventure nor the
// terminal, and that the box the canvas left says the same and claims less.
// The reasoning holds and the case it was written for does not. It assumed a
// terminal that does not answer is unusual; over a connection it is the rule,
// because the question goes out as an OSC and an answer has to find its way
// back through a client that may not pass it. What the refusal produced there
// was a server on which no player ever saw a single glyph — "Una botella ▫▫"
// on every terminal, including the ones that would have drawn it.
//
// A guess that matches the text beside it is worth more than a box. See
// model.glyphs, and Screen.Writes for the answer when it does arrive.
// forget drops what has been built, for when the colour they were built in
// turns out not to be the one the terminal writes in. See Screen.Writes.
func (g *glyphs) forget() {
	if g == nil {
		return
	}

	clear(g.drawn)
}

func (g *glyphs) at(slot, ink byte) image.Image {
	if g == nil {
		return nil
	}

	key := glyphKey{slot: slot, ink: ink}
	if drawn, built := g.drawn[key]; built {
		return drawn
	}

	// The second half of the font, which is where a text's drawings are.
	from := (int(slot) + graphicsHalf) * glyphRows
	if from+glyphRows > len(g.font) {
		return nil
	}

	out := image.NewNRGBA(image.Rect(0, 0, g.width, glyphRows))

	on := color.Color(zxPalette(ink))
	if ink == defaultInk && g.terminal != nil {
		on = g.terminal
	}

	for y := range glyphRows {
		row := g.font[from+y]

		for x := range g.width {
			if row&(0x80>>x) != 0 {
				out.Set(x, y, on)
			}
		}
	}

	g.drawn[key] = out

	return out
}

// zxPalette is one of the sixteen a glyph is drawn in, as a modern screen
// shows them.
//
// The same order the canvas writes text in — see foreground — because a glyph
// is text and has to come out in the colour the letters beside it did. It is
// our own table and not the terminal's, which is a difference that shows only
// where an adventure prints a drawing in a colour: the letters are in the
// terminal's idea of that colour and the drawing in ours.
func zxPalette(n byte) color.NRGBA {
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

	return color.NRGBA{R: at[0], G: at[1], B: at[2], A: 0xFF}
}

// glyphAt is the slot a cell holds, and whether it holds one.
func glyphAt(c cell) (byte, bool) { return vm.GlyphOf(c.ch) }
