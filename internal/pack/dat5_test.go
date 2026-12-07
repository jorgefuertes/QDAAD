package pack

import (
	"encoding/binary"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/zx0"
	"github.com/stretchr/testify/require"
)

// The archive ADP reads, which is the one a release carries.
//
// What this is held against is script/compare-dmg.sh: it hands the archive to
// ADP's own dmg tool, which decodes every entry and extracts every picture, and
// compares those against what dmg itself writes from the same pixels. The
// header and the table are compared as bytes there; the streams are not, for
// the reason compare-zx0 gives — two shortest paths of equal cost are both
// right.

func TestTheDAT5HeaderSaysWhatIsInIt(t *testing.T) {
	archive, err := stDAT5Archive(map[int][]byte{
		7:  stFixture(t, stCanvasWidth, stCanvasHeight, 16, func(x, y int) int { return x / 20 }),
		44: stFixture(t, stCanvasWidth, stCanvasHeight, 2, func(x, y int) int { return y / 50 }),
	}, nil, imageLines, nil)
	require.NoError(t, err)

	require.Equal(t, []byte{'D', 'A', 'T', 0x00, 0x00, 0x05}, archive[0:6])
	require.Equal(t, stCanvasWidth, int(binary.BigEndian.Uint16(archive[0x06:])))
	require.Equal(t, stCanvasHeight, int(binary.BigEndian.Uint16(archive[0x08:])))
	require.Equal(t, 7, int(binary.BigEndian.Uint16(archive[0x0A:])), "the first picture")
	require.Equal(t, 44, int(binary.BigEndian.Uint16(archive[0x0C:])), "and the last")
	require.Equal(t, byte(dat5PlanarST.mode), archive[0x0E], "four planes in the Atari's word order")
	require.Equal(t, byte(0), archive[0x0F])
}

// The table runs from the first picture to the last, which is what makes this
// container smaller than the classic one for the same drawings: an adventure
// whose illustrations start at location 7 writes no entries for 0 to 6, where
// the classic archive always writes 256 slots of 48 bytes.
func TestTheDAT5TableRunsFromTheFirstPictureToTheLast(t *testing.T) {
	pictures := map[int][]byte{
		7:  stFixture(t, stCanvasWidth, stCanvasHeight, 4, func(x, y int) int { return x / 80 }),
		9:  stFixture(t, stCanvasWidth, stCanvasHeight, 4, func(x, y int) int { return y / 50 }),
		44: stFixture(t, stCanvasWidth, stCanvasHeight, 2, func(x, y int) int { return 1 }),
	}

	archive, err := stDAT5Archive(pictures, nil, imageLines, nil)
	require.NoError(t, err)

	entries := 44 - 7 + 1
	data := stDAT5Header + entries*stDAT5Entry

	entry := func(n int) []byte {
		return archive[stDAT5Header+(n-7)*stDAT5Entry:][:stDAT5Entry]
	}

	require.Equal(t, data, int(binary.BigEndian.Uint32(entry(7))),
		"the first picture is right behind the table")
	require.Zero(t, binary.BigEndian.Uint32(entry(8)), "and 8 has no picture")
	require.NotZero(t, binary.BigEndian.Uint32(entry(9)))
	require.NotZero(t, binary.BigEndian.Uint32(entry(44)))

	// Every offset and length lands inside the file, and every picture is
	// where the one before it ended.
	at := data

	for _, n := range []int{7, 9, 44} {
		require.Equal(t, at, int(binary.BigEndian.Uint32(entry(n))), "picture %d", n)

		size := int(binary.BigEndian.Uint32(entry(n)[0x04:]))
		require.Positive(t, size)

		at += size
	}

	require.Equal(t, len(archive), at, "and the last one ends at the end of the file")
}

// An entry says what the picture is and where it goes.
func TestADAT5EntryDescribesItsPicture(t *testing.T) {
	archive, err := stDAT5Archive(map[int][]byte{
		3: stFixture(t, stCanvasWidth, stCanvasHeight, 16, func(x, y int) int { return x / 20 }),
	}, nil, imageLines, nil)
	require.NoError(t, err)

	entry := archive[stDAT5Header:][:stDAT5Entry]

	require.Equal(t, byte(stDAT5Image), entry[0x08])
	require.Equal(t, byte(stDAT5Depth), entry[0x09], "four bits a pixel")

	flags := binary.BigEndian.Uint16(entry[0x0A:])
	require.NotZero(t, flags&stDAT5ZX0, "a picture of bands compresses")
	require.Zero(t, flags&stDAT5Floating, "fixed, so it is drawn where X and Y say")
	require.Zero(t, flags&stDAT5Buffered)

	require.Zero(t, binary.BigEndian.Uint16(entry[0x0C:]), "X")
	require.Zero(t, binary.BigEndian.Uint16(entry[0x0E:]), "Y")
	require.Equal(t, stCanvasWidth, int(binary.BigEndian.Uint16(entry[0x10:])))
	require.Equal(t, imageLines, int(binary.BigEndian.Uint16(entry[0x12:])))
	require.Equal(t, byte(0), entry[0x14], "the first palette entry")
	require.Equal(t, byte(stColours-1), entry[0x15], "and the last")
}

