package qtest_test

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/back"
	"github.com/jorgefuertes/QDAAD/internal/ddbfile"
	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/front/legacy"
	"github.com/jorgefuertes/QDAAD/internal/qtest"
	"github.com/stretchr/testify/require"
)

// Whether the generic drawing lands on top of a drawing that was just put up.
//
// Defect 8 of examples/AO/README.md, and the one that was found from the chair
// every single time: the right picture comes up and the wrong one paints over
// it a moment later. The mechanism is flag 40. The main loop does
//
//	CLEAR 40 / PICTURE @38 / DISPLAY 0 / SET 40
//
// and the description table paints the generic wherever flag 40 is still
// clear. @38 is the player's location, so a location whose picture the tables
// paint under a **different** number — the grate at 3, painted 106 or 107, or
// the padlock at 26, painted 046 — only sets that flag if a drawing exists
// under its own number too. Where it does not, the good drawing is painted and
// the generic goes over it.
//
// Reading the sources for it is guesswork: the guard may be a NOTAT in another
// entry, the location may paint the generic itself on purpose, and an entry
// may set flag 40 by hand. So this plays instead. Every PICTURE says itself in
// a transcript — see the condact — so what the defect looks like is two of
// those lines in one turn with the generic second, which is a thing to read
// rather than to infer.
//
// It caught one the day it was written: the 48K tree had been given the grate
// drawings and not the NOTAT 3 that goes with them, so 106 and 107 came up and
// the generic cave covered them.

// paintedOver is a drawing the adventure deliberately paints the generic over,
// by number and part.
//
// These are the full-screen pictures of the second part — the dragon's maw at
// 082, the ending at 043, the cave at 054 — each shown in its own window with
// an ANYKEY, and then the entry after it puts the room's own drawing back.
// That entry carries no ZERO 40: it is unconditional at location 54, which is
// the adventure saying it means it.
var paintedOver = map[int]map[int]string{
	2: {
		43: "an ending, shown whole and then the room put back",
		54: "the same, at the location it belongs to",
		82: "the dragon's maw, with a key-press on it",
	},
}

// generics is the drawing each part puts up for a location with no drawing of
// its own. The two parts do not agree on the number, which is the adventure's
// doing and not ours.
var generics = map[int]int{1: 27, 2: 95}

var saidPicture = regexp.MustCompile(`\[PICTURE (\d+)( MISSING)?\]`)

func TestTheGenericDoesNotCoverADrawingThatWasJustPutUp(t *testing.T) {
	if testing.Short() {
		t.Skip("plays every tree's walkthrough")
	}

	for _, tree := range trees {
		t.Run(tree, func(t *testing.T) {
			for part := 1; part <= 2; part++ {
				where := filepath.Join("..", "..", "examples", "AO", tree,
					"part"+strconv.Itoa(part))

				if _, err := os.Stat(filepath.Join(where, "game.sce")); err != nil {
					continue
				}

				said := play(t, where, part, "")

				for _, turn := range strings.Split(said, "\n>") {
					covered(t, tree, part, turn)
				}
			}
		})
	}
}

// covered reads one turn and fails on a generic that followed another drawing.
func covered(t *testing.T, tree string, part int, turn string) {
	t.Helper()

	generic := generics[part]

	// What was last put up, and nothing when the last thing was a miss.
	//
	// A PICTURE that finds nothing is the loop's own PICTURE @38 at a location
	// with no drawing of its own, and that is where one screen ends and the
	// next begins. Without it the credits of one screen and the generic of the
	// next read as a covering, because a turn here runs from prompt to prompt
	// and the opening has three screens inside one.
	last := 0

	for _, m := range saidPicture.FindAllStringSubmatch(turn, -1) {
		if m[2] != "" {
			last = 0

			continue
		}

		n, err := strconv.Atoi(m[1])
		require.NoError(t, err)

		_, meant := paintedOver[part][last]

		if n == generic && last != 0 && last != generic && !meant {
			require.Failf(t, "the generic covered a drawing",
				"%s part %d: picture %03d was put up and the generic %03d painted over "+
					"it on the same screen. Either the location needs a drawing of its "+
					"own number, so the loop's PICTURE @38 sets flag 40, or the entry "+
					"that paints the generic needs a NOTAT for it. See defect 8 of "+
					"examples/AO/README.md.",
				tree, part, last, generic)
		}

		last = n
	}
}

// play compiles a part and plays the walkthrough its tree uses, giving back
// everything the adventure said.
//
// Which walkthrough is read from the tree's own Makefile rather than guessed:
// two trees carry the texts of 1989 and the rest the long ones of the 16-bit
// editions, and the scripts quote them.
func play(t *testing.T, where string, part int, kind string) string {
	t.Helper()

	db, err := legacy.Analyze(filepath.Join(where, "game.sce"), legacy.Options{
		Machine: arch.PC, Subtarget: "VGA",
		Language: language.LanguageSpanish, Version: 3,
	})
	require.NoError(t, err)

	image, _, err := back.LinkWithLayout(db, back.Options{
		Machine: arch.PC, Subtarget: "VGA",
		Language: language.LanguageSpanish, Version: 3,
	})
	require.NoError(t, err)

	r, ok := ddbfile.At(image, 0)
	require.True(t, ok)

	script, err := qtest.Parse(walkthrough(t, where, part, kind))
	require.NoError(t, err)

	var said strings.Builder

	numbers := make([]int, 0, 64)
	for number := range drawings(t, where) {
		n, err := strconv.Atoi(number)
		require.NoError(t, err)

		numbers = append(numbers, n)
	}

	err = qtest.Play(r, script, qtest.Options{
		Report:      qtest.NewReport(io.Discard),
		Transcript:  &said,
		Pictures:    numbers,
		HasPictures: true,
	})
	require.NoError(t, err, "%s does not pass its own walkthrough", where)

	return said.String()
}

// walkthrough is the script the tree's Makefile runs for this part, of the
// kind asked for: "" is the one that finishes the adventure and "-death" the
// one that dies in it.
func walkthrough(t *testing.T, where string, part int, kind string) string {
	t.Helper()

	body, err := os.ReadFile(filepath.Join(where, "..", "Makefile"))
	require.NoError(t, err)

	name := "part" + strconv.Itoa(part) + kind
	if strings.Contains(string(body), "part$$part-extended.qtest") {
		name += "-extended"
	}

	return filepath.Join("..", "..", "examples", "AO", "test", name+".qtest")
}
