package tui

import (
	"strings"
	"testing"
)

// fake is a Terminal that keeps what was printed and answers from a script.
//
// The same arrangement qtest.Runner is for the interpreter: the menu talks to
// nine methods and this has all nine, so every screen in this package is
// tested with no terminal, no Bubble Tea and no SSH. That is the whole reason
// Terminal is declared here rather than taken from screen.
type fake struct {
	// said is everything printed, in order.
	said strings.Builder
	// answers are what Input and Secret give back, in order. When they run
	// out, both say there is nobody left to ask — which is what a player
	// disconnecting looks like, and is a case every screen has to handle.
	answers []string
	at      int
	// keys counts the presses AnyKey waited for.
	keys int
	// width and height are what Size says.
	width, height int
	// cleared counts the screens that were cleared, for the tests that care
	// that one question did not get printed under another.
	cleared int
	// window, winAt and winSize are the last arrangement asked for, so that a
	// test can say the menu took the whole screen back before clearing it.
	window  int
	winAt   [2]int
	winSize [2]int
}

func newFake(answers ...string) *fake {
	return &fake{answers: answers, width: 80, height: 25}
}

func (f *fake) Print(text string) { f.said.WriteString(text) }

func (f *fake) Input() (string, bool) {
	if f.at >= len(f.answers) {
		return "", false
	}

	answer := f.answers[f.at]
	f.at++

	// Printed as well as returned, because the screen echoes what a player
	// types and a transcript without it is not what the player saw.
	f.said.WriteString(answer + "\n")

	return answer, true
}

// Secret answers from the same script and does not put it in the transcript,
// which is the one thing that makes it different from Input.
func (f *fake) Secret() (string, bool) {
	if f.at >= len(f.answers) {
		return "", false
	}

	answer := f.answers[f.at]
	f.at++

	f.said.WriteString(strings.Repeat("*", len([]rune(answer))) + "\n")

	return answer, true
}

func (f *fake) AnyKey()          { f.keys++ }
func (f *fake) Cls()             { f.cleared++; f.said.WriteString("\f") }
func (f *fake) Ink(int)          {}
func (f *fake) Paper(int)        {}
func (f *fake) Border(int)       {}
func (f *fake) Size() (int, int) { return f.width, f.height }

// The window calls are remembered rather than ignored, because what they do is
// the difference between a menu on a clear screen and a menu drawn into the
// six-line box an adventure left behind.
func (f *fake) Window(n int)            { f.window = n }
func (f *fake) WinAt(line, col int)     { f.winAt = [2]int{line, col} }
func (f *fake) WinSize(lines, cols int) { f.winSize = [2]int{lines, cols} }

// transcript is everything the player saw, as one string.
func (f *fake) transcript() string { return f.said.String() }

// screens is the transcript split at each clear, so that a test can say which
// question was on which screen.
func (f *fake) screens() []string {
	return strings.Split(f.transcript(), "\f")
}

// last is the screen the player was left looking at.
func (f *fake) last() string {
	screens := f.screens()

	return screens[len(screens)-1]
}

// used says whether every answer in the script was taken, which catches a test
// that thought it was answering a question nobody asked.
func (f *fake) used(t *testing.T) {
	t.Helper()

	if f.at != len(f.answers) {
		t.Fatalf("%d of %d answers were used; the rest were %q",
			f.at, len(f.answers), f.answers[f.at:])
	}
}
