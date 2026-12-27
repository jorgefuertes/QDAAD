// Package screen is the visible console qrun plays an adventure in.
//
// It is one of the two ways qrun runs. The other is a test: a .qtest script
// answers the adventure and nothing is drawn, which is what the walkthroughs
// and the suite use. This one is for a person, and what it has to be is a DAAD
// screen — a window for the text, a window for the picture, a prompt — rather
// than a scrolling transcript.
//
// # Who drives
//
// The awkward part, and the reason this is a package rather than a file. The
// machine pulls: vm.Console.Input is a call that blocks until there is a line.
// Bubble Tea pushes: it owns the loop and calls Update when something happens.
// Two things cannot both own the loop.
//
// So the program owns it and the adventure runs in a goroutine beside it. What
// the adventure draws goes on the canvas under a lock and the program is woken;
// Input sends a message and then waits on a channel the model writes to when
// the player presses enter. The machine never learns that any of this
// happened, which is the point of vm.Console being as small as it is.
package screen

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"sync"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jorgefuertes/QDAAD/internal/vm"
)

// The smallest screen an adventure is drawn on, when nothing else says.
//
// Eighty by twenty-five is the PC's own text screen rounded up, and it is what
// is asked for when the machine this adventure was built for is one whose
// screen we have not established — see arch.Machine.TextSize. Where we have,
// the answer is that machine's own and this is not used: a Spectrum adventure
// asks for 42 by 24 and a PCW one for 90 by 32, because that is the screen
// their windows were written against.
const (
	MinWidth  = 80
	MinHeight = 25
)

// The frame drawn around the adventure's screen.
//
// It is there to say where the machine's screen ends, because a terminal is
// almost never the same size: without it a 42-column Spectrum adventure on an
// eighty-column terminal is text that stops in the middle of nowhere.
//
// A column of air between the line and the screen, because a letter against a
// box edge reads as though it has been cut off. Across only: a blank row above
// and below would be two rows of the machine's screen spent on nothing, and
// the adventure puts its own space there.
const (
	frameLeft = 2 // the line and the column of air
	frameTop  = 1
	frameWide = 2 * frameLeft
	frameTall = 2 * frameTop
)

// Screen is a vm.Console, a vm.Display and a vm.Illustrator, drawn by a Bubble
// Tea program.
//
// Everything on it is called from the adventure's goroutine. What it draws goes
// on the canvas under the lock and what it waits for goes through a channel;
// nothing here touches the terminal.
type Screen struct {
	// program is set by Play and read by everything that waits or wakes.
	//
	// Atomic because those are two goroutines and a third arrived: a console
	// at the far end of a connection has somebody forwarding window sizes into
	// Resize, and that one can be running before Play has assigned it. What
	// made the plain field safe until now was an accident of order — the
	// closure that starts the adventure is called by the program itself, so
	// the write happened first — and an accident is not a thing to add a
	// goroutine to.
	program atomic.Pointer[tea.Program]

	// mu guards the canvas and the picture, which the adventure's goroutine
	// writes and the program's goroutine reads to draw a frame. It is a lock
	// and not a queue of messages because a screen is state: an adventure
	// writing to it wants the last word, not a place in a line.
	mu     sync.Mutex
	canvas *canvas

	// art is the drawing that is up and artNumber the PICTURE that asked for
	// it. DAAD leaves one on the screen until something is drawn over it.
	art       image.Image
	artNumber int

	// cover is the screen held before the adventure starts. See Cover.
	cover image.Image

	// font is the adventure's own, for the drawings its texts print. See
	// glyphs.go.
	font *glyphs

	// saves is where a saved position goes, or nothing where the adventure
	// was opened from somewhere there is nowhere to put one. See saves.go.
	saves *saveFolder

	// rows and cols are the machine's own screen and pixels how wide it is in
	// pixels, nought when they are not known. See Machine.
	rows, cols, pixels int

	// term is how big the terminal last said it was, packed into one word. It
	// is remembered so that the canvas can go back to it when the machine
	// changes between one adventure and the next, which is what a menu in
	// front of them needs. See resettle.
	term atomic.Uint64

	// protocol is how the terminal turned out to draw pictures, or below
	// nought before it has answered. Written by the program's goroutine when
	// the answer arrives and read by whoever wants to report it. See
	// DrawsWith.
	protocol atomic.Int32

	// interrupt is the line Ctrl+C stands for where something is waiting for
	// one, or nothing. See Interrupt.
	interrupt atomic.Pointer[string]

	// drawings are the release's pictures, by the name it gave them, and
	// nothing where the adventure was opened without one. See Picture.
	drawings map[string][]byte

	// lines carries what the player typed, and keys a bare keypress for
	// ANYKEY. Both are unbuffered: the adventure is meant to wait.
	lines chan string
	keys  chan Key

	// over is closed when the player has gone — Ctrl+C, the window closing, a
	// connection dropping. Every wait selects on it, so a goroutine blocked
	// for input comes back with "no more input", which is how vm.Console
	// spells the end of a game.
	//
	// Closed through once, because the two things that close it can both
	// happen: Play defers it and a server may have called Stop first. Closing
	// a closed channel is a panic, and a panic in a session goroutine is a
	// player's game.
	over     chan struct{}
	overOnce sync.Once
}

