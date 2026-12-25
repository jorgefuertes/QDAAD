package screen

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// A DAAD screen: a grid of characters and the eight windows an adventure
// writes into.
//
// This is the piece that was missing. Until it existed, twenty-one condacts in
// internal/vm answered with nothing and the comment beside them said why — "a
// console has no use for this" — which was true of a console that was a
// scrolling transcript and is not true of one that owns a terminal. CLS,
// WINDOW, WINAT, WINSIZE, PRINTAT, TAB, CENTRE, SAVEAT, BACKAT, INK, PAPER and
// BORDER are all here now, and the difference is visible in the first screen of
// La Aventura Original: its title ran together into one paragraph because the
// PRINTATs that spread it over the screen did nothing.
//
// # What a window is
//
// Eight of them, numbered 0 to 7, every one starting as the whole screen. A
// window is a rectangle, a cursor inside it, and the two colours text is
// written in. Only one is current — flag 63 says which — and every condact here
// means the current one.
//
// The model is daad_condacts.c's and the names are kept: winX, winY, winW,
// winH, cursorX, cursorY. What is not kept is the character set, which is each
// machine's, and the "More..." pause: both are noted where they would go.
//
// # What this is not
//
// It is not a terminal emulator and nothing here parses an escape sequence.
// What arrives is text and a cursor position, and what leaves is a string with
// colour in it — the render below is the only place that knows ANSI exists.
type canvas struct {
	width, height int

	cells []cell

	windows [windowCount]window
	current int

	// The saved print position is the screen's and not the window's, which is
	// what the reference does — savedPosX and savedPosY are two globals — even
	// though the manual's paragraph for SAVEAT talks about a window. An
	// adventure that saves in one window and restores in another gets the
	// position it saved, as it would on the machine.
	savedX, savedY int

	border byte
}

// cell is one character on the screen, with the colours it was written in.
type cell struct {
	ch         rune
	ink, paper byte
}

// window is one of the eight an adventure writes into.
type window struct {
	x, y, w, h       int
	cursorX, cursorY int
	ink, paper       byte
}

const (
	// windowCount is DAAD's own, WINDOWS_NUM in daad.h.
	windowCount = 8
	// The colours a window starts in: white on black, which is what
	// daadInit does for every one of the eight.
	defaultInk   = 15
	defaultPaper = 0
	// A character cell of the machine, in its pixels. It is arithmetic and not
	// a font: all it does is turn a drawing's size into the number of cells it
	// covered on the screen it was drawn for.
	//
	// Six wide and not eight, because DAAD's own font is six — FONTWIDTH in
	// daad_platform_msx2.h, "6/8px" — which is why a Spectrum gives an
	// adventure 42 columns of a 256-pixel screen, and why La Aventura Original
	// asks every edition for "WINSIZE 25 53", 320 over six.
	//
	// The letters on this console are the terminal's own and nothing here
	// changes them. That is what it costs to be a console rather than an
	// emulator: the display face a title is printed in is whatever the player
	// has, and a "#g" run that was a drawing of an object comes out named
	// rather than drawn. Drawing those glyphs is a thing that could be done —
	// they are in the .chr beside the database — and it is not done here.
	cellWidth  = 6
	cellHeight = 8
	// glyphBox is what stands in for one of the drawings a text prints, in the
	// one cell the drawing takes. See glyphs.go.
	glyphBox = '▫'
	// blank is what an empty cell holds. A space would do as well; this makes
	// a cell that was never written tell itself apart from one that holds a
	// space, which is the difference between a window that was cleared and one
	// that was painted over.
	blank = ' '
)

// newCanvas builds a screen of the given size with every window covering it.
func newCanvas(width, height int) *canvas {
	c := &canvas{width: width, height: height}

	c.cells = make([]cell, width*height)
	c.wipe()

	for i := range c.windows {
		c.windows[i] = window{
			w: width, h: height, ink: defaultInk, paper: defaultPaper,
		}
	}

	return c
}

