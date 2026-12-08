package pack

import (
	"encoding/binary"
	"os"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/stretchr/testify/require"
)

// The archive an Atari ST release carries its drawings in.
//
// What this is held against is script/compare-img2daad.sh, which runs the
// reference converter over the same pictures and compares the whole file. These
// are the pieces of it that are worth naming on their own, and the two real
// archives in the checkout.

// The empty archive, which a release with no drawings still carries: without
// one nothing starts.
func TestAnEmptyArchiveIsTheHeaderAndTheTable(t *testing.T) {
	archive, err := stArchive(nil, 0, nil)
	require.NoError(t, err)

	require.Len(t, archive, stArchiveHeader+stArchiveTable)
	require.Equal(t, 12298, len(archive), "where a first picture would begin")

	require.Equal(t, []byte{0x03, 0x00}, archive[0:2], "the signature")
	require.Equal(t, []byte{0x00, 0x00}, archive[2:4], "the 320x200 screen")
	require.Equal(t, []byte{0x00, 0x00}, archive[4:6], "no pictures")
	require.Equal(t, []byte{0x00, 0x00, 0x30, 0x0A}, archive[6:10], "its own length")

	require.Equal(t, make([]byte, stArchiveTable), archive[stArchiveHeader:])
}

// A picture goes behind the table and its slot says where.
func TestAnArchiveSlotPointsAtItsPicture(t *testing.T) {
	archive, err := stArchive(map[int][]byte{
		7:  stFixture(t, stCanvasHeight, 16, func(x, _ int) int { return x / 20 }),
		44: stFixture(t, stCanvasHeight, 2, func(_, y int) int { return y / 50 }),
	}, imageLines, nil)
	require.NoError(t, err)

	require.Equal(t, 2, int(binary.BigEndian.Uint16(archive[4:])))
	require.Equal(t, len(archive), int(binary.BigEndian.Uint32(archive[6:])))

	slot := func(n int) []byte {
		return archive[stArchiveHeader+n*stArchiveSlotSize:][:stArchiveSlotSize]
	}

	// The two that are there, and one of the 254 that are not.
	seven := int(binary.BigEndian.Uint32(slot(7)))
	require.Equal(t, stArchiveHeader+stArchiveTable, seven, "the first picture, right behind the table")
	require.Equal(t, uint16(stFixed), binary.BigEndian.Uint16(slot(7)[4:]))
	require.Equal(t, byte(0), slot(7)[10], "the first palette entry")
	require.Equal(t, byte(15), slot(7)[11], "and the last, so the whole of it")
	require.Equal(t, make([]byte, 4), slot(7)[44:48], "no Amiga signature on an Atari archive")

	require.Greater(t, int(binary.BigEndian.Uint32(slot(44))), seven,
		"in number order, so two builds of one adventure come out the same")

	require.Equal(t, make([]byte, stArchiveSlotSize), slot(3), "nothing in slot 3")

	// And the six bytes in front of the pixels.
	require.Equal(t, imageLines, int(binary.BigEndian.Uint16(archive[seven+2:])))
	require.Equal(t, len(archive[seven+stPictureHeader:]) > 0, true)
}

// A picture that is not a whole screen is refused, which is the one place this
// is stricter than the PC's converter and for a reason the PC does not have:
// the palette is collected off the screen in a fixed order.
func TestAnAtariPictureHasToBeAWholeScreen(t *testing.T) {
	_, err := stArchive(map[int][]byte{
		3: stFixture(t, 96, 4, func(x, _ int) int { return x / 80 }),
	}, imageLines, nil)

	require.ErrorContains(t, err, "a whole 320x200 screen")
	require.ErrorContains(t, err, "wrong colours")
}

// Seventeen colours is one more than the machine draws.
func TestAnAtariPictureIsSixteenColours(t *testing.T) {
	_, err := stArchive(map[int][]byte{
		3: stFixture(t, stCanvasHeight, 17, func(x, _ int) int { return x / 18 }),
	}, imageLines, nil)

	require.ErrorContains(t, err, "draws 16 colours")
}

