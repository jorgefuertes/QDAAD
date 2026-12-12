package pack

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/stretchr/testify/require"
)

// someScreen is a Spectrum screen with something in it, down to the row asked
// for, so that pictureLines has a height to find.
func someScreen(lines int, fill byte) []byte {
	screen := make([]byte, screenSize)

	for y := range lines {
		at := (y>>6)*2048 + (y&7)*256 + ((y>>3)&7)*bytesWide
		for x := range bytesWide {
			screen[at+x] = fill
		}
	}

	for i := screenSize - scrAttributes; i < screenSize; i++ {
		screen[i] = 0x47
	}

	return screen
}

// An esxDOS release is the tape and the files that go beside it on the card.
func TestAnESXDOSReleaseIsATapeAndTheCardFilesBesideIt(t *testing.T) {
	r, err := ZXRelease(someDatabase(), "esxdos", Options{
		Language:  language.LanguageSpanish,
		Name:      "AO",
		Images:    map[int][]byte{1: someScreen(96, 0xFF), 17: someScreen(96, 0x0F)},
		XMessages: []byte("some text\xF5"),
	})
	require.NoError(t, err)

	names := make([]string, 0, len(r.Files()))
	for _, f := range r.Files() {
		names = append(names, f.Name)
	}

	// In number order, and the texts last, under the name the interpreter has
	// built into it.
	require.Equal(t, []string{"AO.tap", "001.ZX", "017.ZX", "0.XMB"}, names)
}

// The tape is the esxDOS interpreter's and not the 48K's.
//
// It is worth a test of its own because nothing downstream would say: the two
// tapes are the same shape, load at the same addresses and start the same way,
// so a release built around the wrong one is a tape that loads and then cannot
// find a single drawing. What tells them apart is the mould the esxDOS one
// builds its filenames from, at 0x03AA, which the 48K interpreter has no use
// for and does not carry.
func TestAnESXDOSTapeCarriesTheESXDOSInterpreter(t *testing.T) {
	r, err := ZXRelease(someDatabase(), "esxdos", Options{
		Language: language.LanguageSpanish, Name: "AO",
	})
	require.NoError(t, err)

	tape, err := r.Single()
	require.NoError(t, err, "with no pictures and no texts, the release is just the tape")

	require.True(t, bytes.Contains(tape.Body, []byte("UTO"+esxdosPictureSuffix)),
		"the tape does not carry the interpreter that opens pictures from the card")

	// And the 48K's tape does not, which is what makes the check above mean
	// anything.
	plain, err := ZX48(someDatabase(), Options{
		Language: language.LanguageSpanish, Name: "AO",
	})
	require.NoError(t, err)
	require.False(t, bytes.Contains(plain, []byte("UTO"+esxdosPictureSuffix)))
}

// The pictures are not on the tape, however many there are.
//
// This is the split the whole target rests on: the tape is the same bytes
// whether the adventure has two drawings or forty, because none of them travel
// in memory. Carry one by accident and the index says a picture is somewhere it
// is not.
func TestAnESXDOSTapeIsTheSameWithPicturesAndWithout(t *testing.T) {
	opts := Options{Language: language.LanguageSpanish, Name: "AO"}

	bare, err := ZXRelease(someDatabase(), "esxdos", opts)
	require.NoError(t, err)

	opts.Images = map[int][]byte{}
	for n := range 40 {
		opts.Images[n] = someScreen(96, byte(n)|1)
	}

	full, err := ZXRelease(someDatabase(), "esxdos", opts)
	require.NoError(t, err)

	require.Equal(t, bare.Files()[0].Body, full.Files()[0].Body,
		"the pictures reached the tape")

	// And every one of them is there as a file. A 48K drops whatever does not
	// fit between the database and the graphics stub, and forty screens never
	// would; here there is nothing to run out of.
	require.Len(t, full.Files(), 1+len(opts.Images))
}

// Unlike a 48K tape, it takes xmessages: the card is a filesystem, which is the
// one thing a 48K lacks and the reason it has to refuse them.
func TestAnESXDOSReleaseTakesXMessagesWhereA48KCannot(t *testing.T) {
	opts := Options{
		Language:  language.LanguageSpanish,
		Name:      "AO",
		XMessages: []byte("some text\xF5"),
	}

	_, err := ZXRelease(someDatabase(), "48k", opts)
	require.ErrorContains(t, err, "no disk to read xmessages from")

	r, err := ZXRelease(someDatabase(), "esxdos", opts)
	require.NoError(t, err)

	last := r.Files()[len(r.Files())-1]
	require.Equal(t, esxdosXMessages, last.Name)
	require.Equal(t, opts.XMessages, last.Body,
		"anything in front of the first message puts every offset out by that much")
}

