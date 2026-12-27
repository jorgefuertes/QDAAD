package screen

import tea "charm.land/bubbletea/v2"

// A keypress, for the things that are chosen with the arrows rather than typed
// in a line.
//
// # Why there is a type here at all
//
// Because the menu in front of the adventures is drawn on this screen and has
// to move a highlight, and nothing in an adventure ever needed that: DAAD
// reads lines, so the console reads lines, and the one key ANYKEY waits for
// was a key whose identity nobody wanted.
//
// It is this package's own and not Bubble Tea's, for the reason vm.Console is
// vm's own: what reads it — see internal/qserver/tui — is tested with a double
// and no terminal, and a type from a terminal library in that interface would
// drag the library in behind it.
//
// Only the keys a list needs. A screen that grows a text field one day can
// grow the keys for it then; guessing at them now would be inventing an API
// for a caller that does not exist.
type Key struct {
	// Code is which key, for the ones that are not characters.
	Code KeyCode
	// Rune is the character, where Code is KeyRune.
	Rune rune
}

// KeyCode is which key was pressed.
type KeyCode int

// The keys a list is driven with.
const (
	// KeyRune is a printable character, in Key.Rune.
	KeyRune KeyCode = iota
	KeyUp
	KeyDown
	KeyEnter
	// KeyEscape is the way back out of a question, which a list offers as
	// well as its own "back" row: somebody who presses escape means it.
	KeyEscape
	// KeyHome and KeyEnd jump to the ends of a list, because a list of
	// nineteen machines is one where they are worth having.
	KeyHome
	KeyEnd
	// KeyOther is a key this does not read: a function key, a modifier on its
	// own. A caller ignores them rather than treating them as a choice.
	KeyOther
)

// keyOf is a Bubble Tea keypress as one of the above.
//
// Enter, up and down have more than one spelling because terminals and habits
// differ: a player who learnt vi presses k and j, and a terminal in
// application mode sends something else for an arrow. All of them mean the
// same thing to a list, so all of them arrive as the same key.
func keyOf(msg tea.KeyPressMsg) Key {
	switch msg.Key().Code {
	case tea.KeyUp:
		return Key{Code: KeyUp}
	case tea.KeyDown:
		return Key{Code: KeyDown}
	case tea.KeyEnter:
		return Key{Code: KeyEnter}
	case tea.KeyEscape:
		return Key{Code: KeyEscape}
	case tea.KeyHome:
		return Key{Code: KeyHome}
	case tea.KeyEnd:
		return Key{Code: KeyEnd}
	}

	// A printable character, which includes the digits a list is also chosen
	// by and the letters its extra rows are marked with.
	if text := msg.Key().Text; text != "" {
		return Key{Code: KeyRune, Rune: []rune(text)[0]}
	}

	return Key{Code: KeyOther}
}
