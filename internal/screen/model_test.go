package screen

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/vm"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/require"
)

// The warning takes the whole screen below 80 by 25, and nothing else is on it.
//
// The sizes either side of the two edges are what this is for: 79 by 25 and 80
// by 24 are the two a comparison written with the wrong operator lets through,
// and both of them are a screen an adventure cannot be drawn in.
func TestASmallTerminalGetsTheWarningAndNothingElse(t *testing.T) {
	for _, c := range []struct {
		width, height int
		enough        bool
	}{
		{MinWidth, MinHeight, true},
		{MinWidth + 40, MinHeight + 10, true},
		{MinWidth - 1, MinHeight, false},
		{MinWidth, MinHeight - 1, false},
		{40, 24, false},
		{200, 3, false},
	} {
		m := &model{start: func() {}, screen: New()}
		m.Update(tea.WindowSizeMsg{Width: c.width, Height: c.height})

		content := m.View().Content

		if c.enough {
			require.NotContains(t, content, "needs a screen",
				"%dx%d is big enough and got the warning", c.width, c.height)

			continue
		}

		require.Contains(t, content, "needs a screen",
			"%dx%d is too small and did not get the warning", c.width, c.height)
		require.Contains(t, content, "Ctrl+C", "the warning does not say how to get out")
	}
}

// Nothing is drawn before the terminal has said how big it is.
//
// The first WindowSizeMsg arrives after the program starts, so a model that
// treated an unknown size as a small one would flash the warning at the
// beginning of every game on every terminal.
func TestNothingIsDrawnBeforeTheSizeIsKnown(t *testing.T) {
	m := &model{start: func() {}, screen: New()}

	require.Empty(t, m.View().Content)
	require.False(t, m.fits())
}

// The adventure does not start until there is room for it, and is not stopped
// when the room goes away.
//
// Both halves matter and they are different halves. Starting behind the
// warning would be a game running where nobody can see it, with a turn or two
// already taken by the time the window is made bigger. Stopping on a resize
// would throw away a game in progress because somebody dragged a corner.
func TestTheAdventureWaitsForRoomAndThenKeepsIt(t *testing.T) {
	starts := 0
	m := &model{start: func() { starts++ }, screen: New()}

	m.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	require.Equal(t, 0, starts, "it started behind the warning")

	m.Update(tea.WindowSizeMsg{Width: MinWidth, Height: MinHeight})
	require.Equal(t, 1, starts, "it did not start when there was room")

	// Smaller again: the warning comes back and the game is still there.
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	require.Contains(t, m.View().Content, "needs a screen")
	require.Equal(t, 1, starts)

	// And bigger again: it is drawn, not started a second time.
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	require.NotContains(t, m.View().Content, "needs a screen")
	require.Equal(t, 1, starts, "it was started twice")

	// And the screen is the size it was settled at, not the one it ended on.
	require.Equal(t, MinWidth-frameWide, m.screen.canvas.width)
	require.Equal(t, MinHeight-frameTall, m.screen.canvas.height)
}

// What the adventure said survives the window being made too small and back.
//
// The warning replaces the drawing and not the game. The screen is settled
// once and never resized after it — see Screen.settle — so what comes back is
// what the player was looking at, down to the column.
//
// It used to follow the terminal, and this is the test that would have caught
// what that cost: dragged small and back, the game came up blank and stayed
// blank, because the adventure is waiting in Input and has no reason to print
// again until the next turn.
func TestTheTextSurvivesAResizeThroughTheWarning(t *testing.T) {
	m := &model{start: func() {}, screen: New()}

	m.Update(tea.WindowSizeMsg{Width: MinWidth, Height: MinHeight})
	m.screen.Print("Estás en el bosque.\n")

	require.Contains(t, m.View().Content, "Estás en el bosque")

	m.Update(tea.WindowSizeMsg{Width: 30, Height: 10})
	require.NotContains(t, m.View().Content, "Estás en el bosque")

	m.Update(tea.WindowSizeMsg{Width: MinWidth, Height: MinHeight})
	require.Contains(t, m.View().Content, "Estás en el bosque")
}

