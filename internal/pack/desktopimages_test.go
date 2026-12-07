package pack

import (
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/stretchr/testify/require"
)

// The planes of a desktop picture, which script/compare-dmg.sh holds against
// ADP's own dmg over five whole screens. What these say is the shape of it, in
// numbers small enough to read.

// Eight pixels of 0 to 7 put one bit in each plane, and the lowest plane goes
// first: plane 0 is set for the odd values, plane 1 for the pairs, plane 2 for
// the top four, and planes 3 to 7 for nothing at all.
func TestTheLowestPlaneGoesFirst(t *testing.T) {
	screen := []byte{0, 1, 2, 3, 4, 5, 6, 7}

	planes := desktopPlanar(screen, 8, 1)

	// One byte a row a plane at this width, padded out to a whole word.
	require.Len(t, planes, 2*desktopPlanes)

	require.Equal(t, []byte{
		0b01010101, 0,
		0b00110011, 0,
		0b00001111, 0,
		0, 0,
		0, 0,
		0, 0,
		0, 0,
		0, 0,
	}, planes)
}

// A row is padded to a whole number of words and not of bytes, which is what
// ADP's own arithmetic asks for: (width + 15) >> 4 words a row, times the
// height, times the planes.
func TestARowIsPaddedToAWholeWord(t *testing.T) {
	for width, stride := range map[int]int{
		8:   2,
		16:  2,
		17:  4,
		256: 32,
		300: 38,
		320: 40,
	} {
		screen := make([]byte, width*3)

		require.Len(t, desktopPlanar(screen, width, 3), stride*3*desktopPlanes,
			"%d pixels wide", width)
	}
}

// The padding is zero rather than whatever the row ran out at: a picture 300
// pixels wide has four columns nobody asked for and they are not to be the
// leftmost four of the next row.
func TestThePaddingIsBlank(t *testing.T) {
	screen := make([]byte, 17)
	for i := range screen {
		screen[i] = 0xFF
	}

	planes := desktopPlanar(screen, 17, 1)

	// Four bytes a plane at this width: two for the seventeen pixels and two of
	// padding, of which the first carries the seventeenth pixel alone.
	require.Equal(t, []byte{0xFF, 0xFF, 0x80, 0x00}, planes[:4])
}

// The whole picture, through the entry it goes in: eight planes declared, the
// palette whole, and DAAD's own sixteen colours at the bottom of it where the
// interpreter draws its text from.
func TestADesktopPictureReservesTheBottomOfThePalette(t *testing.T) {
	image, err := desktopDAT5Image(pcxFixture(t, 1), imageLines)
	require.NoError(t, err)

	require.Equal(t, byte(desktopPlanes), image.depth)
	require.Equal(t, byte(0), image.first)
	require.Len(t, image.palette, pcPaletteSize)
	require.Equal(t, pcStandardPalette[:], image.palette[:pcReservedColours*3])

	require.Equal(t, pcCanvasWidth, image.width)
	require.Equal(t, imageLines, image.height)
	require.Equal(t, 0, image.at, "a whole screen is not centred anywhere")
}

// A drawing narrower than the screen is placed by its coordinate and not by its
// pixels, which is the PC's answer and the same one.
func TestANarrowDesktopPictureIsCentred(t *testing.T) {
	image, err := desktopDAT5Image(pcx(t, 256, 112, 1), 96)
	require.NoError(t, err)

	require.Equal(t, 256, image.width)
	require.Equal(t, 96, image.height)
	require.Equal(t, (pcCanvasWidth-256)/2, image.at)
}

// Zero lines is each drawing as tall as it is, which is the PC's default and
// not DAAD's: these are the PC's pictures and its rooms and its titles are not
// the same height.
func TestNoHeightGivenTakesTheDrawingsOwn(t *testing.T) {
	image, err := desktopDAT5Image(pcx(t, 256, 112, 1), 0)
	require.NoError(t, err)

	require.Equal(t, 112, image.height)
}

// And "as tall as it is" is the drawing and not the canvas. The trees that
// borrow the 68000 machines' pictures hold them as whole screens with the
// drawing in the top of them, so without this every one would carry a hundred
// rows of black and the coder would be asked to think about all of them.
func TestADrawingIsCutToItsOwnLastRow(t *testing.T) {
	// A whole screen with eight rows drawn on it and the rest background.
	screen := pcx(t, pcCanvasWidth, pcCanvasHeight, 0)

	painted, err := media.ReadPCX(screen)
	require.NoError(t, err)

	for i := range 8 * pcCanvasWidth {
		painted.Pixels[i] = 5
	}

	image, err := desktopDAT5Image(repaint(t, screen, painted.Pixels), 0)
	require.NoError(t, err)

	require.Equal(t, 8, image.height)

	// And a height that was asked for is honoured whatever the drawing does:
	// --lines means the build decided.
	image, err = desktopDAT5Image(repaint(t, screen, painted.Pixels), 96)
	require.NoError(t, err)

	require.Equal(t, 96, image.height)
}

// A picture with nothing on it keeps one row, because an entry cannot declare
// none.
func TestAnEmptyDrawingKeepsOneRow(t *testing.T) {
	image, err := desktopDAT5Image(pcx(t, pcCanvasWidth, pcCanvasHeight, 0), 0)
	require.NoError(t, err)

	require.Equal(t, 1, image.height)
}

// repaint writes pixels back into a PCX, uncompressed, so that a test can say
// what is in the picture it is about.
func repaint(t *testing.T, file []byte, pixels []byte) []byte {
	t.Helper()

	out := make([]byte, 0, len(file))
	out = append(out, file[:128]...)
	out[2] = 0 // not run encoded, so the pixels go in as they are

	out = append(out, pixels...)
	out = append(out, 12)

	return append(out, file[len(file)-768:]...)
}

// And a drawing that uses the colours the shift needs is refused rather than
// wrapped round, because a wrap would paint those pixels in the text colours
// and look almost right.
func TestADrawingWithNoRoomToMoveUpIsRefused(t *testing.T) {
	_, err := desktopDAT5Image(pcxFixture(t, 250), imageLines)
	require.ErrorContains(t, err, "have to be free")
}

// The archive itself: the header says the screen it is for and the mode ADP
// switches its decoder on, and the table runs from the first picture to the
// last rather than from zero.
func TestTheDesktopArchiveSaysWhatItIs(t *testing.T) {
	// Small pictures on purpose: what this reads is the header and the table,
	// and a whole screen is sixty-four kilobytes through the ZX0 coder for the
	// sake of two numbers. See someOptions in desktop_test.go.
	archive, err := desktopDAT5Archive(map[int][]byte{
		7: pcx(t, 16, 8, 1), 9: pcx(t, 16, 8, 2),
	}, nil, 0, nil)
	require.NoError(t, err)

	require.Equal(t, []byte{'D', 'A', 'T', 0x00, 0x00, 0x05}, archive[:6])

	require.Equal(t, pcCanvasWidth, int(archive[6])<<8|int(archive[7]))
	require.Equal(t, pcCanvasHeight, int(archive[8])<<8|int(archive[9]))
	require.Equal(t, 7, int(archive[10])<<8|int(archive[11]))
	require.Equal(t, 9, int(archive[12])<<8|int(archive[13]))

	// DMG_DAT5_COLORMODE_PLANAR8, which is what makes ADP open a VGA and not a
	// VGA16: eight planes or more is 256 colours (dmg.cpp:896-901).
	require.Equal(t, byte(5), archive[14])
}