// New builds a screen that is not running yet. Play starts it.
//
// The canvas starts at the smallest screen there is, because the terminal has
// not said how big it is yet: the first WindowSizeMsg arrives after the
// program starts, and resize takes it from there.
func New() *Screen {
	s := &Screen{
		canvas: newCanvas(MinWidth, MinHeight),
		lines:  make(chan string),
		keys:   make(chan Key),
		over:   make(chan struct{}),
	}

	// Below nought for "the terminal has not said", because nought is
	// ImageProtocolAuto and that is a real answer.
	s.protocol.Store(-1)

	return s
}

// Machine says how much text the screen of the machine this adventure was
// built for holds, which is the size the canvas takes however big the terminal
// is.
//
// The pixel width goes with them because a drawing is measured in pixels and
// has to land in columns: see cells.
//
// It has to be the machine's and not the terminal's, and the reason is the one
// thing an adventure relies on without ever saying so: DAAD clips every window
// to the screen — _internal_windowCheck — and the authors write past the edge
// on purpose. La Aventura Original asks its +3 edition for a window at column
// four, forty wide, which on a 42-column Spectrum is clipped to 38 and on a
// hundred-column terminal is not clipped at all. The four columns that only
// exist here are text the adventure's own CLS never clears, left sitting
// beside the drawing for the rest of the game.
//
// Nought for either is a machine whose screen we have not established — see
// arch.Machine.TextSize — and then the terminal is what there is. It is the
// wrong answer and it is the only one available; what it costs is those four
// columns, on the four machines still missing from that table.
// Called before Play, which is qrun's way, and between one adventure and the
// next, which is a server's: a player who leaves a Spectrum game and picks an
// Amiga one is on a screen of another size, and nought for all three puts the
// canvas back to the terminal's own, which is where a menu belongs.
func (s *Screen) Machine(rows, cols, pixels int) {
	s.rows, s.cols, s.pixels = rows, cols, pixels

	// Before Play this does nothing, because nothing has said how big the
	// terminal is: the first WindowSizeMsg settles it. After Play it is the
	// whole point of the call.
	s.resettle()
	s.wake()
}

// cells is how many columns a drawing of so many pixels covers.
//
// A picture is a rectangle of the machine's own screen, so what this works out
// is its share of it: a 320-pixel drawing on a 320-pixel screen is the whole
// width whether that screen is the Amstrad's forty columns or the PC's
// fifty-three, and a 512-pixel one on the PCW's 720 is sixty-four of its
// ninety.
//
// Six pixels to the column where the machine is not known, which is DAAD's own
// font — FONTWIDTH, "6/8px" — and wrong on the three machines that take the
// eight. It is the best guess there is without knowing which machine, and the
// trees all say which.
func (s *Screen) cells(pixels int) int {
	if s.pixels > 0 && s.cols > 0 {
		return max(pixels*s.cols/s.pixels, 1)
	}

	const font = 6

	return max(pixels/font, 1)
}

