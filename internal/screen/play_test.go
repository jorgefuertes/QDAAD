package screen

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/jorgefuertes/QDAAD/internal/vm"
	"github.com/stretchr/testify/require"
)

// offTerminal is what a program needs to run where there is no terminal, which
// in a test is a reader with nothing in it and a writer that throws it away.
//
// It is also, give or take the reader, what a console at the far end of an SSH
// session needs — which is the point of Play taking options at all.
func offTerminal(ctx context.Context) []tea.ProgramOption {
	return []tea.ProgramOption{
		tea.WithContext(ctx),
		tea.WithInput(strings.NewReader("")),
		tea.WithOutput(io.Discard),
		// Without a size the program would sit at 0x0 and never start the
		// adventure, because a screen that small is one the warning covers.
		tea.WithWindowSize(100, 40),
		tea.WithoutSignalHandler(),
	}
}

// A player who walks out does not leave the adventure running behind them.
//
// This is the fix for a leak, and the leak was the ordinary case rather than
// an edge of one. Run returns an error whenever the program is stopped from
// outside, which on a connection is how every session ends: the context is
// cancelled and Run comes back with ErrProgramKilled. The early return on that
// error skipped the close of the over channel, and the adventure's goroutine
// stayed blocked in Input for the life of the process, holding a Machine and
// the release it was reading.
//
// On a terminal it never showed, because there the process exits and takes the
// goroutine with it. A server does not.
func TestAPlayerWhoWalksOutDoesNotLeaveTheAdventureBehind(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var (
		s       = New()
		playing = make(chan struct{})
		left    = make(chan struct{})
		run     = make(chan error, 1)
	)

	go func() {
		run <- s.Play(func(c vm.Console) error {
			close(playing)

			// What an adventure does for all but a few microseconds of its
			// life: sit in Input waiting for a line.
			_, more := c.Input()
			require.False(t, more, "the player is gone, so there is nobody to ask")

			close(left)

			return nil
		}, offTerminal(ctx)...)
	}()

	select {
	case <-playing:
	case <-time.After(5 * time.Second):
		t.Fatal("the adventure never started")
	}

	// The player closes the window, or the connection drops, or the server is
	// going down: all three arrive here.
	cancel()

	select {
	case <-left:
	case <-time.After(5 * time.Second):
		t.Fatal("the adventure is still in Input, and will be for ever")
	}

	select {
	case err := <-run:
		// Whatever Run said about being killed is not this test's business;
		// that the goroutine came back is.
		_ = err
	case <-time.After(5 * time.Second):
		t.Fatal("Play never returned")
	}
}

// Stop does the same from the outside, for a server that has to let a screen
// go without the program having finished.
func TestAScreenCanBeStoppedFromOutside(t *testing.T) {
	s := New()
	left := make(chan struct{})

	go func() {
		_, more := s.Input()
		require.False(t, more)

		close(left)
	}()

	// Twice, because a server will call it and Play defers it, and closing a
	// closed channel is a panic in somebody's game.
	s.Stop()
	s.Stop()

	select {
	case <-left:
	case <-time.After(5 * time.Second):
		t.Fatal("Stop did not end the wait")
	}
}

// A password is drawn as stars while it is typed and is never put on the
// screen when it is entered.
//
// No adventure asks for one. The menu in front of them does, and it is drawn
// on this same canvas by this same code, so a sign-in that echoed would be one
// anybody behind the player can read.
func TestAPasswordIsNotDrawnWhereItIsTyped(t *testing.T) {
	m := &model{start: func() {}, screen: New()}
	m.Update(tea.WindowSizeMsg{Width: MinWidth, Height: MinHeight})
	m.screen.Print("Clave: ")
	m.want = wantSecret

	for _, r := range "ábrete-sésamo" {
		m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}

	shown := m.View().Content
	require.Contains(t, shown, "Clave: *************", "thirteen characters, thirteen stars")
	require.NotContains(t, shown, "ábrete", "the password was drawn")

	// And entering it puts a newline on the canvas and not the password: a line
	// that appeared in full the moment it was entered would undo the stars.
	m.Update(tea.KeyPressMsg{Code: 'ò', Text: ""})
	m.want = wantSecret
	m.typed = "ábrete-sésamo"

	go func() { <-m.screen.lines }()

	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter, Text: ""})
	require.NotNil(t, cmd)
	cmd()

	require.NotContains(t, m.screen.canvas.text(), "ábrete",
		"the password went onto the canvas when it was entered")
	require.NotContains(t, m.View().Content, "ábrete")

	// An ordinary line is still echoed, which is the thing this must not have
	// broken: the interpreter of the period drew each character as it came and
	// the machine itself echoes nothing.
	m.want = wantLine
	m.typed = ""

	for _, r := range "COGER SACO" {
		m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}

	require.Contains(t, m.View().Content, "COGER SACO")
}

// The canvas goes back to the machine's screen when the machine changes, and
// to the terminal's when there is no machine.
//
// Settling twice is what a menu in front of the adventures needs: it is drawn
// on the terminal's own size, a player picks a Spectrum game and the canvas
// becomes 42 by 24, and when they leave it goes back. What must not happen is
// a resize during a game, which is a different thing and still does not.
func TestTheScreenIsSettledAgainWhenTheMachineChanges(t *testing.T) {
	m := &model{start: func() {}, screen: New()}
	s := m.screen

	m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})

	// No machine: the terminal, less the frame.
	require.Equal(t, 100-frameWide, s.canvas.width)
	require.Equal(t, 40-frameTall, s.canvas.height)

	// A Spectrum: its own screen, whatever the terminal is.
	s.Machine(24, 42, 256)
	require.Equal(t, 42, s.canvas.width)
	require.Equal(t, 24, s.canvas.height)

	// A PCW next, which is bigger than the terminal and is still the PCW's.
	s.Machine(32, 90, 720)
	require.Equal(t, 90, s.canvas.width)
	require.Equal(t, 32, s.canvas.height)

	// And back to the menu.
	s.Machine(0, 0, 0)
	require.Equal(t, 100-frameWide, s.canvas.width)
	require.Equal(t, 40-frameTall, s.canvas.height)

	// A screen that was never told how big the terminal is has nothing to go
	// back to, and says nothing rather than resizing to nought.
	fresh := New()
	fresh.Machine(0, 0, 0)
	require.Equal(t, MinWidth, fresh.canvas.width)
}

// A screen with no program behind it answers "there is nobody to ask" rather
// than panicking on a nil pointer.
//
// Two states reach it: a screen built and not played, which is what a test
// does, and one whose program has gone. Every wait used to call Send without
// asking, and only wake checked.
func TestAScreenWithNoProgramSaysThereIsNobodyToAsk(t *testing.T) {
	s := New()

	line, more := s.Input()
	require.Empty(t, line)
	require.False(t, more)

	secret, more := s.Secret()
	require.Empty(t, secret)
	require.False(t, more)

	line, more, expired := s.InputWithin(time.Hour)
	require.Empty(t, line)
	require.False(t, more)
	require.False(t, expired, "it did not run out of time, there was nobody to ask")

	// And the two that have nothing to return come back rather than blocking.
	done := make(chan struct{})

	go func() {
		s.AnyKey()
		s.Resize(80, 25)
		s.wake()

		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("something waited for a program that is not there")
	}
}
