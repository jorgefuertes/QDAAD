package qtest_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/stretchr/testify/require"
)

// exampleTrees is every tree in examples/AO, and which machine each is for.
//
// One table and not three. There were three — this one, the list of names the
// drawings and death tests walk, and AO_TREES in the root Makefile — all
// written by hand, with nothing holding them against one another, and they
// drifted: the Makefile built fourteen trees while this table measured twelve.
// The Amiga and the Desktop were in every list but this one, so for as long as
// they were there nobody was checking that their text fitted their screen.
//
// Still written out rather than found with a wildcard, because a tree says
// nothing about which machine it is for — the Makefile beside it does — and a
// table is the place to notice that a new machine needs looking at. What is new
// is that TestTheExampleTreesAreAllAccountedFor will not let it drift again.
var exampleTrees = []struct {
	path      string
	machine   arch.Machine
	subtarget string
}{
	{"Sinclair/ZXSpectrum48K", arch.ZX, "48k"},
	{"Sinclair/ZXSpectrum128K", arch.ZX, "128k"},
	{"Sinclair/+3", arch.ZX, "plus3"},
	{"Sinclair/esxDOS", arch.ZX, "esxdos"},
	// The ZX-Uno is 42 columns like every other Spectrum here, which is why its
	// tree could take the extended sources unmeasured: the width they were
	// written for is the width it has.
	{"Sinclair/ZXUno", arch.ZX, "uno"},
	{"Sinclair/Next", arch.NEXT, ""},
	{"Amstrad/CPC6128", arch.CPC, ""},
	{"Amstrad/CPC464", arch.CPC, ""},
	{"Amstrad/PCW", arch.PCW, ""},
	{"Commodore/C64", arch.C64, ""},
	{"Commodore/Plus4", arch.CP4, ""},
	{"Commodore/Amiga", arch.AMIGA, ""},
	{"Atari/ST", arch.ST, ""},
	// The MSX of 1985, which is 42 columns by 24 — the Spectrum's own screen,
	// which is why its tree could take the extended sources unmeasured.
	{"MSX/MSX1", arch.MSX, ""},
	{"MSX/MSX2", arch.MSX2, "8_6"},
	{"PC/MSDOS", arch.PC, "vga256"},
	// Not machines, and the three rows here whose machine is somebody else's: a
	// desktop release is built from a PC vga256 build and played by ADP, which
	// is why their Makefiles compile for the PC and why their text is laid out
	// for the PC's 53 columns.
	{"Desktop/Windows", arch.PC, "vga256"},
	{"Desktop/MacOS", arch.PC, "vga256"},
	{"Desktop/Linux", arch.PC, "vga256"},
}

// trees is the same list by name, for the tests that need no machine.
var trees = func() []string {
	out := make([]string, 0, len(exampleTrees))
	for _, tree := range exampleTrees {
		out = append(out, tree.path)
	}

	return out
}()

// examplesDir is where the trees are, from this package.
const examplesDir = "../../examples/AO"

// Every tree on disk is in the table, and in the Makefile, and nothing is in
// either that is not on disk.
//
// This is the guard the other tests here lean on, and it is worth its own
// sentence why. Every one of them walks a list of paths and reads files under
// them, and a path that is not there reads nothing — so a tree left out of a
// list is not a failure anywhere, it is simply never looked at, and a tree
// whose name is misspelled passes every test in this package. Both of those had
// already happened before this was written.
//
// The truth is the disk: a tree is a directory with a Makefile in it, because
// that is what makes it buildable and what `make example-ao` walks.
func TestTheExampleTreesAreAllAccountedFor(t *testing.T) {
	onDisk := treesOnDisk(t)
	require.NotEmpty(t, onDisk, "no trees found: this test is measuring nothing")

	inTable := slices.Clone(trees)
	slices.Sort(inTable)

	require.Equal(t, onDisk, inTable,
		"examples/AO and exampleTrees disagree: a tree here is never looked at "+
			"by any test in this package, and a name misspelled here matches nothing")

	inMakefile := treesInMakefile(t)
	slices.Sort(inMakefile)

	require.Equal(t, onDisk, inMakefile,
		"examples/AO and AO_TREES disagree: a tree missing there is not built "+
			"by make example-ao and never reaches CI")
}

// treesOnDisk is every directory under examples/AO that has a Makefile, sorted.
func treesOnDisk(t *testing.T) []string {
	t.Helper()

	var found []string

	err := filepath.WalkDir(examplesDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Neither is a tree and both are full of files that look like one.
		if d.IsDir() && (d.Name() == "tmp" || d.Name() == "dist") {
			return fs.SkipDir
		}

		if d.IsDir() || d.Name() != "Makefile" {
			return nil
		}

		at, err := filepath.Rel(examplesDir, filepath.Dir(path))
		if err != nil {
			return err
		}

		found = append(found, filepath.ToSlash(at))

		return nil
	})
	require.NoError(t, err)

	slices.Sort(found)

	return found
}

// aoTrees is the list the root Makefile builds, which is a := assignment
// continued over as many backslashed lines as there are trees.
var aoTrees = regexp.MustCompile(`(?s)AO_TREES\s*:=\s*(.*?)\n\n`)

// treesInMakefile reads AO_TREES out of the root Makefile, as paths relative to
// examples/AO so that they can be held against the other two lists.
func treesInMakefile(t *testing.T) []string {
	t.Helper()

	body, err := os.ReadFile(filepath.Join("..", "..", "Makefile"))
	require.NoError(t, err)

	found := aoTrees.FindSubmatch(body)
	require.Len(t, found, 2, "the root Makefile has no AO_TREES to read")

	var out []string

	for line := range strings.SplitSeq(string(found[1]), "\n") {
		at := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line), `\`))
		if at == "" {
			continue
		}

		require.True(t, strings.HasPrefix(at, "examples/AO/"),
			"AO_TREES holds %q, which is not a tree", at)

		out = append(out, strings.TrimPrefix(at, "examples/AO/"))
	}

	return out
}
