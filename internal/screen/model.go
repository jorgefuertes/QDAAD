package screen

import (
	"fmt"
	"image"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// What the model is told, all of it from the adventure's goroutine.
type (
	// drawnMsg is the screen having changed. What changed is already on the
	// canvas — see Screen.with — so this carries nothing: it is the wake-up,
	// not the news.
	drawnMsg struct{}
	// wantMsg is the adventure waiting for the player, or no longer waiting.
	wantMsg struct {
		what  want
		limit time.Duration
	}
	// endedMsg is the adventure finishing, well or badly. What it carries is
	// not read here: the error goes back through Play to the command, which
	// prints it once the terminal is its own again.
	endedMsg struct{}
	// shownMsg is the cover having been up long enough.
	shownMsg struct{}
)

// want is what the adventure is waiting for, which is what a keypress means
// and whether there is a cursor.
type want int

const (
	wantNothing want = iota
	wantLine
	wantKey
	// wantSecret is a line that is not shown as it is typed. No adventure asks
	// for one; the menu in front of them asks for a password. See
	// Screen.Secret.
	wantSecret
)

// typing says whether a keypress is a letter in a line rather than the press
// ANYKEY waits for.
func (w want) typing() bool { return w == wantLine || w == wantSecret }

// model is the screen: the canvas the adventure writes on, what is being
// typed, and how big the terminal is.
type model struct {
	screen *Screen

	// start launches the adventure, and is called once — when the terminal is
	// first known to be big enough. Starting it before that would mean a game
	// running behind a warning nobody can see past.
	start   func()
	started bool

	width, height int

	// showing is the cover being up, before the adventure has been started.
	showing bool

	// sharp is whether the terminal has an image protocol rather than
	// half-blocks. See tea.ImageSupportMsg.
	sharp bool

	typed string
	want  want
}

// Init asks the terminal two things, before anything needs either.
//
// How it draws pictures, because Bubble Tea would ask for itself only when a
// view first has one — which for an adventure is a drawing of a room, and by
// then a text may already have printed one of the little pictures its
// sentences carry. And what colour it writes in, which is what those drawings
// are drawn in where the adventure has not chosen. See model.glyphs.
func (m *model) Init() tea.Cmd {
	return tea.Batch(tea.RequestImageSupport, tea.RequestForegroundColor)
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height

		// The adventure starts the moment there is room for it, and never
		// before. The screen is settled at that same moment and never again —
		// see Screen.settle — so a resize afterwards decides whether the
		// warning is up and nothing else, which is what the warning says: make
		// the window bigger and the game comes back as it was.
		if !m.started && m.fits() {
			m.started = true

			m.screen.settle(msg.Width-frameWide, msg.Height-frameTall)

			// The cover first, where there is one, and the adventure when it
			// has been up long enough. See Screen.CoverFor.
			if m.screen.cover != nil {
				m.showing = true

				return m, tea.Tick(CoverFor, func(time.Time) tea.Msg { return shownMsg{} })
			}

			m.start()
		}

		return m, nil

	case shownMsg:
		m.showing = false
		m.start()

		return m, nil

	case drawnMsg:
		return m, nil

	case wantMsg:
		m.want = msg.what

		return m, nil

	case endedMsg:
		// Out, and not a key waited for first. An adventure that has finished
		// has finished: END asks "another game?" itself and goes back to the
		// beginning if the answer is yes, so reaching here means the player
		// said no — and what a machine does then is give you back the system
		// prompt. See do_END and _internal_exit.
		return m, tea.Quit

	case tea.ImageSupportMsg:
		// Whether the terminal draws a picture or paints half-blocks in its
		// place. A drawing of a room survives that; one of a key, which is a
		// single cell, comes out as two coloured dots. See images.
		m.sharp = msg.Protocol != tea.ImageProtocolHalfBlocks
		m.screen.drawsWith(msg.Protocol)

		return m, nil

	case tea.ForegroundColorMsg:
		m.screen.Writes(msg.Color)

		return m, nil

	case tea.KeyPressMsg:
		return m.key(msg)
	}

	return m, nil
}

