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

// ChooseAdventure walks the player down the tree and gives back what they
// landed on, or nothing if they left.
//
// Each screen can go back to the one above, which is what makes it bearable: a
// player who picks the wrong machine should not have to leave and reconnect.
func ChooseAdventure(to Terminal, cat *catalogue.Catalogue, player *Player) (*Chosen, bool) {
	m := newMenu(to, player.Language)

	works := cat.Works(player.Language)
	if len(works) == 0 {
		m.heading(m.t.welcome)
		m.problem(m.t.nothingHere)

		return nil, false
	}

	for {
		work, ok := chooseWork(m, works, player)
		if !ok {
			return nil, false
		}

		for {
			ports := cat.Ports(player.Language, work.Work)

			port, back, ok := choosePort(m, ports, work, to)
			if !ok {
				return nil, false
			}

			if back {
				break
			}

			parts := cat.Parts(player.Language, work.Work, port)

			entry, back, ok := choosePart(m, parts, work, port)
			if !ok {
				return nil, false
			}

			if back {
				continue
			}

			return &Chosen{Entry: entry}, true
		}
	}
}

// chooseWork is the first question: which adventure.
func chooseWork(m *menu, works []catalogue.Work, player *Player) (catalogue.Work, bool) {
	// One adventure is not a question, and a server with one is the ordinary
	// case: the example trees hold La Aventura Original and nothing else.
	if len(works) == 1 {
		return works[0], true
	}

	m.heading(m.t.welcome)
	m.line("%s", player.Name)
	m.blank()

	choices := make([]choice, 0, len(works))

	for _, w := range works {
		c := choice{label: w.Title}
		if w.Parts > 1 {
			c.note = fmt.Sprintf("%d %s", w.Parts, m.t.parts)
		}

		choices = append(choices, c)
	}

	chosen := m.ask(m.t.chooseWork, choices, m.t.quit)
	if chosen < 0 {
		return catalogue.Work{}, false
	}

	return works[chosen], true
}

// choosePort is the second: which machine's edition.
//
// The ones that will not fit in the player's window are shown and refused,
// with what they need and what the window is. Hiding them would be worse: a
// player who knows the Spectrum edition exists and cannot see it has no way of
// finding out why.
func choosePort(m *menu, ports []catalogue.Port, work catalogue.Work, to Terminal) (
	port catalogue.Port, back, ok bool,
) {
	width, height := to.Size()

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
		return ports[0], false, true
	}

	m.heading(work.Title)

	// Where none of them fits, say so before the list rather than letting the
	// player find out by picking one.
	//
	// It is not a rare case. Eighty by twenty-five is the commonest window
	// there is and the smallest screen here wants twenty-six rows, so a player
	// who has not resized anything meets this first: every edition refused,
	// one at a time, with no hint that the answer is to drag the window
	// bigger. The adventures are still listed, because a player should be able
	// to see what is here before they go and make room for it.
	if noneFit(choices) {
		m.line("%s", m.t.noneFit)
		m.blank()
	}

	chosen := m.ask(m.t.choosePort, choices, m.t.back, m.t.quit)

	switch which, isExtra := extra(chosen); {
	case chosen == chosenGone:
		return catalogue.Port{}, false, false
	case isExtra && which == 0:
		return catalogue.Port{}, true, true
	case isExtra:
		return catalogue.Port{}, false, false
	}

	return ports[chosen], false, true
}

// choosePart is the third: which part of the story.
func choosePart(m *menu, parts []*catalogue.Entry, work catalogue.Work, port catalogue.Port) (
	entry *catalogue.Entry, back, ok bool,
) {
	if len(parts) == 1 {
		return parts[0], false, true
	}

	m.heading(work.Title)
	m.line("%s", port.String())
	m.blank()

	choices := make([]choice, 0, len(parts))

	for _, e := range parts {
		label := fmt.Sprintf("%s %d", m.t.part, e.Part)
		if e.Title != "" && e.Title != work.Title {
			label = fmt.Sprintf("%s %d — %s", m.t.part, e.Part, e.Title)
		}

		choices = append(choices, choice{label: label})
	}

	chosen := m.ask(m.t.choosePart, choices, m.t.back, m.t.quit)

	switch which, isExtra := extra(chosen); {
	case chosen == chosenGone:
		return nil, false, false
	case isExtra && which == 0:
		return nil, true, true
	case isExtra:
		return nil, false, false
	}

	return parts[chosen], false, true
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

	// Two columns either side and one row top and bottom, which is
	// screen.frameWide and screen.frameTall. Not imported because they are
	// that package's own and small; if they change, this line is the other
	// place to change.
	return cols + 4, rows + 2, true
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
