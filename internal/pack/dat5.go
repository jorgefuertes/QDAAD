package pack

import (
	"encoding/binary"
	"fmt"
	"sort"

	"github.com/jorgefuertes/QDAAD/internal/zx0"
)

// The archive ADP reads, which is not the one the classic interpreters do.
//
// There are two, and finding that out cost an afternoon with an emulator. The
// classic archive — signature 0x0300, the one stimages.go writes and the one
// DAAD READY's ATARIST.BAT builds — is what DSTEI3.PRG plays, illustrations and
// all. Hand the same file to ADP on an Atari and it stops with "Panic: Illegal
// Instruction" at a program counter of 0x108, which is low memory and not
// anywhere a program is: it jumped through a pointer it never set. It does that
// with an archive built here and with the one inside The Secret of Barron
// Wood's own Atari disk, and it starts only when the archive holds nothing.
//
// What it wants is DAT5, and ADP's source says why the other one cannot work.
// Its reader knows the classic signature perfectly well (dmg.cpp:1682) and its
// own dmg tool reads ours without complaint — "Version2, big endian", every
// picture decoded and ok — but the Atari build only ever converts
// ImageMode_PlanarST and ImageMode_PlanarFalcon (src-atarist/video.cpp:154), and
// the classic path never reaches either. Measured, not deduced: converting the
// Barron Wood archive to DAT5 with ADP's own tool and changing nothing else
// makes the same binary draw the same title screen and play.
//
// So this is DAT5, big-endian like everything else on this machine:
//
//	the header, sixteen bytes
//	  6  "DAT" and 0x00 0x00 0x05
//	  2  the screen's width
//	  2  its height
//	  2  the first entry the table holds
//	  2  the last
//	  1  the colour mode: 6 is four planes in the Atari's own word order
//	  1  flags
//
//	then one 32-byte entry per index from the first to the last
//	  4  where the data is
//	  4  how much of it there is, palette and pixels together
//	  1  0 for a picture, 1 for a sound
//	  1  how many bits a pixel
//	  2  flags: 8 compressed, 0x10 floating, 0x20 buffered
//	  2  X
//	  2  Y
//	  2  width
//	  2  height
//	  1  the first palette entry the data carries
//	  1  the last
//
//	then, at each offset, the palette as three bytes a colour and the pixels
//	behind it, compressed with ZX0
//
// Two things in there are easier than the classic archive rather than harder.
// The palette is plain 24-bit RGB with none of the nibble-turning the ST's own
// words need, and the pixels are the machine's native screen layout — sixteen
// pixels to four plane words — which is what stPlanar already writes, with no
// regrouping at all.
const (
	stDAT5Header   = 16
	stDAT5Entry    = 32
	stDAT5Depth    = 4
	stDAT5Image    = 0
	stDAT5ZX0      = 0x0008
	stDAT5Floating = 0x0010
	stDAT5Buffered = 0x0020
	// stDAT5CGABlue picks the blue of the two four-colour palettes a CGA has,
	// and it means nothing at all on an Atari: this archive holds four planes
	// of a sixteen-colour screen and no CGA ever looks at it.
	//
	// It is written because the reference writes it. ADP reads bit 0 of a
	// classic archive's flags as the choice between the two CGA palettes
	// (dmg.cpp:1585) — which is the bit img2daad uses for something else
	// entirely, the float flag — so a fixed picture comes out blue, and
	// converting one of those to DAT5 with ADP's own tool sets this. Leaving it
	// off is the one byte that stopped the table matching.
	stDAT5CGABlue = 0x0040
)

// dat5Image is one picture ready to go in: the palette as ADP holds it, the
// pixels in the layout the colour mode asks for, and where on the screen the
// drawing goes.
type dat5Image struct {
	// palette is three bytes a colour, and first is the entry the first of
	// them lands on. A mode that leaves the bottom of the palette to DAAD's
	// own inks starts above them.
	palette []byte
	first   byte
	// pixels are already in the mode's layout: nothing between here and the
	// compressor rearranges them.
	pixels []byte
	// depth is how many bits a pixel the entry declares, which is the number
	// of planes where there are planes.
	depth byte
	// at is the column the drawing starts at, and width and height its own
	// size rather than the screen's.
	at            int
	width, height int
}

// dat5Format is what tells one archive from another.
//
// Everything else is shared — the header, the table, the entries, ZX0 — and
// this is the whole of the difference. The colour mode is the number ADP writes
// at offset 0x0E and switches its decoder on; the screen is what it reads the
// mode off, because a 320x200 archive of eight planes is a VGA and the same
// archive of four is a VGA16 (dmg.cpp:896-901).
type dat5Format struct {
	mode          byte
	width, height int
	picture       func(file []byte, lines int) (dat5Image, error)
}

