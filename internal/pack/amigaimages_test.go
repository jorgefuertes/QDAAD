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