// The palette is sorted so that the black is entry 0 and the white entry 15,
// because the interpreter's default ink is 1 and what it shows depends on it.
// See png.php:3-6.
func TestThePaletteIsSortedBlackFirstAndWhiteLast(t *testing.T) {
	// A picture whose colours turn up in the wrong order: white first, then
	// fourteen greys, then black.
	colours := make([][3]byte, 16)
	colours[0] = [3]byte{0xFF, 0xFF, 0xFF}
	colours[15] = [3]byte{0x00, 0x00, 0x00}

	for i := 1; i < 15; i++ {
		colours[i] = [3]byte{byte(i * 17), byte(i * 11), byte(i * 7)}
	}

	picture := stPalettedFixture(t, colours, func(x, y int) int { return (x/20 + y) % 16 })

	archive, err := stArchive(map[int][]byte{3: picture}, imageLines, nil)
	require.NoError(t, err)

	slot := archive[stArchiveHeader+3*stArchiveSlotSize:]

	require.Equal(t, []byte{0x00, 0x00}, slot[12:14], "the black moved to entry 0")
	require.Equal(t, []byte{0x0F, 0xFF}, slot[12+15*2:12+16*2],
		"and the white to entry 15")
}

// Every nibble of the palette is rotated one place right, which is how a
// program written for a three-bit ST goes on working on a four-bit STE.
//
// White is the one colour that proves nothing about it: 1111 rotated is still
// 1111, so 0x0FFF goes in as 0x0FFF. These are the ones that show the turn.
func TestThePaletteNibblesAreTurnedRound(t *testing.T) {
	for from, want := range map[byte]byte{
		0x00: 0x00,
		0xFF: 0xFF, // 1111 rotated is 1111, twice over
		0x11: 0x88, // 0001 -> 1000, twice over
		0x28: 0x14, // 0010 -> 0001, and 1000 -> 0100
		0x0F: 0x0F,
		0x13: 0x89, // 0001 -> 1000 and 0011 -> 1001
	} {
		require.Equal(t, want, stTwist(from), "from %02X", from)
	}
}

// Four bits a component, rounding up on bit 3 rather than truncating.
func TestAColourIsCutToFourBitsRoundingUp(t *testing.T) {
	for colour, want := range map[int]uint16{
		0x000000: 0x000,
		0xFFFFFF: 0xFFF,
		0x080808: 0x111, // bit 3 set, so up rather than down
		0x070707: 0x000, // and one below it, down
		0xF8F8F8: 0xFFF, // 15 + 1 is clamped
	} {
		require.Equal(t, want, stQuantise(colour), "from %06X", colour)
	}
}

// A picture of runs is compressed and one of alternating pixels is not: the
// scheme costs two nibbles a run, so a run of one pixel is twice the size.
func TestAPictureIsOnlyCompressedWhenItIsWorthIt(t *testing.T) {
	width := func(archive []byte, n int) uint16 {
		at := binary.BigEndian.Uint32(archive[stArchiveHeader+n*stArchiveSlotSize:])

		return binary.BigEndian.Uint16(archive[at:])
	}

	runs := stFixture(t, stCanvasHeight, 2, func(_, y int) int { return y / 100 })
	noise := stFixture(t, stCanvasHeight, 2,
		func(x, y int) int { return (x + y) % 2 })

	archive, err := stArchive(map[int][]byte{3: runs, 4: noise}, imageLines, nil)
	require.NoError(t, err)

	require.Equal(t, uint16(stCanvasWidth|stCompressed), width(archive, 3),
		"two long runs a line: the top bit says so")
	require.Equal(t, uint16(stCanvasWidth), width(archive, 4),
		"every run one pixel: the planes are smaller than the coding")
}