// The three of them: the Atari, which interleaves its planes by the word; the
// Amiga, which keeps one complete bitmap per plane; and the desktop, which is
// the Amiga's layout with eight planes instead of four and the PC's 256
// colours instead of sixteen.
//
// Measured rather than deduced. A picture whose first sixteen pixels are 0 to
// 15, written by ADP's own dmg with -mode planar4 and no compression, comes
// back 55 55 / 33 33 / 0f 0f / 00 ff at forty bytes a row and 96 rows a plane;
// and the same tool with -mode planar8 writes plane 0 whole before plane 1
// starts, lowest bit first, which is the Amiga's order with four more planes.
var (
	dat5PlanarST = dat5Format{
		mode:   6, // DMG_DAT5_COLORMODE_PLANAR4ST
		width:  stCanvasWidth,
		height: stCanvasHeight,
		picture: func(file []byte, lines int) (dat5Image, error) {
			return stPlanarImage(file, lines, func(screen []byte, lines int) []byte {
				return stPlanar(screen)[:lines*stBytesPerLine]
			})
		},
	}

	dat5Planar = dat5Format{
		mode:   3, // DMG_DAT5_COLORMODE_PLANAR4
		width:  stCanvasWidth,
		height: stCanvasHeight,
		picture: func(file []byte, lines int) (dat5Image, error) {
			return stPlanarImage(file, lines, amigaPlanar)
		},
	}

	dat5Planar8 = dat5Format{
		mode:    5, // DMG_DAT5_COLORMODE_PLANAR8
		width:   pcCanvasWidth,
		height:  pcCanvasHeight,
		picture: desktopDAT5Image,
	}
)

// stDAT5Archive builds the PART1.DAT that ADP reads.
//
// lines is how tall each drawing is cut to, as in stArchive, and the pictures
// come in as the same whole-screen PCX: everything up to the planes is shared,
// and what differs is the container and the coding.
func dat5Archive(
	format dat5Format, pictures, sounds map[int][]byte, lines int, report Progress,
) ([]byte, error) {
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

	// The samples share the table with the drawings, because they share the
	// numbering: a sample is played by pointing PICTURE at its slot, which
	// succeeds on a sound where it would have drawn a picture, and then asking
	// for it with SFX (ddb_run.cpp:3954 and 4284). So the two cannot be in the
	// same slot, and a release that tried would be a drawing that went missing.
	noises, err := dat5Sounds(sounds, pictures)
	if err != nil {
		return nil, err
	}

	// The table runs from the first entry to the last and not from zero: an
	// adventure whose drawings start at location 3 writes no entries for 0, 1
	// and 2, which is the whole of why this container is smaller than the
	// classic one for the same pictures.
	//
	// With nothing at all the table still has to hold one entry, because a
	// last below the first is what ADP reads as a broken file
	// (dmg.cpp:891-895). An empty entry is a slot with no offset, which is what
	// it would have written for a gap anyway.
	first, last := 0, 0

	for i, n := range append(append([]int{}, numbers...), sortedKeys(noises)...) {
		if i == 0 {
			first, last = n, n

			continue
		}

		first, last = min(first, n), max(last, n)
	}

	built, err := compressPictures(numbers, report, func(n int) ([]byte, error) {
		one, err := dat5Picture(format, pictures[n], lines)
		if err != nil {
			return nil, fmt.Errorf("picture %d: %w", n, err)
		}

		return one, nil
	})
	if err != nil {
		return nil, err
	}

	table := (last - first + 1) * stDAT5Entry
	out := make([]byte, stDAT5Header+table)

	copy(out, []byte{'D', 'A', 'T', 0x00, 0x00, 0x05})
	binary.BigEndian.PutUint16(out[0x06:], uint16(format.width))
	binary.BigEndian.PutUint16(out[0x08:], uint16(format.height))
	binary.BigEndian.PutUint16(out[0x0A:], uint16(first))
	binary.BigEndian.PutUint16(out[0x0C:], uint16(last))
	out[0x0E] = format.mode

	place := func(n int, body []byte) {
		entry := out[stDAT5Header+(n-first)*stDAT5Entry:][:stDAT5Entry]

		copy(entry, body[:stDAT5Entry])
		binary.BigEndian.PutUint32(entry[0x00:], uint32(len(out)))
		binary.BigEndian.PutUint32(entry[0x04:], uint32(len(body)-stDAT5Entry))

		out = append(out, body[stDAT5Entry:]...)
	}

	for i, n := range numbers {
		place(n, built[i])
	}

	for _, n := range sortedKeys(noises) {
		place(n, noises[n])
	}

	return out, nil
}

