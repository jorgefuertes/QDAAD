package pack

import (
	"encoding/binary"
	"fmt"
	"sort"

	"github.com/jorgefuertes/QDAAD/internal/media"
)

// The illustrations of an Atari ST build, which do not travel as files: they go
// into one archive, PART1.DAT, and the interpreter seeks in it by location.
//
// The format is img2daad's, and it is first-hand from both ends. The converter
// is in the checkout as PHP and documents itself at img2daad.php:48-77, and our
// own decompiler reads these archives back
// (cmd/qundaad/decompiler/archive.go:299), so what is below is read rather than
// measured. Its first line is worth quoting: "meant to be used with Amiga and
// Atari ST targets only (or any compatible as ADP)" — one archive for the two
// interpreters this machine has.
//
// Everything in it is big-endian, as a 68000 is:
//
//	the header, ten bytes
//	  2  signature, 0x0300
//	  2  screen mode: 0 is 320x200, which is DAAD's
//	  2  how many pictures
//	  4  the length of the whole file
//
//	then 256 slots of 48 bytes, zero where there is no picture
//	  4  where the pixels are
//	  2  flags
//	  2  X, or the sample rate when the slot holds a sound
//	  2  Y
//	  1  the first palette entry the interpreter may touch
//	  1  the last
//	 32  the palette, sixteen words
//	  4  0xDAADDAAD on an Amiga, to say the palette is four bits
//
//	then the pictures, each behind its own six bytes
//	  2  width, bit 15 set when the pixels are compressed
//	  2  height, bit 15 set when the slot holds a sound
//	  2  how many bytes of pixels follow
//
// What is not written here is sound. A slot can hold a sample — flag 0x10, and
// the rate where X would be — and no adventure in this project has one.
const (
	stArchiveSignature = 0x0300
	stArchiveLowRes    = 0 // the 320x200 screen, which is the only one DAAD draws on
	stArchiveHeader    = 10
	stArchiveSlots     = 256
	stArchiveSlotSize  = 48
	stArchiveTable     = stArchiveSlots * stArchiveSlotSize

	// stPlanes is how many bit planes a sixteen-colour ST screen has, and
	// stCanvasWidth and stCanvasHeight the screen itself.
	//
	// The canvas is not a limit to be generous about. The palette is collected
	// off the whole of it in a fixed order — down the first column, then the
	// next — so a picture that is not a whole screen would come out with its
	// colours in different places and draw in the wrong ones. The reference
	// refuses anything else outright (png.php:33-34) and so does this.
	stPlanes       = 4
	stCanvasWidth  = 320
	stCanvasHeight = 200
	stBytesPerLine = stCanvasWidth * stPlanes / 8

	// stColours is the palette, and stWhite where the whitest of them has to
	// end up.
	//
	// That is not tidiness. The ST interpreter draws its text in colour 1 by
	// default, and png.php:3-6 records what happens when the white is anywhere
	// else: "if I put the whitest color at palette entry 15, the Atari ST
	// interpreter shows white text if either you execute INK 1 or do nothing.
	// But if I use any other number, i.e. 7, then you have to do INK 8". So the
	// palette is sorted, black to 0 and white to 15, and every pixel is
	// renumbered to follow.
	stColours = 16
	stBlack   = 0
	stWhite   = 15

	// stPictureHeader is the six bytes in front of a picture's pixels, and
	// stCompressed the bit the width carries when they are packed.
	stPictureHeader = 6
	stCompressed    = 0x8000

	// stFixed is the flag a picture goes in with: drawn where X and Y say
	// rather than wherever the last window was.
	//
	// Bit 2 is in it because img2daad.php:538-539 puts it there, under a
	// comment that reads "CGAP01 ; No idea". Nothing in the interpreters or in
	// our decompiler does anything with it and it is in every real archive, so
	// it goes in here too.
	stFixed = 0x0004
)

