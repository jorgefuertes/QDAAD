package pack

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

// cp4Blocks reads a picture back the way the interpreter does, and hands back
// the three it would have blown into video memory plus the background.
//
// This is 0x4175 of dcp4isf3.prg written out in Go: two bytes of magic, one of
// height, then three run-coded blocks decoded in the order the loader sets its
// pointer — 0x2000, 0x0C00, 0x0800 — and one byte for $FF15. There being no
// oracle to diff the file against, see cp4images.go, what this package can
// check is that what the machine would do with the file gets the picture back.
func cp4Blocks(t *testing.T, file []byte) (bitmap, colour, luminance []byte, background byte) {
	t.Helper()

	require.Greater(t, len(file), 4)
	require.Equal(t, cp4Magic, string(file[:2]), "the magic is not the one 0x414D checks")

	rows := int(file[2])
	require.Positive(t, rows)

	at := 3

	for _, block := range []struct {
		into *[]byte
		size int
	}{
		{&bitmap, rows * c64Columns * c64CellBytes},
		{&colour, rows * c64Columns},
		{&luminance, rows * c64Columns},
	} {
		decoded, next := cp4Decode(t, file, at)
		require.Len(t, decoded, block.size)

		*block.into = decoded
		at = next
	}

	require.Len(t, file[at:], 1, "the background is the one byte after the three blocks")

	return bitmap, colour, luminance, file[at]
}

// cp4Decode is c64Decode with the end of the block reported, because here
// there are three of them in a row and the second has to start where the first
// stopped.
func cp4Decode(t *testing.T, stream []byte, from int) (out []byte, end int) {
	t.Helper()

	require.Less(t, from, len(stream))

	mark := stream[from]

	for at := from + 1; at < len(stream); {
		if stream[at] != mark {
			out = append(out, stream[at])
			at++

			continue
		}

		require.Less(t, at+1, len(stream), "a mark with no count behind it")

		count := stream[at+1]
		if count == 0 {
			return out, at + 2
		}

		require.Less(t, at+2, len(stream), "a run with no value behind it")

		for range count {
			out = append(out, stream[at+2])
		}

		at += 3
	}

	t.Fatal("the block never ended")

	return nil, 0
}

// The whole file, read back the way the interpreter reads it.
func TestAPlus4PictureComesBackOutOfItsThreeBlocks(t *testing.T) {
	// Every cell distinct in both halves, so that a block read short or a
	// nibble the wrong way round lands somewhere cmp can name.
	art := c64Art(func(cell, row int) (byte, byte) {
		return byte(cell*7 + row), byte(cell%16<<4 | (cell/16)%16)
	})

	got, err := cp4Picture(art, 0)
	require.NoError(t, err)

	bitmap, colour, luminance, background := cp4Blocks(t, got)

	require.Equal(t, art[c64ArtAt:c64ArtAt+len(bitmap)], bitmap)
	require.Equal(t, byte(cp4Background), background)

	screen := art[c64ArtAt+c64ArtBitmap:]

	for i := range colour {
		ink, paper := cp4Palette[screen[i]>>4], cp4Palette[screen[i]&0x0F]

		require.Equal(t, ink.hue<<4|paper.hue, colour[i], "cell %d", i)
		require.Equal(t, paper.luminance<<4|ink.luminance, luminance[i], "cell %d", i)
	}
}

// The magic is "04" and not the Commodore's "64".
//
// Worth its own test because the two machines share everything else about this
// format and a picture built with the wrong two bytes is refused by 0x414D
// without a word: the interpreter closes the file and carries on, so what the
// player sees is a location with no drawing and no error.
func TestAPlus4PictureIsMarkedForThisMachine(t *testing.T) {
	got, err := cp4Picture(c64Art(func(_, _ int) (byte, byte) {
		return 0xFF, 0x71
	}), 8)
	require.NoError(t, err)

	require.Equal(t, "04", string(got[:2]))
	require.NotEqual(t, c64Magic, string(got[:2]))
}

// A colour comes apart into a hue and a luminance, and the two go in different
// blocks.
//
// This is the whole of what the Plus/4 does differently from the Commodore,
// and it is the one thing here with nothing to hold it against: a C64 index is
// a colour and a TED one is a hue with a brightness over it. What is asked is
// the property rather than the table — that the ink leads the colour byte and
// trails the luminance one, which is the packing the machine turned out to
// want, and that two different Commodore colours do not come out as one pair.
func TestAPlus4PictureSplitsColourFromLuminance(t *testing.T) {
	// Ink 1 on paper 0: white on black, which is most of this art.
	got, err := cp4Picture(c64Art(func(_, _ int) (byte, byte) {
		return 0xAA, 0x10
	}), 8)
	require.NoError(t, err)

	_, colour, luminance, _ := cp4Blocks(t, got)

	white, black := cp4Palette[1], cp4Palette[0]

	for i := range colour {
		require.Equal(t, white.hue<<4|black.hue, colour[i])
		require.Equal(t, black.luminance<<4|white.luminance, luminance[i],
			"the ink goes in the low nibble of a luminance byte")
	}

	// And the twelve the drawings use are twelve pairs and not fewer: a table
	// that mapped two of them together would lose a colour of the art without
	// anything failing.
	used := []byte{0, 1, 14, 5, 2, 3, 7, 4, 12, 13, 10, 6}
	seen := map[[2]byte]byte{}

	for _, c := range used {
		pair := [2]byte{cp4Palette[c].hue, cp4Palette[c].luminance}

		if was, already := seen[pair]; already {
			t.Fatalf("Commodore colours %d and %d both become hue %d luminance %d",
				was, c, pair[0], pair[1])
		}

		seen[pair] = c
	}
}

// A picture is as tall as it is, unless a height is asked for.
func TestAPlus4PictureIsAsTallAsItNeeds(t *testing.T) {
	// Pixels in the top three character rows and nowhere else.
	art := c64Art(func(cell, _ int) (byte, byte) {
		if cell < 3*c64Columns {
			return 0xFF, 0x10
		}

		return 0, 0x10
	})

	short, err := cp4Picture(art, 0)
	require.NoError(t, err)
	require.Equal(t, byte(3), short[2], "three character rows, which is all it has")

	tall, err := cp4Picture(art, 96)
	require.NoError(t, err)
	require.Equal(t, byte(12), tall[2], "the height asked for, blank rows and all")

	require.Greater(t, len(tall), len(short))
}

func TestAPlus4PictureThatIsNotArtStudioIsRefused(t *testing.T) {
	_, err := cp4Picture(make([]byte, 1000), 0)
	require.ErrorContains(t, err, "an Art Studio HiRes screen is")

	_, err = cp4Picture(c64Art(func(_, _ int) (byte, byte) { return 0, 0 }), 0)
	require.ErrorContains(t, err, "the picture is blank")
}

// The name is the number and a four, which is the mould 0x42A5 writes over.
func TestAPlus4PictureIsNamedAfterItsNumber(t *testing.T) {
	for number, want := range map[int]string{0: "0004", 7: "0074", 118: "1184"} {
		require.Equal(t, want, cp4PictureName(number), fmt.Sprintf("picture %d", number))
	}
}
