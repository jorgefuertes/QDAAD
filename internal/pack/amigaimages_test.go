package pack

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The Amiga keeps one complete bitmap per plane where the Atari interleaves
// them by the word, and that is the whole of the difference between the two
// machines' archives.
//
// These are the bytes ADP's own dmg writes for a picture whose first sixteen
// pixels are the numbers 0 to 15, with -mode planar4 and no compression. What
// holds the archive as a whole is script/compare-dmg.sh.
func TestTheAmigaKeepsOneBitmapPerPlane(t *testing.T) {
	const rowBytes = stCanvasWidth / 8

	screen := make([]byte, stCanvasWidth*stCanvasHeight)
	for i := range 16 {
		screen[i] = byte(i)
	}

	planes := amigaPlanar(screen, imageLines)

	require.Len(t, planes, rowBytes*imageLines*stPlanes)

	for plane, want := range [][]byte{
		{0x55, 0x55}, // the odd pixels
		{0x33, 0x33}, // pairs
		{0x0F, 0x0F}, // fours
		{0x00, 0xFF}, // and the top eight
	} {
		at := plane * rowBytes * imageLines

		require.Equal(t, want, planes[at:at+2], "plane %d", plane)
	}

	// A plane's bitmap is the whole picture before the next one starts, so the
	// row under the first is still the first plane's.
	require.Equal(t, make([]byte, rowBytes), planes[rowBytes:rowBytes*2],
		"the second row of plane 0, which this picture leaves empty")
}

// And the two machines disagree about every byte but the empty ones, which is
// why handing one the other's archive is not a picture that looks wrong.
func TestTheTwoMachinesArrangeTheSamePixelsDifferently(t *testing.T) {
	screen := make([]byte, stCanvasWidth*stCanvasHeight)
	for i := range screen {
		screen[i] = byte(i % 16)
	}

	amiga := amigaPlanar(screen, imageLines)
	atari := stPlanar(screen)[:imageLines*stBytesPerLine]

	require.Len(t, amiga, len(atari))
	require.NotEqual(t, atari, amiga)
}

// The cover is a DEGAS screen in shape and neither of its halves in content:
// the palette is not turned round and the planes are the Amiga's.
func TestTheAmigaCoverIsRawAndNotTurnedRound(t *testing.T) {
	picture := stFixture(t, stCanvasWidth, stCanvasHeight, 16,
		func(x, y int) int { return x / 20 })

	cover, err := amigaCover(picture)
	require.NoError(t, err)

	require.Len(t, cover, 2+stDegasPalette+stDegasScreen)
	require.Equal(t, []byte{0x00, 0x00}, cover[0:2], "the resolution word, skipped")

	palette, screen, err := stCanvas(picture)
	require.NoError(t, err)

	// Plain 0x0RGB, where the Atari's DEGAS file rotates every nibble.
	for i, c := range palette {
		require.Equal(t, byte(c>>8), cover[2+i*2], "entry %d, high", i)
		require.Equal(t, byte(c), cover[3+i*2], "entry %d, low", i)
	}

	degas, err := stDegas(picture)
	require.NoError(t, err)
	require.NotEqual(t, degas[2:34], cover[2:34], "the Atari turns its nibbles round")

	// And the whole screen, plane by plane, where the archive carries a window.
	require.Equal(t, amigaPlanar(screen, stCanvasHeight), cover[34:])
}
