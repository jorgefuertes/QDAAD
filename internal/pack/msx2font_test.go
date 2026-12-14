package pack

import (
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/runtime"
	"github.com/stretchr/testify/require"
)

// someCharset is a character set where every glyph says which one it is: the
// first row of glyph n is n, so a glyph that moved can be found again.
func someCharset() []byte {
	out := make([]byte, charsetSize)
	for glyph := range 256 {
		out[glyph*8] = byte(glyph)
	}

	return out
}

// The glue is nine bytes and they are the kit's.
//
// It is written here rather than embedded because thirteen bytes of somebody
// else's file is a dependency for nothing — but the thirteen are in the
// checkout, so what the file says is what this has to say.
func TestTheGlueIsTheChunkTheKitShips(t *testing.T) {
	companions, err := runtime.Companions(runtime.MSX2)
	require.NoError(t, err)

	theirs, carried := companions[msx2GlueName]
	require.True(t, carried, "%s is not embedded", msx2GlueName)
	require.Len(t, theirs, 13, "the whole file is a magic and one chunk")
	require.Equal(t, msx2Magic, string(theirs[:4]))

	require.Equal(t, theirs[4:], msx2FixedImage(msx2FontBelowScreen),
		"our glue is not the one the engine was given")
}

// The first sixteen glyphs are not drawn and the rest are moved sixteen places.
//
// It is the one piece of arithmetic in the character set and the one nobody
// would arrive at twice by accident, so it is pinned by where a glyph lands
// rather than by the bytes of the whole: glyph 16 at the very start, the first
// half shifted back, the second half shifted on.
func TestTheGlyphsAreWhereTheRotationPutsThem(t *testing.T) {
	bitmap := msx2FontBitmap(someCharset())

	require.Len(t, bitmap, msx2FontWidth*msx2FontHeight)

	// Where a glyph's first row of pixels begins, as the bitmap is laid out:
	// thirty-two glyphs to a row of characters, eight pixel rows each.
	at := func(slot int) int {
		return (slot/32)*8*msx2FontWidth + (slot%32)*8
	}

	// The first row of glyph n is the byte n, so the eight pixels of it are
	// the bits of n. Reading them back says which glyph landed there.
	glyphAt := func(slot int) byte {
		var out byte

		for bit := range 8 {
			if bitmap[at(slot)+bit] != 0 {
				out |= 1 << (7 - bit)
			}
		}

		return out
	}

	require.Equal(t, byte(16), glyphAt(0), "glyph 16 does not start the bitmap")
	require.Equal(t, byte(17), glyphAt(1))
	require.Equal(t, byte(127), glyphAt(111), "the first half does not end where it should")

	// And the second half, which is moved the other way: glyph 128 lands
	// sixteen slots past where it would have.
	require.Equal(t, byte(128), glyphAt(144))
	require.Equal(t, byte(255), glyphAt(271))

	// The gap between the two halves is blank, and so are the control codes
	// that were left out.
	for slot := 112; slot < 144; slot++ {
		require.Zero(t, glyphAt(slot), "slot %d should be empty", slot)
	}
}

// A release carries the stock character set when the source asks for none,
// which is the file every DAAD build of every machine uses.
func TestACharsetIsBuiltAndItIsTheStockOneByDefault(t *testing.T) {
	companions, err := runtime.Companions(runtime.MSX2)
	require.NoError(t, err)

	stock, err := msx2Charset(nil, companions)
	require.NoError(t, err)

	require.Equal(t, msx2Magic, string(stock[:4]))

	// Three parts: the first half, the glue, the second half — and the glue
	// is the join, so it has to be in the middle and once.
	glue := msx2FixedImage(msx2FontBelowScreen)
	require.Equal(t, 1, countBytes(stock, glue), "the glue is not in there exactly once")

	// And a source with its own font gets its own font.
	ours, err := msx2Charset(someCharset(), companions)
	require.NoError(t, err)
	require.NotEqual(t, stock, ours)

	// A .CHR that is not one is refused rather than drawn as noise.
	_, err = msx2Charset(make([]byte, 100), companions)
	require.ErrorContains(t, err, "a charset is 2048 bytes")
}

// countBytes is how many times a run appears, without overlaps.
func countBytes(haystack, needle []byte) int {
	count, at := 0, 0

	for {
		found := indexBytes(haystack[at:], needle)
		if found < 0 {
			return count
		}

		count++
		at += found + len(needle)
	}
}

func indexBytes(haystack, needle []byte) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if string(haystack[i:i+len(needle)]) == string(needle) {
			return i
		}
	}

	return -1
}

// The font is a file the engine opens by name, so a release has to carry it
// under that name and the right one.
func TestAReleaseCarriesItsFont(t *testing.T) {
	release, err := MSX2Release(someDatabase(), Options{
		Language: language.LanguageSpanish, Name: "AO", Subtarget: msx2Subtarget,
	})
	require.NoError(t, err)

	names := make([]string, 0, len(release.Files()))
	for _, f := range release.Files() {
		names = append(names, f.Name)
	}

	require.Equal(t, []string{msx2Interpreter, msx2Database, msx2Font}, names)
}

// The other eleven screens compile and do not package, and the whole point of
// saying so here is that the alternative is silent: the files would come out
// named for screen 8 and the header would ask for another one, which is an
// interpreter that starts and stops without printing anything.
func TestAReleaseIsOneScreenOnly(t *testing.T) {
	for _, sub := range []string{"", "5_6", "8_8", "12_8"} {
		_, err := MSX2Release(someDatabase(), Options{
			Language: language.LanguageSpanish, Name: "AO", Subtarget: sub,
		})
		require.ErrorContains(t, err, "-s "+msx2Subtarget, "subtarget %q", sub)
	}

	// And the one that does, however it was spelled on the command line.
	_, err := MSX2Release(someDatabase(), Options{
		Language: language.LanguageSpanish, Name: "AO", Subtarget: "8_6",
	})
	require.NoError(t, err)
}
