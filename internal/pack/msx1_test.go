package pack

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

// msx1VRAM reads a picture back the way the interpreter does, and hands back
// the two tables it would have blown into video memory.
//
// This is 0xB3F0 and 0xB417 of DMSXIEF3.BIN written out in Go: take the height
// from byte 0, divide it by eight, and then copy that many 256-byte blocks to
// 0x0000 and that many more to 0x2000. There being no oracle to diff the file
// against — see msx1images.go — the check this package can make is that what
// the machine would do with the file gets the picture back.
func msx1VRAM(t *testing.T, file []byte) (pattern, colour []byte) {
	t.Helper()

	require.NotEmpty(t, file)

	rows := int(file[0]) >> 3
	block := rows * msx1RowBytes

	require.Len(t, file, msx1PictureHeader+block*2,
		"the interpreter reads %d rows twice over and the file is not that long", rows)

	return file[msx1PictureHeader : msx1PictureHeader+block],
		file[msx1PictureHeader+block:]
}

// The header is the height in pixels, because that is what the interpreter
// divides by eight.
//
// Worth its own test because it is the one byte in the file and getting it
// wrong by a factor of eight is the easiest mistake here: the number every
// other format in this packager keeps is the row count, and this one keeps the
// pixels. 0xB1DF is three srl and not none.
func TestAnMSX1PictureKeepsItsHeightInPixels(t *testing.T) {
	for _, lines := range []int{8, 96, 192} {
		got, err := msx1Picture(someScreen(lines, 0xFF), lines)
		require.NoError(t, err)

		require.Equal(t, byte(lines), got[0], "%d lines", lines)

		pattern, colour := msx1VRAM(t, got)
		require.Len(t, pattern, lines/8*msx1RowBytes)
		require.Len(t, colour, len(pattern), "the two tables are the same size")
	}
}

// The pattern table is the screen with its interleaving undone, cell by cell.
//
// A Spectrum keeps the eight scanlines of a character row 256 bytes apart and a
// SCREEN 2 keeps a cell's eight bytes together, so this is where a stride read
// wrong lands a byte somewhere its value does not belong.
func TestAnMSX1PictureLaysTheScreenOutCellByCell(t *testing.T) {
	// Every byte says where it came from, which is what makes a stride read
	// wrong visible rather than merely wrong.
	screen := make([]byte, screenSize)
	for i := range screen {
		screen[i] = byte(i*7%251 + 1)
	}

	const lines = 96

	got, err := msx1Picture(screen, lines)
	require.NoError(t, err)

	pattern, _ := msx1VRAM(t, got)

	for row := range lines / 8 {
		for x := range bytesWide {
			for line := range msx1CellBytes {
				y := row*msx1CellBytes + line
				from := (y>>6)*2048 + (y&7)*256 + ((y>>3)&7)*bytesWide

				require.Equal(t, screen[from+x],
					pattern[row*msx1RowBytes+x*msx1CellBytes+line],
					"cell %d of row %d, scanline %d", x, row, line)
			}
		}
	}
}

// The colour table gives every scanline of a cell that cell's own pair.
//
// A SCREEN 2 asks for a colour per scanline and our drawings have one per cell,
// so the eight bytes of a cell are the same byte. It is the ZX-Uno's expansion
// again and it is exact for the same reason: the art only ever had the one
// colour there.
func TestAnMSX1PictureGivesEveryScanlineOfACellItsOwnColour(t *testing.T) {
	screen := make([]byte, screenSize)
	for i := screenSize - scrAttributes; i < screenSize; i++ {
		screen[i] = byte(i)
	}

	const rows = 12

	got, err := msx1Picture(screen, rows*8)
	require.NoError(t, err)

	_, colour := msx1VRAM(t, got)

	for row := range rows {
		for x := range bytesWide {
			want := msx1Colour(screen[screenSize-scrAttributes+row*bytesWide+x])

			for line := range msx1CellBytes {
				require.Equal(t, want, colour[row*msx1RowBytes+x*msx1CellBytes+line],
					"cell %d of row %d, scanline %d", x, row, line)
			}
		}
	}
}

// The ink goes in the high nibble and the paper in the low one.
//
// That is the VDP's order and not a choice, and getting it the wrong way round
// is a picture in its own colours inverted — which is the kind of thing that
// looks deliberate on a screenshot.
func TestAnMSX1ColourPutsTheInkInTheHighNibble(t *testing.T) {
	// White on black, not bright: ink 7 is grey here and paper 0 is black.
	require.Equal(t, byte(14<<4|1), msx1Colour(0x07))

	// And bright white on black, where the ink is the MSX's own white.
	require.Equal(t, byte(15<<4|1), msx1Colour(0x47))

	// Black on cyan, so that the paper is the one that moves.
	require.Equal(t, byte(1<<4|7), msx1Colour(0x05<<3))
}

// BRIGHT reaches a different colour, which is the whole of what the bit buys on
// a machine that has no such bit.
//
// A Spectrum has eight colours and a brightness; an MSX has fifteen colours and
// no brightness at all, so the bit has to become a different entry or it
// becomes nothing. The one that matters is white: plain white is the MSX's grey
// so that bright white has somewhere of its own, and a converter that mapped
// both to 15 would flatten every drawing's two whites into one.
func TestAnMSX1ColourSpendsBrightOnADifferentColour(t *testing.T) {
	for ink := range byte(8) {
		plain := msx1Colour(ink)
		lit := msx1Colour(ink | 0x40)

		// Black is the exception and is allowed to be: there is one black.
		if ink == 0 {
			require.Equal(t, plain, lit)

			continue
		}

		// Magenta and cyan are the two the MSX has only one of, so they are
		// allowed to stay put; the rest have to move.
		if ink == 3 || ink == 5 {
			continue
		}

		require.NotEqual(t, plain, lit, "ink %d spends BRIGHT on nothing", ink)
	}

	require.NotEqual(t, msx1Colour(0x07), msx1Colour(0x47),
		"the two whites came out the same colour")
}

// A picture is as tall as it is, unless a height is asked for.
func TestAnMSX1PictureIsAsTallAsItNeeds(t *testing.T) {
	short, err := msx1Picture(someScreen(24, 0xFF), 0)
	require.NoError(t, err)
	require.Equal(t, byte(24), short[0], "three character rows, which is all it has")

	tall, err := msx1Picture(someScreen(24, 0xFF), 96)
	require.NoError(t, err)
	require.Equal(t, byte(96), tall[0], "the height asked for, blank rows and all")

	require.Greater(t, len(tall), len(short))

	// A screen with nothing in it still carries a row, because that is the
	// least the format can say.
	empty, err := msx1Picture(make([]byte, screenSize), 0)
	require.NoError(t, err)
	require.Equal(t, byte(8), empty[0])
}

func TestAnMSX1PictureThatIsNotAScreenIsRefused(t *testing.T) {
	_, err := msx1Picture(make([]byte, 1000), 0)
	require.ErrorContains(t, err, "a Spectrum screen is 6912 bytes, not 1000")

	_, err = msx1Picture(make([]byte, screenSize), 97)
	require.ErrorContains(t, err, "a multiple of 8, not 97")
}

// The name is the number, three digits, which is the FCB the interpreter writes
// over rather than anything of ours.
func TestAnMSX1PictureIsNamedAfterItsNumber(t *testing.T) {
	for number, want := range map[int]string{0: "000.MS2", 7: "007.MS2", 118: "118.MS2"} {
		require.Equal(t, want, msx1PictureName(number), fmt.Sprintf("picture %d", number))
	}
}