// A picture is the geometry and then the screen, unwoven.
//
// The numbers are SCRMAKER's, which script/compare-scrmaker.sh holds the whole
// file against; what is checked here is the arithmetic that harness cannot run
// without fpc.
func TestAnESXDOSPictureIsTheGeometryAndThenTheScreenUnwoven(t *testing.T) {
	// Every byte says where it came from, which is what makes a stride read
	// wrong visible rather than merely wrong.
	screen := make([]byte, screenSize)
	for i := range screen {
		screen[i] = byte(i*7%251 + 1)
	}

	got, err := esxdosPicture(screen, 96)
	require.NoError(t, err)

	rows := 96 / 8
	attributes := rows * bytesWide

	require.Equal(t, []byte{
		canvasWidth / 8, byte(rows), canvasWidth / 6, 0, esxdosTopOfScreen,
		byte(attributes), byte(attributes >> 8),
	}, got[:esxdosPictureHeader])

	require.Len(t, got, esxdosPictureHeader+attributes+attributes*8,
		"7 bytes of geometry, the attributes, and eight scanlines a character row")

	// The attributes are one run, taken from where they sit.
	require.Equal(t,
		screen[screenSize-scrAttributes:screenSize-scrAttributes+attributes],
		got[esxdosPictureHeader:esxdosPictureHeader+attributes])

	// And the pixels are the file's whole difficulty: a Spectrum keeps the
	// eight scanlines of a character row 256 bytes apart, and this is where
	// each of them has to land.
	pixels := got[esxdosPictureHeader+attributes:]

	// The file is in scanline order and the screen is not: what moves is the
	// place each one is read from.
	for y := range rows * 8 {
		from := (y>>6)*2048 + (y&7)*256 + ((y>>3)&7)*bytesWide
		at := y * bytesWide

		require.Equal(t, screen[from:from+bytesWide], pixels[at:at+bytesWide],
			"scanline %d of character row %d", y%8, y/8)
	}
}

// A picture is as tall as it is, unless a height is asked for.
//
// Zero is the useful answer and the reference has no way of giving it: SCRMAKER
// crops every drawing in a build to one height, which is the wrong number for
// an adventure whose drawings are not all the same size. See pictureLines.
func TestAnESXDOSPictureIsAsTallAsItNeeds(t *testing.T) {
	short, err := esxdosPicture(someScreen(24, 0xFF), 0)
	require.NoError(t, err)
	require.Equal(t, byte(3), short[1], "three character rows, which is all it has")

	tall, err := esxdosPicture(someScreen(24, 0xFF), 96)
	require.NoError(t, err)
	require.Equal(t, byte(12), tall[1], "the height asked for, blank rows and all")

	require.Greater(t, len(tall), len(short))

	// A screen with nothing in it still carries a row, because that is the
	// least the format can say.
	empty, err := esxdosPicture(make([]byte, screenSize), 0)
	require.NoError(t, err)
	require.Equal(t, byte(1), empty[1])
}

func TestAnESXDOSPictureThatIsNotAScreenIsRefused(t *testing.T) {
	_, err := esxdosPicture(make([]byte, 1000), 0)
	require.ErrorContains(t, err, "a Spectrum screen is 6912 bytes, not 1000")

	_, err = esxdosPicture(make([]byte, screenSize), 97)
	require.ErrorContains(t, err, "a multiple of 8, not 97")
}

// A drawing taken out of a tree stops being on the card.
//
// The interpreter opens 017.ZX by name, so a stale file is played as readily as
// a fresh one: a release that left them behind would go on showing a drawing
// the adventure no longer has. ZXESXDOS.BAT clears them too.
func TestARebuiltESXDOSReleaseClearsTheDrawingsItNoLongerHas(t *testing.T) {
	dir := t.TempDir()

	opts := Options{
		Language: language.LanguageSpanish,
		Name:     "AO",
		Images:   map[int][]byte{1: someScreen(96, 0xFF), 17: someScreen(96, 0x0F)},
	}

	before, err := ZXRelease(someDatabase(), "esxdos", opts)
	require.NoError(t, err)

	_, err = before.WriteDir(dir)
	require.NoError(t, err)

	// Something of the player's own, which is not ours to delete: esxDOS keeps
	// the saved games on the same card, under the names at 0x0391.
	save := filepath.Join(dir, "PLACEHOLD.SAV")
	require.NoError(t, os.WriteFile(save, []byte("a game in progress"), 0o644))

	opts.Images = map[int][]byte{1: someScreen(96, 0xFF)}

	after, err := ZXRelease(someDatabase(), "esxdos", opts)
	require.NoError(t, err)

	cleared, err := after.WriteDir(dir)
	require.NoError(t, err)
	require.Equal(t, []string{esxdosPictureName(17)}, cleared)

	require.NoFileExists(t, filepath.Join(dir, esxdosPictureName(17)))
	require.FileExists(t, filepath.Join(dir, esxdosPictureName(1)))
	require.FileExists(t, save, "a saved game is not a stale picture")
	require.FileExists(t, filepath.Join(dir, "AO.tap"),
		"the tape is written to somebody's card and is not this release's to clear")
}

// The name is the number, three digits, which is the mould the interpreter
// writes over rather than anything of ours.
func TestAnESXDOSPictureIsNamedAfterItsNumber(t *testing.T) {
	for number, want := range map[int]string{0: "000.ZX", 7: "007.ZX", 118: "118.ZX"} {
		require.Equal(t, want, esxdosPictureName(number), fmt.Sprintf("picture %d", number))
	}
}
