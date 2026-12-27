// Package tui is what a player meets before an adventure starts.
//
// Choosing a language, signing in, picking a work, a machine and a part. All
// of it drawn on the same screen the adventure is drawn on, by printing and
// asking, which is why there is no second Bubble Tea model in here: see
// internal/qserver's package comment for the reason there cannot be one.
//
// # Why it looks like an adventure
//
// Because it is one, as far as the screen is concerned. A player connects and
// is inside a framed DAAD screen from that moment to the moment they leave,
// and the menu is text printed on it and lines read back. That is both what
// makes it cheap — nothing here knows what Bubble Tea is — and what makes it
// testable: Terminal is nine methods and a fake has all nine.
//
// The cost is that it cannot have arrows and highlighting. The day it should,
// the thing to write is a model that wraps screen's own and a menu that draws
// into it, and everything else in this server stays as it is.
package tui

import (
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/screen"
)

// Terminal is everything the menu asks of the screen it is drawn on.
//
// Declared here, on the side that uses it, which is the arrangement vm.Console
// is: *screen.Screen satisfies it without knowing this package exists, and a
// double satisfies it with a transcript and a script of answers. That is what
// lets every screen below be tested without a terminal and without SSH.
type Terminal interface {
	// Print, Input and AnyKey are vm.Console's own three.
	Print(text string)
	Input() (string, bool)
	AnyKey()
	// Secret is a line that is not drawn as it is typed. See screen.Secret.
	Secret() (string, bool)
	// Key is a single keypress and which one it was, for the lists that are
	// driven with the arrows. See screen.Key.
	Key() (screen.Key, bool)

	// And the few parts of vm.Display a menu has any use for.
	//
	// The window ones are not decoration. DAAD's CLS clears the window that is
	// current and not the screen, and the window that is current when a menu
	// is drawn is whichever one the adventure left behind — which for La
	// Aventura Original is a box of six lines under a picture. A menu that
	// only cleared that would be drawn over the room the player just left.
	Window(n int)
	WinAt(line, col int)
	WinSize(lines, cols int)
	Cls()
	Ink(colour int)
	Paper(colour int)
	Border(colour int)
	// Size is the terminal's own, for saying which machines will not fit in
	// it. See screen.Size.
	Size() (width, height int)
}

// Player is who got through the sign-in, as the rest of the server needs them.
type Player struct {
	Name     string
	Language language.Language
}
