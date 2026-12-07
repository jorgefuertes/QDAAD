package pack

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/stretchr/testify/require"
)

// Writing a release out, which is the step every machine shares.
func TestWritingAReleaseToADirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nuevo", "AO")

	r := NewRelease(
		File{Name: "DISK", Body: []byte("loader"), Note: "the BASIC loader"},
		File{Name: "PART1.DDB", Body: []byte("database"), Note: "the game"},
	)

	_, err := r.WriteDir(dir)
	require.NoError(t, err, "it would not make the directory it was given")

	for name, want := range map[string]string{"DISK": "loader", "PART1.DDB": "database"} {
		body, err := os.ReadFile(filepath.Join(dir, name))
		require.NoError(t, err)
		require.Equal(t, want, string(body))
	}

	require.Equal(t, 14, r.Total())
	require.Equal(t, []string{"DISK", "PART1.DDB"}, r.sortedNames())
}

// A player is written executable and the rest is not, and a rebuild does not
// lose the bit: WriteFile only applies a mode to a file it creates, so a
// release written twice over would come out unstartable the second time.
func TestOnlyWhatAsksForItIsExecutable(t *testing.T) {
	dir := t.TempDir()

	r := NewRelease(
		File{Name: "AO1", Body: []byte("the player"), Exec: true},
		File{Name: "AO1.DDB", Body: []byte("database")},
	)

	for range 2 {
		_, err := r.WriteDir(dir)
		require.NoError(t, err)

		for name, want := range map[string]os.FileMode{"AO1": 0o755, "AO1.DDB": 0o644} {
			info, err := os.Stat(filepath.Join(dir, name))
			require.NoError(t, err)
			require.Equal(t, want, info.Mode().Perm(), "%s", name)
		}
	}
}

// A tar is how a folder of files is handed to somebody, and the one format here
// that carries a permission: a macOS bundle that arrives without its executable
// bit does not open.
func TestATarballKeepsTheFolderAndTheModes(t *testing.T) {
	r := NewRelease(
		File{Name: "AO1.app/Contents/MacOS/ADP", Body: []byte("player"), Exec: true},
		File{Name: "AO1.app/Contents/Resources/AO1.DDB", Body: []byte("database")},
	)

	body, err := r.AsTarGz("AO1-macos")
	require.NoError(t, err)

	zipped, err := gzip.NewReader(bytes.NewReader(body))
	require.NoError(t, err)

	got := map[string]int64{}
	archive := tar.NewReader(zipped)

	for {
		head, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}

		require.NoError(t, err)
		got[head.Name] = head.Mode

		// Fixed, so that two builds of one adventure give the same archive.
		require.Equal(t, media.Epoch, head.ModTime.UTC(), "%s", head.Name)
	}

	require.Equal(t, map[string]int64{
		"AO1-macos/":                                   0o755,
		"AO1-macos/AO1.app/Contents/MacOS/ADP":         0o755,
		"AO1-macos/AO1.app/Contents/Resources/AO1.DDB": 0o644,
	}, got)
}

// And the folder it unpacks into is a name, not a path out of the directory
// somebody ran tar in.
func TestATarballWillNotEscapeItsFolder(t *testing.T) {
	_, err := NewRelease(File{Name: "AO1.DDB", Body: []byte("x")}).AsTarGz("../loose")
	require.ErrorContains(t, err, "the folder the archive unpacks into")
}

// A release of one can be written as one file. A release of several cannot, and
// says what it holds instead of picking.
//
// Getting this wrong would be quiet and bad: writing the first file of a +3
// release under a .dsk name gives you an interpreter with no game in it, on a
// disk image that is not one.
func TestOnlyAReleaseOfOneIsOneFile(t *testing.T) {
	one, err := NewRelease(File{Name: "AO.tap", Body: []byte("tape")}).Single()
	require.NoError(t, err)
	require.Equal(t, "AO.tap", one.Name)

	_, err = NewRelease(
		File{Name: "DISK"},
		File{Name: "DAAD.BIN"},
		File{Name: "PART1.DDB"},
	).Single()
	require.ErrorContains(t, err, "3 files")
	require.ErrorContains(t, err, "PART1.DDB", "the error does not say what it holds")
}

// Nothing in a release writes outside the directory it was given.
//
// The names are a machine's own conventions — DISK, PART1.DDB, DAAD.FNT — and
// not one of those conventions has a directory in it, so a name that does is a
// mistake somewhere upstream rather than something to honour. A packager is
// handed a path by whoever ran it and has no business writing above it.
func TestAReleaseCannotEscapeItsDirectory(t *testing.T) {
	dir := t.TempDir()

	for _, name := range []string{
		"../escapado", "/absoluto", "..", ".", "",
		"DATA/../../fuera", "DATA/", "/DATA/fichero",
	} {
		_, err := NewRelease(File{Name: name, Body: []byte("x")}).WriteDir(dir)
		require.ErrorContains(t, err, "is not a file name", "name %q was accepted", name)
	}

	left, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Empty(t, left, "something was written anyway")

	// A folder inside it is allowed, and made: a NEXTDAAD release keeps
	// everything but the interpreter in one.
	_, err = NewRelease(
		File{Name: "AO1.NEX", Body: []byte("interpreter")},
		File{Name: "DATA/GAME.DDB", Body: []byte("adventure")},
	).WriteDir(dir)
	require.NoError(t, err)

	body, err := os.ReadFile(filepath.Join(dir, "DATA", "GAME.DDB"))
	require.NoError(t, err)
	require.Equal(t, "adventure", string(body))
}

