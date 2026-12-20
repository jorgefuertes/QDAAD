package pack

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/runtime"
	"github.com/stretchr/testify/require"
)

// A ZX-Uno release is the tape and the files that go beside it on the card.
func TestAZXUnoReleaseIsATapeAndTheCardFilesBesideIt(t *testing.T) {
	r, err := ZXRelease(someDatabase(), "uno", Options{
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
	require.Equal(t, []string{"AO.tap", "001.ZXU", "017.ZXU", "0.XMB"}, names)
}

// The tape is the ZX-Uno interpreter's and not the 48K's or esxDOS's.
//
// It is worth a test of its own because nothing downstream would say: the three
// tapes are the same shape, load at the same addresses and start the same way,
// so a release built around the wrong one is a tape that loads and then shows
// its drawings in the wrong mode, or cannot find one at all. What tells them
// apart is the mould each builds its filenames from — ".ZXU" at 0x05D0 here,
// ".ZX" at 0x03AA there, and the 48K carrying neither.
func TestAZXUnoTapeCarriesTheZXUnoInterpreter(t *testing.T) {
	r, err := ZXRelease(someDatabase(), "uno", Options{
		Language: language.LanguageSpanish, Name: "AO",
	})
	require.NoError(t, err)

	tape, err := r.Single()
	require.NoError(t, err, "with no pictures and no texts, the release is just the tape")

	require.True(t, bytes.Contains(tape.Body, []byte("UTO"+zxunoPictureSuffix)),
		"the tape does not carry the interpreter that opens hicolour pictures")

	// And neither of the other two does, which is what makes the check above
	// mean anything. esxDOS is the one that would pass a looser test: its mould
	// is this one without the U.
	plain, err := ZX48(someDatabase(), Options{
		Language: language.LanguageSpanish, Name: "AO",
	})
	require.NoError(t, err)
	require.False(t, bytes.Contains(plain, []byte("UTO"+zxunoPictureSuffix)))

	card, err := ZXRelease(someDatabase(), "esxdos", Options{
		Language: language.LanguageSpanish, Name: "AO",
	})
	require.NoError(t, err)

	esxdos, err := card.Single()
	require.NoError(t, err)
	require.False(t, bytes.Contains(esxdos.Body, []byte("UTO"+zxunoPictureSuffix)))
}

// The pictures are not on the tape, however many there are.
//
// This is the split the whole target rests on: the tape is the same bytes
// whether the adventure has two drawings or forty, because none of them travel
// in memory. Carry one by accident and the index says a picture is somewhere it
// is not.
func TestAZXUnoTapeIsTheSameWithPicturesAndWithout(t *testing.T) {
	opts := Options{Language: language.LanguageSpanish, Name: "AO"}

	bare, err := ZXRelease(someDatabase(), "uno", opts)
	require.NoError(t, err)

	opts.Images = map[int][]byte{}
	for n := range 40 {
		opts.Images[n] = someScreen(96, byte(n)|1)
	}

	full, err := ZXRelease(someDatabase(), "uno", opts)
	require.NoError(t, err)

	require.Equal(t, bare.Files()[0].Body, full.Files()[0].Body,
		"the pictures reached the tape")

	// And every one of them is there as a file. A 48K drops whatever does not
	// fit between the database and the graphics stub, and forty screens never
	// would; here there is nothing to run out of.
	require.Len(t, full.Files(), 1+len(opts.Images))
}

// Like esxDOS and unlike a 48K tape, it takes xmessages: the card is a
// filesystem, which is the one thing a 48K lacks.
func TestAZXUnoReleaseTakesXMessagesWhereA48KCannot(t *testing.T) {
	opts := Options{
		Language:  language.LanguageSpanish,
		Name:      "AO",
		XMessages: []byte("some text\xF5"),
	}

	_, err := ZXRelease(someDatabase(), "48k", opts)
	require.ErrorContains(t, err, "no disk to read xmessages from")

	r, err := ZXRelease(someDatabase(), "uno", opts)
	require.NoError(t, err)

	last := r.Files()[len(r.Files())-1]
	require.Equal(t, zxunoXMessages, last.Name)
	require.Equal(t, opts.XMessages, last.Body,
		"anything in front of the first message puts every offset out by that much")
}

// A drawing taken out of a tree stops being on the card.
//
// The interpreter opens 017.ZXU by name, so a stale file is played as readily
// as a fresh one: a release that left them behind would go on showing a drawing
// the adventure no longer has. ZXUNO.BAT clears them too.
func TestARebuiltZXUnoReleaseClearsTheDrawingsItNoLongerHas(t *testing.T) {
	dir := t.TempDir()

	opts := Options{
		Language: language.LanguageSpanish,
		Name:     "AO",
		Images:   map[int][]byte{1: someScreen(96, 0xFF), 17: someScreen(96, 0x0F)},
	}

	before, err := ZXRelease(someDatabase(), "uno", opts)
	require.NoError(t, err)

	_, err = before.WriteDir(dir)
	require.NoError(t, err)

	// Something of the player's own, which is not ours to delete: the card holds
	// the saved games on the same root.
	save := filepath.Join(dir, "PLACEHOLD.SAV")
	require.NoError(t, os.WriteFile(save, []byte("a game in progress"), 0o644))

	opts.Images = map[int][]byte{1: someScreen(96, 0xFF)}

	after, err := ZXRelease(someDatabase(), "uno", opts)
	require.NoError(t, err)

	cleared, err := after.WriteDir(dir)
	require.NoError(t, err)
	require.Equal(t, []string{zxunoPictureName(17)}, cleared)

	require.NoFileExists(t, filepath.Join(dir, zxunoPictureName(17)))
	require.FileExists(t, filepath.Join(dir, zxunoPictureName(1)))
	require.FileExists(t, save, "a saved game is not a stale picture")
	require.FileExists(t, filepath.Join(dir, "AO.tap"),
		"the tape is written to somebody's card and is not this release's to clear")
}

// A picture is the geometry, the palette, and then the screen twice.
//
// The numbers are SCRMAKER's, which script/compare-scrmaker.sh holds the whole
// file against; what is checked here is the arithmetic that harness cannot run
// without fpc.
func TestAZXUnoPictureIsTheGeometryThePaletteAndTheScreenTwice(t *testing.T) {
	// Every byte says where it came from, which is what makes a stride read
	// wrong visible rather than merely wrong.
	screen := make([]byte, screenSize)
	for i := range screen {
		screen[i] = byte(i*7%251 + 1)
	}

	got, err := zxunoPicture(screen, 96)
	require.NoError(t, err)

	rows := 96 / 8
	block := rows * 8 * bytesWide

	require.Equal(t, []byte{
		canvasWidth / 8, byte(rows), canvasWidth / 6,
		zxunoPaletteFirst, zxunoPaletteLast,
		0, zxunoTopOfScreen,
		byte(block), byte(block >> 8),
	}, got[:zxunoPictureHeader])

	require.Len(t, got, zxunoPictureHeader+zxunoPaletteSize+block*2,
		"9 bytes of geometry, 64 of palette, and the pixels and attributes alike")

	// The pixels are the file's whole difficulty: a Spectrum keeps the eight
	// scanlines of a character row 256 bytes apart, and this is where each of
	// them has to land.
	pixels := got[zxunoPictureHeader+zxunoPaletteSize:][:block]

	for y := range rows * 8 {
		from := (y>>6)*2048 + (y&7)*256 + ((y>>3)&7)*bytesWide
		at := y * bytesWide

		require.Equal(t, screen[from:from+bytesWide], pixels[at:at+bytesWide],
			"scanline %d of character row %d", y%8, y/8)
	}
}

// The attributes are the cell's colour given to each of its eight scanlines.
//
// This is the one thing about the format that is a decision of ours rather than
// a reading of the reference's: SCRMAKER is handed a hicolour screen and does
// not know how one is made, so there is nothing to hold this against but the
// property itself. The eight runs of a character row have to be equal to one
// another and to the row's own attributes, or the drawing comes out striped.
func TestAZXUnoPictureGivesEveryScanlineTheColourOfItsCell(t *testing.T) {
	screen := make([]byte, screenSize)
	for i := screenSize - scrAttributes; i < screenSize; i++ {
		screen[i] = byte(i)
	}

	rows := 12

	got, err := zxunoPicture(screen, rows*8)
	require.NoError(t, err)

	block := rows * 8 * bytesWide
	attributes := got[zxunoPictureHeader+zxunoPaletteSize+block:]

	for row := range rows {
		want := screen[screenSize-scrAttributes+row*bytesWide:][:bytesWide]

		for line := range 8 {
			at := (row*8 + line) * bytesWide

			require.Equal(t, want, attributes[at:at+bytesWide],
				"scanline %d of character row %d does not carry its cell's colour", line, row)
		}
	}
}

// The palette in the file is the one the interpreter is going to be running.
//
// The table is written out in zxunoimages.go rather than read at pack time, so
// this is what keeps the copy honest: it reads the 64 bytes live out of both
// interpreters and holds the file's against them. An interpreter update that
// moved a colour fails here, where it says so, instead of in ZEsarUX, where it
// says a drawing looks wrong.
func TestAZXUnoPictureCarriesTheInterpretersOwnPalette(t *testing.T) {
	// 0x0577 in the file, which is 0x6577 in memory: the address the start-up
	// code loads from. See zxunoPalette.
	const paletteAt = 0x0577

	got, err := zxunoPicture(someScreen(96, 0xFF), 96)
	require.NoError(t, err)

	inFile := got[zxunoPictureHeader:][:zxunoPaletteSize]

	for _, lang := range []language.Language{language.LanguageEnglish, language.LanguageSpanish} {
		name, body, err := runtime.Interpreter(runtime.ZXUno, lang)
		require.NoError(t, err)
		require.Greater(t, len(body), paletteAt+zxunoPaletteSize)

		require.Equal(t, body[paletteAt:paletteAt+zxunoPaletteSize], inFile,
			"%s does not carry the palette this writes", name)
	}
}

// A bright cell stays bright.
//
// Bit 6 of an attribute is BRIGHT on a Spectrum and the CLUT selector under
// ULAplus, and zxunoPalette is the table that makes those the same thing. A
// converter that masked the bit, or shifted the attribute into another CLUT,
// would pass every other test here and come out of the emulator with the art in
// the wrong colours.
func TestAZXUnoPictureLeavesBrightAlone(t *testing.T) {
	screen := make([]byte, screenSize)

	const (
		plain  = 0x07 // white on black
		bright = 0x47 // the same, bright
	)

	for i := screenSize - scrAttributes; i < screenSize; i++ {
		screen[i] = plain
		if i%2 == 0 {
			screen[i] = bright
		}
	}

	got, err := zxunoPicture(screen, 8)
	require.NoError(t, err)

	attributes := got[zxunoPictureHeader+zxunoPaletteSize+bytesWide*8:]

	for i, b := range attributes {
		want := byte(plain)
		if (screenSize-scrAttributes+i%bytesWide)%2 == 0 {
			want = bright
		}

		require.Equal(t, want, b, "attribute %d lost its CLUT", i)
	}
}

// A picture is as tall as it is, unless a height is asked for.
//
// Zero is the useful answer and the reference has no way of giving it: SCRMAKER
// crops every drawing in a build to one height, which is the wrong number for
// an adventure whose drawings are not all the same size. See pictureLines.
func TestAZXUnoPictureIsAsTallAsItNeeds(t *testing.T) {
	short, err := zxunoPicture(someScreen(24, 0xFF), 0)
	require.NoError(t, err)
	require.Equal(t, byte(3), short[1], "three character rows, which is all it has")

	tall, err := zxunoPicture(someScreen(24, 0xFF), 96)
	require.NoError(t, err)
	require.Equal(t, byte(12), tall[1], "the height asked for, blank rows and all")

	require.Greater(t, len(tall), len(short))

	// A screen with nothing in it still carries a row, because that is the
	// least the format can say.
	empty, err := zxunoPicture(make([]byte, screenSize), 0)
	require.NoError(t, err)
	require.Equal(t, byte(1), empty[1])
}

// The block size in the header is the length of each block and not of both.
//
// Worth its own test because it is the one field a reader cannot work out for
// itself and the one an off-by-two would halve: the interpreter reads the
// pixels by it and then the attributes by it again, so getting it wrong puts
// the colours into the picture or the picture into the colours.
func TestAZXUnoPictureSaysHowLongOneBlockIs(t *testing.T) {
	for _, lines := range []int{8, 96, 192} {
		got, err := zxunoPicture(someScreen(lines, 0xFF), lines)
		require.NoError(t, err)

		block := int(got[7]) | int(got[8])<<8

		require.Equal(t, lines*bytesWide, block, "%d lines", lines)
		require.Len(t, got, zxunoPictureHeader+zxunoPaletteSize+block*2)
	}
}

func TestAZXUnoPictureThatIsNotAScreenIsRefused(t *testing.T) {
	_, err := zxunoPicture(make([]byte, 1000), 0)
	require.ErrorContains(t, err, "a Spectrum screen is 6912 bytes, not 1000")

	_, err = zxunoPicture(make([]byte, screenSize), 97)
	require.ErrorContains(t, err, "a multiple of 8, not 97")
}

// The name is the number, three digits, which is the mould the interpreter
// writes over rather than anything of ours.
func TestAZXUnoPictureIsNamedAfterItsNumber(t *testing.T) {
	for number, want := range map[int]string{0: "000.ZXU", 7: "007.ZXU", 118: "118.ZXU"} {
		require.Equal(t, want, zxunoPictureName(number), fmt.Sprintf("picture %d", number))
	}
}
