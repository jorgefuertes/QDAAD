// scrpcx turns a decompiled edition's illustrations into a sixteen-bit tree's.
//
//	go run ./script/scrpcx work/decomp/ao/atarist/part1/gfx examples/AO/Atari/ST/part1/gfx/scr
//	go run ./script/scrpcx work/decomp/ao/amiga/part1/gfx   examples/AO/Commodore/Amiga/part1/gfx/scr
//
// A third argument writes the edition's cover there as well, out of the
// decompiler's scr.png. It is worth doing per machine rather than once: the two
// editions' drawings are the same file to the byte, and their covers are the
// same artwork with sixteen different colours — one entry in common — because
// one was quantised for an Amiga's four bits a component and the other for an
// ST's three.
//
// These are the two targets in the project whose drawings are not borrowed. The
// Atari ST and Amiga editions of 1989 are in work/aventuras, the decompiler
// reads their archives, and what comes out goes back into an archive for the
// same machine — so the pictures a release carries are the pictures that machine
// showed. One program for both because the two archives hold the same thing: a
// window onto a 320x200 screen of sixteen colours.
//
// What it reads is the decompiler's own output rather than the archive:
// work/decomp/ao/<machine>/*/gfx holds every drawing as a PNG and an index.txt
// saying where each one was drawn and which locations it is for.
//
// # The canvas is the whole screen
//
// Unlike the Next's, these are not cropped pictures. An ST archive holds a
// window onto a 320x200 screen, and the palette is collected off the whole of
// that screen in a fixed order — so a drawing has to be put where it was,
// black around it, and the file has to be a whole screen. See
// internal/pack/stimages.go.
//
// Where it was is in the index: "fixed 40,0" under a 240x96 drawing is the
// middle of the screen, which is where the machine showed it. Those coordinates
// are used rather than a centring rule, because two of the drawings are not
// centred — the skull the game puts up when you die sits at 112,0, which is
// the middle for an 80-wide picture, and nothing says the next edition will
// agree.
//
// # The numbering is the location's
//
// DAAD shows a location's drawing with PICTURE @38, and flag 38 is the player's
// location, so the picture's number is the location's and a drawing used by
// three locations is written three times under three names. Same as
// script/amigapcx, and for the same reason.
//
// It needs work/, so a fresh checkout does not run it: what the tree carries is
// the PCX files it produced.
package main

import (
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The screen a sixteen-bit picture is a window onto. Not a choice and not
// negotiable: the archive's palette is read off a screen of exactly this size.
const (
	canvasWidth  = 320
	canvasHeight = 200
)

// How tall a window is: IMGLINES, which is 96 in every target of DAAD READY and
// what the packager crops to unless told otherwise. A drawing taller than this
// would have its bottom rows left out of the archive rather than out of the
// file, so it is worth saying here instead of finding out later.
const pictureLines = 96

// A drawing of one colour is not a drawing. The archives carry a small grey
// square filed under a location that is not one, which is reserved space for
// the engine rather than anything drawn.
const leastColours = 2

// screenColours is what four bitplanes draw at once. A picture with more cannot
// go into an archive at all, and the packager says so; saying it here names the
// file instead of the location.
const screenColours = 16

func main() {
	if len(os.Args) != 3 && len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr,
			"usage: scrpcx <decompiled gfx directory> <directory> [cover.pcx]")
		os.Exit(2)
	}

	cover := ""
	if len(os.Args) == 4 {
		cover = os.Args[3]
	}

	if err := run(os.Args[1], os.Args[2], cover); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// entry is one line of the decompiler's index: a drawing, where it was drawn,
// and which locations it is for.
type entry struct {
	number    int
	x, y      int
	locations []int
}

