package qserver

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gliderlabs/ssh"
	"github.com/jorgefuertes/QDAAD/internal/screen"
)

// What a Bubble Tea program needs to run on somebody else's terminal.
//
// This is the whole of what makes a console remote, and it is five options. The
// screen, the canvas, the interpreter and the adventure do not change and do
// not know: internal/screen says in its own doc that nothing in it touches the
// terminal, and this is what that sentence was worth.
//
// # Why this is written rather than imported
//
// charmbracelet/wish is exactly this, already done, by the people who wrote
// Bubble Tea. Its bubbletea middleware speaks v1 — github.com/charmbracelet/
// bubbletea — and this project is on v2, charm.land/bubbletea/v2, so the one
// piece of it that would have saved work is the one piece that does not fit.
// What is left is fifty lines, against a dependency that brings a logger and a
// middleware framework for them.

// Options are what a program needs to draw on the far end of an SSH session
// rather than on a terminal here.
func Options(sess ssh.Session, pty ssh.Pty) []tea.ProgramOption {
	return []tea.ProgramOption{
		// The only thing that stops the program when the client disappears.
		//
		// A closed connection does not end it by itself: the reader's EOF is
		// turned into a nil by the terminal reader underneath, so a program
		// whose client has gone goes on waiting for input that will not come.
		// Run returns ErrProgramKilled when the context is cancelled, which is
		// a session ending and not a failure — see Server, which tells them
		// apart.
		tea.WithContext(sess.Context()),

		// The session is the terminal, in both directions. It is not a
		// term.File, so Bubble Tea leaves the raw mode alone, which is right:
		// the terminal that needs to be in raw mode is the client's, and the
		// client put it there before it connected.
		tea.WithInput(sess),
		tea.WithOutput(sess),

		// The client's TERM and not the server's. It decides the colour
		// profile and the image protocol, and a daemon's own environment has
		// no TERM at all — so without this every player would be drawn for
		// whatever a service manager happened to export.
		tea.WithEnvironment(append(sess.Environ(), "TERM="+pty.Term)),

		// Because the output is not a TTY as far as Bubble Tea can tell, so it
		// cannot ask how big it is and would start at nought by nought — which
		// is a screen the "make the window bigger" warning covers, and the
		// adventure would never start. The window-change requests that follow
		// go through Screen.Resize.
		tea.WithWindowSize(windowOf(pty)),

		// A player's terminal is not this process. SIGWINCH here is the
		// server's own window, if it even has one, and SIGINT is the operator
		// stopping the server — which is handled once, centrally, and must not
		// be a thing forty programs each react to.
		tea.WithoutSignalHandler(),
	}
}

// windowOf is how big the client's window is, with a usable answer where it
// did not say.
//
// A client that asks for a pty with no terminal behind it — "ssh -tt host"
// from a script, which is a thing people do — asks for one of nought by
// nought. Taken at face value that is a screen too small to draw in, so the
// player would be shown the "make the window bigger" warning and the adventure
// would never start: a session that looks hung and is in fact waiting for a
// resize nobody is going to send.
//
// Eighty by twenty-five is the answer, which is screen.MinWidth by
// screen.MinHeight and the size of the PC text screen everything here falls
// back to. If a real resize arrives later it wins, through Screen.Resize.
func windowOf(pty ssh.Pty) (width, height int) {
	width, height = pty.Window.Width, pty.Window.Height

	if width <= 0 || height <= 0 {
		return screen.MinWidth, screen.MinHeight
	}

	return width, height
}

// forwardWindowSize passes the client's window-change requests to the screen.
//
// Started before Play and finishes when the channel closes, which gliderlabs
// does when the session ends. The first sizes may arrive before there is a
// program to tell, and nothing is lost by it: Options already gave the size
// the session started at.
func forwardWindowSize(windows <-chan ssh.Window, to resizer) {
	for w := range windows {
		to.Resize(w.Width, w.Height)
	}
}

// resizer is the part of a screen this needs, declared here so that the
// forwarding can be tested without one.
type resizer interface {
	Resize(width, height int)
}
