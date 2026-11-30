package pack

import (
	"strings"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/stretchr/testify/require"
)

// The release is the folder the player copies to the card and launches the
// interpreter from inside, so what the test is about is the names: every one of
// these is a name the interpreter opens, and nothing derives them.
func TestANextDAADReleaseIsTheFolderItIsLaunchedFrom(t *testing.T) {
	release, err := NextDAADRelease(someDatabase(), Options{
		Language:  language.LanguageSpanish,
		Name:      "prueba",
		Charset:   make([]byte, charsetSize),
		Images:    map[int][]byte{3: pcx(t, nextPaperWidth, 96, 7), 44: pcx(t, nextPaperWidth, 96, 9)},
		Loading:   pcx(t, nextWideWidth, nextWideHeight, 11),
		XMessages: make([]byte, 100),
	})
	require.NoError(t, err)

	require.Equal(t,
		[]string{
			"DATA/0.XMB", "DATA/003.NXI", "DATA/044.NXI", "DATA/DAAD.NX2",
			"DATA/FONT.CHR", "DATA/GAME.DDB", "PRUEBA.NEX",
		},
		release.sortedNames())

	// And it is never one file, whatever is in it: there is no container for a
	// caller to ask for instead.
	_, err = release.Single()
	require.Error(t, err)
}

// The shortest release there is: the interpreter and the adventure. A game
// with no pictures, no font of its own and no title screen still runs — the
// interpreter has a font built in.
func TestTheShortestReleaseIsTwoFiles(t *testing.T) {
	release, err := NextDAADRelease(someDatabase(), Options{Language: language.LanguageSpanish})
	require.NoError(t, err)

	require.Equal(t,
		[]string{"DATA/GAME.DDB", "GAME.NEX"},
		release.sortedNames())
}

// There is nothing to write without a database, and the interpreter's own
// answer to a folder without one is error E1 on a magenta bar. Better here.
func TestAReleaseWithoutADatabaseIsRefused(t *testing.T) {
	_, err := NextDAADRelease(nil, Options{Language: language.LanguageSpanish})

	require.ErrorContains(t, err, "no database")
}

// The title screen is the one picture whose name is a word and not a number,
// and the extension still says which shape it is: the interpreter probes both.
func TestTheTitleScreenIsNamedForItsShape(t *testing.T) {
	for _, tc := range []struct {
		name  string
		width int
		want  string
	}{
		{"the whole screen", nextWideWidth, "DATA/DAAD.NX2"},
		{"the paper area", nextPaperWidth, "DATA/DAAD.NXI"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			release, err := NextDAADRelease(someDatabase(), Options{
				Language: language.LanguageSpanish,
				Loading:  pcx(t, tc.width, 96, 1),
			})
			require.NoError(t, err)

			require.Contains(t, release.sortedNames(), tc.want)
		})
	}
}

// A title screen the interpreter would refuse is refused here, and said to be
// the title screen: "picture 0" would be a lie, because there is no picture 0.
func TestATitleScreenOfTheWrongShapeSaysWhichFileItIs(t *testing.T) {
	_, err := NextDAADRelease(someDatabase(), Options{
		Language: language.LanguageSpanish,
		Loading:  pcx(t, 240, 96, 1),
	})

	require.ErrorContains(t, err, "the title screen")
	require.ErrorContains(t, err, "240")
}

// The character set is optional here and it is the only target where that is
// true without a fallback of ours: the interpreter carries 256 glyphs of its
// own and uses them when there is no FONT.CHR beside it.
func TestTheCharacterSetIsOptional(t *testing.T) {
	release, err := NextDAADRelease(someDatabase(), Options{Language: language.LanguageSpanish})
	require.NoError(t, err)
	require.NotContains(t, release.sortedNames(), "DATA/FONT.CHR")

	// And when there is one it goes in as the plain 2048 bytes, with the
	// header some .CHR files carry read past rather than written.
	release, err = NextDAADRelease(someDatabase(), Options{
		Language: language.LanguageSpanish,
		Charset:  make([]byte, charsetHeader+charsetSize),
	})
	require.NoError(t, err)

	for _, f := range release.Files() {
		if f.Name == "DATA/FONT.CHR" {
			require.Len(t, f.Body, charsetSize,
				"the interpreter refuses any other length and sounds its own font")

			return
		}
	}

	t.Fatal("no DATA/FONT.CHR in the release")
}