// The palette is plain RGB, three bytes a colour, with none of the nibble
// turning the classic archive's ST words need: four bits doubled into a byte,
// which is the inverse of what ADP does on the way in.
func TestTheDAT5PaletteIsPlainRGB(t *testing.T) {
	// Black first and white last, which is where the reduction puts them.
	colours := make([][3]byte, 16)
	colours[0] = [3]byte{0x00, 0x00, 0x00}
	colours[15] = [3]byte{0xFF, 0xFF, 0xFF}

	for i := 1; i < 15; i++ {
		colours[i] = [3]byte{byte(i * 16), byte(i * 16), byte(i * 16)}
	}

	archive, err := stDAT5Archive(map[int][]byte{
		3: stPalettedFixture(t, colours, func(x, y int) int { return (x / 20) % 16 }),
	}, nil, imageLines, nil)
	require.NoError(t, err)

	at := int(binary.BigEndian.Uint32(archive[stDAT5Header:]))
	palette := archive[at : at+stColours*3]

	require.Equal(t, []byte{0x00, 0x00, 0x00}, palette[0:3], "black")
	require.Equal(t, []byte{0xFF, 0xFF, 0xFF}, palette[15*3:16*3], "white")

	// And nothing in between is a stray value: every byte is a nibble doubled.
	for i, b := range palette {
		require.Equal(t, b>>4, b&0x0F, "byte %d of the palette is %02X", i, b)
	}
}

// The pixels are the Atari's own screen layout and nothing is regrouped, which
// is the whole difference from the classic archive: there the four planes are
// rearranged eight pixels at a time, and here they go in as the chip reads them.
func TestTheDAT5PixelsAreTheScreenAsItIs(t *testing.T) {
	picture := stFixture(t, stCanvasWidth, stCanvasHeight, 2,
		func(x, y int) int { return (x + y) % 2 })

	archive, err := stDAT5Archive(map[int][]byte{3: picture}, nil, imageLines, nil)
	require.NoError(t, err)

	entry := archive[stDAT5Header:][:stDAT5Entry]
	at := int(binary.BigEndian.Uint32(entry))
	size := int(binary.BigEndian.Uint32(entry[0x04:]))
	pixels := archive[at+stColours*3 : at+size]

	palette, screen, err := stCanvas(picture)
	require.NoError(t, err)
	require.NotZero(t, palette[stWhite], "the reduction ran")

	want := stPlanar(screen)[:imageLines*stBytesPerLine]

	if binary.BigEndian.Uint16(entry[0x0A:])&stDAT5ZX0 != 0 {
		require.Equal(t, zx0.Compress(want), pixels)
	} else {
		require.Equal(t, want, pixels)
	}

	// Either way it is the size the mode says: sixteen pixels to four plane
	// words, every row of the window.
	require.Len(t, want, ((stCanvasWidth+15)/16)*imageLines*stPlanes*2)
}

// With no drawings the table still holds one entry, because ADP reads a last
// below a first as a broken file.
func TestAnEmptyDAT5StillHasAnEntry(t *testing.T) {
	archive, err := stDAT5Archive(nil, nil, 0, nil)
	require.NoError(t, err)

	require.Len(t, archive, stDAT5Header+stDAT5Entry)
	require.Zero(t, binary.BigEndian.Uint16(archive[0x0A:]), "the first")
	require.Zero(t, binary.BigEndian.Uint16(archive[0x0C:]), "and the last, the same one")
	require.Zero(t, binary.BigEndian.Uint32(archive[stDAT5Header:]), "with nothing behind it")
}

// A release carries DAT5, and --classic is what asks for the other one.
// The two are told apart by their first bytes, which is what ADP and the
// Atari's own interpreter each look at.
func TestAReleaseCarriesDAT5UnlessTheClassicIsAskedFor(t *testing.T) {
	pictures := map[int][]byte{
		3: stFixture(t, stCanvasWidth, stCanvasHeight, 4, func(x, y int) int { return x / 80 }),
	}

	archive := func(classic bool) []byte {
		release, err := STRelease(someDatabase(), Options{
			Language: language.LanguageSpanish,
			Name:     "AO",
			Images:   pictures,
			Lines:    imageLines,
			Classic:  classic,
		})
		require.NoError(t, err)

		for _, f := range release.Files() {
			if f.Name == stPictures {
				return f.Body
			}
		}

		t.Fatal("the release has no archive")

		return nil
	}

	require.Equal(t, []byte{'D', 'A', 'T', 0x00, 0x00, 0x05}, archive(false)[0:6],
		"what ADP reads")
	require.Equal(t, []byte{0x03, 0x00}, archive(true)[0:2],
		"and what DSTEI3.PRG reads")
}