// CoverFor is how long the screen shown before the adventure is held.
//
// Three seconds, because there is nothing to load. On every machine DAAD
// targets this picture is what you look at while the tape or the disk goes in,
// and the loading is what times it; here the file is already open by the time
// anything is drawn, so the wait has to be put back by hand or the cover would
// be a frame nobody sees.
const CoverFor = 3 * time.Second

// Cover is the screen to hold before the adventure starts, or nothing.
func (s *Screen) Cover(art image.Image) { s.cover = art }

// Charset is the adventure's own font and how wide a character of its machine
// is, which is what the drawings in its texts are read out of. See glyphs.go.
func (s *Screen) Charset(font []byte, width int) { s.font = newGlyphs(font, width) }

// Writes is what the terminal writes in, which is the colour a drawing takes
// where the adventure has not chosen one. See glyphs.at.
//
// The answer can arrive after drawings have already been made, because it is
// an OSC the terminal replies to in its own time and an adventure does not
// wait for it. The ones made in the meantime were made in the colour the table
// gives, so they are dropped and built again: what the terminal says about
// itself beats what this worked out, whenever it says it.
func (s *Screen) Writes(ink color.Color) {
	if s.font == nil {
		return
	}

	s.font.terminal = ink
	s.font.forget()
}

// Glyph is vm.Illustrator: whether a drawing in the middle of a sentence is
// marked for this console to draw or named for a reader.
//
// It is the font that decides and not the terminal. A release with none has
// nothing to draw either way, and one that has it is better off with the cell
// the drawing takes even where the terminal cannot fill it — the words after
// it are then where the author put them. See model.images.
func (s *Screen) Glyph() bool { return s.font != nil }

// Drawings hands over the release's pictures, which is what makes this a
// vm.Illustrator rather than a console that prints "[PICTURE 46]".
//
// By name and in memory, because a release arrives both ways: a folder on disk
// and a .qdb, which is one file and never unpacked. Said nothing, nothing is
// drawn — a database with no release around it still plays, and a PICTURE in
// it is a line of text the way it is for a walkthrough.
func (s *Screen) Drawings(files map[string][]byte) { s.drawings = files }

// Play runs the program and the adventure together, and returns when either
// has finished.
//
// The adventure is not started until the terminal is big enough, which is why
// it is handed over as a function rather than started by the caller: on a
// small window the first thing a player sees is the warning and not half a
// game they cannot read.
//
// The options are for a program that is not on this terminal. Nothing here
// needs any — qrun passes none — and a console at the far end of an SSH
// session is all of them: which reader, which writer, which TERM, how big the
// window is. That is the whole of what this file knows about being remote.
func (s *Screen) Play(adventure func(vm.Console) error, options ...tea.ProgramOption) error {
	done := make(chan error, 1)

	m := &model{
		screen: s,
		start: func() {
			go func() {
				err := adventure(s)

				// The program goes with it. What the adventure said last is
				// already on the screen and already read — the question it
				// asked before ending is what the player just answered.
				done <- err

				s.send(endedMsg{})
			}()
		},
	}

	// Closing over is deferred rather than done after Run, and that is a bug
	// fix and not a tidy-up.
	//
	// Run returns an error whenever the program was stopped from outside,
	// which on a connection is the ordinary way a session ends: the context
	// goes and Run comes back with ErrProgramKilled. Returning that error
	// early skipped the close, and the adventure's goroutine stayed blocked in
	// Input for ever, holding a Machine and the release it was reading. One
	// per player who shut their window.
	//
	// It never showed on a terminal because there the process exits.
	defer s.stop()

	// The alternate screen is asked for by the view rather than by an option
	// here — tea.View.AltScreen — so it is the model that decides, frame by
	// frame, and this only has to start the program.
	s.program.Store(tea.NewProgram(m, options...))

	if _, err := s.program.Load().Run(); err != nil {
		return err
	}

	// A game the player walked out of has no error to report: quitting is an
	// ordinary way to stop playing.
	select {
	case err := <-done:
		return err
	default:
		return nil
	}
}