// One interpreter and no language variant, which no other target here manages:
// the system messages are in the database, so both languages are the same file.
func TestBothLanguagesGetTheSameInterpreter(t *testing.T) {
	var bodies [][]byte

	for _, lang := range []language.Language{
		language.LanguageEnglish, language.LanguageSpanish,
	} {
		release, err := NextDAADRelease(someDatabase(), Options{Language: lang})
		require.NoError(t, err)

		for _, f := range release.Files() {
			if f.Name == "GAME.NEX" {
				bodies = append(bodies, f.Body)
			}
		}
	}

	require.Len(t, bodies, 2)
	require.Equal(t, bodies[0], bodies[1])
}

// Every drawing under its own number, and a drawing serving three locations
// written three times. There is no index here mapping numbers to places: the
// interpreter builds a filename out of the number and opens that, so sharing
// one copy is not something the format can express.
func TestARepeatedDrawingIsWrittenUnderEveryNumberThatUsesIt(t *testing.T) {
	same := pcx(t, nextPaperWidth, 32, 5)

	release, err := NextDAADRelease(someDatabase(), Options{
		Language: language.LanguageSpanish,
		Images:   map[int][]byte{17: same, 27: same, 95: same},
	})
	require.NoError(t, err)

	names := release.sortedNames()
	require.Contains(t, names, "DATA/017.NXI")
	require.Contains(t, names, "DATA/027.NXI")
	require.Contains(t, names, "DATA/095.NXI")

	var bodies [][]byte

	for _, f := range release.Files() {
		if f.Name == "DATA/017.NXI" || f.Name == "DATA/027.NXI" || f.Name == "DATA/095.NXI" {
			bodies = append(bodies, f.Body)
		}
	}

	require.Len(t, bodies, 3)
	require.Equal(t, bodies[0], bodies[1])
	require.Equal(t, bodies[0], bodies[2])
}

// The interpreter is named after the adventure, because a card holds a folder
// per game and what the player sees is the thing to launch. A folder of files
// all called NEXTDAAD.NEX tells them which interpreter each game uses and
// nothing about which game it is.
func TestTheInterpreterIsNamedAfterTheAdventure(t *testing.T) {
	for name, want := range map[string]string{
		"AO1":               "AO1.NEX",
		"prueba":            "PRUEBA.NEX",
		"La Aventura":       "LAAVENTU.NEX",
		"":                  "GAME.NEX",
		"¡!¿?":              "GAME.NEX",
		"part-1_of_the_two": "PART1OFT.NEX",
	} {
		release, err := NextDAADRelease(someDatabase(), Options{
			Language: language.LanguageSpanish, Name: name,
		})
		require.NoError(t, err)

		require.Contains(t, release.sortedNames(), want, "from %q", name)
	}
}

// And everything that is not the interpreter goes under DATA, which is the
// folder the interpreter walks into by itself when the one it started in has
// no database. Nothing in the release says which layout it is.
func TestEverythingButTheInterpreterGoesUnderData(t *testing.T) {
	release, err := NextDAADRelease(someDatabase(), Options{
		Language: language.LanguageSpanish,
		Name:     "AO1",
		Charset:  make([]byte, charsetSize),
		Images:   map[int][]byte{3: pcx(t, nextPaperWidth, 32, 7)},
		Loading:  pcx(t, nextWideWidth, 32, 11),
	})
	require.NoError(t, err)

	for _, f := range release.Files() {
		if f.Name == "AO1.NEX" {
			continue
		}

		require.True(t, strings.HasPrefix(f.Name, "DATA/"), "%s is loose", f.Name)
	}
}