// stArchive builds PART1.DAT.
//
// lines is how tall each drawing is cut to, or zero for the reference's own
// default of 96 — IMGLINES, the one number every target of DAAD READY crops to.
// Unlike the PC's, this height is not taken from the file: a picture here is a
// window onto a whole screen and the screen is always 320 by 200, so the height
// says where the window ends rather than how big the drawing was.
//
// A release with no drawings still gets an archive, and that is not a courtesy:
// without one nothing starts. ADP paints "File not found" on a red bar and the
// Atari's own interpreter puts up an empty GEM alert and freezes, both measured
// under Hatari with everything else in place.
func stArchive(pictures map[int][]byte, lines int, report Progress) ([]byte, error) {
	if lines == 0 {
		lines = imageLines
	}

	if lines < 1 || lines > stCanvasHeight {
		return nil, fmt.Errorf("a picture is between 1 and %d lines tall, not %d",
			stCanvasHeight, lines)
	}

	numbers := make([]int, 0, len(pictures))
	for n := range pictures {
		numbers = append(numbers, n)
	}

	sort.Ints(numbers)

	for _, n := range numbers {
		if n < 0 || n >= stArchiveSlots {
			return nil, fmt.Errorf(
				"picture %d: an archive holds %d of them, numbered from zero", n, stArchiveSlots)
		}
	}

	// Each drawing comes back as its own slot with the pixels behind it, which
	// is the one shape that carries both without a second return value: the
	// palette lives in the slot and the offset in front of it is the only field
	// that cannot be known until the archive is laid out.
	built, err := compressPictures(numbers, report, func(n int) ([]byte, error) {
		one, err := stPicture(pictures[n], lines)
		if err != nil {
			return nil, fmt.Errorf("picture %d: %w", n, err)
		}

		return one, nil
	})
	if err != nil {
		return nil, err
	}

	out := make([]byte, stArchiveHeader+stArchiveTable)

	binary.BigEndian.PutUint16(out[0:], stArchiveSignature)
	binary.BigEndian.PutUint16(out[2:], stArchiveLowRes)
	binary.BigEndian.PutUint16(out[4:], uint16(len(numbers)))

	for i, n := range numbers {
		slot := out[stArchiveHeader+n*stArchiveSlotSize:][:stArchiveSlotSize]

		copy(slot, built[i][:stArchiveSlotSize])
		binary.BigEndian.PutUint32(slot[0:], uint32(len(out)))

		out = append(out, built[i][stArchiveSlotSize:]...)
	}

	binary.BigEndian.PutUint32(out[6:], uint32(len(out)))

	return out, nil
}

// stPicture turns one PCX into its slot and the pixels that go behind it.
//
// The offset in the first four bytes is left at zero: only the archive knows
// where the picture will land.
func stPicture(file []byte, lines int) ([]byte, error) {
	palette, screen, err := stCanvas(file)
	if err != nil {
		return nil, err
	}

	pixels := stClip(stPlanar(screen), stCanvasWidth, lines)

	packed, smaller := stPack(pixels, screen, stCanvasWidth, lines)

	width := stCanvasWidth
	if smaller {
		pixels = packed
		width |= stCompressed
	}

	out := make([]byte, stArchiveSlotSize, stArchiveSlotSize+stPictureHeader+len(pixels))

	binary.BigEndian.PutUint16(out[4:], stFixed)

	// X and Y stay at zero and the drawing is put at the top left, for the
	// reason every other target here pins its pictures to the top: by the time
	// a PICTURE runs, the window is the one the adventure last printed in, so a
	// drawing that floats lands on the text.
	out[11] = stColours - 1 // the last palette entry, so the whole of it

	stWritePalette(out[12:44], palette)

	// out[44:48] is where an Amiga archive writes 0xDAADDAAD, to say its
	// palette is four bits and not three. This is an Atari one, and the two
	// cannot share: the ST sends all four bits to the chip of its own accord,
	// and the Amiga's interpreter had to be patched to stop cropping the fourth
	// (img2daad.php:124-172). So the signature stays out.

	out = binary.BigEndian.AppendUint16(out, uint16(width))
	out = binary.BigEndian.AppendUint16(out, uint16(lines))
	out = binary.BigEndian.AppendUint16(out, uint16(len(pixels)))

	return append(out, pixels...), nil
}

