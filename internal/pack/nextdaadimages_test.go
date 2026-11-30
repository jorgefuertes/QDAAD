package pack

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jorgefuertes/QDAAD/internal/zx0"
)

// A picture is the palette and then the pixels, and nothing else at all: no
// header to check, no magic number, no padding. The length is the geometry,
// because the interpreter works the height back out of it.
func TestANextDAADPictureIsItsPaletteAndThenItsPixels(t *testing.T) {
	const lines = 96

	body, suffix, dodged, err := nextDAADPicture(pcx(t, nextPaperWidth, lines, 3), false)
	require.NoError(t, err)

	require.Equal(t, nextPaperSuffix, suffix)
	require.Zero(t, dodged)
	require.Len(t, body, nextDAADPaletteSize+nextPaperWidth*lines)

	// Every pixel is the colour the drawing asked for, at the index it asked
	// for. This is the line that says NEXTDAAD is not the other machines: a PC
	// picture of colour 3 comes out as 19, because sixteen entries are taken
	// for the text and the drawing is pushed above them. Here the text is on
	// another layer with its own palette and the drawing keeps all 255.
	pixels := body[nextDAADPaletteSize:]
	require.Equal(t, byte(3), pixels[0])

	for i, p := range pixels {
		require.Equal(t, byte(3), p, "pixel %d", i)
	}
}

// The width says which of the two shapes a file is, because the interpreter
// reads the width out of the extension and there is nowhere else for it to be.
func TestTheShapeOfAPictureComesFromItsWidth(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width, height int
		suffix        string
	}{
		{"the paper area", nextPaperWidth, 96, nextPaperSuffix},
		{"the paper area, full height", nextPaperWidth, nextPaperHeight, nextPaperSuffix},
		{"the whole screen", nextWideWidth, 96, nextWideSuffix},
		{"the whole screen, full height", nextWideWidth, nextWideHeight, nextWideSuffix},
		{"one row of the paper area", nextPaperWidth, 1, nextPaperSuffix},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, suffix, _, err := nextDAADPicture(pcx(t, tc.width, tc.height, 1), false)
			require.NoError(t, err)

			require.Equal(t, tc.suffix, suffix)
			require.Len(t, body, nextDAADPaletteSize+tc.width*tc.height)
		})
	}
}

// And a size the interpreter would refuse is refused here instead, because
// what it does with one is draw nothing and say nothing.
func TestAPictureTheInterpreterWouldRefuseIsRefusedHere(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width, height int
		says          string
	}{
		{"a width that is neither shape", 240, 96, "240"},
		{"the Spectrum's whole screen, which is neither", 256 + 1, 96, "257"},
		{"too tall for the paper area", nextPaperWidth, nextPaperHeight + 1, "at most 192 rows"},
		{"too tall for the whole screen", nextWideWidth, nextWideHeight + 1, "at most 256 rows"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := nextDAADPicture(pcx(t, tc.width, tc.height, 1), false)

			require.ErrorContains(t, err, tc.says)
		})
	}
}

// Nine bits a colour, three to a channel, across two bytes: the top eight bits
// of the colour in the first and the ninth bit of blue in the second. Bit 7 of
// the second byte is the Layer 2 priority flag and is left clear.
func TestThePaletteIsNineBitsAcrossTwoBytes(t *testing.T) {
	for _, tc := range []struct {
		name    string
		r, g, b byte
		first   byte
		second  byte
	}{
		{name: "black", first: 0x00, second: 0x00},
		{name: "white", r: 0xFF, g: 0xFF, b: 0xFF, first: 0xFF, second: 0x01},
		// Blue is the channel split across the two bytes: its top two bits go
		// in the first and its third in the second.
		{name: "full blue", b: 0xFF, first: 0x03, second: 0x01},
		{name: "blue without its ninth bit", b: 0xC0, first: 0x03, second: 0x00},
		{name: "full red", r: 0xFF, first: 0xE0, second: 0x00},
		{name: "full green", g: 0xFF, first: 0x1C, second: 0x00},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var from [768]byte

			from[0], from[1], from[2] = tc.r, tc.g, tc.b

			palette, dodged := nextDAADPaletteOf(from)

			require.Len(t, palette, nextDAADPaletteSize)
			require.Zero(t, dodged)
			require.Equal(t, tc.first, palette[0], "the first byte")
			require.Equal(t, tc.second, palette[1], "the second byte")

			// Priority is never asked for, so bit 7 is clear in every entry,
			// and so are the bits between it and the ninth blue bit.
			for i := range nextDAADEntries {
				require.Zero(t, palette[i*2+1]&0xFE, "the spare bits of entry %d", i)
			}
		})
	}
}

// The whole 512 bytes go out whatever the drawing used, because the interpreter
// programs 256 entries and never asks how many the artwork wanted.
func TestThePaletteIsWholeEvenWhenTheDrawingIsNot(t *testing.T) {
	var from [768]byte

	from[0], from[1], from[2] = 0xFF, 0xFF, 0xFF

	palette, _ := nextDAADPaletteOf(from)

	require.Len(t, palette, nextDAADPaletteSize)
	require.Equal(t, []byte{0xFF, 0x01}, palette[:2])
	require.Equal(t, make([]byte, nextDAADPaletteSize-2), palette[2:],
		"and the rest padded rather than left short")
}