// Nothing a player types reaches the adventure while the warning is up, and
// Ctrl+C always does.
func TestTheWarningTakesNothingButCtrlC(t *testing.T) {
	m := &model{start: func() {}, screen: New()}
	m.Update(tea.WindowSizeMsg{Width: 30, Height: 10})
	m.want = wantLine

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	require.Nil(t, cmd)
	require.Empty(t, m.typed, "a key typed behind the warning reached the adventure")

	_, cmd = m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	require.NotNil(t, cmd, "Ctrl+C did not get out")
}

// The screen is exactly as big as the terminal has room for, however much is
// printed into it: a canvas is a grid and not a transcript, so a hundred lines
// into a twenty-three line window scroll rather than grow.
//
// Twenty-three and not twenty-five because the frame takes a row above and
// below, and a column each side.
func TestTheGameScreenIsTheSizeOfTheTerminal(t *testing.T) {
	m := &model{start: func() {}, screen: New()}
	m.Update(tea.WindowSizeMsg{Width: MinWidth, Height: MinHeight})
	m.want = wantLine

	for range 100 {
		m.screen.Print("una línea de las muchas que dice\n")
	}

	lines := strings.Split(m.screen.canvas.text(), "\n")
	require.Len(t, lines, MinHeight-frameTall)

	for _, line := range lines {
		require.Len(t, []rune(line), MinWidth-frameWide)
	}

	// And what is drawn is that with the frame around it, which is the
	// terminal exactly.
	drawn := strings.Split(m.View().Content, "\n")
	require.Len(t, drawn, MinHeight)
	require.Contains(t, drawn[0], "┌")
	require.Contains(t, drawn[MinHeight-1], "┘")
}

// The frame is on the screen's own paper and not the terminal's.
//
// A strip of the terminal's background between the frame and the adventure's
// reads as a gap that is not there: what the player should see is one screen
// with a line around it.
func TestTheFrameIsOnTheScreensPaper(t *testing.T) {
	m := &model{start: func() {}, screen: New()}
	m.Update(tea.WindowSizeMsg{Width: MinWidth, Height: MinHeight})

	m.screen.Window(0)
	m.screen.Paper(4)
	m.screen.Cls()

	top := strings.Split(m.View().Content, "\n")[0]
	require.True(t, strings.HasPrefix(top, background(4)),
		"the top of the frame is not on the paper the screen was cleared to")
	require.Contains(t, top, "┌")
}

// The terminal an adventure asks for is the screen of the machine it was built
// for, with the frame added, and not a number this console picked.
//
// A player told "at least 80 by 25" in front of a Spectrum adventure has been
// told to make the window nearly twice as wide as it needs to be, and one
// playing a PCW adventure has been told it fits when it does not.
func TestTheSizeAskedForIsTheMachinesOwn(t *testing.T) {
	s := New()
	require.Equal(t, [2]int{MinWidth, MinHeight}, size(s), "with no machine, the old floor")

	s.Machine(24, 42, 256) // a Spectrum
	require.Equal(t, [2]int{46, 26}, size(s))

	m := &model{start: func() {}, screen: s}
	m.Update(tea.WindowSizeMsg{Width: 45, Height: 30})
	require.Contains(t, m.View().Content, "at least 46 by 26")

	m.Update(tea.WindowSizeMsg{Width: 46, Height: 26})
	require.NotContains(t, m.View().Content, "needs a screen")
}

// A CLS over the drawing takes the drawing with it.
//
// The game loop of La Aventura Original begins every turn with a full-screen
// CLS, exactly so that the picture of the room you have just left does not
// stay put. Without this the skull of a death screen was still there behind
// the first question of the next game: the canvas was cleared and the image,
// which is a layer of its own, was drawn over it again.
func TestClearingTheScreenTakesTheDrawingWithIt(t *testing.T) {
	s := New()
	s.Machine(25, 53, 320)

	m := &model{start: func() {}, screen: s}
	m.Update(tea.WindowSizeMsg{Width: 60, Height: 30})

	s.art, s.artNumber = image.NewRGBA(image.Rect(0, 0, 320, 96)), 200
	require.NotEmpty(t, m.View().Images, "the drawing was never up")

	// A window of its own, away from the picture, does not touch it.
	s.Window(1)
	s.WinAt(20, 0)
	s.WinSize(4, 53)
	s.Cls()
	require.NotEmpty(t, m.View().Images, "a CLS below the drawing took it")

	// The whole screen does.
	s.Window(0)
	s.WinAt(0, 0)
	s.WinSize(25, 53)
	s.Cls()
	require.Empty(t, m.View().Images, "the drawing survived a full-screen CLS")
}