// Stop ends the waits, for a caller that has to let a screen go without the
// program having finished — a server shutting down with players still in a
// turn, or a session whose connection died.
//
// Everything waiting comes back with "there is nobody to ask", the adventure's
// goroutine unblocks and returns, and the game is over as far as vm is
// concerned. It is safe to call more than once and from anywhere.
func (s *Screen) Stop() { s.stop() }

// stop closes over, once. Once because Play defers it and a caller may have
// called Stop already, and closing a closed channel is a panic.
func (s *Screen) stop() {
	s.overOnce.Do(func() { close(s.over) })
}

// with does something to the screen and asks for it to be drawn. It is the
// adventure's goroutine that calls it, and every condact below is one.
//
// That is the whole of the arrangement: the lock is held for a write to a grid
// of characters, and the program is woken afterwards rather than during. A
// message carrying the work itself would have the same effect and read
// worse — a screen is state, and twelve message types to move a cursor is
// twelve types too many.
func (s *Screen) with(do func(*canvas)) {
	s.draw(do)
	s.wake()
}

// draw is the same without the waking, for the program's own goroutine.
//
// The difference is not tidiness, it is a deadlock. Send hands a message to
// the event loop, and the event loop is what is running Update: a write to the
// screen from inside Update that asked for a frame would wait for a loop that
// is waiting for it. Nothing is lost by not asking — a frame follows every
// Update anyway.
func (s *Screen) draw(do func(*canvas)) {
	s.mu.Lock()
	defer s.mu.Unlock()

	do(s.canvas)
}

// send hands a message to the program, and says whether there was one to hand
// it to.
//
// There is not, in two states. Before Play, which is how a test builds a
// screen; and after it, which is where a player who closed the window leaves
// one. Both mean the same thing to everything below — there is nobody to ask —
// and that is an answer vm.Console already has a spelling for.
//
// Every wait in this file went through program.Send without asking, and only
// wake checked. On a terminal that was safe by the order things happen in: the
// closure that starts the adventure is called by the program, so the program
// existed before anything could want anything. A console on a connection has
// no such guarantee.
func (s *Screen) send(msg tea.Msg) bool {
	program := s.program.Load()
	if program == nil {
		return false
	}

	program.Send(msg)

	return true
}

// wake asks for a frame.
func (s *Screen) wake() {
	s.send(drawnMsg{})
}

// settle fixes the size of the screen, once, when there is first room to play.
//
// A machine's screen does not change size and an adventure written for one
// does not expect it to: the windows are placed against a fixed grid and what
// was printed last turn is on it. So the canvas is the machine's own where
// that is known, and where it is not it is whatever the terminal had room for
// at the moment the adventure started.
//
// Following the terminal is what it used to do, and a window dragged small and
// back came up blank: the shrink clipped the cells away and the adventure,
// which is sitting in Input waiting for a line, had nothing to make it print
// again until the next turn. Now the terminal's size decides one thing only —
// whether the warning is up — and underneath it the screen is still there.
//
// It is the model's to call, from the program's own goroutine, and Machine's
// between one adventure and the next.
func (s *Screen) settle(width, height int) {
	s.term.Store(packSize(width, height))

	s.resettle()
}

// resettle puts the canvas back to whatever it should be now: the machine's
// screen where one is known, and the terminal's otherwise.
//
// Settling twice is not what the comment above forbids. What must not happen
// is a resize *during* a game — that is what left a dragged window blank — and
// what this is for is the moment between two games, when the machine changes
// because the player picked a different one. The canvas keeps its contents
// through it; see canvas.resize, which clips rather than clears.
func (s *Screen) resettle() {
	width, height := unpackSize(s.term.Load())
	if width == 0 {
		// Nothing has said how big the terminal is yet, so there is nothing to
		// fall back to and nothing to do: the first WindowSizeMsg will settle
		// it.
		return
	}

	if s.cols > 0 {
		width = s.cols
	}

	if s.rows > 0 {
		height = s.rows
	}

	s.draw(func(c *canvas) { c.resize(max(width, 1), max(height, 1)) })
}

