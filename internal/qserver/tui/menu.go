package tui

import (
	"fmt"

	"github.com/jorgefuertes/QDAAD/internal/catalogue"
	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
)

// Choosing something to play: a work, a machine, and a part of it.
//
// Three questions and not one list of everything, because the catalogue is a
// tree and so is the choice: La Aventura Original on six machines in two parts
// is one adventure, not twelve rows.

// Chosen is what a player picked.
type Chosen struct {
	Entry *catalogue.Entry
}

// The three questions, in order, as the levels of a walk.
const (
	levelWork = iota
	levelPort
	levelPart
	levels
)

// ChooseAdventure walks the player down the tree and gives back what they
// landed on, or nothing if they left.
//
// Each screen goes back to the one above with escape, which is what makes it
// bearable: a player who picks the wrong machine should not have to leave and
// reconnect. On the first screen there is nothing above, so escape is leaving —
// that is the only way out of the menu and the reason no list has a row for it.
//
// Written as a walk over levels rather than as nested loops because a question
// that was never put is not a screen to go back to. One work, or one machine
// that fits, is not a question and is not asked; nested loops would step back
// into it, find nothing to draw, and come straight down again — which from the
// player's seat is a key that does nothing.
func ChooseAdventure(to Terminal, cat *catalogue.Catalogue, player *Player) (*Chosen, bool) {
	m := newMenu(to, player.Language)

	works := cat.Works(player.Language)
	if len(works) == 0 {
		m.heading(m.t.welcome)
		m.problem(m.t.nothingHere)

		return nil, false
	}

	var (
		// asked is which levels actually put a list up, which is where escape
		// can land.
		asked [levels]bool
		work  catalogue.Work
		port  catalogue.Port
	)

	// up is the last screen before this one that asked something. Where there
	// is none, escape has nothing behind it and means leaving.
	up := func(from int) (int, bool) {
		for level := from - 1; level >= levelWork; level-- {
			if asked[level] {
				return level, true
			}
		}

		return levelWork, false
	}

	for level := levelWork; ; {
		var asks, back, ok bool

		switch level {
		case levelWork:
			work, asks, ok = chooseWork(m, works, player)

		case levelPort:
			port, asks, back, ok = choosePort(m, cat.Ports(player.Language, work.Work), work, to)

		case levelPart:
			var entry *catalogue.Entry

			entry, asks, back, ok = choosePart(m, cat.Parts(player.Language, work.Work, port), work, port)
			if ok && !back {
				return &Chosen{Entry: entry}, true
			}
		}

		if !ok {
			return nil, false
		}

		asked[level] = asks

		if !back {
			level++

			continue
		}

		above, there := up(level)
		if !there {
			return nil, false
		}

		level = above
	}
}

// What each screen gives back: the choice, whether it was asked for at all,
// whether escape was pressed, and whether the player is still there.

// chooseWork is the first question: which adventure.
func chooseWork(m *menu, works []catalogue.Work, player *Player) (
	work catalogue.Work, asked, ok bool,
) {
	// One adventure is not a question, and a server with one is the ordinary
	// case: the example trees hold La Aventura Original and nothing else.
	if len(works) == 1 {
		return works[0], false, true
	}

	choices := make([]choice, 0, len(works))

	for _, w := range works {
		c := choice{label: w.Title}
		if w.Parts > 1 {
			c.note = fmt.Sprintf("%d %s", w.Parts, m.t.parts)
		}

		choices = append(choices, c)
	}

	// The first screen of the menu, so escape here is leaving: there is
	// nothing behind it to go back to.
	chosen := m.ask(m.t.chooseWork, []string{player.Name}, choices)
	if chosen < 0 {
		return catalogue.Work{}, true, false
	}

	return works[chosen], true, true
}

// choosePort is the second: which machine's edition.
//
// The ones that will not fit in the player's window are shown and refused,
// with what they need and what the window is. Hiding them would be worse: a
// player who knows the Spectrum edition exists and cannot see it has no way of
// finding out why.
func choosePort(m *menu, ports []catalogue.Port, work catalogue.Work, to Terminal) (
	port catalogue.Port, asked, back, ok bool,
) {
	width, height := window(to)

	choices := make([]choice, 0, len(ports))

	for _, p := range ports {
		c := choice{label: p.String()}

		if wants, tall, known := needs(p.Machine); known {
			if width > 0 && height > 0 && (width < wants || height < tall) {
				c.cannot = true
				c.note = fmt.Sprintf("%s — %s %d×%d, %s %d×%d",
					m.t.tooSmall, m.t.needs, wants, tall, m.t.yourWindow, width, height)
			}
		}

		choices = append(choices, c)
	}

	// One machine and it fits: nothing to ask.
	if len(choices) == 1 && !choices[0].cannot {
		return ports[0], false, false, true
	}

	// Where none of them fits, say so above the list rather than letting the
	// player find out by picking one.
	//
	// It is not a rare case. Eighty by twenty-five is the commonest window
	// there is and the smallest screen here wants twenty-six rows, so a player
	// who has not resized anything meets this first: every edition refused,
	// with no hint that the answer is to drag the window bigger. The
	// adventures are still listed, because a player should be able to see what
	// is here before they go and make room for it.
	var lines []string
	if noneFit(choices) {
		lines = append(lines, m.t.noneFit)
	}

	switch chosen := m.ask(work.Title+" — "+m.t.choosePort, lines, choices); chosen {
	case chosenGone:
		return catalogue.Port{}, true, false, false
	case chosenBack:
		return catalogue.Port{}, true, true, true
	default:
		return ports[chosen], true, false, true
	}
}