// resize gives the screen a new size, which no machine of 1989 ever had to do.
//
// What was on it is kept where it was, as much of it as still fits. Clearing
// would be the simpler answer and the wrong one: a location is described once,
// on the turn the player walked into it, so a screen wiped by somebody
// widening a window stays empty until they type something — and what they have
// to type is a command given blind.
//
// The windows are clipped to what is left, the way _internal_windowCheck clips
// one that was asked for too large, and the cursors come with them. The
// adventure is told nothing: DAAD has no idea a screen can change size, and
// the next WINAT it runs puts everything back where it wanted it.
func (c *canvas) resize(width, height int) {
	if width == c.width && height == c.height {
		return
	}

	kept := make([]cell, width*height)
	for i := range kept {
		kept[i] = cell{ch: blank, ink: defaultInk, paper: c.win().paper}
	}

	for y := range min(height, c.height) {
		copy(kept[y*width:][:min(width, c.width)], c.cells[y*c.width:][:min(width, c.width)])
	}

	c.width, c.height, c.cells = width, height, kept

	for i := range c.windows {
		w := &c.windows[i]

		c.clip(w)

		w.cursorX = min(w.cursorX, w.w-1)
		w.cursorY = min(w.cursorY, w.h-1)
	}
}

// wipe clears the whole screen to the current window's paper.
func (c *canvas) wipe() {
	paper := c.windows[c.current].paper

	for i := range c.cells {
		c.cells[i] = cell{ch: blank, ink: defaultInk, paper: paper}
	}
}

// win is the current window, which is what every condact below means.
func (c *canvas) win() *window { return &c.windows[c.current] }

// window selects one, and a number that is not one of the eight is ignored —
// do_WINDOW returns without touching anything.
func (c *canvas) window(n int) {
	if n < 0 || n >= windowCount {
		return
	}

	c.current = n
}

// winAt moves the current window, and winSize resizes it. Both clip to the
// screen and both put the cursor back at the top left, which is
// _internal_windowCheck and _internal_windowReset.
func (c *canvas) winAt(line, col int) {
	w := c.win()
	w.y, w.x = line, col

	c.clip(w)
	c.reset()
}

func (c *canvas) winSize(lines, cols int) {
	w := c.win()
	w.h, w.w = lines, cols

	c.clip(w)
	c.reset()
}

// centre puts the current window in the middle of the screen, across only:
// do_CENTRE does not touch the line.
func (c *canvas) centre() {
	w := c.win()
	w.x = (c.width - w.w) / 2

	c.clip(w)
}

// clip keeps a window inside the screen, which is _internal_windowCheck.
func (c *canvas) clip(w *window) {
	w.x = max(min(w.x, c.width-1), 0)
	w.y = max(min(w.y, c.height-1), 0)
	w.w = max(min(w.w, c.width-w.x), 1)
	w.h = max(min(w.h, c.height-w.y), 1)
}

func (c *canvas) reset() {
	w := c.win()
	w.cursorX, w.cursorY = 0, 0
}

// cls clears the current window to its paper and puts the cursor back.
func (c *canvas) cls() {
	w := c.win()

	for y := range w.h {
		for x := range w.w {
			c.cells[(w.y+y)*c.width+w.x+x] = cell{ch: blank, ink: w.ink, paper: w.paper}
		}
	}

	c.reset()
}

// printAt and tab move the cursor.
//
// Neither clips, which is the reference: do_PRINTAT assigns both numbers and
// do_TAB assigns one. A position outside the window is caught when something
// is written there — see put — rather than when it is set, so an adventure
// that moves past the edge and back again lands where it meant to.
func (c *canvas) printAt(line, col int) {
	w := c.win()
	w.cursorY, w.cursorX = line, col
}

func (c *canvas) tab(col int) { c.win().cursorX = col }

// saveAt and backAt keep one print position between them.
func (c *canvas) saveAt() {
	w := c.win()
	c.savedX, c.savedY = w.cursorX, w.cursorY
}

func (c *canvas) backAt() {
	w := c.win()
	w.cursorX, w.cursorY = c.savedX, c.savedY
}

// The colours. See foreground for what a number means.
func (c *canvas) setInk(n byte)    { c.win().ink = n }
func (c *canvas) setPaper(n byte)  { c.win().paper = n }
func (c *canvas) setBorder(n byte) { c.border = n }

