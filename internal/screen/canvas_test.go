package screen

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// row is what one line of the screen says, trimmed, for a test to read.
func row(c *canvas, y int) string {
	return strings.TrimRight(strings.Split(c.text(), "\n")[y], " ")
}

// A window is a rectangle and text written into it stays inside it.
//
// This is the whole point of the canvas and it is what twenty-one no-op
// condacts could not do: an adventure asks for a window ten columns wide and
// gets one, rather than the terminal's own width.
func TestTextStaysInsideItsWindow(t *testing.T) {
	c := newCanvas(40, 10)
	c.winAt(2, 5)
	c.winSize(4, 10)
	c.print("uno dos tres cuatro")

	require.Equal(t, "     uno dos", row(c, 2))
	require.Equal(t, "     tres", row(c, 3))
	require.Equal(t, "     cuatro", row(c, 4))
	require.Empty(t, row(c, 1), "it wrote above the window")
	require.Empty(t, row(c, 6), "it wrote below the window")
}

// A window asked for larger than the screen is clipped and not refused, which
// is _internal_windowCheck: La Aventura Original asks every edition for
// "WINSIZE 25 53", and a terminal 80 wide gives it 53 while one 40 wide gives
// it 40.
func TestAWindowIsClippedToTheScreen(t *testing.T) {
	c := newCanvas(40, 25)
	c.winAt(0, 0)
	c.winSize(25, 53)

	require.Equal(t, 40, c.win().w)
	require.Equal(t, 25, c.win().h)

	c.winAt(20, 30)
	c.winSize(25, 53)

	require.Equal(t, 10, c.win().w, "it did not stop at the right edge")
	require.Equal(t, 5, c.win().h, "it did not stop at the bottom")
}

// The eight windows are eight, each with its own place and its own cursor:
// switching between them is how an adventure keeps a status line and a
// description apart.
func TestTheWindowsAreSeparate(t *testing.T) {
	c := newCanvas(40, 10)

	c.window(1)
	c.winAt(0, 0)
	c.winSize(1, 40)
	c.print("MOCHILA")

	c.window(2)
	c.winAt(5, 0)
	c.winSize(3, 40)
	c.print("Estás en el bosque.")

	require.Equal(t, "MOCHILA", row(c, 0))
	require.Equal(t, "Estás en el bosque.", row(c, 5))

	// Back to the first, which carried on where it was rather than starting
	// again where the second left off.
	c.window(1)
	c.print(" 3")
	require.Equal(t, "MOCHILA 3", row(c, 0))
}

// A number that is not one of the eight changes nothing — do_WINDOW returns
// before it touches anything.
func TestAWindowThatDoesNotExistIsIgnored(t *testing.T) {
	c := newCanvas(40, 10)
	c.window(3)
	c.window(99)

	require.Equal(t, 3, c.current)
}

// CLS clears the window it is in and nothing else, which is what makes a
// status line possible at all.
func TestClsClearsOneWindow(t *testing.T) {
	c := newCanvas(40, 10)

	c.window(0)
	c.winSize(1, 40)
	c.print("MOCHILA")

	c.window(1)
	c.winAt(3, 0)
	c.winSize(2, 40)
	c.print("Estás en el bosque.")
	c.cls()

	require.Equal(t, "MOCHILA", row(c, 0), "it cleared the other window too")
	require.Empty(t, row(c, 3))
	require.Equal(t, 0, c.win().cursorY, "the cursor did not go back")
}

// PRINTAT and TAB put text where the adventure asked for it, which is how a
// title screen is laid out and why one read as a stream is a run-on sentence.
func TestPrintAtPutsTextWhereItWasAsked(t *testing.T) {
	c := newCanvas(40, 10)

	c.printAt(4, 10)
	c.print("AVENTURA ORIGINAL")
	c.printAt(6, 2)
	c.print("Programación:")
	c.tab(20)
	c.print("Andrés Samudio")

	require.Equal(t, "          AVENTURA ORIGINAL", row(c, 4))
	require.Equal(t, "  Programación:     Andrés Samudio", row(c, 6))
}

// SAVEAT and BACKAT keep one position between them, so that something can be
// printed elsewhere and the line carried on.
func TestSaveAtAndBackAt(t *testing.T) {
	c := newCanvas(40, 10)

	c.printAt(2, 0)
	c.print("Llevas ")
	c.saveAt()

	c.printAt(8, 0)
	c.print("—")

	c.backAt()
	c.print("un saco.")

	require.Equal(t, "Llevas un saco.", row(c, 2))
	require.Equal(t, "—", row(c, 8))
}

// CENTRE moves the window across and leaves the line alone, which is what
// do_CENTRE does and what its one-line body says.
func TestCentreMovesAcrossOnly(t *testing.T) {
	c := newCanvas(40, 10)
	c.winAt(3, 0)
	c.winSize(2, 10)
	c.centre()

	require.Equal(t, 15, c.win().x)
	require.Equal(t, 3, c.win().y, "it moved the line as well")
}