// The terminal's size as one number, because it is read and written by two
// goroutines and the two halves of it have to agree: a width from before a
// resize beside a height from after it is a canvas that was never a terminal.
//
// A mutex would do and would mean taking one in Resize, which is called for
// every drag of a window edge. See Resize.
func packSize(width, height int) uint64 {
	return uint64(uint32(width))<<32 | uint64(uint32(height)) //nolint:gosec // sizes are small and positive
}

func unpackSize(packed uint64) (width, height int) {
	return int(uint32(packed >> 32)), int(uint32(packed)) //nolint:gosec // see packSize
}

// drawsWith records how the terminal turned out to draw pictures, which the
// model learns from the terminal's own answer. The model's to call.
func (s *Screen) drawsWith(protocol tea.ImageProtocol) { s.protocol.Store(int32(protocol)) }

// DrawsWith is how pictures are being drawn on this screen, and whether the
// terminal has said yet.
//
// Worth asking from outside because of what the answer costs a player. Kitty
// graphics, iTerm2 and sixel all draw a picture; half blocks paint two
// coloured squares in a cell, which is fine for a room and is nothing at all
// for the little drawings a text prints in the middle of a sentence — those
// are one cell each, and in half blocks they are left as the box that stands
// in for them. A server that cannot say which of those a player got cannot
// answer "why can I not see the glyphs".
func (s *Screen) DrawsWith() (protocol tea.ImageProtocol, said bool) {
	stored := s.protocol.Load()
	if stored < 0 {
		return tea.ImageProtocolHalfBlocks, false
	}

	return tea.ImageProtocol(stored), true
}

// Size is how big the terminal last said it was, nought before it has said.
//
// It is the terminal's own and not the canvas's, which is the question a menu
// in front of the adventures has to ask: a Spectrum game wants 44 by 26 and a
// PCW one 92 by 34, so a player on an 80-column window should be told which of
// them will not fit before they choose rather than after.
func (s *Screen) Size() (width, height int) {
	return unpackSize(s.term.Load())
}

// Resize tells the screen the terminal has changed size.
//
// For a console at the far end of a connection, where there is no SIGWINCH to
// notice it: an SSH session is told in a window-change request and has to pass
// it on. On a terminal Bubble Tea does this for itself and nothing calls this.
//
// Before Play there is no program to tell, and the size is remembered anyway,
// so a forwarder started before the program loses nothing.
func (s *Screen) Resize(width, height int) {
	s.term.Store(packSize(width, height))
	s.send(tea.WindowSizeMsg{Width: width, Height: height})
}

// needs is how big a terminal this adventure wants: the machine's screen and
// the frame around it.
//
// It is the packaged size and not a number this console chose, which is the
// point of asking the machine at all. An adventure built for a PCW wants 92 by
// 34 and one built for a Spectrum 44 by 26, and telling a player "at least 80
// by 25" would be wrong in both directions.
func (s *Screen) needs() (width, height int) {
	width, height = MinWidth, MinHeight

	if s.cols > 0 {
		width = s.cols + frameWide
	}

	if s.rows > 0 {
		height = s.rows + frameTall
	}

	return width, height
}

// Print is vm.Console: what the adventure says.
func (s *Screen) Print(text string) { s.with(func(c *canvas) { c.print(text) }) }

// vm.Display: the adventure's own layout, twelve condacts of it.
//
// Nothing is checked here. A window number that is not one of the eight, a
// column past the edge, a colour above fifteen: each is the canvas's to refuse
// or to clip, and it does it the way the interpreter did.
func (s *Screen) Window(n int)        { s.with(func(c *canvas) { c.window(n) }) }
func (s *Screen) WinAt(line, col int) { s.with(func(c *canvas) { c.winAt(line, col) }) }
func (s *Screen) Centre()             { s.with(func(c *canvas) { c.centre() }) }