// print writes text into the current window, wrapping on words.
//
// The wrapping is printOutMsg's: before each word, look at how long it is and
// start a new line if it will not fit. It is done here and not by the machine
// because the width it wraps at is the window's, and the window is this side of
// the console — which is why vm.Console.Print hands over text with "\n" in it
// and nothing else.
//
// The one space that is dropped is the one a line break has already stood in
// for: where a word does not fit, the space in front of it becomes the break
// — "if (c==' ') c = '\r'" — so printing it as well would indent the line.
//
// Every other space at column zero is kept, and that matters more than it
// sounds. An adventure centres a line by writing the spaces in front of it:
// message 99 of La Aventura Original is "                  ¡LA GRAN CAVERNA!"
// and eighteen more lines like it, and dropped the whole introduction came out
// flat against the left edge. The reference keeps them with "pointer==str",
// which is the same rule read from the other end — it prints a space at column
// zero when it is the first character of what it was handed.
func (c *canvas) print(text string) {
	// Whether the cursor got to column zero by wrapping, rather than by a new
	// line of the adventure's own or by being put there.
	wrapped := false

	for at := 0; at < len(text); {
		r, size := utf8.DecodeRuneInString(text[at:])
		was := at
		at += size

		if r == '\n' || r == '\r' {
			c.newline()

			wrapped = false

			continue
		}

		// The word this character starts, measured to see whether it fits.
		if r != ' ' && atWordStart(text, was) {
			if c.win().cursorX+wordLength(text[was:]) > c.win().w {
				c.newline()

				wrapped = true
			}
		}

		if r == ' ' && wrapped {
			continue
		}

		c.put(r)

		wrapped = c.win().cursorX == 0
	}
}

// newline is printChar's '\r': back to the left of the window and down a line,
// scrolling when there is no line to go down to.
func (c *canvas) newline() {
	w := c.win()
	w.cursorX = 0
	w.cursorY++

	c.scrollIfNeeded()
}

// put writes one character where the cursor is and moves it on.
//
// A cursor outside the window writes nothing — PRINTAT does not clip, so this
// is where a position past the edge stops being harmless — but still advances,
// so text put down out of bounds comes back into view when it wraps.
func (c *canvas) put(r rune) {
	w := c.win()

	if w.cursorX >= 0 && w.cursorX < w.w && w.cursorY >= 0 && w.cursorY < w.h {
		c.cells[(w.y+w.cursorY)*c.width+w.x+w.cursorX] = cell{ch: r, ink: w.ink, paper: w.paper}
	}

	w.cursorX++

	if w.cursorX >= w.w {
		w.cursorX = 0
		w.cursorY++
	}

	c.scrollIfNeeded()
}

// scrollIfNeeded moves the window up a line when the cursor has run off the
// bottom of it.
//
// There is no "More..." here, and that is a hole rather than a decision: the
// interpreter counts the lines it has printed and stops with SYS32 before the
// top of the window scrolls away. Doing it needs a key waited for from inside
// a print, and the text of the message, which is the machine's. Until then a
// window smaller than what is printed into it loses the top of it, exactly as
// one with MODE_DISABLEMORE set does.
func (c *canvas) scrollIfNeeded() {
	w := c.win()

	if w.cursorY < w.h {
		return
	}

	w.cursorY = w.h - 1

	for y := range w.h - 1 {
		copy(c.cells[(w.y+y)*c.width+w.x:][:w.w], c.cells[(w.y+y+1)*c.width+w.x:][:w.w])
	}

	last := (w.y + w.h - 1) * c.width

	for x := range w.w {
		c.cells[last+w.x+x] = cell{ch: blank, ink: w.ink, paper: w.paper}
	}
}

// erase empties a rectangle of the screen without touching a cursor or a
// window.
//
// It is what a drawing does: the machine paints pixels over those cells and
// whatever was written in them is gone. See Screen.Picture.
func (c *canvas) erase(x, y, w, h int) {
	for row := max(y, 0); row < min(y+h, c.height); row++ {
		for col := max(x, 0); col < min(x+w, c.width); col++ {
			c.cells[row*c.width+col] = cell{ch: blank, ink: defaultInk, paper: defaultPaper}
		}
	}
}

// paper is what the screen is on, which is the colour of its top left corner.
//
// Taken from a cell rather than from a window, because a window is whichever
// one the adventure is writing into at this instant and the screen is not: it
// was cleared to a colour once and that is what is behind everything. The
// corner is the plainest cell to ask, and under a drawing it is the paper
// erase left there.
func (c *canvas) paper() byte {
	if len(c.cells) == 0 {
		return defaultPaper
	}

	return c.cells[0].paper
}

// clear says whether a rectangle of the screen has nothing written in it.
//
// It is what decides whether a drawing can be shown: see model.images.
func (c *canvas) clear(x, y, w, h int) bool {
	for row := max(y, 0); row < min(y+h, c.height); row++ {
		for col := max(x, 0); col < min(x+w, c.width); col++ {
			if c.cells[row*c.width+col].ch != blank {
				return false
			}
		}
	}

	return true
}