// key is what a keypress means, which depends on what the adventure asked for.
func (m *model) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m.interrupt()
	}

	// Nothing else reaches the adventure while the warning is up. A window too
	// small to draw in is too small to play in, and a line typed blind would
	// be a turn taken that the player never saw. Nor while the cover is up:
	// there is no adventure yet to take it.
	if !m.fits() || m.showing {
		return m, nil
	}

	switch m.want {
	case wantKey:
		m.want = wantNothing

		return m, send(m.screen.keys, keyOf(msg))

	case wantLine, wantSecret:
		secret := m.want == wantSecret

		switch msg.String() {
		case "enter":
			// The machine echoes nothing — the interpreter of the period drew
			// each character as it was typed — so the line goes on the canvas
			// where the prompt left the cursor. A secret does not, because
			// what was drawn while it was typed was stars and a line that
			// appeared in full at the end would undo them. See enter.
			return m, m.enter(m.typed, secret)

		case "backspace":
			if m.typed != "" {
				m.typed = m.typed[:len(m.typed)-1]
			}

			return m, nil
		}

		if r := msg.Key().Text; r != "" {
			m.typed += r
		}
	case wantNothing:
	}

	return m, nil
}

// interrupt is what Ctrl+C does, which is not one thing.
//
// It used to be tea.Quit always, and that is the right answer only where
// nothing is waiting: it closes the session, and on a server a player who
// meant "leave this game" would lose their connection with it.
//
// So it is whatever the thing waiting would understand:
//
//   - A list is waiting for a key, so it gets escape, which it already reads
//     as the screen before this one. On the first screen of a menu that is
//     leaving, which is where Ctrl+C still ends a session.
//   - An adventure is waiting for an order, so it gets the order that ends a
//     game — see Screen.Interrupt, and note that the word is the caller's.
//     The game is then left the way it expects to be left: it asks whether
//     the player is sure and prints its own farewell.
//   - Where nothing is waiting, there is nobody to tell and quitting is all
//     that is left. It is a narrow window — between a turn being answered and
//     the next being asked for — and the way out of a game that has stopped
//     responding.
func (m *model) interrupt() (tea.Model, tea.Cmd) {
	// Before the adventure has started, or behind the warning, there is
	// nothing to interrupt and the warning promises this.
	if !m.started || m.showing || !m.fits() {
		return m, tea.Quit
	}

	switch {
	case m.want == wantKey:
		m.want = wantNothing

		return m, send(m.screen.keys, Key{Code: KeyEscape})

	case m.want.typing():
		line, said := m.screen.interrupting()
		if !said {
			// Nothing to say in the player's stead. An empty line is what a
			// menu reads as "never mind", and what an adventure answers with
			// its own "I did not understand".
			line = ""
		}

		return m, m.enter(line, m.want == wantSecret)

	default:
		return m, tea.Quit
	}
}

// enter sends a line as though the player had typed it and pressed return.
//
// Shared by the key that does that and by the interrupt that stands in for it,
// because the two have to leave the screen in the same state: the machine
// echoes nothing, so what was entered is put on the canvas here.
func (m *model) enter(line string, secret bool) tea.Cmd {
	m.typed = ""
	m.want = wantNothing

	m.screen.draw(func(c *canvas) {
		if secret {
			c.print("\n")

			return
		}

		c.print(line + "\n")
	})

	return send(m.screen.lines, line)
}

// send hands something to the adventure's goroutine from a command rather than
// from Update.
//
// Update must not block: it is the loop, and nothing is drawn while it is
// running. The channels are unbuffered and the goroutine on the other end is
// waiting, so in practice the send is instant — but "in practice" is how a
// program ends up frozen on the one machine where it is not, so the send
// happens somewhere it is allowed to wait.
func send[T any](to chan T, value T) tea.Cmd {
	return func() tea.Msg {
		to <- value

		return nil
	}
}

// fits says whether the terminal is big enough to draw this adventure in,
// which is the machine's own screen and the frame around it. See Screen.needs.
func (m *model) fits() bool {
	// Zero is not a small terminal, it is one that has not said yet: the first
	// WindowSizeMsg arrives after the program starts.
	if m.width == 0 || m.height == 0 {
		return false
	}

	width, height := m.screen.needs()

	return m.width >= width && m.height >= height
}

func (m *model) View() tea.View {
	view := tea.View{AltScreen: true}

	switch {
	case m.width == 0 || m.height == 0:
		// Nothing is known yet. Drawing a warning here would flash one on
		// every start before the real size arrives.
		return view

	case !m.fits():
		wide, tall := m.screen.needs()
		view.Content = tooSmall(m.width, m.height, wide, tall)

	case m.showing:
		view.Content, view.Images = m.held()

	default:
		view.Content, view.Images, view.Cursor = m.game()
	}

	return view
}

// tooSmall is the whole screen when there is not enough of it.
//
// It replaces everything rather than sitting over the game, which is the
// clearing the player sees: there is no honest way to show half a window the
// adventure sized for itself, so nothing of it is shown.
func tooSmall(width, height, wants, tall int) string {
	lines := []string{
		"This adventure needs a screen of",
		fmt.Sprintf("at least %d by %d.", wants, tall),
		"",
		fmt.Sprintf("This one is %d by %d.", width, height),
		"",
		"Make the window bigger to carry on,",
		"or press Ctrl+C to stop.",
	}

	return block(lines, width, height)
}