// The cover, which is a DEGAS file and not an archive entry at all.
//
// DEGAS is the Atari's own paint format and what a screen is saved as, so a
// cover goes out as one: a word of resolution, the palette, and the screen as
// the chip reads it.
//
//	2      resolution: 0 is the 320x200 one
//	32     the palette, sixteen words, nibbles turned round
//	32000  the screen, four planes interleaved by the word
//	32     DEGAS Elite's colour cycling
//
// The last thirty-two are the one part worth a note. A plain .PI1 is 32034
// bytes and stops at the pixels; DEGAS Elite added a table of four animation
// channels and the files everybody has are 32066. Both the reference converter
// and this write the table as zeros — png.php:234-236 pads to 32066 under a
// comment saying it is unclear why — while La Aventura Original's own cover,
// saved in 1989 by somebody with DEGAS Elite in front of them, has a 1 in each
// of the four directions, which is the value that means "off".
const (
	stDegasLowRes  = 0
	stDegasPalette = stColours * 2
	stDegasScreen  = stCanvasWidth * stCanvasHeight / 2
	stDegasCycling = 32
	stDegasSize    = 2 + stDegasPalette + stDegasScreen + stDegasCycling
)

// stDegas turns a PCX into the cover.
func stDegas(file []byte) ([]byte, error) {
	palette, screen, err := stCanvas(file)
	if err != nil {
		return nil, err
	}

	out := make([]byte, 2, stDegasSize)

	binary.BigEndian.PutUint16(out, stDegasLowRes)

	out = append(out, make([]byte, stDegasPalette)...)
	stWritePalette(out[2:], palette)

	out = append(out, stPlanar(screen)...)

	return append(out, make([]byte, stDegasCycling)...), nil
}

// stCanvas reads a picture and gives back the sixteen colours it draws with and
// the screen of palette entries behind them.
//
// It is where the two archives meet: both start from a whole screen reduced the
// same way, and what differs is the container and what each does with the
// planes. See stDAT5Archive.
func stCanvas(file []byte) (palette [stColours]uint16, screen []byte, err error) {
	image, err := media.ReadPCX(file)
	if err != nil {
		return palette, nil, err
	}

	if image.Width != stCanvasWidth || image.Height != stCanvasHeight {
		return palette, nil, fmt.Errorf(
			"an Atari picture is a whole %dx%d screen and this one is %dx%d: "+
				"the palette is read off the screen in a fixed order, so a part of one "+
				"would draw in the wrong colours",
			stCanvasWidth, stCanvasHeight, image.Width, image.Height)
	}

	return stScreen(image)
}

// stScreen reduces a PCX to the sixteen colours an ST draws with and the screen
// of palette entries that goes with them.
//
// Every step of it is the reference's, down to the order things are looked at,
// because every step decides which colour ends up where:
//
//   - the colours are collected down the first column and then the next, in the
//     order they turn up, which is png.php:43-51;
//   - a picture using fewer than sixteen has the rest filled with white;
//   - each one is cut to four bits a component, rounding up on bit 3;
//   - the black goes to entry 0 and the white to entry 15, and where there is
//     no pure black or white the nearest colour is moved instead.
func stScreen(image *media.PCX) (palette [stColours]uint16, screen []byte, err error) {
	const white = 0xFFFFFF

	rgb := func(at int) int {
		p := int(image.Pixels[at]) * 3

		return int(image.Palette[p])<<16 | int(image.Palette[p+1])<<8 | int(image.Palette[p+2])
	}

	var found []int

	seen := map[int]bool{}

	for x := range stCanvasWidth {
		for y := range stCanvasHeight {
			c := rgb(y*stCanvasWidth + x)
			if !seen[c] {
				seen[c] = true

				found = append(found, c)

				if len(found) > stColours {
					return palette, nil, fmt.Errorf(
						"an Atari screen draws %d colours and this picture has more",
						stColours)
				}
			}
		}
	}

	// A picture of fewer than sixteen colours has the rest filled with white,
	// and with white repeated rather than deduplicated: those entries are never
	// pointed at by a pixel, because a pixel is matched against the first
	// colour equal to it.
	at := make(map[int]int, len(found))
	for i, c := range found {
		if _, already := at[c]; !already {
			at[c] = i
		}
	}

	for len(found) < stColours {
		found = append(found, white)
	}

	for i, c := range found {
		palette[i] = stQuantise(c)
	}

	// Where black and white are now, and where they have to be. A picture with
	// no pure black in it gives up its nearest colour instead, and the same for
	// white — with the black excluded from that second search, for the very
	// rare picture whose one colour is nearest to both.
	black, white16 := -1, -1

	for i, c := range palette {
		if c == 0x000 && black < 0 {
			black = i
		}

		if c == 0xFFF && white16 < 0 {
			white16 = i
		}
	}

	if black < 0 {
		black = stNearest(palette, 0, 0, 0, -1)
	}

	if white16 < 0 {
		white16 = stNearest(palette, 0xF, 0xF, 0xF, black)
	}

	// The white first and then the black, which is the reference's order and
	// not interchangeable: moving the white can move the black, and the line
	// below is why the second search cannot simply be done first.
	swap := make([]int, stColours)
	for i := range swap {
		swap[i] = i
	}

	if white16 != stWhite {
		swap[stWhite], swap[white16] = white16, stWhite
		palette[white16], palette[stWhite] = palette[stWhite], palette[white16]

		if black == stWhite {
			black = white16
		}
	}

	if black != stBlack {
		swap[stBlack], swap[black] = black, stBlack
		palette[black], palette[stBlack] = palette[stBlack], palette[black]
	}

	screen = make([]byte, stCanvasWidth*stCanvasHeight)
	for i := range screen {
		screen[i] = byte(swap[at[rgb(i)]])
	}

	return palette, screen, nil
}

