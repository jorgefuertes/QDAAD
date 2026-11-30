// amigapcx turns the Amiga edition's illustrations into a Spectrum Next tree's.
//
//	go run ./script/amigapcx work/decomp/ao/amiga/part1/gfx examples/AO/ZXSpectrum/Next/part1/gfx/scr
//
// The Amiga is the edition worth taking for a Next. It draws sixteen colours
// with a palette of its own per picture where the PC's CGA has four for the
// whole screen, and a Next draws 256 — so this is the one pairing in the project
// where the artwork is not the thing that runs out.
//
// What it reads is the decompiler's own output rather than the Amiga archive:
// work/decomp/ao/amiga/*/gfx holds every drawing as a PNG and an index.txt
// saying which locations each one is for, and the archive itself is inside an
// ADF that nothing here can open yet.
//
// # The numbering is the location's
//
// DAAD shows a location's drawing with PICTURE @38, and flag 38 is the player's
// location (05-flujo-ejecucion.md). So there is no table: the picture's number
// *is* the location's, and a drawing used by three locations is written three
// times under three names.
//
// Which number goes with which drawing comes from index.txt's "used by
// locations" column, and that column is worth a word because the PC's index has
// it wrong. There it is three out — it calls the opening location's cabin
// location 0 when the game starts at 3 — and the PC tree gets away with it by
// reading archive slots instead, which for that edition are the numbers. The
// Amiga's column is right, checked at the two places that can tell: the cabin
// it calls location 3 is the drawing the game opens on, and the volcano it
// calls location 6 is the one whose text says "terreno tapizado de lava
// vomitada por el activo volcán norteño".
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

// The screen a Next picture is cut from. The width is not a choice: the
// interpreter reads rows at this stride and the converter refuses anything
// else. The drawings are 240 or 232 across, so they are centred and the margins
// are black — which is what the Amiga itself shows.
const (
	canvasWidth = 256
	canvasTall  = 192
)

// A drawing of one colour is not a drawing. The Amiga archive carries a 16x16
// grey square in each part, which the index files under a location that is not
// one — 255, which its own header says means "loaded at the start" — and which
// is reserved space for the Amiga's engine rather than anything drawn.
const leastColours = 2

