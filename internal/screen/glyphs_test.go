package screen

import (
	"image/color"
	"os"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/vm"
	"github.com/stretchr/testify/require"
)

// A glyph is read out of the top half of the font, in the colours of the cell
// it is in.
//
// The top half and not the bottom: a text prints these from the second of the
// two, which is why "Una llave#g,-#t" finds a key where the comma would be a
// comma. Reading the wrong half gives punctuation, which is exactly what the
// sentence looks like it has in it.
func TestAGlyphComesOutOfTheTopHalfOfTheFont(t *testing.T) {
	font := make([]byte, 256*8)

	// The left half of a key, at the slot the comma stands for: a bar across
	// the top row and nothing else.
	font[(','+graphicsHalf)*8] = 0xFC

	// And something else entirely at the comma's own slot, which is what a
	// reader of the wrong half would get.
	font[','*8] = 0x18

	g := newGlyphs(font, 6)

	drawn := g.at(',', 7)
	require.NotNil(t, drawn)
	require.Equal(t, 6, drawn.Bounds().Dx(), "as wide as a character of the machine")
	require.Equal(t, 8, drawn.Bounds().Dy())

	for x := range 6 {
		require.Equal(t, color.Color(zxPalette(7)), drawn.At(x, 0),
			"the top row of the key is not drawn at column %d", x)
	}

	// And what the font says nothing about is transparent, so the cell the
	// console already painted shows through: the paper of a cell is an ANSI
	// colour and what that looks like is the terminal's to decide.
	_, _, _, alpha := drawn.At(0, 1).RGBA()
	require.Zero(t, alpha, "the glyph has a background of its own")

	// Drawn once: the same key printed twice is one picture.
	require.Same(t, drawn, g.at(',', 7))
	require.NotSame(t, drawn, g.at(',', 2), "a different ink is a different picture")
}

// Where the adventure has not chosen an ink, the colour is the terminal's and
// not one of ours — and until the terminal has said, nothing is drawn.
//
// The letters beside the drawing are in that colour and nothing here can know
// what it is: a glyph in white of our own on a terminal that writes in grey is
// the one thing on the screen belonging to neither.
func TestTheDefaultInkIsTheTerminalsOrNothing(t *testing.T) {
	font := make([]byte, 256*8)
	font[(','+graphicsHalf)*8] = 0xFC

	g := newGlyphs(font, 6)

	require.Nil(t, g.at(',', defaultInk), "it drew in a colour nobody chose")

	// An ink the adventure asked for is drawn whatever the terminal says,
	// because that one is the adventure's.
	require.NotNil(t, g.at(',', 2))

	g.terminal = color.NRGBA{R: 0xD0, G: 0xD0, B: 0xD0, A: 0xFF}

	drawn := g.at(',', defaultInk)
	require.NotNil(t, drawn)
	require.Equal(t, color.Color(g.terminal), drawn.At(0, 0))
}

// A release with no font draws nothing and says so, which is what makes the
// machine name its drawings instead of marking them.
func TestNoFontIsNoGlyphs(t *testing.T) {
	require.Nil(t, newGlyphs(nil, 6))
	require.Nil(t, newGlyphs(make([]byte, 2048), 0))

	s := New()
	require.False(t, s.Glyph())

	s.Charset(make([]byte, 2048), 6)
	require.True(t, s.Glyph())
}

// And the real font of La Aventura Original: the bottle its object text names
// is at the slots that text names, and it is not punctuation.
func TestTheRealFontHasTheBottleWhereTheTextSaysItIs(t *testing.T) {
	font, err := os.ReadFile("../../examples/AO/Sinclair/ZXSpectrum48K/part1/gfx/chr/udg.chr")
	if err != nil {
		t.Skip("the example tree is not in this checkout")
	}

	g := newGlyphs(font, 6)

	// "Una botella#f#g&'#t" — the two slots the ampersand and the quote stand
	// for. Both have something in them, and the hollow bottle and the one with
	// water are different drawings.
	for _, slot := range []byte{'&', '\''} {
		drawn := g.at(slot, 7)
		require.NotNil(t, drawn, "slot %q is empty", slot)
	}

	empty := font[('&'+graphicsHalf)*8 : ('&'+graphicsHalf)*8+8]
	full := font[('*'+graphicsHalf)*8 : ('*'+graphicsHalf)*8+8]
	require.NotEqual(t, empty, full, "the bottle and the one with water are the same drawing")
}

// The rune the machine marks a glyph with comes back as the slot it names.
func TestTheMarkAndTheSlotAgree(t *testing.T) {
	slot, is := glyphAt(cell{ch: vm.Glyph + ','})
	require.True(t, is)
	require.Equal(t, byte(','), slot)

	_, is = glyphAt(cell{ch: 'a'})
	require.False(t, is)
}
