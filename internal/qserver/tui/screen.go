package tui

import (
	"fmt"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/screen"
)

// The pieces every screen in here is made of: a heading, a numbered list, a
// question, and an answer that is one of the numbers.
//
// The colours are DAAD's own numbering, which is the Spectrum's: 0 black, 7
// white. The menu writes white on black because that is what a terminal is
// and because the adventures choose their own the moment one starts.

const (
	inkWhite = 7
	// inkGrey is what a row nobody can choose is written in. Seven is white
	// and five is cyan; this is DAAD's own numbering and the dim one in it is
	// the same white without its bright bit, which is what a Spectrum did.
	inkGrey   = 5
	paperDark = 0
)

// menu is a screen being drawn: who it is for, and what it says.
type menu struct {
	to Terminal
	t  text
}

func newMenu(to Terminal, l language.Language) *menu {
	return &menu{to: to, t: say(l)}
}

// heading takes the screen back, clears it, and puts a title on it.
//
// Taking it back is the first three calls and they are the ones that matter.
// What comes before a menu is an adventure, and an adventure leaves the screen
// arranged the way it wants it: a window of six lines at the foot, under a
// picture, in whatever colours it chose. CLS clears the window that is current
// and nothing else — DAAD's own behaviour, see canvas.cls — so a menu that
// only cleared would be drawn into that box with the room still above it.
//
// The size asked for is the terminal's whole, which is more than the canvas
// has where a machine's screen is smaller. That is not a mistake and not a
// special case: DAAD clips every window to the screen, which is the one thing
// an adventure relies on without ever saying so, and the clipping is the
// canvas's own. See Screen.Machine.
func (m *menu) heading(title string) {
	width, height := m.to.Size()

	m.to.Window(0)
	m.to.WinAt(0, 0)
	m.to.WinSize(max(height, 1), max(width, 1))

	m.to.Paper(paperDark)
	m.to.Ink(inkWhite)
	m.to.Border(paperDark)
	m.to.Cls()

	m.to.Print("\n  " + title + "\n")
	m.to.Print("  " + strings.Repeat("-", runeLen(title)) + "\n\n")
}

// line prints one indented line.
func (m *menu) line(format string, args ...any) {
	if len(args) == 0 {
		m.to.Print("  " + format + "\n")

		return
	}

	m.to.Print("  " + fmt.Sprintf(format, args...) + "\n")
}

// blank is a line of nothing, for the space between a list and the question
// under it.
func (m *menu) blank() { m.to.Print("\n") }

// choice is one row of a numbered list: what it says, and anything after it
// that is not a choice — "2 parts", "will not fit".
type choice struct {
	label string
	note  string
	// cannot marks a row that is shown and not takeable, which is what a
	// machine too big for the player's window is. Shown rather than hidden,
	// because a player who cannot see the Spectrum edition will ask where it
	// is.
	cannot bool
}

// ask draws a list with one row highlighted and moves the highlight until
// something is chosen.
//
// # Why the whole screen is redrawn for a keypress
//
// Because it is a screen of a few hundred cells and it is simpler than
// anything else. The alternative is remembering where each row landed and
// repainting two of them, which is a cursor address and an off-by-one for
// every list that ever grows a line above it. A frame goes out either way.
//
// # What drives it
//
// The arrows and enter, which is what was asked for; j and k, because
// somebody will; the digits, because a player who knows the list is quicker
// typing 3 than pressing down twice; home and end for a list of nineteen
// machines. And escape, which goes back to the screen before this one — the
// row for that is not in the list, because a way out that moves when the list
// changes length is one nobody learns.
func (m *menu) ask(title string, lines []string, choices []choice) int {
	if len(choices) == 0 {
		return chosenBack
	}

	at := firstTakeable(choices)

	for {
		m.draw(title, lines, choices, at)

		key, more := m.to.Key()
		if !more {
			return chosenGone
		}

		switch key.Code {
		case screen.KeyUp:
			at = step(choices, at, -1)

		case screen.KeyDown:
			at = step(choices, at, +1)

		case screen.KeyHome:
			at = firstTakeable(choices)

		case screen.KeyEnd:
			at = lastTakeable(choices)

		case screen.KeyEnter:
			if !choices[at].cannot {
				return at
			}

		case screen.KeyEscape:
			return chosenBack

		case screen.KeyRune:
			switch key.Rune {
			case 'k', 'K':
				at = step(choices, at, -1)
			case 'j', 'J':
				at = step(choices, at, +1)
			case ' ':
				if !choices[at].cannot {
					return at
				}
			default:
				// A digit is the row it names, chosen outright: somebody who
				// can see the list is faster than the arrows.
				if n := int(key.Rune - '1'); n >= 0 && n < len(choices) && !choices[n].cannot {
					return n
				}
			}

		case screen.KeyOther:
			// A function key or a modifier on its own. Ignored rather than
			// treated as a choice.
		}
	}
}

