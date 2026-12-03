package pack

import (
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/runtime"
	"github.com/stretchr/testify/require"
)

// An Amiga release is the Atari's with three differences, and these are the
// three. What holds its archive is script/compare-dmg.sh, which builds both
// machines and compares each against what ADP's own dmg writes.

func TestTheAmigaReleaseIsTheFilesTheInterpreterOpens(t *testing.T) {
	release, err := AmigaRelease(someDatabase(), Options{
		Language:  language.LanguageSpanish,
		Name:      "prueba",
		XMessages: []byte("the texts"),
	})
	require.NoError(t, err)

	require.Equal(t,
		[]string{
			"PART1.DAT", "PART1.DDB", "PART1.FNT", "PART1.XMB", "PRUEBA",
			"s/startup-sequence",
		},
		release.sortedNames())
}

// The interpreter has no extension, because an Amiga program has none: what
// makes a file a program there is a bit in its header.
func TestTheAmigaInterpreterHasNoExtension(t *testing.T) {
	_, adp, err := runtime.ADP(runtime.Amiga)
	require.NoError(t, err)

	release, err := AmigaRelease(someDatabase(), Options{Name: "AO1"})
	require.NoError(t, err)

	for _, f := range release.Files() {
		if f.Name == "AO1" {
			require.Equal(t, adp, f.Body)

			return
		}
	}

	t.Fatal("the release has no interpreter named after the adventure")
}

// And it is the Amiga's ADP and not the Atari's: two programs for two
// processors that happen to share an instruction set and nothing else.
func TestTheAmigaCarriesItsOwnPlayer(t *testing.T) {
	_, amiga, err := runtime.ADP(runtime.Amiga)
	require.NoError(t, err)

	_, atari, err := runtime.ADP(runtime.ST)
	require.NoError(t, err)

	require.NotEqual(t, atari, amiga)
}

// The startup-sequence is the difference with no counterpart on the Atari: an
// AmigaDOS disk boots and runs a script, so a release that comes up by itself
// carries the one line that says what to run.
func TestTheStartupSequenceNamesTheInterpreter(t *testing.T) {
	release, err := AmigaRelease(someDatabase(), Options{Name: "La Aventura"})
	require.NoError(t, err)

	for _, f := range release.Files() {
		if f.Name == "s/startup-sequence" {
			require.Equal(t, "LAAVENTU\n", string(f.Body),
				"the name of the program beside it, and a newline AmigaDOS needs")

			return
		}
	}

	t.Fatal("the release has no startup-sequence")
}

// The charset goes in under the name the kit writes here, which is not the one
// it writes on the Atari.
func TestTheAmigaCharsetIsCHRAndNotCH0(t *testing.T) {
	release, err := AmigaRelease(someDatabase(), Options{
		Name: "AO", Charset: make([]byte, charsetSize),
	})
	require.NoError(t, err)

	require.Contains(t, release.sortedNames(), "PART1.CHR")
	require.NotContains(t, release.sortedNames(), "PART1.CH0")
	require.NotContains(t, release.sortedNames(), "PART1.FNT")
}

// The archive is DAT5 with the Amiga's planes, and the one byte that says so
// is the colour mode: three where the Atari writes six.
func TestTheAmigaArchiveSaysWhichPlanesItHas(t *testing.T) {
	pictures := map[int][]byte{
		3: stFixture(t, stCanvasWidth, stCanvasHeight, 16, func(x, y int) int { return x / 20 }),
	}

	amiga, err := AmigaRelease(someDatabase(), Options{
		Name: "AO", Images: pictures, Lines: imageLines,
	})
	require.NoError(t, err)

	atari, err := STRelease(someDatabase(), Options{
		Name: "AO", Images: pictures, Lines: imageLines,
	})
	require.NoError(t, err)

	archive := func(r *Release) []byte {
		for _, f := range r.Files() {
			if f.Name == amigaPictures {
				return f.Body
			}
		}

		return nil
	}

	require.Equal(t, byte(dat5Planar.mode), archive(amiga)[0x0E])
	require.Equal(t, byte(dat5PlanarST.mode), archive(atari)[0x0E])

	// Same header but for that byte, and different pixels behind it.
	require.NotEqual(t, archive(atari), archive(amiga))
}
