package pack

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// c64Decode is 0x0B3A of dc64ief3.prg, written out in Go.
//
//	0B3A  the first byte is taken as the mark and stored into the CMP at 0B44
//	0B40  read a byte; if it is not the mark, emit it
//	      if it is, read the count; a count of zero ends the block
//	      read the value and emit it count times
//
// It is here rather than in the file it tests because it is the only check
// this format can have: the tool that writes these on the other side is a
// Windows binary with no source, so there are no bytes to agree with — only an
// interpreter to satisfy, and this is that interpreter's loop.
func c64Decode(t *testing.T, stream []byte) []byte {
	t.Helper()

	require.NotEmpty(t, stream)

	mark := stream[0]

	var out []byte

	for at := 1; at < len(stream); {
		if stream[at] != mark {
			out = append(out, stream[at])
			at++

			continue
		}

		require.Less(t, at+1, len(stream), "a mark with no count behind it")

		count := stream[at+1]
		if count == 0 {
			return out
		}

		require.Less(t, at+2, len(stream), "a run with no value behind it")

		for range count {
			out = append(out, stream[at+2])
		}

		at += 3
	}

	t.Fatal("the block never ended")

	return nil
}

// c64Art builds an Art Studio HiRes screen to convert.
func c64Art(fill func(cell, row int) (byte, byte)) []byte {
	art := make([]byte, 9009)

	for cell := range c64ArtScreen {
		for row := range c64CellBytes {
			pixels, ink := fill(cell, row)
			art[c64ArtAt+cell*c64CellBytes+row] = pixels
			art[c64ArtAt+c64ArtBitmap+cell] = ink
		}
	}

	return art
}

// What the interpreter reads is what went in. Three screens, chosen for the
// edges of the coding: one that is all runs, one that is all literals, and one
// whose every byte is the mark it would otherwise have picked.
func TestACommodorePictureDecodesToWhatWentIn(t *testing.T) {
	for _, tc := range []struct {
		name string
		fill func(cell, row int) (byte, byte)
	}{
		{"solid, every byte a run", func(int, int) (byte, byte) { return 0xFF, 0x16 }},
		{"alternating, no run to code", func(cell, row int) (byte, byte) {
			return byte((cell + row) % 251), byte(cell % 251)
		}},
		{"every byte the same but one", func(cell, row int) (byte, byte) {
			if cell == 0 && row == 0 {
				return 0x5A, 0x01
			}

			return 0xA5, 0x16
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			art := c64Art(tc.fill)

			got, err := c64Picture(art, 96)
			require.NoError(t, err)

			require.Equal(t, "64", string(got[:2]), "what 0x094E checks for")
			require.Equal(t, byte(12), got[2], "96 lines is twelve character rows")

			// The two blocks, one after the other, each ending in its own
			// mark and a count of zero.
			bitmap := c64Decode(t, got[3:])
			require.Len(t, bitmap, 12*c64Columns*c64CellBytes)
			require.Equal(t, art[c64ArtAt:c64ArtAt+len(bitmap)], bitmap)

			at := 3 + c64BlockLength(t, got[3:])
			screen := c64Decode(t, got[at:])
			require.Len(t, screen, 12*c64Columns)
			require.Equal(t,
				art[c64ArtAt+c64ArtBitmap:c64ArtAt+c64ArtBitmap+len(screen)], screen)
		})
	}
}

// c64BlockLength walks a block the way the interpreter does, to find where the
// next one starts.
func c64BlockLength(t *testing.T, stream []byte) int {
	t.Helper()

	mark := stream[0]

	for at := 1; at < len(stream); {
		if stream[at] != mark {
			at++

			continue
		}

		if stream[at+1] == 0 {
			return at + 2
		}

		at += 3
	}

	t.Fatal("the block never ended")

	return 0
}

// The height is in character rows and is rounded up, because that is the unit
// the format counts in and a picture cut mid-row would leave the cells it was
// cut through undrawn.
func TestACommodorePictureIsCutToWholeCharacterRows(t *testing.T) {
	art := c64Art(func(int, int) (byte, byte) { return 0xFF, 0x16 })

	for lines, want := range map[int]byte{96: 12, 97: 13, 8: 1, 200: 25, 999: 25} {
		got, err := c64Picture(art, lines)
		require.NoError(t, err)
		require.Equal(t, want, got[2], "%d lines", lines)
	}

	// With nothing asked for, the picture goes down to its own last row with a
	// pixel in it.
	short := c64Art(func(cell, _ int) (byte, byte) {
		if cell < 3*c64Columns {
			return 0xFF, 0x16
		}

		return 0, 0x16
	})

	got, err := c64Picture(short, 0)
	require.NoError(t, err)
	require.Equal(t, byte(3), got[2])
}

// A picture that is not an Art Studio HiRes screen is refused rather than
// converted as one. The multicolour path is a release-wide mode this does not
// build, and a Koala file taken for a HiRes one is a picture of noise with
// nothing on screen to say why.
func TestACommodorePictureRefusesWhatItCannotConvert(t *testing.T) {
	for _, size := range []int{0, 10003, 9008, 10242} {
		_, err := c64Picture(make([]byte, size), 96)
		require.ErrorContains(t, err, "Art Studio HiRes screen", "%d bytes", size)
	}

	_, err := c64Picture(make([]byte, 9009), 0)
	require.ErrorContains(t, err, "blank")
}

func TestACommodorePictureIsNamedTheWayTheInterpreterBuildsIt(t *testing.T) {
	require.Equal(t, "00064", c64PictureName(0))
	require.Equal(t, "02764", c64PictureName(27))
	require.Equal(t, "20064", c64PictureName(200))
}
