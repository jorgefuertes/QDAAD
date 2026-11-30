package pack

import (
	"bytes"
	"fmt"
	"slices"
	"sort"
	"sync"

	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/jorgefuertes/QDAAD/internal/zx0"
)

// The pictures of a NEXTDAAD build, which are files the interpreter opens.
//
// The format has no header at all: 512 bytes of palette and then one byte a
// pixel, row by row, and nothing else. No magic number, no footer, no padding.
// The width is not in the file either — it is in the extension — and the height
// is worked back out of the length. Specified at
// work/NextDAAD/manual/reference/picture-format.md and read by gfx_derive_height
// and gfx_read_banks, src/overlay2.asm:1596-1750.
//
// What makes this unlike every other machine here is that none of the 255
// colours is spoken for. The text of a NEXTDAAD game is a hardware tilemap on
// its own layer with its own fixed palette, so a picture's palette only ever
// reaches Layer 2 and no artwork can recolour the prose — which is why there is
// no shift here and no reserved inks, where the PC gives up sixteen of its 256
// and DAAD READY's own Next gives up the same sixteen.
//
// They go raw unless the build asks for ZX0, and that way round because a card
// has no size to run out of: compressing buys loading speed rather than room,
// and the cost of being wrong is a picture of noise with nothing on screen to
// explain it. See nextDAADZip for why the format is not a choice. Compressed,
// La Aventura Original's drawings come to about a fifth of what they are here.
const (
	// The two shapes, by what they are called on the card. The width is implied
	// by the extension and that is the whole of how the interpreter knows it.
	nextWideSuffix  = ".NX2"
	nextPaperSuffix = ".NXI"
	nextWideWidth   = 320
	nextPaperWidth  = 256
	nextWideHeight  = 256
	nextPaperHeight = 192
	// And the same two shapes compressed. The interpreter takes either these
	// or the double extensions Gfx2Next writes, .NX2.ZX0 and .NXI.ZX0, and
	// probes the compressed names first; these are the three-letter synonyms,
	// which is what a filesystem with no long names leaves room for
	// (gfxExtTab, src/overlay2.asm).
	nextWideZipped  = ".N2Z"
	nextPaperZipped = ".NXZ"
	// nextDAADPaletteSize is the palette, two bytes an entry because a colour
	// here is nine bits, and nextDAADEntries how many there are of it.
	nextDAADPaletteSize = 512
	nextDAADEntries     = 256
	// nextTransparentInk is the index the interpreter stamps with the
	// transparent colour on every picture load, so it is not a colour a
	// drawing may paint with.
	nextTransparentInk = 255
	// nextReservedByte is the Next's global transparency colour, RGB332 $E3.
	// The hardware compares the top eight bits of a palette entry against it,
	// so a colour that lands on this value is a hole wherever it is used.
	nextReservedByte = 0xE3
	// nextDodgeByte is that colour nudged one step up the green scale, which
	// is the same magenta to the eye and is not the transparent one. It is the
	// value the interpreter itself substitutes (l2_palette_load,
	// src/overlay2.asm:229-257).
	nextDodgeByte = 0xE7
)

// nextDAADPicture turns a PCX into the file the interpreter opens, and says
// which of the two shapes it came out as and how many of its colours had to be
// moved off the reserved one.
//
// The shape follows from the artwork rather than from a flag: 256 pixels across
// is the classic paper area with a border around it, and 320 is the whole
// screen edge to edge. Those are the only two widths there are, so a PCX of
// either width names its own form and a PCX of any other width is refused.
//
// The height is whatever the drawing is, which is the same answer pcPicture
// gives and for the same reason: La Aventura Original's rooms are not as tall
// as its title. Here it costs nothing at all — the interpreter derives the
// height from the file's length and draws a short picture against the top of
// its area, leaving the rest to the border.
func nextDAADPicture(file []byte, compress bool) (body []byte, suffix string, dodged int, err error) {
	image, err := media.ReadPCX(file)
	if err != nil {
		return nil, "", 0, err
	}

	suffix, err = nextDAADShape(image.Width, image.Height)
	if err != nil {
		return nil, "", 0, err
	}

	if err := nextDAADOpaque(image.Pixels); err != nil {
		return nil, "", 0, err
	}

	palette, dodged := nextDAADPaletteOf(image.Palette)

	pixels := image.Width * image.Height

	body = make([]byte, 0, nextDAADPaletteSize+pixels)
	body = append(body, palette...)
	body = append(body, image.Pixels[:pixels]...)

	// The length is the geometry here, so it is worth the one assertion rather
	// than trusting the arithmetic above: the interpreter works the height back
	// out of the size and refuses a file that is not an exact number of rows —
	// and it refuses it silently, drawing nothing.
	if want := nextDAADPaletteSize + pixels; len(body) != want {
		return nil, "", 0, fmt.Errorf(
			"built %d bytes for a %dx%d picture and it has to be exactly %d",
			len(body), image.Width, image.Height, want)
	}

	if compress {
		body, suffix, err = nextDAADZip(body, suffix)
		if err != nil {
			return nil, "", 0, err
		}
	}

	return body, suffix, dodged, nil
}