// Pure magenta is the colour the Next's hardware reads as transparent, and it
// compares the colour and not the index — so an entry that lands on it is a
// hole wherever the drawing uses it. It is moved one step up the green scale,
// which is the same magenta to the eye, rather than left for the interpreter to
// move silently.
func TestTheColourTheNextReadsAsTransparentIsMovedAside(t *testing.T) {
	var from [768]byte

	// #FF00FF at an index the artwork draws with, and at the reserved one.
	from[7*3], from[7*3+1], from[7*3+2] = 0xFF, 0x00, 0xFF
	from[255*3], from[255*3+1], from[255*3+2] = 0xFF, 0x00, 0xFF

	palette, dodged := nextDAADPaletteOf(from)

	require.Equal(t, 1, dodged, "the drawing's entry, and not the reserved one")
	require.Equal(t, byte(nextDodgeByte), palette[7*2], "moved off the reserved colour")

	// Entry 255 is left exactly as it came. The interpreter stamps it with the
	// transparent colour on every load, so what is in it does not matter — and
	// moving it would be moving the one entry that is meant to be a hole.
	require.Equal(t, byte(nextReservedByte), palette[255*2], "the reserved entry, untouched")
}

// A drawing that paints with index 255 is refused. Every pixel of it would be
// a hole showing the text layer, and a converter cannot tell one somebody meant
// from one a 256-colour quantisation left behind.
func TestAPicturePaintingWithTheTransparentInkIsRefused(t *testing.T) {
	_, _, _, err := nextDAADPicture(pcx(t, nextPaperWidth, 96, nextTransparentInk), false)

	require.ErrorContains(t, err, "reserves for transparency")
	require.ErrorContains(t, err, "0 to 254")
}

// A name is not a function of the number alone: the extension says how wide the
// drawing is, so a build holding both shapes needs a name apiece.
func TestEveryPictureIsNamedForItsOwnShape(t *testing.T) {
	built, names, numbers, err := nextDAADPictures(map[int][]byte{
		3:  pcx(t, nextPaperWidth, 96, 1),
		44: pcx(t, nextWideWidth, 176, 2),
	}, false, nil, nil)
	require.NoError(t, err)

	require.Equal(t, []int{3, 44}, numbers, "in number order, so two builds agree")

	require.Equal(t, map[int]string{3: "003.NXI", 44: "044.NX2"}, names)

	require.Len(t, built[3], nextDAADPaletteSize+nextPaperWidth*96)
	require.Len(t, built[44], nextDAADPaletteSize+nextWideWidth*176)
}

// The dodge is counted across the whole build and said once, not once a
// picture: it is worth knowing and it is not worth a line apiece.
func TestTheDodgeIsSaidOnceForTheBuild(t *testing.T) {
	magenta := func() []byte {
		file := pcx(t, nextPaperWidth, 8, 1)

		// The palette is the last 768 bytes of a PCX, behind its marker.
		at := len(file) - 768

		file[at+7*3], file[at+7*3+1], file[at+7*3+2] = 0xFF, 0x00, 0xFF

		return file
	}

	var said []string

	notes := func(_ Notice, text string) { said = append(said, text) }

	_, _, _, err := nextDAADPictures(
		map[int][]byte{1: magenta(), 2: magenta()}, false, notes, nil)
	require.NoError(t, err)

	require.Len(t, said, 1)
	require.Contains(t, said[0], "2 palette entries")
	require.Contains(t, said[0], "punching a hole")
}

// Compressed, a picture is renamed for the shape it is and comes out as the
// two streams the interpreter's own tooling writes: the palette packed on its
// own, then the pixels.
//
// Classic, which is a different stream from the one every other machine here
// gets rather than a dialect of it, and two streams and not one, which is what
// the interpreter's own tooling writes. See nextDAADZip.
func TestACompressedPictureIsNamedAndReadsBack(t *testing.T) {
	for _, tc := range []struct {
		name   string
		width  int
		suffix string
	}{
		{"the paper area", nextPaperWidth, nextPaperZipped},
		{"the whole screen", nextWideWidth, nextWideZipped},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Short on purpose: ZX0 parses a shortest path, and a full screen
			// of one colour is the worst case there is for it. Eight rows
			// prove the naming and the round trip just as well.
			const lines = 8

			raw, rawSuffix, _, err := nextDAADPicture(pcx(t, tc.width, lines, 3), false)
			require.NoError(t, err)

			body, suffix, _, err := nextDAADPicture(pcx(t, tc.width, lines, 3), true)
			require.NoError(t, err)

			require.Equal(t, tc.suffix, suffix, "renamed for the shape")
			require.NotEqual(t, rawSuffix, suffix)

			require.Less(t, len(body), len(raw), "and smaller than the raw one")

			// The file is exactly those two streams back to back, and each
			// reads back as the half it came from.
			palette := zx0.CompressClassic(raw[:nextDAADPaletteSize])
			pixels := zx0.CompressClassic(raw[nextDAADPaletteSize:])

			require.Equal(t, append(palette, pixels...), body)

			back, err := zx0.DecompressClassic(palette)
			require.NoError(t, err)
			require.Equal(t, raw[:nextDAADPaletteSize], back, "the palette")

			back, err = zx0.DecompressClassic(pixels)
			require.NoError(t, err)
			require.Equal(t, raw[nextDAADPaletteSize:], back, "the pixels")
		})
	}
}

// And the names follow all the way out to the release listing, so a build is
// either all raw or all packed and never a mixture nobody asked for.
func TestCompressionReachesEveryPicturesName(t *testing.T) {
	built, names, _, err := nextDAADPictures(map[int][]byte{
		3:  pcx(t, nextPaperWidth, 8, 1),
		44: pcx(t, nextWideWidth, 8, 2),
	}, true, nil, nil)
	require.NoError(t, err)

	require.Equal(t, map[int]string{3: "003.NXZ", 44: "044.N2Z"}, names)

	require.Less(t, len(built[3]), nextDAADPaletteSize+nextPaperWidth*8)
}