// And the listing a person reads after a build names every file and says what
// each is for, because a directory of DISK, DAAD.BIN and PART1.SDG explains
// itself to nobody.
func TestTheListingSaysWhatEachFileIsFor(t *testing.T) {
	r := NewRelease(
		File{Name: "DISK", Body: make([]byte, 180), Note: "the BASIC loader"},
		File{Name: "PART1.SDG", Body: make([]byte, 2076), Note: "graphics stub and font"},
	)

	listing := r.Listing()
	require.Contains(t, listing, "DISK")
	require.Contains(t, listing, "the BASIC loader")
	require.Contains(t, listing, "2076")
}

// A rebuild clears the files it is not writing any more, and nothing else.
//
// Leaving them is not dead weight: the interpreter opens what is there by
// name, so a drawing taken out of a tree goes on being played, and on a
// machine that probes several extensions for one picture an old file under a
// preferred one hides the new file under a later one.
func TestARebuildClearsWhatItNoLongerWrites(t *testing.T) {
	dir := t.TempDir()

	before := NewRelease(
		File{Name: "GAME.DDB", Body: []byte("one")},
		File{Name: "003.NX2", Body: []byte("the wide one")},
		File{Name: "044.NXI", Body: []byte("a drawing this tree had")},
	)
	before.Owns("*.NX2", "*.NXI", "GAME.DDB")

	cleared, err := before.WriteDir(dir)
	require.NoError(t, err)
	require.Empty(t, cleared, "nothing was there to clear")

	// Somebody's own file, and a directory, neither of them ours.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "NOTAS.TXT"), []byte("mías"), 0o644))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "PART2"), 0o755))

	// The second build draws picture 3 the narrow way and has dropped 44.
	after := NewRelease(
		File{Name: "GAME.DDB", Body: []byte("two")},
		File{Name: "003.NXI", Body: []byte("the narrow one")},
	)
	after.Owns("*.NX2", "*.NXI", "GAME.DDB")

	cleared, err = after.WriteDir(dir)
	require.NoError(t, err)

	require.Equal(t, []string{"003.NX2", "044.NXI"}, cleared)

	left := make([]string, 0, 4)

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)

	for _, e := range entries {
		left = append(left, e.Name())
	}

	require.Equal(t, []string{"003.NXI", "GAME.DDB", "NOTAS.TXT", "PART2"}, left)

	// And the file it does write is the new one, not the old one put back.
	body, err := os.ReadFile(filepath.Join(dir, "GAME.DDB"))
	require.NoError(t, err)
	require.Equal(t, "two", string(body))
}

// A machine that declares nothing clears nothing, which is what every target
// that is not a directory release wants: the old behaviour, untouched.
func TestAReleaseThatOwnsNothingClearsNothing(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, "003.NXI"), []byte("x"), 0o644))

	cleared, err := NewRelease(File{Name: "GAME.DDB", Body: []byte("x")}).WriteDir(dir)
	require.NoError(t, err)

	require.Empty(t, cleared)
	require.FileExists(t, filepath.Join(dir, "003.NXI"))
}

// The card and the disk these go on have a filesystem that does not care about
// case, so a 001.nxi left by one tool and a 001.NXI written by another are one
// file to the interpreter and have to be one file here.
func TestClearingDoesNotCareAboutCase(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(dir, "007.nx2"), []byte("x"), 0o644))

	r := NewRelease(File{Name: "GAME.DDB", Body: []byte("x")})
	r.Owns("*.NX2")

	cleared, err := r.WriteDir(dir)
	require.NoError(t, err)

	require.Equal(t, []string{"007.nx2"}, cleared)
}

// Clearing follows the release into the folders it writes, and no further.
//
// Both halves matter. A stale picture under DATA is read by the interpreter
// exactly like one at the top, so leaving it there would be the same bug in a
// subdirectory; and a card holds a folder per game, so a packager that walked
// the whole tree would reach somebody else's.
func TestClearingFollowsTheReleaseIntoItsFolders(t *testing.T) {
	dir := t.TempDir()

	before := NewRelease(
		File{Name: "AO1.NEX", Body: []byte("one")},
		File{Name: "DATA/GAME.DDB", Body: []byte("one")},
		File{Name: "DATA/003.NXI", Body: []byte("a drawing this tree had")},
	)
	before.Owns("*.NEX", "*.NXI", "*.NXZ", "GAME.DDB")

	_, err := before.WriteDir(dir)
	require.NoError(t, err)

	// A folder of ours to leave alone, with one of our own names in it.
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "OTROJUEGO"), 0o755))
	require.NoError(t, os.WriteFile(
		filepath.Join(dir, "OTROJUEGO", "004.NXI"), []byte("not ours"), 0o644))

	// And a saved game, which is nobody's to delete.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "DATA", "PARTIDA.SAV"),
		[]byte("progress"), 0o644))

	// The second build compresses, so 003 changes name, and renames the
	// interpreter with the adventure.
	after := NewRelease(
		File{Name: "AO.NEX", Body: []byte("two")},
		File{Name: "DATA/GAME.DDB", Body: []byte("two")},
		File{Name: "DATA/003.NXZ", Body: []byte("the same drawing, packed")},
	)
	after.Owns("*.NEX", "*.NXI", "*.NXZ", "GAME.DDB")

	cleared, err := after.WriteDir(dir)
	require.NoError(t, err)

	require.Equal(t, []string{"AO1.NEX", "DATA/003.NXI"}, cleared)

	require.NoFileExists(t, filepath.Join(dir, "DATA", "003.NXI"))
	require.FileExists(t, filepath.Join(dir, "DATA", "003.NXZ"))
	require.FileExists(t, filepath.Join(dir, "DATA", "PARTIDA.SAV"))
	require.FileExists(t, filepath.Join(dir, "OTROJUEGO", "004.NXI"),
		"another game's folder is not this release's to clean")
}