// stQuantise cuts a 24-bit colour to the four bits a component an STE palette
// holds, packed as 0x0RGB.
//
// It rounds up when bit 3 of the byte is set, which is the reference's rule
// (png.php:113-116) and not the obvious one: an even division would put 0xFF at
// 15 and 0xF8 at 15 as well, and this puts 0x08 at 1 rather than at 0.
func stQuantise(colour int) uint16 {
	component := func(c int) int {
		n := c >> 4
		if c&0x08 != 0 {
			n++
		}

		return min(n, 0xF)
	}

	r := component((colour >> 16) & 0xFF)
	g := component((colour >> 8) & 0xFF)
	b := component(colour & 0xFF)

	return uint16(r<<8 | g<<4 | b)
}

// stNearest finds the palette entry closest to a colour, for a picture with no
// pure black or no pure white in it.
//
// The weights are the reference's, and so is the way they are applied: red's
// multiplies the square where green's and blue's are squared with the
// difference (png.php:253). That is almost certainly a slip in the original —
// the comment above it talks about three weights of 0.4, 0.4 and 0.2 — and it
// is copied rather than corrected, because the point of this function is to
// pick the entry the reference picks.
func stNearest(palette [stColours]uint16, r, g, b, skip int) int {
	best, closest := -1, 0.0

	for i, c := range palette {
		if i == skip {
			continue
		}

		pr := int(c>>8) & 0xF
		pg := int(c>>4) & 0xF
		pb := int(c) & 0xF

		distance := square(float64(abs(pr-r))) * 0.4
		distance += square(float64(abs(pg-g)) * 0.4)
		distance += square(float64(abs(pb-b)) * 0.2)

		if best < 0 || distance < closest {
			best, closest = i, distance
		}
	}

	return best
}

func square(x float64) float64 { return x * x }

func abs(x int) int {
	if x < 0 {
		return -x
	}

	return x
}

// stWritePalette writes the sixteen colours as the slot holds them: two bytes
// each, and every nibble turned round.
//
// The turning is the one thing in this format nothing on paper suggests. A
// Degas palette looks like it should hold xxxxRRRR GGGGBBBB and holds
// xxxxR0R3R2R1 G0G3G2G1 B0B3B2B1 instead — the low bit of each component
// leading rather than trailing — which is how a program written for an ST with
// three bits a component goes on working on an STE with four. img2daad.php:166
// writes it out in those words; png.php:89-99 does the rotation.
func stWritePalette(into []byte, palette [stColours]uint16) {
	for i, c := range palette {
		into[i*2] = stTwist(byte(c >> 8))
		into[i*2+1] = stTwist(byte(c))
	}
}

// stTwist rotates both nibbles of a byte one place right.
func stTwist(b byte) byte {
	nibble := func(n byte) byte { return n>>1 | (n&1)<<3 }

	return nibble(b&0x0F) | nibble(b>>4)<<4
}