// nextDAADZip packs a picture with ZX0 and renames it for the shape it is.
//
// The format is ZX0 classic, and that word is load-bearing: it is a different
// stream from the one every other machine here gets, not a dialect of it. The
// interpreter's depacker says so in capitals — "FORMAT: ZX0 CLASSIC (v1), and
// that is a hard requirement", src/overlay2.asm — and zx0.CompressClassic is
// what writes it. Hand this path zx0.Compress instead and the pictures do not
// appear at all, which is how this was found.
//
// # Two streams and not one
//
// The palette is packed on its own and the pixels after it, which is what
// Gfx2Next writes: "A compressed file holds one ZX0 stream or several back to
// back (Gfx2Next writes two: the palette, then the pixels)". One stream for
// the whole file is allowed by that same sentence and is five bytes smaller,
// and this wrote one at first. It is written the way the tooling writes it
// because there is no reason to be the only thing that does not.
//
// # Why it is read back here
//
// The round trip cannot prove the interpreter agrees with us — only running it
// can, as the above cost us — but it does catch the class of failure where the
// coder emits a stream its own decoder cannot read, and it costs a few
// milliseconds against a failure mode that is silent on the far end.
func nextDAADZip(raw []byte, suffix string) ([]byte, string, error) {
	var zipped []byte

	for _, part := range [][]byte{raw[:nextDAADPaletteSize], raw[nextDAADPaletteSize:]} {
		stream := zx0.CompressClassic(part)

		back, err := zx0.DecompressClassic(stream)
		if err != nil {
			return nil, "", fmt.Errorf("the compressed picture does not read back: %w", err)
		}

		if !bytes.Equal(back, part) {
			return nil, "", fmt.Errorf(
				"a compressed stream reads back as %d bytes and it went in as %d",
				len(back), len(part))
		}

		zipped = append(zipped, stream...)
	}

	switch suffix {
	case nextPaperSuffix:
		return zipped, nextPaperZipped, nil
	case nextWideSuffix:
		return zipped, nextWideZipped, nil
	}

	return nil, "", fmt.Errorf("%q is not a picture this compresses", suffix)
}

// nextDAADShape picks the form from the width and checks the height against it.
func nextDAADShape(width, height int) (string, error) {
	var (
		suffix string
		tall   int
	)

	switch width {
	case nextPaperWidth:
		suffix, tall = nextPaperSuffix, nextPaperHeight
	case nextWideWidth:
		suffix, tall = nextWideSuffix, nextWideHeight
	default:
		return "", fmt.Errorf(
			"a NEXTDAAD picture is %d pixels wide for the paper area or %d for the whole "+
				"screen, and this one is %d",
			nextPaperWidth, nextWideWidth, width)
	}

	if height < 1 {
		return "", fmt.Errorf("a picture with no rows has nothing to draw")
	}

	if height > tall {
		return "", fmt.Errorf(
			"a %d-wide NEXTDAAD picture is at most %d rows and this one is %d",
			width, tall, height)
	}

	return suffix, nil
}

