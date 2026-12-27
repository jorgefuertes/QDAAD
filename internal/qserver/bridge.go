package qserver

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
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

// Images is how pictures are to be drawn, where that is not to be worked out
// from the terminal's own answer.
//
// Auto is right nearly always and is what qrun does. The reason for the rest
// is that the working out is a question asked of the terminal and an answer
// read back, and a question can go unanswered: through a multiplexer that
// swallows it, a client that does not implement it, a link slow enough that
// the reply misses its window. What happens then is a fall back to half
// blocks, which draws a room well enough and cannot draw a glyph at all —
// those are one cell each, and a cell of half blocks is two coloured squares.
//
// So an operator who knows what their players connect with can say so.
type Images int

// The ways a picture can be drawn, by the names a person would type.
const (
	ImagesAuto Images = iota
	ImagesKitty
	ImagesITerm2
	ImagesSixel
	ImagesHalfBlocks
)

// ParseImages reads one of the names above.
func ParseImages(name string) (Images, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "auto":
		return ImagesAuto, nil
	case "kitty":
		return ImagesKitty, nil
	case "iterm", "iterm2":
		return ImagesITerm2, nil
	case "sixel":
		return ImagesSixel, nil
	case "half", "halfblocks", "half-blocks", "blocks":
		return ImagesHalfBlocks, nil
	default:
		return ImagesAuto, fmt.Errorf(
			"%q is not a way of drawing pictures: auto, kitty, iterm2, sixel or half-blocks", name)
	}
}

// protocol is the Bubble Tea option this stands for.
func (i Images) protocol() (tea.ImageProtocol, bool) {
	switch i {
	case ImagesKitty:
		return tea.ImageProtocolKitty, true
	case ImagesITerm2:
		return tea.ImageProtocolITerm2, true
	case ImagesSixel:
		return tea.ImageProtocolSixel, true
	case ImagesHalfBlocks:
		return tea.ImageProtocolHalfBlocks, true
	case ImagesAuto:
		return tea.ImageProtocolAuto, false
	default:
		return tea.ImageProtocolAuto, false
	}
}

// Options are what a program needs to draw on the far end of an SSH session
// rather than on a terminal here.
func Options(sess ssh.Session, pty ssh.Pty, images Images) []tea.ProgramOption {
	options := []tea.ProgramOption{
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
		tea.WithEnvironment(environOf(sess, pty)),

		// And the colour, worked out from that environment rather than
		// detected from the output. This is the option that makes the
		// drawings appear; see colourOf.
		tea.WithColorProfile(colourOf(environOf(sess, pty), pty.Term)),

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

	// And the way of drawing pictures, where the operator said one rather than
	// leaving it to the question and the answer. See Images.
	if protocol, said := images.protocol(); said {
		options = append(options, tea.WithImageProtocol(protocol))
	}

	return options
}

// environOf is the client's environment with its terminal in it.
//
// Nearly always just the TERM: OpenSSH sends no variables of its own unless it
// is told to and the server is told to accept them, so Environ is usually
// empty. The terminal's name arrives in the pty request instead, which is why
// it is put in by hand.
func environOf(sess ssh.Session, pty ssh.Pty) []string {
	return append(sess.Environ(), "TERM="+pty.Term)
}

// colourOf is how much colour the client's terminal has.
//
// # Why this is asked rather than detected
//
// Because detecting it gives the wrong answer here, and the wrong answer is a
// screen with no pictures on it.
//
// colorprofile.Detect decides whether there is a terminal by looking for a
// file descriptor — output.(term.File) — and an ssh.Session has none. What it
// returns for anything that is not a File is NoTTY, which means no colour at
// all. Bubble Tea then picks how to draw images from that profile, and every
// way of drawing one needs colour: kitty graphics is refused below ANSI256 and
// half blocks are two coloured blocks in a cell. So an adventure played over
// SSH drew all of its text and none of its drawings, on a terminal that would
// have drawn them perfectly well.
//
// The environment is where the answer actually is. The client named its
// terminal in the pty request, and both of the sources below read that name
// without caring what the output is attached to.
//
// # Why the larger of the two
//
// They know different things. Env knows COLORTERM and the terminals that
// announce themselves by name; Terminfo knows what this machine's database
// says about the name. Measured: TERM=xterm-256color is ANSI256 to the first
// and ANSI to the second, and TERM=xterm-ghostty is TrueColor to both. A
// server on a stripped-down machine has no terminfo for a modern terminal at
// all and gets nothing from the second, which is exactly when the first is
// carrying the answer.
//
// Whatever this settles on is a floor and not a ceiling: a terminal that
// answers the capability query with RGB or Tc is moved up to TrueColor by
// Bubble Tea itself.
func colourOf(environ []string, term string) colorprofile.Profile {
	profile := max(colorprofile.Env(environ), colorprofile.Terminfo(term))

	// A client that asked for a pty and named a terminal is a terminal, and
	// anything written this century has 256 colours. Where neither source
	// knows the name, that is a better guess than no colour — which is a game
	// with no illustrations.
	//
	// Two names are taken at their word: "dumb", which is what a terminal
	// calls itself when it means it, and nothing at all, which is a client
	// that did not claim to be a terminal.
	if profile >= colorprofile.ANSI256 || term == "" || strings.EqualFold(term, "dumb") {
		return profile
	}

	return colorprofile.ANSI256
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