// stPlanar turns the screen of palette entries into the bytes an ST's video
// chip reads: sixteen pixels at a time, four planes of a word each, the first
// pixel in the top bit.
func stPlanar(screen []byte) []byte {
	out := make([]byte, 0, stCanvasWidth*stCanvasHeight/2)

	for at := 0; at < len(screen); at += 16 {
		var planes [stPlanes]uint16

		for i := range 16 {
			value := screen[at+i]

			for p := range stPlanes {
				planes[p] = planes[p]<<1 | uint16(value>>p)&1
			}
		}

		for _, plane := range planes {
			out = append(out, byte(plane>>8), byte(plane))
		}
	}

	return out
}

// stClip cuts the top left of a planar screen down to a picture.
//
// What comes out is not a smaller screen: it is the same four planes regrouped
// eight pixels at a time instead of sixteen, four bytes to a group, which is
// what the interpreter blits. The walk is the reference's, which is itself Tim
// Gilbert's and carries his name in a comment saying nobody has tried to
// understand it (img2daad.php:640-641).
func stClip(screen []byte, width, height int) []byte {
	columns := width / 8

	out := make([]byte, 0, columns*height*stPlanes)

	line := 0

	for range height {
		group := 0

		for range columns {
			for p := range stPlanes {
				out = append(out, screen[line+group+p*2])
			}

			group++

			// Two eight-pixel columns share a group of four plane words, so
			// after the second one the walk steps over the whole group.
			if group%2 == 0 {
				group += (stPlanes - 1) * 2
			}
		}

		line += stBytesPerLine
	}

	return out
}

// stPack compresses a picture, and says whether it was worth it.
//
// The scheme is the interpreter's own and it works on palette entries rather
// than on planes: a nibble is a colour, and a colour whose bit is set in a
// sixteen-bit mask is followed by a second nibble saying how many more pixels
// of it there are. The nibbles go into 32-bit words filled from the bottom up
// and written big-endian, so the first pixel of a word is the low nibble of its
// last byte.
//
// Which colours are worth compressing is decided per colour and not for the
// picture: two nibbles for every run of a colour against one nibble for every
// pixel of it. A picture where that saves nothing is left alone, which the
// width's top bit is how the interpreter is told.
func stPack(planar, screen []byte, width, height int) (packed []byte, smaller bool) {
	const longestRun = 16

	pixels := make([]byte, 0, width*height)
	for y := range height {
		pixels = append(pixels, screen[y*stCanvasWidth:y*stCanvasWidth+width]...)
	}

	// What each colour would cost either way, in nibbles.
	var asRuns, asPixels [stColours]int

	for at := 0; at < len(pixels); {
		colour := pixels[at]
		run := 1
		at++

		for run < longestRun && at < len(pixels) && pixels[at] == colour {
			run++
			at++
		}

		asRuns[colour] += 2
		asPixels[colour] += run
	}

	var (
		mask  uint16
		total int
	)

	for c := range stColours {
		if asRuns[c] < asPixels[c] {
			mask |= 1 << c
			total += asRuns[c]

			continue
		}

		total += asPixels[c]
	}

	// Nibbles to bytes, then the mask in front and the tail rounded up to a
	// whole word, because that is what the writer below emits.
	total = (total + 1) / 2
	total = 2 + ((total + 3) &^ 3)

	if total >= len(planar) {
		return nil, false
	}

	out := binary.BigEndian.AppendUint16(nil, mask)

	var (
		word  uint32
		count int
	)

	put := func(nibble byte) {
		word |= uint32(nibble) << (count * 4)

		count++
		if count == 8 {
			out = binary.BigEndian.AppendUint32(out, word)
			word, count = 0, 0
		}
	}

	for at := 0; at < len(pixels); {
		colour := pixels[at]
		at++

		put(colour)

		if mask&(1<<colour) == 0 {
			continue
		}

		repeats := byte(0)
		for at < len(pixels) && pixels[at] == colour && repeats < longestRun-1 {
			at++
			repeats++
		}

		put(repeats)
	}

	if count != 0 {
		out = binary.BigEndian.AppendUint32(out, word)
	}

	// The measurement above is an estimate of this, and the reference compares
	// the two the same way: a stream that came out no smaller than the planes
	// is thrown away rather than written with the bit set.
	if len(out) >= len(planar) {
		return nil, false
	}

	return out, true
}
