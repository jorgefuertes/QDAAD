package qtest_test

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Whether a death has a screen, and whether it is the right one.
//
// Defect 4 of examples/AO/README.md. What the player used to get when the game
// was over was the AD logo between the trees, the stand-in for a location with
// no drawing of its own — because the adventure's own tables say nothing about
// ending, so what comes up afterwards is whatever the port put there, and what
// three ports put there was nothing.
//
// Five commands south from the forest walk off the cliff at 28 and the fall
// ends the game, which is part one's one way to die. That walk is already a
// script — part1-death.qtest and its long-text twin — and what it could not
// ask until now is what was on the screen: qrun drew nothing and said nothing
// about it. It says it now, so this reads the same play and asks the two
// things worth asking.
//
// There are two right answers and the trees are split between them. On the
// machines whose edition numbers a drawing by the location it belongs to, the
// skull is 029 and the main loop has already put it up by itself — PICTURE @38
// at location 29 — and no entry is needed. On the 16-bit ones the skull is 200
// and the loop finds nothing at 029, so the entry that names it is the whole
// of what draws. Both are fine. What is not is the generic, and what is worse
// is nothing at all.
func TestEveryTreeHasADeathScreen(t *testing.T) {
	if testing.Short() {
		t.Skip("plays every tree's death walkthrough")
	}

	for _, tree := range trees {
		t.Run(tree, func(t *testing.T) {
			where := filepath.Join("..", "..", "examples", "AO", tree, "part1")

			said := play(t, where, 1, "-death")

			// From the fall to the question that follows it, and no further:
			// answering yes starts a new game, and the title's own drawings
			// would otherwise be read as this screen's.
			//
			// The drawing comes after the text and not before. The order of a
			// turn is the move, the text, and then the tables that run at the
			// location it left the player at — which is 29, and which is where
			// the skull is put up.
			at := strings.Index(said, "un poco muerto")
			require.Positive(t, at,
				"%s never died, so this tested nothing: the walkthrough changed", tree)

			ends := strings.Index(said[at:], "¿Hace otra partidita?")
			require.Positive(t, ends,
				"%s did not ask for another game, so where the screen ends is "+
					"anybody's guess: the walkthrough changed", tree)

			up := drawn(t, said[at:at+ends])

			require.NotEmpty(t, up,
				"%s shows no drawing at the death. The location of the fall is 29: "+
					"either the tree carries a 029, which the loop puts up by itself, "+
					"or its sources need the entry that names the skull by the number "+
					"its own edition files it under. See defect 4 of examples/AO/README.md.",
				tree)

			require.NotEqual(t, generics[1], up[len(up)-1],
				"%s shows the generic %03d at the death, which is the AD logotype "+
					"between the trees and not a death screen",
				tree, generics[1])
		})
	}
}

// drawn is the pictures that were put up and found, in order, with the misses
// left out: a miss draws nothing, so it is not what is on the screen.
func drawn(t *testing.T, said string) []int {
	t.Helper()

	var out []int

	for _, m := range saidPicture.FindAllStringSubmatch(said, -1) {
		if m[2] != "" {
			continue
		}

		n, err := strconv.Atoi(m[1])
		require.NoError(t, err)

		out = append(out, n)
	}

	return out
}
