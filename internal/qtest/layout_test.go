package qtest_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/front/legacy"
	"github.com/stretchr/testify/require"
)

// Whether each example tree is laid out for the machine it is for.
//
// This exists because the same thing came out wrong on every conversion and
// nothing caught it: the prompt off centre, the opening text off centre and
// wrapping, the location text using two thirds of the screen. None of them is a
// defect a database can have — qrun plays the parser and the flags and has no
// screen at all, so every walkthrough passed with the text wrapped wrong — and
// each time they were found by looking at an emulator, one machine late.
//
// What they have in common is a width, written by hand in three files that have
// to agree: the windows the main loop sizes in columns, the spaces written into
// a message to centre a line, and the PRINTAT that names the middle of the
// screen. A tree started from another tree inherits all three, and the PC's got
// two of them re-measured and not the third — which the Atari then included.
//
// Two things are asked here, and they are the two that are always true. Neither
// is a picture of the screen, which no test can be; what they say is that
// nobody is laying out more columns than the machine has.
func TestTheExampleTreesAreMeasured(t *testing.T) {
	// Written out rather than deduced from the paths. A tree says nothing about
	// which machine it is for — the Makefile beside it does — and a table is
	// the place to notice that a new machine needs looking at.
	for _, tree := range []struct {
		path      string
		machine   arch.Machine
		subtarget string
	}{
		{"ZXSpectrum/48", arch.ZX, "48k"},
		{"ZXSpectrum/+3", arch.ZX, "plus3"},
		{"ZXSpectrum/+3_Extended", arch.ZX, "plus3"},
		// The ZX-Uno is 42 columns like every other Spectrum here, which is
		// why its tree could take the extended sources unmeasured: the width
		// they were written for is the width it has.
		{"ZXSpectrum/ZXUno", arch.ZX, "uno"},
		{"ZXSpectrum/Next", arch.NEXT, ""},
		{"Amstrad/CPC", arch.CPC, ""},
		{"Amstrad/CPC464", arch.CPC, ""},
		{"Amstrad/PCW", arch.PCW, ""},
		{"PC", arch.PC, "vga256"},
		{"Atari/ST", arch.ST, ""},
		{"Commodore/64", arch.C64, ""},
		{"MSX2", arch.MSX2, "8_6"},
	} {
		t.Run(tree.path, func(t *testing.T) {
			columns := legacy.Cols(tree.machine, tree.subtarget)
			require.Positive(t, columns, "the compiler has no width for this machine")

			for _, part := range []string{"part1", "part2"} {
				where := filepath.Join("..", "..", "examples", "AO", tree.path, part)

				if _, err := os.Stat(where); err != nil {
					continue
				}

				widest := windows(t, where, columns)
				laidOut(t, where, columns, widest)
			}
		})
	}
}

var (
	// WINSIZE takes rows and then columns, which is the way round that catches
	// people out: the first number is the height.
	winSize = regexp.MustCompile(`(?m)^\s*WINSIZE\s+(\d+)\s+(\d+)`)
	// A line of a message, which is everything between quotes. A long message
	// is broken over several quoted strings in the source and its own lines are
	// separated by #n, so the lines are the pieces of that and not the file's.
	quoted = regexp.MustCompile(`"([^"]*)"`)
)

// windows reads every WINSIZE in a tree, requires none to ask for more columns
// than the machine has, and gives back the widest.
//
// A window wider than the screen is clamped by every interpreter here, so it
// draws correctly and says nothing — which is why three of these were in the
// tree for a year. It is still a number that is not true of the machine, and
// the clamp is luck rather than design: the Amstrad's loop asked for the
// Spectrum's 42 on a screen of 40, and the Spectrum's second part asked for 127.
func windows(t *testing.T, where string, columns int) int {
	t.Helper()

	widest := 0

	for _, name := range []string{"v3-loop.sce", "processes.sce"} {
		body, err := os.ReadFile(filepath.Join(where, name))
		if err != nil {
			continue
		}

		for _, m := range winSize.FindAllStringSubmatch(string(body), -1) {
			at, err := strconv.Atoi(m[2])
			require.NoError(t, err)

			require.LessOrEqual(t, at, columns,
				"%s/%s sizes a window to %d columns and the machine has %d",
				filepath.Base(filepath.Dir(where)), name, at, columns)

			widest = max(widest, at)
		}
	}

	// A tree that never resizes anything is laid out by the interpreter, which
	// is what DAAD READY's own template does and is always right. Then the
	// window is the screen.
	if widest == 0 {
		return columns
	}

	return widest
}