// skullLocation is where the Amiga index files the skull it shows when the
// game is over — a place nobody walks to, which is why it is written out as a
// number the death screen asks for by hand rather than as a location's
// drawing. Both parts have one, 80 by 88 pixels.
const skullLocation = 200

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr,
			"usage: amigapcx <decompiled gfx directory|scr.png> <directory>")
		os.Exit(2)
	}

	// Pointed at the title screen rather than at the archive, which is the
	// same pair of invocations script/pcpcx takes: the cover is not in the
	// archive and does not come out of it.
	do := run
	if strings.EqualFold(filepath.Ext(os.Args[1]), ".png") {
		do = cover
	}

	if err := do(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// cover converts the Amiga's presentation screen, which the interpreter puts
// up at boot without a condact asking it to.
//
// It is 320 by 200, and that is the whole of why it goes in untouched: a
// NEXTDAAD picture 320 pixels across is the full screen edge to edge, and 200
// rows is inside the 256 that shape allows. Nothing is centred, nothing is
// cropped, and the sixteen colours it draws with all survive — the Next has
// 256 of a possible 512 and the Amiga used sixteen.
//
// Only the first part has one. The 1989 second disks carried no cover and the
// decompiler finds none for part two either.
func cover(from, into string) error {
	pixels, palette, width, height, err := readPNG(from)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(into, 0o755); err != nil {
		return err
	}

	name := filepath.Join(into, "loading.pcx")

	if err := os.WriteFile(name, pcx(pixels, width, height, palette), 0o644); err != nil {
		return err
	}

	fmt.Printf("%s: %dx%d, %d colours, the whole screen\n",
		name, width, height, len(palette)/3)

	return nil
}

// entry is one line of the decompiler's index: a drawing and where it goes.
type entry struct {
	number    int
	locations []int
}

func run(from, into string) error {
	index, err := readIndex(filepath.Join(from, "index.txt"))
	if err != nil {
		return err
	}

	if err := os.MkdirAll(into, 0o755); err != nil {
		return err
	}

	var (
		written  []int
		skipped  []string
		tooWide  []string
		bytesOut int
	)

	for _, e := range index {
		name := filepath.Join(from, "png", fmt.Sprintf("%03d.png", e.number))

		pixels, palette, width, height, err := readPNG(name)
		if err != nil {
			return err
		}

		if len(palette)/3 < leastColours {
			skipped = append(skipped, fmt.Sprintf("%03d (%d colour)", e.number, len(palette)/3))

			continue
		}

		if width > canvasWidth || height > canvasTall {
			tooWide = append(tooWide, fmt.Sprintf("%03d (%dx%d)", e.number, width, height))

			continue
		}

		body := pcx(centre(pixels, width, height), canvasWidth, height, palette)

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
	fmt.Printf("%d KiB of PCX, before the packager turns them into .NXI\n", bytesOut/1024)

	if len(skipped) > 0 {
		fmt.Printf("left out, nothing drawn in them: %s\n", strings.Join(skipped, ", "))
	}

	if len(tooWide) > 0 {
		fmt.Printf("left out, bigger than a %dx%d screen: %s\n",
			canvasWidth, canvasTall, strings.Join(tooWide, ", "))
	}

	return nil
}

// readIndex takes the drawings and their locations out of the decompiler's
// index. A line is "; number offset size WxH [locations]".
func readIndex(name string) ([]entry, error) {
	body, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}

	line := regexp.MustCompile(`(?m)^; +(\d+) +\d+ +\d+ +\S+ +\[([^\]]*)\]`)

	var out []entry

	for _, m := range line.FindAllStringSubmatch(string(body), -1) {
		number, err := strconv.Atoi(m[1])
		if err != nil {
			return nil, err
		}

		e := entry{number: number}

		for _, where := range strings.Fields(m[2]) {
			loc, err := strconv.Atoi(where)
			if err != nil {
				return nil, err
			}

			// The index files two drawings under locations that are not
			// places: 200 for the skull it shows when the game is over, and
			// 255 for what its own header calls a buffer. Neither is reachable
			// by walking, so PICTURE @38 never asks for either.
			//
			// The skull is kept anyway, and it is the one picture here written
			// under a number nobody walks to: the death screen asks for it by
			// hand. 255 is dropped, because what is filed there is a sixteen
			// by sixteen grey square and not a drawing.
			if loc < 200 || loc == skullLocation {
				e.locations = append(e.locations, loc)
			}
		}

		if len(e.locations) > 0 {
			out = append(out, e)
		}
	}

	return out, nil
}

// readPNG reads one of the decompiler's drawings back into indexed pixels and
// a palette.
//
// They are written as RGB with sixteen colours or fewer, so the palette is
// rebuilt by collecting what is in them. Which colour gets which index does not
// matter — the palette travels with the picture — except for one: black is put
// first so that the margins a 240-wide drawing leaves on a 256-wide screen are
// the black the Amiga itself shows there.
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

	at := map[rgb]byte{{0, 0, 0}: 0}
	order := []rgb{{0, 0, 0}}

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

	palette = make([]byte, 0, len(order)*3)
	for _, c := range order {
		palette = append(palette, c[0], c[1], c[2])
	}

	return pixels, palette, width, height, nil
}

// centre puts a drawing in the middle of a screen-wide row, the margins in
// colour zero.
func centre(pixels []byte, width, height int) []byte {
	out := make([]byte, canvasWidth*height)
	left := (canvasWidth - width) / 2

	for y := range height {
		copy(out[y*canvasWidth+left:], pixels[y*width:(y+1)*width])
	}

	return out
}

// pcx writes an 8-bit PCX. See script/pcpcx, which writes the same format for
// the PC tree.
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