// block centres a few lines in the terminal, as well as it can.
//
// "As well as it can" is the whole of it: this is the one thing drawn on a
// screen too small for what it says, so a line longer than the width is cut
// rather than wrapped, and a screen too short to hold them all shows what fits
// from the top. Something unreadable is better than nothing at all, and the
// player is being asked to make the window bigger anyway.
func block(lines []string, width, height int) string {
	var out strings.Builder

	top := max((height-len(lines))/2, 0)

	for range top {
		out.WriteString("\n")
	}

	for i, line := range lines {
		if len(line) > width {
			line = line[:width]
		}

		if pad := (width - len(line)) / 2; pad > 0 {
			line = strings.Repeat(" ", pad) + line
		}

		out.WriteString(line)

		if i < len(lines)-1 {
			out.WriteString("\n")
		}
	}

	return out.String()
}

// game is the adventure's own screen: what it has drawn, where it is drawing
// next, and what the player has typed since.
//
// Nothing is laid out here. The canvas is the whole terminal and the adventure
// put its windows on it with WINAT and WINSIZE, which is the point of this
// console existing: the screen of La Aventura Original is the one its author
// wrote, down to the column.
func (m *model) game() (string, []tea.Image, *tea.Cursor) {
	m.screen.mu.Lock()
	defer m.screen.mu.Unlock()

	content, x, y := m.typedOver()

	var cursor *tea.Cursor
	if m.want.typing() {
		cursor = tea.NewCursor(x+frameLeft, y+frameTop)
	}

	return framed(content, m.screen.canvas.width, m.screen.canvas.paper()), m.images(), cursor
}

// held is the cover, on an empty screen.
//
// It is drawn through the same box as a picture, so a cover that is the whole
// of the machine's screen fills the whole of this one and one that is not sits
// where it would have sat. See Screen.pictureBox.
func (m *model) held() (string, []tea.Image) {
	m.screen.mu.Lock()
	defer m.screen.mu.Unlock()

	x, y, width, height := m.screen.pictureBox(m.screen.cover)

	return framed(m.screen.canvas.render(), m.screen.canvas.width, m.screen.canvas.paper()), []tea.Image{{
		Image:  m.screen.cover,
		Key:    "cover",
		X:      frameLeft + x,
		Y:      frameTop + y,
		Width:  width,
		Height: height,
		Fit:    tea.FitStretch,
	}}
}

// framed draws the single line around the adventure's screen.
//
// Nothing of the adventure's own colour reaches it: every line the canvas
// renders ends in a reset, so the bars are drawn in whatever the terminal's
// own foreground is. That is the right way round — the frame is this console
// saying where the machine's screen ends, and not something the adventure
// drew.
func framed(content string, width int, paper byte) string {
	bar := strings.Repeat("─", width+frameWide-2)

	// On the screen's own paper rather than on the terminal's. The frame is
	// around a machine's screen and a strip of the terminal's background
	// between the two reads as a gap that is not there — see canvas.paper.
	// The line itself is left in whatever the terminal writes in, because it
	// is this console's and not the adventure's.
	on, off := background(paper), "\x1b[0m"

	var out strings.Builder

	out.WriteString(on + "┌" + bar + "┐" + off + "\n")

	// The column of air each side is the frame's and takes its colour; the
	// line between them ends in a reset of its own, which is why the paper is
	// put back before the bar on the right.
	for _, line := range strings.Split(content, "\n") {
		out.WriteString(on + "│ " + line + on + " │" + off + "\n")
	}

	out.WriteString(on + "└" + bar + "┘" + off)

	return out.String()
}

// typedOver draws the screen with the player's line on it, and says where the
// cursor ends up.
//
// What has been typed goes on a copy of the canvas and not on the canvas
// itself, because backspace has to be able to take it off again: the canvas
// keeps what the adventure said, and the line is the player's until enter
// makes it the adventure's.
//
// The copy is rendered rather than the string edited, because a string with
// colour in it is not a grid: putting a character at column 40 of one means
// counting escape sequences. Two renders a keypress is nothing beside the
// terminal write that follows.
func (m *model) typedOver() (content string, x, y int) {
	c := m.screen.canvas

	if m.typed == "" {
		x, y = c.cursor()

		return c.render(), x, y
	}

	shadow := *c
	shadow.cells = append([]cell(nil), c.cells...)
	shadow.print(m.shown())

	x, y = shadow.cursor()

	return shadow.render(), x, y
}