// Cls clears the current window, and takes the drawing with it when the window
// covers any of it.
//
// A machine clears a window by painting its pixels, and a picture is pixels:
// what the two share is gone. Here the drawing is a layer of its own and the
// nearest honest thing is all or nothing, so a window that reaches into the
// picture ends it.
//
// It is not an edge case. The game loop of La Aventura Original begins every
// turn with a full-screen CLS, exactly so that the drawing of the room you
// have just left does not stay put — and without this, a death screen's skull
// was still there behind the first question of the next game.
func (s *Screen) Cls() {
	s.mu.Lock()

	if s.art != nil {
		px, py, pw, ph := s.pictureBox(s.art)
		if x, y, w, h := s.canvas.windowBox(); overlaps(x, y, w, h, px, py, pw, ph) {
			s.art = nil
		}
	}

	s.canvas.cls()
	s.mu.Unlock()

	s.wake()
}

// overlaps says whether two rectangles share a cell.
func overlaps(ax, ay, aw, ah, bx, by, bw, bh int) bool {
	return ax < bx+bw && bx < ax+aw && ay < by+bh && by < ay+ah
}

func (s *Screen) Tab(col int)       { s.with(func(c *canvas) { c.tab(col) }) }
func (s *Screen) SaveAt()           { s.with(func(c *canvas) { c.saveAt() }) }
func (s *Screen) BackAt()           { s.with(func(c *canvas) { c.backAt() }) }
func (s *Screen) Ink(colour int)    { s.with(func(c *canvas) { c.setInk(byte(colour)) }) }
func (s *Screen) Paper(colour int)  { s.with(func(c *canvas) { c.setPaper(byte(colour)) }) }
func (s *Screen) Border(colour int) { s.with(func(c *canvas) { c.setBorder(byte(colour)) }) }

func (s *Screen) WinSize(lines, cols int) {
	s.with(func(c *canvas) { c.winSize(lines, cols) })
}

func (s *Screen) PrintAt(line, col int) {
	s.with(func(c *canvas) { c.printAt(line, col) })
}

// Input is vm.Console: a line from the player.
//
// The second result is false when there is nobody left to ask, which is what
// ends the game — see vm.Console.
func (s *Screen) Input() (string, bool) {
	return s.ask(wantLine)
}

// Secret is a line that is not drawn where it is typed, for a password.
//
// It is not vm's: no condact asks for one and no adventure has a use for one.
// It is here because the menu in front of the adventures is drawn on this same
// screen by the same code, and a sign-in that echoed would be a sign-in
// everybody behind the player can read. See internal/qserver/tui.
func (s *Screen) Secret() (string, bool) {
	return s.ask(wantSecret)
}

// ask is the two of them: say what is wanted, then wait for it or for the
// player to be gone.
func (s *Screen) ask(what want) (string, bool) {
	if !s.send(wantMsg{what: what}) {
		return "", false
	}

	select {
	case line := <-s.lines:
		return line, true
	case <-s.over:
		return "", false
	}
}

// InputWithin is vm.Impatient: the same with a deadline, which is what a TIME
// gives the player.
func (s *Screen) InputWithin(limit time.Duration) (string, bool, bool) {
	if !s.send(wantMsg{what: wantLine, limit: limit}) {
		return "", false, false
	}

	timer := time.NewTimer(limit)
	defer timer.Stop()

	select {
	case line := <-s.lines:
		return line, true, false
	case <-timer.C:
		// The cursor has to come down with the clock, or the player goes on
		// typing into a turn that has already been taken for them.
		s.send(wantMsg{what: wantNothing})

		return "", true, true
	case <-s.over:
		return "", false, false
	}
}

// AnyKey is vm.Console: wait for a keypress.
//
// Which key it was is thrown away, because no adventure has ever wanted to
// know: ANYKEY is a pause with a key at the end of it.
func (s *Screen) AnyKey() { _, _ = s.Key() }