// laidOut reads the messages and asks two things of every line that was
// centred by hand.
//
// **That it fits where it is printed.** This is the one that failed: the
// opening text of the PC tree is centred for 53 columns and was printed in a
// window of 40, so each line ran past the right edge and came back at the left
// margin, under itself. A line that does not fit is the only one of these four
// defects that is obvious on the screen, and it was still found by eye.
//
// **That the middle it was aimed at is on this screen.** A line centred for a
// wider screen than the machine has is one measured somewhere else; it may
// still fit, and then it sits off to one side with nothing to say why.
//
// What is not asked is that it be centred for the *screen*, because that is
// not always what is wanted: the Spectrum's own text of 1989 is centred for
// about thirty columns of its forty-two, and that is how the adventure looked.
//
// Only lines of four spaces or more are looked at. Fewer than that is an indent
// and not an attempt at the middle of anything.
func laidOut(t *testing.T, where string, columns, widest int) {
	t.Helper()

	const leastIndent = 4

	body, err := os.ReadFile(filepath.Join(where, "messages.sce"))
	if err != nil {
		return
	}

	for _, m := range quoted.FindAllStringSubmatch(string(body), -1) {
		for _, line := range screenLines(m[1]) {
			text := strings.TrimRight(line, " ")
			bare := strings.TrimLeft(text, " ")

			indent := len([]rune(text)) - len([]rune(bare))
			if indent < leastIndent || bare == "" {
				continue
			}

			width := len([]rune(text))

			require.LessOrEqual(t, width, widest,
				"%s has a line of %d characters and the widest window is %d: "+
					"it will wrap under itself — %q",
				filepath.Base(filepath.Dir(where)), width, widest, text)

			// One over the screen is an odd width rounding down.
			require.LessOrEqual(t, indent*2+len([]rune(bare)), columns+1,
				"%s centres a line for %d columns and the machine has %d: %q",
				filepath.Base(filepath.Dir(where)), indent*2+len([]rune(bare)), columns, text)
		}
	}
}

// screenLines turns a message into the lines it puts on the screen, with every
// character standing for one cell.
//
// Measuring the source instead is what this test did at first, and it is wrong
// twice over. A source is UTF-8 and Go counts bytes, so "¡¡¡FELICIDADES!!!"
// measured 20 where the screen shows 17; and the escapes are not text. The
// rules are the interpreter's own — see expand in internal/vm/condacts.go:571,
// which is where they are read out of the five Aventuras AD adventures:
//
//	#n #r   a new line, which is where one of these ends
//	#f #s   a forced space: one cell, and the thing a line is indented with
//	        when the author did not use literal spaces
//	#g #t   the graphics font on and off: no cell at all
//
// Anything else keeps its #, which is what the interpreter does with it.
func screenLines(text string) []string {
	var (
		out  []string
		line strings.Builder
	)

	runes := []rune(text)

	for at := 0; at < len(runes); {
		if runes[at] != '#' || at+1 >= len(runes) {
			line.WriteRune(runes[at])
			at++

			continue
		}

		switch runes[at+1] {
		case 'n', 'r':
			out = append(out, line.String())
			line.Reset()
		case 'f', 's':
			line.WriteByte(' ')
		case 'g', 't':
		default:
			line.WriteRune('#')
			at++

			continue
		}

		at += 2
	}

	return append(out, line.String())
}