// shown is what the typing looks like on the screen, which for a password is
// not what it is.
//
// A star a character rather than a fixed-width blob, because the cursor is
// drawn after it: a player backspacing has to see something move. Asterisks
// and not bullets because this is a screen of 1989 drawn in a character set
// that has one.
func (m *model) shown() string {
	if m.want != wantSecret {
		return m.typed
	}

	return strings.Repeat("*", len([]rune(m.typed)))
}

// images is the drawing that is up, in the box it would have had on the
// machine.
//
// The box is where the drawing was on the machine's own screen, in that
// screen's columns: a 320-pixel Amstrad drawing is the whole forty columns of
// one and a 320-pixel PC drawing the whole fifty-three of the other, which is
// why the adventure's own "WINAT 14 0" puts its text window clear of it. See
// Screen.cells.
//
// FitStretch and not the default. The box is already the picture's own shape
// measured in cells, so filling it exactly is what puts a square pixel back
// where it was; keeping the picture's pixel aspect ratio inside it would
// letterbox a drawing that is not letterboxed, because a terminal cell is
// about twice as tall as it is wide.
//
// # When it is not shown
//
// When something has been written where it would go. A terminal draws an image
// over its cells and nothing can be put on top of one, where a machine of 1989
// draws text and pictures into the same pixels and the last one written wins.
//
// Half of that is kept: a drawing clears the cells it covers when it is drawn,
// which is Screen.Picture, so it does cover what was there. What cannot be
// kept is the other half — text printed into those cells afterwards takes them
// back, and takes the drawing with it, because the alternative is text nobody
// can read.
//
// It costs the opening screen of La Aventura Original its frame: picture 44 is
// a border with the credits printed inside it, and the first credit printed
// takes the border away. That is the trade and it is the right way round.
//
// Key is the number and not the image, so that a redraw after a keypress does
// not send the whole picture to the terminal again — which over the kitty
// protocol is the difference between a console and a slideshow.
func (m *model) images() []tea.Image {
	art := m.screen.art
	if art == nil {
		return m.glyphs()
	}

	x, y, width, height := m.screen.pictureBox(art)

	if !m.screen.canvas.clear(x, y, width, height) {
		return m.glyphs()
	}

	return append([]tea.Image{{
		Image:  art,
		Key:    fmt.Sprintf("picture-%d", m.screen.artNumber),
		X:      frameLeft + x,
		Y:      frameTop + y,
		Width:  width,
		Height: height,
		Fit:    tea.FitStretch,
	}}, m.glyphs()...)
}

// glyphs are the little drawings the texts put in the middle of a sentence,
// one image to the cell they are in.
//
// One apiece and not one a run, because that is what they are: each is a
// character of the font and takes a character's cell, so a key written across
// two of them is two of these side by side. Key is the slot and the colours,
// so the same drawing printed twice is sent to the terminal once.
//
// Nothing where the terminal has no image protocol. One cell of half-blocks is
// two coloured dots, and two dots in the middle of a sentence read as damage;
// the box the canvas left is a better answer, and it is in the right place.
func (m *model) glyphs() []tea.Image {
	if !m.sharp || m.screen.font == nil {
		return nil
	}

	c := m.screen.canvas

	var out []tea.Image

	for y := range c.height {
		for x := range c.width {
			at := c.cells[y*c.width+x]

			slot, is := glyphAt(at)
			if !is {
				continue
			}

			drawn := m.screen.font.at(slot, at.ink)
			if drawn == nil {
				continue
			}

			out = append(out, tea.Image{
				Image:  drawn,
				Key:    fmt.Sprintf("glyph-%d-%d", slot, at.ink),
				X:      frameLeft + x,
				Y:      frameTop + y,
				Width:  1,
				Height: 1,
				Fit:    tea.FitStretch,
			})
		}
	}

	return out
}

// pictureBox is which cells of the screen a drawing covers.
//
// Across the top, and centred across: every drawing in the nineteen example
// trees is the full width of its machine's screen except the Amstrad PCW's,
// which is 512 pixels of a 720-pixel screen, and a drawing narrower than the
// screen left against the edge reads as a drawing that has slipped. Nothing in
// a PCW picture says where it goes — the four bytes in front of it are its
// width and its height — so the middle is this console's answer rather than
// one read off anything.
func (s *Screen) pictureBox(art image.Image) (x, y, width, height int) {
	size := art.Bounds().Size()

	width = s.cells(size.X)

	// Rounded up, because a drawing that ends part way down a row still owns
	// that row: 111 pixels is fourteen character rows of which the last is
	// mostly empty, not thirteen with seven pixels nowhere.
	height = max((size.Y+cellHeight-1)/cellHeight, 1)

	return max((s.canvas.width-width)/2, 0), 0, width, height
}
