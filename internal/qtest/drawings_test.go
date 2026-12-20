package qtest_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Whether each example tree carries the drawings its sources ask for.
//
// Three of the defects in examples/AO/README.md are one fault seen from three
// sides, and all three used to be found by playing a release on a machine, one
// conversion late:
//
//	6. a declaration missing or pointing nowhere
//	7. a tree's sources built against another tree's artwork
//	9. a literal PICTURE the tree has no drawing for
//
// What makes them invisible is that PICTURE is a **condition** in version 3: a
// drawing that is not there fails it, which abandons the rest of its entry —
// and those entries go on to print the location's text, to put the text window
// back where the text goes, and in one place to kill the player. Nothing says
// so, nothing crashes, and the only way to see it was to walk into the room.
//
// The walkthroughs catch it now, where they go: every tree's test target hands
// qrun --images, so a missing drawing fails there as it does on a machine. What
// is here is the half a walkthrough cannot reach, which is the whole of a tree
// rather than the path through it.
//
// There is no table of exceptions, and that is on purpose. There was one for a
// while, for the drawings a tree asks for and has not got on purpose — and
// every line in it turned out to be a tree asking for something nothing could
// give it: either a drawing its own edition never had, or one of another
// edition's shape. A source that asks for a drawing nobody can supply is a
// source to fix, so they were fixed and the table went with them. If one is
// ever needed again, it wants the reason in the source and not here.

// trees is written out rather than found with a wildcard, so that a new one is
// added on purpose and a renamed one fails here instead of being quietly
// skipped. It is the same list as in layout_test.go and for the same reason.
var trees = []string{
	"ZXSpectrum/48",
	"ZXSpectrum/+3",
	"ZXSpectrum/+3_Extended",
	"ZXSpectrum/ZXUno",
	"ZXSpectrum/Next",
	"Amstrad/CPC",
	"Amstrad/CPC464",
	"Amstrad/PCW",
	"PC",
	"Atari/ST",
	"Amiga",
	"Desktop",
	"Commodore/64",
	"MSX2",
}

var (
	declaration  = regexp.MustCompile(`(?m)^;\s*qdaad:\s*(charset|images|loading)=(\S+)`)
	literalPic   = regexp.MustCompile(`\bPICTURE\s+(\d+)\b`)
	numberedFile = regexp.MustCompile(`^(\d{3})`)
	included     = regexp.MustCompile(`(?m)^#include\s+(\S+)`)
)

// Every literal PICTURE in a tree's sources has a drawing in that tree.
//
// Defects 7 and 9. Literal and not `PICTURE @38`, which names whatever flag 38
// holds: a location without its own drawing is ordinary and the adventure has
// the generic for it. A number written into the source is the author saying
// this exact drawing, and there is no fallback for it anywhere — qpack's
// --generic is gone, and only the Amstrad ever had one.
func TestEveryTreeCarriesTheDrawingsItsSourcesName(t *testing.T) {
	for _, tree := range trees {
		t.Run(tree, func(t *testing.T) {
			var missing []string

			for _, part := range []string{"part1", "part2"} {
				where := filepath.Join("..", "..", "examples", "AO", tree, part)

				sources := reachable(t, where)
				if len(sources) == 0 {
					continue
				}

				carried := drawings(t, where)

				for _, number := range named(t, sources) {
					if !carried[number] {
						missing = append(missing, part+"/"+number)
					}
				}
			}

			// All of them at once rather than the first: a tree built against
			// the wrong artwork is short of a dozen, and being told them one
			// build at a time is what made this slow to find in the first
			// place.
			require.Emptyf(t, missing,
				"%s asks for %s by number and has no such drawing: each one "+
					"abandons the entry it is in, text and all",
				tree, strings.Join(missing, ", "))
		})
	}
}