// The real archive in the checkout, read with our own numbers.
//
// It is not compared byte for byte — another adventure, converted by another
// tool, from pictures that are not in the tree — and what it is for is the
// shape: that the header says what we think it says, in the order we think,
// big-endian. What holds the bytes is script/compare-img2daad.sh.
func TestTheRealArchiveIsTheShapeThisWrites(t *testing.T) {
	const real = "../../work/aventuras/The_Secret_Of_Barron_Wood/Barron_AtariST.st"

	raw, err := os.ReadFile(real)
	if err != nil {
		t.Skipf("%s is not in the checkout: nothing to read", real)
	}

	disk, err := media.NewFAT12(raw)
	require.NoError(t, err)

	files, err := disk.Files()
	require.NoError(t, err)

	var archive []byte

	for _, f := range files {
		if f.Name == "PART1.DAT" {
			archive = f.Data
		}
	}

	require.NotNil(t, archive, "%s holds no PART1.DAT", real)

	require.Equal(t, uint16(stArchiveSignature), binary.BigEndian.Uint16(archive[0:]))
	require.Equal(t, uint16(stArchiveLowRes), binary.BigEndian.Uint16(archive[2:]))
	require.Equal(t, 35, int(binary.BigEndian.Uint16(archive[4:])), "its drawings")
	require.Equal(t, len(archive), int(binary.BigEndian.Uint32(archive[6:])),
		"the length is the file's own")

	// Every populated slot points behind the table and inside the file, and the
	// first one lands exactly where the table ends.
	first := 0

	for n := range stArchiveSlots {
		at := int(binary.BigEndian.Uint32(archive[stArchiveHeader+n*stArchiveSlotSize:]))
		if at == 0 {
			continue
		}

		require.GreaterOrEqual(t, at, stArchiveHeader+stArchiveTable, "slot %d", n)
		require.Less(t, at, len(archive), "slot %d", n)

		if first == 0 || at < first {
			first = at
		}
	}

	require.Equal(t, stArchiveHeader+stArchiveTable, first,
		"the first picture is right behind the table")
}

// stFixture writes a PCX as wide as the screen, using the first n of a
// generated palette, which is what every test here starts from.
//
// The width is not a parameter: an ST picture is 320 across or it is not an
// ST picture. The height is one, because a room is shorter than a title
// screen and a test about trimming needs to say so.
func stFixture(t *testing.T, height, colours int, pixel func(x, y int) int) []byte {
	t.Helper()

	palette := make([][3]byte, colours)
	for i := range palette {
		palette[i] = [3]byte{byte(i * 16), byte(i*11 + 3), byte(i*23 + 7)}
	}

	return stPalettedFixtureOf(t, stCanvasWidth, height, palette, pixel)
}

func stPalettedFixture(t *testing.T, palette [][3]byte, pixel func(x, y int) int) []byte {
	t.Helper()

	return stPalettedFixtureOf(t, stCanvasWidth, stCanvasHeight, palette, pixel)
}

// stPalettedFixtureOf writes an 8-bit PCX by hand, with every colour of the
// palette used at least once: both converters collect the palette off the
// pixels, so a colour nothing points at is a colour neither of them sees.
func stPalettedFixtureOf(
	t *testing.T, width, height int, palette [][3]byte, pixel func(x, y int) int,
) []byte {
	t.Helper()

	rows := make([][]byte, height)
	for y := range rows {
		rows[y] = make([]byte, width)
		for x := range rows[y] {
			rows[y][x] = byte(pixel(x, y) % len(palette))
		}
	}

	for i := range palette {
		rows[0][i] = byte(i)
	}

	out := make([]byte, 128)

	out[0], out[1], out[2], out[3] = 0x0A, 5, 1, 8
	out[65] = 1

	word := func(at, value int) {
		out[at] = byte(value)
		out[at+1] = byte(value >> 8)
	}

	word(8, width-1)
	word(10, height-1)
	word(66, width)
	word(68, 1)

	for _, row := range rows {
		out = append(out, encodePCXRow(row)...)
	}

	out = append(out, 12)

	full := make([]byte, 768)
	for i, c := range palette {
		copy(full[i*3:], c[:])
	}

	return append(out, full...)
}

func encodePCXRow(row []byte) []byte {
	out := make([]byte, 0, len(row))

	for at := 0; at < len(row); {
		run := 1
		for at+run < len(row) && row[at+run] == row[at] && run < 63 {
			run++
		}

		if run > 1 || row[at] >= 0xC0 {
			out = append(out, 0xC0|byte(run), row[at])
		} else {
			out = append(out, row[at])
		}

		at += run
	}

	return out
}