// draw puts the whole screen up: the heading, whatever goes above the list,
// the list with its highlight, and the line that says how to drive it.
func (m *menu) draw(title string, lines []string, choices []choice, at int) {
	m.heading(title)

	for _, line := range lines {
		m.line("%s", line)
	}

	if len(lines) > 0 {
		m.blank()
	}

	width := rowWidth(choices)

	for i, c := range choices {
		m.row(c, i == at, width)
	}

	m.blank()
	m.line("%s", m.t.driving)
}

// row is one line of the list, highlighted or not.
//
// The highlight is the screen's colours the other way round, which is what a
// machine of 1989 would have done and what reads at a glance on a terminal
// whose palette we do not know. A marker as well, because a player on a
// terminal that lost the colours somewhere still has to be able to see which
// row is theirs.
//
// It begins at the marker and not at the margin, and every row is padded to the
// same width: a block that starts a column early, or that ends where its own
// text happens to end, is a ragged edge down the middle of the screen.
func (m *menu) row(c choice, on bool, width int) {
	marker := "  "
	if on {
		marker = "> "
	}

	said := marker + rowText(c)
	said += strings.Repeat(" ", max(0, width-runeLen(said)))

	// The margin, outside the highlight.
	m.to.Print("  ")

	// A row that cannot be taken is dimmer than the rest, and still shown: a
	// player who knows an edition exists and cannot see it has no way of
	// finding out why.
	switch {
	case on && c.cannot:
		m.to.Paper(inkGrey)
		m.to.Ink(paperDark)
	case on:
		m.to.Paper(inkWhite)
		m.to.Ink(paperDark)
	case c.cannot:
		m.to.Ink(inkGrey)
	}

	m.to.Print(said)

	// Put back before the newline, so that the colours do not run on to the
	// line under it.
	m.to.Paper(paperDark)
	m.to.Ink(inkWhite)
	m.to.Print("\n")
}

// rowText is what a row says: its label and whatever is not a choice after it.
func rowText(c choice) string {
	if c.note == "" {
		return c.label
	}

	return c.label + "  (" + c.note + ")"
}

// rowWidth is how wide every row of a list is drawn: the longest of them and a
// space, so that the highlight is a block and not a staircase.
func rowWidth(choices []choice) int {
	widest := 0
	for _, c := range choices {
		widest = max(widest, runeLen(rowText(c)))
	}

	// Two for the marker, one for the space after the longest row.
	return 2 + widest + 1
}

// step moves the highlight, skipping the rows that cannot be taken and
// stopping at the ends rather than wrapping.
//
// Stopping, because wrapping in a list of six machines means a player holding
// down an arrow never knows where they are. Skipping, because a highlight that
// lands on something it cannot choose is a highlight that looks broken.
func step(choices []choice, at, by int) int {
	for next := at + by; next >= 0 && next < len(choices); next += by {
		if !choices[next].cannot {
			return next
		}
	}

	return at
}

func firstTakeable(choices []choice) int {
	for i, c := range choices {
		if !c.cannot {
			return i
		}
	}

	// Every row refused. The highlight sits on the first anyway, so that the
	// screen does not look like it lost it; enter does nothing there.
	return 0
}

func lastTakeable(choices []choice) int {
	for i := len(choices) - 1; i >= 0; i-- {
		if !choices[i].cannot {
			return i
		}
	}

	return 0
}

// What ask gives back besides an index.
const (
	// chosenGone is the player having left mid-question.
	chosenGone = -1
	// chosenBack is escape: the screen before this one.
	chosenBack = -2
)

// askLine prints a prompt and reads a line, trimmed.
func (m *menu) askLine(prompt string) (string, bool) {
	m.to.Print("  " + prompt + ": ")

	line, more := m.to.Input()

	return strings.TrimSpace(line), more
}

// askSecret is the same for something that must not be drawn.
func (m *menu) askSecret(prompt string) (string, bool) {
	m.to.Print("  " + prompt + ": ")

	// Not trimmed. A space is a character of a password like any other, and
	// taking one off would mean a password that cannot be typed back.
	return m.to.Secret()
}

// problem says something went wrong and waits for it to be read.
func (m *menu) problem(what string) {
	m.blank()
	m.line("%s", what)
	m.blank()
	m.line("%s", m.t.anyKey)
	m.to.AnyKey()
}

// runeLen is how wide a string is on a screen of fixed-width characters, which
// for "La Aventura Original" is not how many bytes it is.
func runeLen(s string) int { return len([]rune(s)) }