// choosePart is the third: which part of the story.
func choosePart(m *menu, parts []*catalogue.Entry, work catalogue.Work, port catalogue.Port) (
	entry *catalogue.Entry, asked, back, ok bool,
) {
	if len(parts) == 1 {
		return parts[0], false, false, true
	}

	choices := make([]choice, 0, len(parts))

	for _, e := range parts {
		label := fmt.Sprintf("%s %d", m.t.part, e.Part)
		if e.Title != "" && e.Title != work.Title {
			label = fmt.Sprintf("%s %d — %s", m.t.part, e.Part, e.Title)
		}

		choices = append(choices, choice{label: label})
	}

	switch chosen := m.ask(work.Title+" — "+port.String(), nil, choices); chosen {
	case chosenGone:
		return nil, true, false, false
	case chosenBack:
		return nil, true, true, true
	default:
		return parts[chosen], true, false, true
	}
}

// noneFit says whether every edition on offer is too big for the window.
func noneFit(choices []choice) bool {
	for _, c := range choices {
		if !c.cannot {
			return false
		}
	}

	return len(choices) > 0
}

// The frame drawn round a machine's screen: two columns either side and a row
// above and below. screen.frameWide and screen.frameTall, not imported because
// they are that package's own and small; if they change, this is the other
// place to change.
const (
	frameWide = 4
	frameTall = 2
)

// window is how big the player's terminal is.
//
// Not what Size gives back, which is the canvas — the terminal with the frame
// already taken off, see screen.settle. The frame goes back on here so that
// both halves of "needs 46×26, your window is 80×25" are the terminal's own
// numbers: that is the one a player can compare with what their emulator says,
// and the one they can act on.
//
// Getting this wrong is not cosmetic. Comparing a canvas against a size that
// has the frame in it counts the frame twice, and refuses an edition that fits
// by exactly the four columns and two rows the frame takes.
func window(to Terminal) (width, height int) {
	width, height = to.Size()

	return width + frameWide, height + frameTall
}

// needs is how big a terminal a machine's screen wants, frame and all.
//
// The same sum screen.needs does, from the same table, because this has to
// answer the question before the screen is resized rather than after: a player
// told "will not fit" in a menu can pick something else, and one shown the
// warning instead is looking at a game they cannot get out of.
func needs(machine arch.Machine) (width, height int, known bool) {
	rows, cols, known := machine.TextSize()
	if !known {
		return 0, 0, false
	}

	return cols + frameWide, rows + frameTall, true
}

// Loading is what is said while an adventure is opened, which on a half-megabyte
// release over a slow link is long enough to need saying.
func Loading(to Terminal, player *Player, entry *catalogue.Entry) {
	m := newMenu(to, player.Language)
	m.heading(entry.Title)
	m.line("%s…", m.t.loading)
}

// TakenOver says that somebody else is playing this game now.
//
// Its own screen, and said rather than left to be guessed at: a game that
// stopped at a prompt for no visible reason is a game that looks broken. What
// happened is almost always this player themselves, in another window or
// through a connection that had not noticed it was dead.
//
// The position is safe and says so, because that is the first thing anybody
// would want to know.
func TakenOver(to Terminal, player *Player) {
	m := newMenu(to, player.Language)
	m.heading(m.t.welcome)
	m.line("%s", m.t.takenOver)
	m.blank()
	m.line("%s", m.t.stillSaved)
	m.blank()
	m.line("%s", m.t.anyKey)
	to.AnyKey()
}

// Goodbye is the last thing a player sees.
//
// On a clean screen, because what is behind it is somebody's game and a
// farewell printed into the middle of a room description reads as part of the
// adventure.
func Goodbye(to Terminal, player *Player) {
	l := language.LanguageSpanish
	if player != nil {
		l = player.Language
	}

	m := newMenu(to, l)
	m.heading(m.t.welcome)

	if player != nil {
		m.line("%s, %s.", m.t.bye, player.Name)

		return
	}

	m.line("%s", m.t.bye)
}
