package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
)

// The pieces every screen in here is made of: a heading, a numbered list, a
// question, and an answer that is one of the numbers.
//
// The colours are DAAD's own numbering, which is the Spectrum's: 0 black, 7
// white. The menu writes white on black because that is what a terminal is
// and because the adventures choose their own the moment one starts.

const (
	inkWhite  = 7
	paperBlue = 1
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

// ask prints a numbered list and reads a choice out of it.
//
// The result is an index into the list, or one of the two below. A line that
// is not a number, or a number that is not on the list, is said and asked
// again rather than taken for something: a menu that does the wrong thing
// because somebody typed a letter is worse than one that asks twice.
func (m *menu) ask(question string, choices []choice, extras ...string) int {
	for {
		for i, c := range choices {
			row := fmt.Sprintf("%2d. %s", i+1, c.label)

			if c.note != "" {
				row += "  (" + c.note + ")"
			}

			m.line("%s", row)
		}

		for i, extra := range extras {
			m.line("%2s. %s", extraKeys[i], extra)
		}

		m.blank()
		m.to.Print("  " + question + ": ")

		line, more := m.to.Input()
		if !more {
			return chosenGone
		}

		line = strings.TrimSpace(line)

		// The extras first, because they are letters and a number could never
		// be one of them.
		for i, key := range extraKeys[:min(len(extras), len(extraKeys))] {
			if strings.EqualFold(line, key) {
				return chosenExtra - i
			}
		}

		if n, err := strconv.Atoi(line); err == nil && n >= 1 && n <= len(choices) {
			if choices[n-1].cannot {
				m.blank()
				m.line("%s", choices[n-1].note)
				m.blank()

				continue
			}

			return n - 1
		}

		m.blank()
		m.line("%s", m.t.notAnOption)
		m.blank()
	}
}

// extraKeys are the letters the choices that are not in the list are picked
// by. Letters rather than numbers so that "back" never moves when the list
// above it changes length, which is what makes a menu learnable.
var extraKeys = []string{"b", "q"}

// What ask gives back besides an index.
const (
	// chosenGone is the player having left mid-question.
	chosenGone = -1
	// chosenExtra is the first extra, chosenExtra-1 the second, and so on
	// downwards. Negative so that nothing can be mistaken for an index.
	chosenExtra = -2
)

// extra says which of the extras was picked, counting from nought.
func extra(chosen int) (int, bool) {
	if chosen > chosenExtra {
		return 0, false
	}

	return chosenExtra - chosen, true
}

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