// nextDAADOpaque refuses a drawing that paints with the reserved index.
//
// Index 255 is not a colour here: the interpreter stamps it with the
// transparent colour on every picture load, so every pixel carrying it is a
// hole showing the text layer through. A converter cannot tell a hole somebody
// meant from one a 256-colour quantisation left behind, and the second is by
// far the likelier — so it is refused rather than drawn. Opaque artwork
// quantises into 0 to 254, which is 255 colours and not 256.
func nextDAADOpaque(pixels []byte) error {
	if slices.Contains(pixels, nextTransparentInk) {
		return fmt.Errorf(
			"this picture paints with colour %d, which the interpreter reserves for "+
				"transparency: every pixel of it would be a hole showing the text "+
				"underneath, so opaque artwork has to quantise into 0 to %d",
			nextTransparentInk, nextTransparentInk-1)
	}

	return nil
}

// nextDAADPaletteOf packs a 24-bit palette into the Next's nine, and says how
// many entries had to be moved off the reserved colour.
//
// Three bits a channel, 512 colours, across two bytes an entry: the top eight
// bits of the colour in the first and the ninth bit of blue in the second. Bit
// 7 of the second byte is the Layer 2 priority flag, which is left clear
// because nothing here means to ask for it.
//
// The whole 512 bytes go out whatever the drawing used, padded with zeros,
// because the interpreter programs 256 entries and never asks how many the
// artwork wanted.
//
// The channels are truncated and not rounded, which is what the format's own
// reference prescribes for an exporter. Rounding to the nearest of the eight
// levels is the more faithful conversion — and a different file: it is what
// Gfx2Next does, so rounding here would stop us agreeing byte for byte with the
// kit's own output on the same artwork.
func nextDAADPaletteOf(from [768]byte) (palette []byte, dodged int) {
	palette = make([]byte, nextDAADPaletteSize)

	for i := range nextDAADEntries {
		r, g, b := from[i*3], from[i*3+1], from[i*3+2]

		first := r&0xE0 | g>>3&0x1C | b>>6
		second := b >> 5 & 1

		// The reserved colour, moved out of the way. The interpreter would do
		// this itself on the way in, and the format's reference says not to
		// lean on that because it changes the author's colour without saying
		// so — so it is done here, where it can be said out loud.
		if first == nextReservedByte && i != nextTransparentInk {
			first = nextDodgeByte
			dodged++
		}

		palette[i*2] = first
		palette[i*2+1] = second
	}

	return palette, dodged
}

// nextDAADPictureName is what a picture is called in the release: three digits
// and the extension, which is the mould the interpreter writes the number into
// (gfxName, src/gfxcache.asm:120).
func nextDAADPictureName(number int, suffix string) string {
	return fmt.Sprintf("%03d%s", number, suffix)
}

// nextDAADPictures turns every PCX into its own file, in number order so that
// two builds of one adventure come out the same.
//
// It comes back with a name apiece and not just the bodies, because the name
// is not a function of the number alone: the extension says how wide the
// drawing is, and a build may hold both shapes.
//
// Every drawing is written under its own number and none is dropped for being
// a repeat of another, which is the choice the +3, the PCW and the PC make too
// and for the same reason: there is no index here mapping numbers to places.
// The interpreter builds a filename out of the number and opens that, so a
// drawing serving three locations is three files.
func nextDAADPictures(
	pictures map[int][]byte, compress bool, notes Notes, report Progress,
) (map[int][]byte, map[int]string, []int, error) {
	numbers := make([]int, 0, len(pictures))
	for number := range pictures {
		numbers = append(numbers, number)
	}

	sort.Ints(numbers)

	// The build runs several at a time, so what it learns about each picture
	// comes back under a lock rather than out of the callback.
	var (
		turn   sync.Mutex
		names  = make(map[int]string, len(numbers))
		dodged int
	)

	bodies, err := compressPictures(numbers, report, func(number int) ([]byte, error) {
		body, suffix, moved, err := nextDAADPicture(pictures[number], compress)
		if err != nil {
			return nil, fmt.Errorf("picture %d: %w", number, err)
		}

		turn.Lock()
		names[number] = nextDAADPictureName(number, suffix)
		dodged += moved
		turn.Unlock()

		return body, nil
	})
	if err != nil {
		return nil, nil, nil, err
	}

	if dodged > 0 {
		notes.say(NoticeSaid,
			"%d palette entries across the pictures are the exact magenta the Next reads "+
				"as transparent, and are moved one step in green so that they draw instead "+
				"of punching a hole",
			dodged)
	}

	built := make(map[int][]byte, len(numbers))
	for i, number := range numbers {
		built[number] = bodies[i]
	}

	return built, names, numbers, nil
}