// sortedKeys is the numbers of a slot map, in order, so that two builds of one
// adventure lay their archive out the same way.
func sortedKeys(of map[int][]byte) []int {
	out := make([]int, 0, len(of))
	for n := range of {
		out = append(out, n)
	}

	sort.Ints(out)

	return out
}

// dat5Picture turns one PCX into its entry and the data that goes behind it.
//
// The offset and the length in the entry are left at zero: only the archive
// knows where the picture will land, and the length is what is behind it.
func dat5Picture(format dat5Format, file []byte, lines int) ([]byte, error) {
	image, err := format.picture(file, lines)
	if err != nil {
		return nil, err
	}

	pixels := image.pixels
	packed := zx0.Compress(pixels)

	flags := uint16(stDAT5CGABlue)
	if len(packed) < len(pixels) {
		flags |= stDAT5ZX0
		pixels = packed
	}

	out := make([]byte, stDAT5Entry, stDAT5Entry+len(image.palette)+len(pixels))

	out[0x08] = stDAT5Image
	out[0x09] = image.depth

	// Fixed and not floating, for the reason every other target here pins its
	// drawings to the top: by the time a PICTURE runs, the window is the one
	// the adventure last printed in.
	binary.BigEndian.PutUint16(out[0x0A:], flags)
	binary.BigEndian.PutUint16(out[0x0C:], uint16(image.at))
	binary.BigEndian.PutUint16(out[0x10:], uint16(image.width))
	binary.BigEndian.PutUint16(out[0x12:], uint16(image.height))

	out[0x14] = image.first
	out[0x15] = image.first + byte(len(image.palette)/3-1)

	return append(append(out, image.palette...), pixels...), nil
}

// stPlanarImage is the picture of the two sixteen-bit machines: a whole screen
// reduced to the sixteen colours they draw with, laid out in planes.
//
// It is where their two archives meet. Both start from the same reduction and
// what differs is the plane order, which is the argument.
func stPlanarImage(
	file []byte, lines int, planar func(screen []byte, lines int) []byte,
) (dat5Image, error) {
	if lines == 0 {
		lines = imageLines
	}

	if lines < 1 || lines > stCanvasHeight {
		return dat5Image{}, fmt.Errorf("a picture is between 1 and %d lines tall, not %d",
			stCanvasHeight, lines)
	}

	palette, screen, err := stCanvas(file)
	if err != nil {
		return dat5Image{}, err
	}

	// The palette as ADP holds it: three bytes a colour, and each component the
	// four bits the machine has, doubled into a byte. That doubling is the
	// inverse of what Pal2RGB does on the way in (ddb_pal.cpp:84-107), so a
	// picture written here and read back by ADP's own tool comes out in the
	// colours it went in with.
	colours := make([]byte, 0, stColours*3)
	for _, c := range palette {
		colours = append(colours,
			stSpread(byte(c>>8)&0x0F),
			stSpread(byte(c>>4)&0x0F),
			stSpread(byte(c)&0x0F))
	}

	// The picture's own rows out of the screen, in the machine's own plane
	// order. No regrouping either way: this is the layout each one draws from,
	// which is what the classic archive's clip exists to undo.
	return dat5Image{
		palette: colours,
		pixels:  planar(screen, lines),
		depth:   stDAT5Depth,
		width:   stCanvasWidth,
		height:  lines,
	}, nil
}

// stSpread turns a four-bit component into the byte ADP stores for it, by
// doubling the nibble: 0 stays 0 and 15 becomes 255, with nothing drifting in
// between.
func stSpread(nibble byte) byte { return nibble<<4 | nibble }

// stDAT5Archive is the Atari's.
func stDAT5Archive(
	pictures, sounds map[int][]byte, lines int, report Progress,
) ([]byte, error) {
	return dat5Archive(dat5PlanarST, pictures, sounds, lines, report)
}

// amigaDAT5Archive is the Amiga's, which differs in the two fields of
// dat5Format and in nothing else.
func amigaDAT5Archive(
	pictures, sounds map[int][]byte, lines int, report Progress,
) ([]byte, error) {
	return dat5Archive(dat5Planar, pictures, sounds, lines, report)
}