// An adventure that has finished takes the program with it, without a key
// waited for first.
//
// END asks "another game?" by itself and starts over if the answer is yes, so
// getting here means the player said no — and what a machine does then is give
// the system prompt back. It used to sit on the last screen until a key was
// pressed, which was left over from a bottom line that said so and no longer
// exists.
func TestTheEndOfTheAdventureIsTheEndOfTheProgram(t *testing.T) {
	m := &model{start: func() {}, screen: New()}
	m.Update(tea.WindowSizeMsg{Width: MinWidth, Height: MinHeight})

	_, cmd := m.Update(endedMsg{})
	require.NotNil(t, cmd, "the program was left running")
	require.IsType(t, tea.QuitMsg{}, cmd())
}

// A release with a cover holds it before the adventure starts, and the
// adventure does not start behind it.
//
// Three seconds of a screen nobody is playing is the whole point: on a machine
// this is what you look at while the tape goes in, and here the file is
// already open, so the wait has to be put back by hand.
func TestTheCoverIsHeldBeforeTheAdventure(t *testing.T) {
	starts := 0

	s := New()
	s.Machine(24, 42, 256)
	s.Cover(image.NewRGBA(image.Rect(0, 0, 256, 192)))

	m := &model{start: func() { starts++ }, screen: s}

	_, cmd := m.Update(tea.WindowSizeMsg{Width: 46, Height: 26})
	require.Zero(t, starts, "it started behind the cover")
	require.NotNil(t, cmd, "nothing was going to end the cover")
	require.NotEmpty(t, m.View().Images, "the cover was not drawn")

	// Nothing a player types reaches an adventure that has not started.
	m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	require.Zero(t, starts)

	m.Update(shownMsg{})
	require.Equal(t, 1, starts, "it never started")
	require.False(t, m.showing)
}

// A drawing a text prints is one image in the one cell it takes, and only
// where the terminal can draw one.
//
// Half-blocks in a single cell are two coloured dots, which in the middle of a
// sentence read as damage; the box the canvas left is better and is in the
// right place either way. What must not change is the width: the cell is the
// cell whether anything is drawn in it or not.
func TestAGlyphIsOneCellDrawnOrNot(t *testing.T) {
	s := New()
	s.Machine(24, 42, 256)

	font := make([]byte, 256*8)
	font[(','+graphicsHalf)*8] = 0xFC
	s.Charset(font, 6)

	m := &model{start: func() {}, screen: s}
	m.Update(tea.WindowSizeMsg{Width: 46, Height: 26})
	s.Print("Una llave " + string(rune(vm.Glyph+',')))

	// Without an image protocol: a box, and nothing sent to the terminal.
	// Half blocks in a cell are two coloured squares and can make nothing of a
	// drawing this size, so the box is what is left and it is in the right
	// cell.
	require.Contains(t, s.canvas.text(), "Una llave ▫")
	require.Empty(t, m.View().Images)

	// With one, the drawing is made, whether or not the terminal has said what
	// colour it writes in.
	//
	// It used to wait for that answer and draw nothing until it came. Over a
	// connection the answer often never comes — it goes out as an OSC and has
	// to find its way back through somebody's client — so what the waiting
	// produced was a game with no glyphs in it at all. See glyphs.at.
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty, CellWidth: 10, CellHeight: 20})
	require.Len(t, m.View().Images, 1, "a terminal that can draw it should have been sent it")

	// And when the terminal does say, that is the colour it takes.
	m.Update(tea.ForegroundColorMsg{Color: color.RGBA{R: 0xD0, G: 0xD0, B: 0xD0, A: 0xFF}})

	images := m.View().Images
	require.Len(t, images, 1)
	require.Equal(t, 1, images[0].Width)
	require.Equal(t, 1, images[0].Height)
	require.Equal(t, frameLeft+10, images[0].X, "it is not over the cell the glyph is in")
	require.Contains(t, s.canvas.text(), "Una llave ▫", "the cell moved")
}

func size(s *Screen) [2]int {
	w, h := s.needs()

	return [2]int{w, h}
}