// Interrupt is what Ctrl+C stands for where the adventure is waiting for a
// line: the order it sends in the player's stead, or nothing to leave it
// meaning what it meant.
//
// # Why this is a caller's to decide
//
// Because what Ctrl+C should do depends on what is on the screen, and this
// package cannot know. In an adventure it should be the order that ends a
// game — FIN in Spanish, QUIT in English, and the adventure's own word either
// way — so that the game is left the way the game expects to be left, with
// its "are you sure" and its score. In a menu it should go back a screen. On
// a terminal with nothing running it can only mean quit.
//
// The word is not chosen here because the word is the adventure's: a console
// does not know what language it is printing, and guessing would mean sending
// FIN to an English game, where it is not a verb.
//
// Said nothing, Ctrl+C quits, which is what it did before any of this and
// what the small-window warning still promises.
func (s *Screen) Interrupt(line string) {
	if line == "" {
		s.interrupt.Store(nil)

		return
	}

	s.interrupt.Store(&line)
}

// interrupting is the line Ctrl+C stands for, and whether there is one.
func (s *Screen) interrupting() (string, bool) {
	line := s.interrupt.Load()
	if line == nil {
		return "", false
	}

	return *line, true
}

// Key waits for a keypress and says which one it was.
//
// For the menu in front of the adventures, which is a list with a highlight
// in it and needs the arrows. Nothing in vm asks for this; see keys.go for
// why the type is this package's own.
//
// The second result is false when there is nobody left to ask, which is the
// same answer Input gives and means the same thing.
func (s *Screen) Key() (Key, bool) {
	if !s.send(wantMsg{what: wantKey}) {
		return Key{}, false
	}

	select {
	case key := <-s.keys:
		return key, true
	case <-s.over:
		return Key{}, false
	}
}

// Pause is vm.Pauser: wait, because the adventure wants something read before
// it writes over it.
//
// It comes back early if the player has gone, so Ctrl+C during the four
// seconds a death screen holds does not have to be waited out. The sleep is in
// the adventure's goroutine, which is the one allowed to wait: the program
// goes on drawing while it does.
func (s *Screen) Pause(d time.Duration) {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-timer.C:
	case <-s.over:
	}
}

// Picture is vm.Illustrator: show the drawing a PICTURE named.
//
// The file is read and decoded here rather than in the model, because this is
// the goroutine that is allowed to wait: Update is the drawing loop and a
// 54 kilobyte PNG decoded inside it is a frame nobody gets.
//
// A drawing that will not open is said in words and not drawn. It is not a
// failed entry: the machine has already decided whether the release carries
// this number — see vm.Machine.SetPictures — so a file that is there and
// unreadable is a broken release rather than a missing picture, and the player
// is owed the difference.
func (s *Screen) Picture(number int) {
	if s.drawings == nil {
		s.Print(fmt.Sprintf("[PICTURE %d]\n", number))

		return
	}

	art, err := readPicture(s.drawings, number)
	if err != nil {
		s.Print(fmt.Sprintf("[PICTURE %d: %s]\n", number, err))

		return
	}

	// The cells it covers are cleared, because that is what the machine does
	// with them: a picture is pixels painted over whatever was written there.
	// Without it, the four columns of an intro that a narrower window's CLS
	// could not reach would sit beside the drawing for the rest of the game.
	s.mu.Lock()

	x, y, width, height := s.pictureBox(art)
	s.canvas.erase(x, y, width, height)
	s.art, s.artNumber = art, number

	s.mu.Unlock()

	s.wake()
}

// ReadCover is the screen a release is held on before it starts, and nothing
// where there is none: most adventures have no cover and that is not a failure
// to report.
func ReadCover(files map[string][]byte) (image.Image, error) {
	body, there := files[CoverName]
	if !there {
		return nil, nil
	}

	return decodePNG(CoverName, body)
}

// CoverName is what a release calls it. It is pack.QRunCoverName said on this
// side, and the two have to agree.
const CoverName = "loading.png"

// readPicture decodes one drawing of a release.
func readPicture(files map[string][]byte, number int) (image.Image, error) {
	name := fmt.Sprintf("%03d.png", number)

	body, there := files[name]
	if !there {
		return nil, fmt.Errorf("%s is not in this release", name)
	}

	return decodePNG(name, body)
}

func decodePNG(name string, body []byte) (image.Image, error) {
	art, err := png.Decode(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	return art, nil
}