func run(from, into, cover string) error {
	index, err := readIndex(filepath.Join(from, "index.txt"))
	if err != nil {
		return err
	}

	if err := os.MkdirAll(into, 0o755); err != nil {
		return err
	}

	if cover != "" {
		if err := writeCover(filepath.Join(from, "png", "scr.png"), cover); err != nil {
			return err
		}
	}

	var (
		written  []int
		skipped  []string
		tooBig   []string
		bytesOut int
	)

	for _, e := range index {
		name := filepath.Join(from, "png", fmt.Sprintf("%03d.png", e.number))

		pixels, palette, width, height, err := readPNG(name)
		if err != nil {
			return err
		}

		switch {
		case len(palette)/3 < leastColours:
			skipped = append(skipped, fmt.Sprintf("%03d (%d colour)", e.number, len(palette)/3))

			continue
		case len(palette)/3 > screenColours:
			skipped = append(skipped, fmt.Sprintf("%03d (%d colours)", e.number, len(palette)/3))

			continue
		case e.x+width > canvasWidth || e.y+height > canvasHeight:
			tooBig = append(tooBig,
				fmt.Sprintf("%03d (%dx%d at %d,%d)", e.number, width, height, e.x, e.y))

			continue
		}

		// A drawing that would hang below the window is lifted into it rather
		// than cut off at the bottom.
		//
		// The archive can hold a picture's own height and its own Y — the
		// fields are in the entry — and nothing here writes them: a window is
		// 320 by IMGLINES at the top left, which is what DAAD READY's own chain
		// produces for every target it has. So the three drawings of part two
		// that were placed sixteen and twenty-four pixels down move up by that
		// much, and the whole of each is in the release.
		at := e.y
		if at+height > pictureLines {
			at = max(pictureLines-height, 0)

			fmt.Printf("%03d was drawn at y=%d and is %d tall, which a window of %d "+
				"does not hold: lifted to y=%d\n", e.number, e.y, height, pictureLines, at)
		}

		body := pcx(place(pixels, width, height, e.x, at), canvasWidth, canvasHeight, palette)

		for _, loc := range e.locations {
			out := filepath.Join(into, fmt.Sprintf("%03d.pcx", loc))
			if err := os.WriteFile(out, body, 0o644); err != nil {
				return err
			}

			written = append(written, loc)
			bytesOut += len(body)
		}
	}

	if len(written) == 0 {
		return fmt.Errorf("%s holds no illustrations", from)
	}

	sort.Ints(written)
	fmt.Printf("%d drawings into %s, as locations %v\n", len(written), into, written)
	fmt.Printf("%d KiB of PCX, before the packager puts them in a PART1.DAT\n", bytesOut/1024)

	if len(skipped) > 0 {
		fmt.Printf("left out, not a drawing four bitplanes can hold: %s\n", strings.Join(skipped, ", "))
	}

	if len(tooBig) > 0 {
		fmt.Printf("left out, off a %dx%d screen: %s\n",
			canvasWidth, canvasHeight, strings.Join(tooBig, ", "))
	}

	return nil
}

// writeCover turns the edition's presentation screen into a PCX.
//
// It needs no placing: a cover is already the whole 320x200 screen, which is
// what a drawing has to be made into.
func writeCover(from, into string) error {
	pixels, palette, width, height, err := readPNG(from)
	if err != nil {
		return err
	}

	if width != canvasWidth || height != canvasHeight {
		return fmt.Errorf("%s is %dx%d and a cover is %dx%d",
			from, width, height, canvasWidth, canvasHeight)
	}

	if err := os.MkdirAll(filepath.Dir(into), 0o755); err != nil {
		return err
	}

	body := pcx(pixels, canvasWidth, canvasHeight, palette)
	if err := os.WriteFile(into, body, 0o644); err != nil {
		return err
	}

	fmt.Printf("the cover into %s, %d KiB of PCX\n", into, len(body)/1024)

	return nil
}

// readIndex takes the drawings, their coordinates and their locations out of
// the decompiler's index.
//
// Two lines make an entry: "; number offset size WxH [locations]", and under it
// either "fixed x,y" or "floating x,y". A floating drawing is drawn in whatever
// window is current and its coordinates are only where it was cut from the
// artist's sheet — but every drawing in these two archives is fixed, so the
// coordinates are taken either way and a floating one would land where it was
// cut, which is the best guess there is.
func readIndex(name string) ([]entry, error) {
	body, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}

	var (
		head  = regexp.MustCompile(`^; +(\d+) +\d+ +\d+ +\S+ +\[([^\]]*)\]`)
		where = regexp.MustCompile(`^; +(?:fixed|floating) +(\d+),(\d+)`)
		out   []entry
		open  *entry
	)

	// A drawing is finished by the next one's heading, and only then does it go
	// into the list. Collecting it on sight instead would hand its coordinates
	// to whatever came before it whenever the drawing itself is left out: the
	// Amiga's buffer is the last entry of part one, filed at 120,184 under
	// location 255, and picture 26 was taking that and falling off the screen.
	flush := func() {
		if open != nil && len(open.locations) > 0 {
			out = append(out, *open)
		}

		open = nil
	}

	for line := range strings.SplitSeq(string(body), "\n") {
		if m := where.FindStringSubmatch(line); m != nil && open != nil {
			if open.x, err = strconv.Atoi(m[1]); err != nil {
				return nil, err
			}

			if open.y, err = strconv.Atoi(m[2]); err != nil {
				return nil, err
			}

			continue
		}

		m := head.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		flush()

		number, err := strconv.Atoi(m[1])
		if err != nil {
			return nil, err
		}

		open = &entry{number: number}

		for at := range strings.FieldsSeq(m[2]) {
			loc, err := strconv.Atoi(at)
			if err != nil {
				return nil, err
			}

			// The index files drawings under locations that are not places:
			// 255 for what its own header calls a buffer, and 200 for the skull
			// shown when the game is over. Neither is reachable by walking, so
			// PICTURE @38 never asks for either — and the skull is kept anyway,
			// because the death screen asks for it by number.
			if loc == 255 {
				continue
			}

			open.locations = append(open.locations, loc)
		}
	}

	flush()

	return out, nil
}