// A window prints until it is full and then scrolls, which is the behaviour
// the "More..." pause exists to interrupt. Until that is written, the top of
// the window is what goes.
func TestAFullWindowScrolls(t *testing.T) {
	c := newCanvas(20, 10)
	c.winAt(0, 0)
	c.winSize(3, 20)

	c.print("una\ndos\ntres\ncuatro")

	require.Equal(t, "dos", row(c, 0))
	require.Equal(t, "tres", row(c, 1))
	require.Equal(t, "cuatro", row(c, 2))
	require.Empty(t, row(c, 3), "it scrolled the screen and not the window")
}

// Only the window scrolls, so a status line above a scrolling description
// stays where it is.
func TestScrollingLeavesTheRestOfTheScreenAlone(t *testing.T) {
	c := newCanvas(20, 10)

	c.window(0)
	c.winSize(1, 20)
	c.print("MOCHILA")

	c.window(1)
	c.winAt(5, 0)
	c.winSize(2, 20)
	c.print("una\ndos\ntres")

	require.Equal(t, "MOCHILA", row(c, 0))
	require.Equal(t, "dos", row(c, 5))
	require.Equal(t, "tres", row(c, 6))
}

// A word is not broken across two lines, and a line does not start with the
// space that was between two words. This is printOutMsg's rule.
func TestWordsAreNotBroken(t *testing.T) {
	c := newCanvas(12, 5)
	c.print("abre la puerta")

	require.Equal(t, "abre la", row(c, 0))
	require.Equal(t, "puerta", row(c, 1))
}

// An accented letter is one cell and not two.
//
// The texts are UTF-8 by the time they reach a console, so measuring a word in
// bytes would wrap a Spanish description a third too early — which is most of
// them.
func TestAnAccentedLetterIsOneCell(t *testing.T) {
	c := newCanvas(8, 3)
	c.print("estás aquí")

	require.Equal(t, "estás", row(c, 0))
	require.Equal(t, "aquí", row(c, 1))
}

// The spaces an adventure writes in front of a line are kept, because that is
// how a line is centred: message 99 of La Aventura Original is eighteen spaces
// and then "¡LA GRAN CAVERNA!", and nineteen more lines like it.
//
// The one space that goes is the one a wrap has already stood in for.
func TestTheSpacesInFrontOfALineAreKept(t *testing.T) {
	c := newCanvas(20, 4)
	c.print("     centrado\n     también")

	require.Equal(t, "     centrado", row(c, 0))
	require.Equal(t, "     también", row(c, 1))

	// And a line that wrapped does not begin with the space between the two
	// words it broke between.
	c = newCanvas(12, 4)
	c.print("abre la puerta")

	require.Equal(t, "puerta", row(c, 1))
}

// Colour is written when it changes and not for every cell, and a line ends
// with a reset so nothing bleeds into the next.
func TestColourIsWrittenOnlyWhenItChanges(t *testing.T) {
	c := newCanvas(6, 1)
	c.setInk(2)
	c.setPaper(4)
	c.print("rojo")

	drawn := c.render()

	require.Equal(t, 1, strings.Count(drawn, "\x1b[32m"), "the ink was set more than once")
	require.Equal(t, 1, strings.Count(drawn, "\x1b[44m"), "the paper was set more than once")
	require.True(t, strings.HasSuffix(drawn, "\x1b[0m"))
}

// A screen made bigger keeps what was on it, and the windows come with it.
//
// Clearing would be simpler and would leave a player looking at an empty
// screen until they typed something — which is a command given blind, since
// the description they would have read is what went away.
func TestResizeKeepsTheScreenAndTheWindows(t *testing.T) {
	c := newCanvas(40, 10)
	c.winAt(1, 0)
	c.winSize(4, 20)
	c.print("Estás en el bosque.")

	c.resize(80, 25)

	require.Contains(t, row(c, 1), "Estás en el bosque.")
	require.Equal(t, 4, c.win().h)
	require.Equal(t, 20, c.win().w)

	// And smaller than the window: it is clipped, not left hanging off the
	// edge where a write would be out of bounds.
	c.resize(10, 3)

	require.LessOrEqual(t, c.win().x+c.win().w, 10)
	require.LessOrEqual(t, c.win().y+c.win().h, 3)

	c.print("más")
	require.Contains(t, c.text(), "más")
}

// A cursor outside its window writes nothing. PRINTAT does not clip — the
// reference assigns both numbers — so this is where a position past the edge
// stops being harmless.
func TestWritingOutsideTheWindowDrawsNothing(t *testing.T) {
	c := newCanvas(20, 5)
	c.winAt(0, 0)
	c.winSize(2, 5)
	c.printAt(9, 0)
	c.print("x")

	require.NotContains(t, c.text(), "x")
}