// The three declarations travel together, and each one points at something
// that is there.
//
// Defect 6, and two thirds of it fails silently. Without charset= the build
// falls back on the stock AD8x6.CHR and the objects lose their icons — the
// little drawing after "Una botella" is two characters in the upper half of
// the adventure's own .chr, and with the stock set they come out as whatever
// sits at those codes, which reads as a text bug. Without images= there are no
// drawings at all, which at least shows.
//
// loading= is not asked for. Two trees pass it on the command line instead —
// the Amstrad CPC's and the Commodore's Makefiles do — and one second part has
// none on purpose: the PCW's, because the second disk of 1989 had no cover
// either and leaving it out is what buys the room for all fifty-six
// illustrations. What is asked is that a loading= written down leads somewhere.
func TestEveryTreesDeclarationsLeadSomewhere(t *testing.T) {
	for _, tree := range trees {
		t.Run(tree, func(t *testing.T) {
			for _, part := range []string{"part1", "part2"} {
				where := filepath.Join("..", "..", "examples", "AO", tree, part)

				body, err := os.ReadFile(filepath.Join(where, "game.sce"))
				if err != nil {
					continue
				}

				said := map[string]bool{}

				for _, m := range declaration.FindAllStringSubmatch(string(body), -1) {
					said[m[1]] = true

					at := filepath.Join(where, filepath.FromSlash(m[2]))
					_, err := os.Stat(at)
					require.NoError(t, err,
						"%s/%s declares %s=%s and there is nothing there",
						tree, part, m[1], m[2])
				}

				require.True(t, said["charset"],
					"%s/%s declares no charset, so the objects lose their icons "+
						"and nothing says so", tree, part)
				require.True(t, said["images"],
					"%s/%s declares no images", tree, part)
			}
		})
	}
}

// drawings is the numbers a part carries, read from the directory its own
// source declares.
//
// The number is the first three digits of the file name and the rest is
// ignored, because every machine spells the rest differently: 046.scr on a
// Spectrum, 046.pcx on a PC, 04664 on a Commodore.
func drawings(t *testing.T, where string) map[string]bool {
	t.Helper()

	body, err := os.ReadFile(filepath.Join(where, "game.sce"))
	require.NoError(t, err)

	at := ""

	for _, m := range declaration.FindAllStringSubmatch(string(body), -1) {
		if m[1] == "images" {
			at = filepath.Join(where, filepath.FromSlash(m[2]))
		}
	}

	require.NotEmpty(t, at, "%s declares no images", where)

	entries, err := os.ReadDir(at)
	require.NoError(t, err)

	out := map[string]bool{}

	for _, e := range entries {
		if m := numberedFile.FindStringSubmatch(e.Name()); m != nil {
			out[m[1]] = true
		}
	}

	return out
}

// reachable is every source a part is built from: the ones beside its
// game.sce and the ones that game.sce reaches with #include.
//
// Following the includes matters even though no tree reaches outside its own
// directory any more. It used to: the Atari ST's, the Amiga's and the
// Desktop's game.sce included the PC's tables, so a check that read only what
// sat beside them asked nothing at all of three trees — and it let one
// through, the PC's death entry changed to name a drawing those three have
// not, which took the skull off all of them with nothing said. They have their
// own tables now, and a game.sce still reaches them with #include.
func reachable(t *testing.T, where string) []string {
	t.Helper()

	beside, err := filepath.Glob(filepath.Join(where, "*.sce"))
	require.NoError(t, err)

	seen := map[string]bool{}

	var out []string

	var walk func(path string)

	walk = func(path string) {
		at, err := filepath.Abs(path)
		require.NoError(t, err)

		if seen[at] {
			return
		}

		seen[at] = true

		body, err := os.ReadFile(path)
		if err != nil {
			return
		}

		out = append(out, path)

		for _, m := range included.FindAllStringSubmatch(string(body), -1) {
			walk(filepath.Join(filepath.Dir(path), filepath.FromSlash(m[1])))
		}
	}

	for _, path := range beside {
		walk(path)
	}

	return out
}

// named is every number a literal PICTURE asks for, three digits wide.
func named(t *testing.T, sources []string) []string {
	t.Helper()

	seen := map[string]bool{}

	var out []string

	for _, path := range sources {
		body, err := os.ReadFile(path)
		require.NoError(t, err)

		for _, m := range literalPic.FindAllStringSubmatch(uncommented(string(body)), -1) {
			n, err := strconv.Atoi(m[1])
			require.NoError(t, err)

			number := pad(n)
			if !seen[number] {
				seen[number] = true
				out = append(out, number)
			}
		}
	}

	return out
}

// uncommented is a source with its comments taken out.
//
// A comment can hold the name of a condact — these ones explain why a drawing
// is or is not asked for, and say "PICTURE 44" while doing it — and reading
// one as if it were code is how a tree that asks for nothing came out asking.
// The compiler's rule is the whole of it: a semicolon starts a comment and it
// runs to the end of the line.
func uncommented(body string) string {
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		if at := strings.IndexByte(line, ';'); at >= 0 {
			lines[i] = line[:at]
		}
	}

	return strings.Join(lines, "\n")
}

// pad writes a number the way a drawing's file name does.
func pad(n int) string {
	s := strconv.Itoa(n)

	return strings.Repeat("0", max(0, 3-len(s))) + s
}