// readPNG reads one of the decompiler's drawings.
//
// They are written as RGB with sixteen colours or fewer, so the palette is
// rebuilt by collecting what is in them. Which index each one gets does not
// matter — the packager collects its own palette off the screen it builds —
// except for entry 0, which is what the margins around the drawing are painted
// in and so has to be the darkest colour there is.
//
// Black is added for that where there is room for it, and where there is not
// the drawing's own darkest colour is used instead. One of La Aventura
// Original's Atari drawings needs that: its palette is sixteen colours and
// none of them is pure black, so a seventeenth would put the picture over what
// the machine can draw. Its entry 0 is 0x001 — very nearly black, and what the
// Atari showed around it.
func readPNG(name string) (pixels []byte, palette []byte, width, height int, err error) {
	file, err := os.Open(name)
	if err != nil {
		return nil, nil, 0, 0, err
	}

	defer func() { _ = file.Close() }()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, nil, 0, 0, fmt.Errorf("%s: %w", name, err)
	}

	bounds := img.Bounds()
	width, height = bounds.Dx(), bounds.Dy()

	type rgb [3]byte

	at := map[rgb]byte{}

	var order []rgb

	pixels = make([]byte, width*height)

	for y := range height {
		for x := range width {
			r, g, b, _ := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			c := rgb{byte(r >> 8), byte(g >> 8), byte(b >> 8)}

			i, known := at[c]
			if !known {
				if len(order) == 256 {
					return nil, nil, 0, 0, fmt.Errorf("%s: more than 256 colours", name)
				}

				i = byte(len(order))
				at[c] = i
				order = append(order, c)
			}

			pixels[y*width+x] = i
		}
	}

	// The darkest colour to entry 0, which is what the margins get.
	darkest := 0
	for i, c := range order {
		if int(c[0])+int(c[1])+int(c[2]) < int(order[darkest][0])+
			int(order[darkest][1])+int(order[darkest][2]) {
			darkest = i
		}
	}

	if order[darkest] != (rgb{}) && len(order) < screenColours {
		order = append([]rgb{{0, 0, 0}}, order...)
		darkest = 0

		for i := range pixels {
			pixels[i]++
		}
	}

	if darkest != 0 {
		order[0], order[darkest] = order[darkest], order[0]

		for i, p := range pixels {
			switch int(p) {
			case 0:
				pixels[i] = byte(darkest)
			case darkest:
				pixels[i] = 0
			}
		}
	}

	palette = make([]byte, 0, len(order)*3)
	for _, c := range order {
		palette = append(palette, c[0], c[1], c[2])
	}

	return pixels, palette, width, height, nil
}

// place puts a drawing on a whole screen at the coordinates the index gave,
// everything around it in colour zero.
func place(pixels []byte, width, height, x, y int) []byte {
	out := make([]byte, canvasWidth*canvasHeight)

	for row := range height {
		copy(out[(y+row)*canvasWidth+x:], pixels[row*width:(row+1)*width])
	}

	return out
}

// pcx writes an 8-bit PCX. See script/amigapcx, which writes the same format
// for the Next tree.
func pcx(pixels []byte, width, height int, palette []byte) []byte {
	out := make([]byte, 128)

	out[0], out[1], out[2], out[3] = 0x0A, 5, 1, 8
	out[65] = 1

	word := func(at, value int) {
		out[at] = byte(value)
		out[at+1] = byte(value >> 8)
	}

	word(8, width-1)
	word(10, height-1)
	word(12, 72)
	word(14, 72)
	word(66, width)
	word(68, 1)

	for y := range height {
		out = append(out, encode(pixels[y*width:(y+1)*width])...)
	}

	out = append(out, 12)

	full := make([]byte, 768)
	copy(full, palette)

	return append(out, full...)
}

// encode run-encodes one scanline.
func encode(row []byte) []byte {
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