// windowBox is where the current window is on the screen, for something that
// has to know whether it overlaps a drawing.
func (c *canvas) windowBox() (x, y, w, h int) {
	win := c.win()

	return win.x, win.y, win.w, win.h
}

// cursor is where the next character goes, in screen coordinates, so that the
// player's typing can be shown where the adventure left off.
func (c *canvas) cursor() (x, y int) {
	w := c.win()

	return w.x + w.cursorX, w.y + w.cursorY
}

// atWordStart says whether the character at this offset begins a word, which
// is the only place a line break may be decided.
func atWordStart(text string, at int) bool {
	if at == 0 {
		return true
	}

	switch text[at-1] {
	case ' ', '\n', '\r':
		return true
	}

	return false
}

// wordLength is how many cells the word at the front of this text takes.
//
// Cells and not bytes: the texts are UTF-8 by the time they arrive and an á is
// one character on the screen, so a line of them would wrap a third too early
// measured any other way.
func wordLength(text string) int {
	n := 0

	for at := 0; at < len(text); {
		r, size := utf8.DecodeRuneInString(text[at:])
		if r == ' ' || r == '\n' || r == '\r' {
			break
		}

		n++
		at += size
	}

	return n
}

// palette turns a DAAD colour into the terminal's.
//
// The table is the graphics editor's and so each machine's own, and this takes
// the PC's: the first eight are the CGA order and the second eight the same
// again bright, which is also the order every terminal has had since the
// VT100. Nothing is converted, in other words — colour 4 is red there and red
// here — and on the 8-bit machines, whose order is the Spectrum's, it is the
// one place this console is its own machine rather than theirs.
func foreground(n byte) string {
	// The colour every window starts in is not a colour: it is "the adventure
	// has not said", and what a terminal writes in when nobody has said is
	// its own. Asking for white would be this console choosing, and on a
	// terminal whose text is grey the adventure would be the one thing on the
	// screen in a different white.
	if n == defaultInk {
		return "\x1b[39m"
	}

	n &= 15
	if n < 8 {
		return fmt.Sprintf("\x1b[%dm", 30+n)
	}

	return fmt.Sprintf("\x1b[%dm", 90+n-8)
}

func background(n byte) string {
	// The same, and it shows more. Colour 0 is "black" and a terminal paints
	// it the black of its palette, which is almost never the background of
	// its theme: a screen filled with it is a black rectangle sitting in a
	// window of dark grey.
	if n == defaultPaper {
		return "\x1b[49m"
	}

	n &= 15
	if n < 8 {
		return fmt.Sprintf("\x1b[%dm", 40+n)
	}

	return fmt.Sprintf("\x1b[%dm", 100+n-8)
}

// render turns the screen into the string the terminal is handed.
//
// A colour is written when it changes and not for every cell, which is the
// difference between four kilobytes a frame and forty. The line ends with a
// reset so that the next one starts from nothing, and nothing bleeds into the
// terminal's own scrollback when the program quits.
func (c *canvas) render() string {
	var out strings.Builder

	for y := range c.height {
		ink, paper := byte(255), byte(255)

		for x := range c.width {
			at := c.cells[y*c.width+x]

			// A cell holding one of the drawings a text prints keeps a box
			// rather than the rune itself, which is a private-use code point
			// no font has. The drawing goes over it where there is a terminal
			// that can draw one; where there is not, the box is what is left
			// and it is in the right cell. See glyphs.go.
			if _, is := glyphAt(at); is {
				at.ch = glyphBox
			}

			if at.ink != ink {
				out.WriteString(foreground(at.ink))

				ink = at.ink
			}

			if at.paper != paper {
				out.WriteString(background(at.paper))

				paper = at.paper
			}

			out.WriteRune(at.ch)
		}

		out.WriteString("\x1b[0m")

		if y < c.height-1 {
			out.WriteString("\n")
		}
	}

	return out.String()
}

// text is what the screen says, with no colour in it, for a test to read.
func (c *canvas) text() string {
	var out strings.Builder

	for y := range c.height {
		for x := range c.width {
			at := c.cells[y*c.width+x]
			if _, is := glyphAt(at); is {
				at.ch = glyphBox
			}

			out.WriteRune(at.ch)
		}

		if y < c.height-1 {
			out.WriteString("\n")
		}
	}

	return out.String()
}