// The player's line is drawn where the adventure left the cursor, and taking
// it back takes it off the screen again.
//
// It is drawn on a copy of the canvas rather than on the canvas, which is the
// whole reason for that copy: a line typed and then erased must leave nothing
// behind, and what the adventure wrote under it must still be there.
func TestWhatIsTypedIsDrawnAndCanBeTakenBack(t *testing.T) {
	m := &model{start: func() {}, screen: New()}
	m.Update(tea.WindowSizeMsg{Width: MinWidth, Height: MinHeight})
	m.screen.Print("> ")
	m.want = wantLine

	for _, r := range "COGER SACO" {
		m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}

	require.Contains(t, m.View().Content, "> COGER SACO")
	require.NotContains(t, m.screen.canvas.text(), "COGER SACO",
		"what was typed went on the canvas instead of over it")

	for range len("COGER SACO") {
		m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	}

	require.NotContains(t, m.View().Content, "COGER")
	require.Contains(t, m.screen.canvas.text(), "> ", "the prompt went with it")
}

// Enter puts the line on the canvas, because the machine echoes nothing: the
// interpreter of the period drew each character as it was typed.
func TestTheLineIsKeptOnceItIsEntered(t *testing.T) {
	m := &model{start: func() {}, screen: New()}
	m.Update(tea.WindowSizeMsg{Width: MinWidth, Height: MinHeight})
	m.want = wantLine
	m.typed = "SUR"

	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.NotNil(t, cmd, "the line never reached the adventure")

	// The command is what hands it over, and the adventure is waiting for it.
	go cmd()
	require.Equal(t, "SUR", <-m.screen.lines)

	require.Contains(t, m.screen.canvas.text(), "SUR")
	require.Empty(t, m.typed)
}

// Ctrl+C is whatever the thing waiting for a key would understand, because on
// a server quitting the program is quitting the connection: a player who meant
// "leave this game" would lose the session with it.
func TestCtrlCIsAnswerEnoughForWhateverIsWaiting(t *testing.T) {
	// A list is waiting for a key, so it gets escape — which is already what it
	// reads as the screen before this one.
	m := &model{start: func() {}, screen: New()}
	m.Update(tea.WindowSizeMsg{Width: MinWidth, Height: MinHeight})
	m.want = wantKey

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	require.NotNil(t, cmd)

	go cmd()
	require.Equal(t, Key{Code: KeyEscape}, <-m.screen.keys)
	require.Equal(t, wantNothing, m.want)

	// An adventure is waiting for an order, so it gets the order that ends a
	// game. The word is the caller's: it comes out of the adventure's own
	// vocabulary, because one sent a word its parser has never heard would
	// print "I do not understand" at somebody who asked to leave.
	m = &model{start: func() {}, screen: New()}
	m.Update(tea.WindowSizeMsg{Width: MinWidth, Height: MinHeight})
	m.screen.Interrupt("FIN")
	m.want = wantLine
	m.typed = "COGER SA"

	_, cmd = m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	require.NotNil(t, cmd)

	go cmd()
	require.Equal(t, "FIN", <-m.screen.lines)
	require.Empty(t, m.typed, "the half-typed order went with it")
	require.Contains(t, m.screen.canvas.text(), "FIN",
		"the order has to be drawn, because the machine echoes nothing")

	// With nothing to say in the player's stead, an empty line: a menu reads
	// that as "never mind" and an adventure answers it with its own words.
	m = &model{start: func() {}, screen: New()}
	m.Update(tea.WindowSizeMsg{Width: MinWidth, Height: MinHeight})
	m.want = wantLine

	_, cmd = m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	require.NotNil(t, cmd)

	go cmd()
	require.Empty(t, <-m.screen.lines)
}

// And where nothing is waiting, there is nobody to tell and quitting is all
// that is left.
//
// A narrow window — between one turn being answered and the next being asked
// for — and the way out of a game that has stopped responding.
func TestCtrlCWithNothingWaitingQuits(t *testing.T) {
	m := &model{start: func() {}, screen: New()}
	m.Update(tea.WindowSizeMsg{Width: MinWidth, Height: MinHeight})
	m.screen.Interrupt("FIN")

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	require.NotNil(t, cmd)
	require.IsType(t, tea.QuitMsg{}, cmd())
}
