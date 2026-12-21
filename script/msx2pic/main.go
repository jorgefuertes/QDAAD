// msx2pic turns the 16-bit editions' illustrations into an MSX2 tree's.
//
//	go run ./script/msx2pic examples/AO/Atari/ST/part1/gfx/scr examples/AO/MSX/MSX2/part1/gfx/scr
//	go run ./script/msx2pic examples/AO/Atari/ST/part1/gfx/loading.pcx examples/AO/MSX/MSX2/part1/gfx/loading.scr
//
// La Aventura Original was never released for an MSX2, so its tree has to take
// its drawings from somewhere, and the Atari ST's are the ones to take: they
// are 320 by 200 in sixteen colours and a screen 8 holds 256 at 256 by 212, so
// nothing of them is thrown away except the width. The PC's are four colours of
// CGA and look it; the Spectrum's are one ink per eight-by-eight cell, which
// converts in five minutes of arithmetic and comes out looking like a Spectrum
// screen with its attributes spread out.
//
// It is a conversion and not a port either way. An MSX2 edition would have been
// drawn for the V9938.
package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/media"
)

const (
	// A screen 8, which is what the whole of this is for.
	screenWidth  = 256
	screenHeight = 212
	// 320 into 256 is four fifths, so the height goes with it and 200 becomes
	// 160: the drawing keeps its proportions, and what is left of the screen
	// is where the text goes. Scaling to the full 212 would stretch every
	// illustration by a third of its height, and 256 is as wide as the screen
	// gets, so four fifths is not a choice but the only ratio there is.
	drawnHeight = 160
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr,
			"usage: msx2pic <source .pcx or directory> <destination .scr or directory>")
		os.Exit(2)
	}

	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "msx2pic:", err)
		os.Exit(1)
	}
}

func run(source, destination string) error {
	info, err := os.Stat(source)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		return convert(source, destination)
	}

	names, err := filepath.Glob(filepath.Join(source, "*.pcx"))
	if err != nil {
		return err
	}

	if len(names) == 0 {
		return fmt.Errorf("%s holds no .pcx", source)
	}

	if err := os.MkdirAll(destination, 0o755); err != nil {
		return err
	}

	for _, name := range names {
		stem := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
		if err := convert(name, filepath.Join(destination, stem+".scr")); err != nil {
			return err
		}
	}

	fmt.Printf("%d drawings converted\n", len(names))

	return nil
}

func convert(source, destination string) error {
	file, err := os.ReadFile(source)
	if err != nil {
		return err
	}

	picture, err := media.ReadPCX(file)
	if err != nil {
		return fmt.Errorf("%s: %w", source, err)
	}

	screen := make([]byte, screenWidth*screenHeight)
	copy(screen, scale(picture))

	return os.WriteFile(destination, append(bsave(), screen...), 0o644)
}

// bsave is the seven bytes an MSX puts in front of a screen dump, which is what
// makes the file the BSAVE image the machine's own tooling writes: a marker,
// where it starts, where it ends and where to run it.
func bsave() []byte {
	header := make([]byte, 7)
	header[0] = 0xFE
	binary.LittleEndian.PutUint16(header[1:], 0)
	binary.LittleEndian.PutUint16(header[3:], screenWidth*screenHeight-1)
	binary.LittleEndian.PutUint16(header[5:], 0)

	return header
}

// scale reads the drawing down to 256 by 160 and quantises as it goes.
//
// Each pixel out covers a square and a quarter of the pixels in, so it is the
// average of what it covers weighted by how much of each it covers — an area
// average, which at four fifths is both the simplest filter and a good one:
// every pixel in has a say, which is what a sharpening filter cannot promise
// on a drawing with single-pixel outlines in it.
func scale(picture *media.PCX) []byte {
	out := make([]byte, screenWidth*drawnHeight)

	wide := float64(picture.Width) / float64(screenWidth)
	tall := float64(picture.Height) / float64(drawnHeight)

	for y := range drawnHeight {
		top, bottom := float64(y)*tall, float64(y+1)*tall

		for x := range screenWidth {
			left, right := float64(x)*wide, float64(x+1)*wide

			var red, green, blue, weight float64

			for sy := int(top); sy < int(bottom)+1 && sy < picture.Height; sy++ {
				cover := overlap(top, bottom, float64(sy))
				if cover == 0 {
					continue
				}

				for sx := int(left); sx < int(right)+1 && sx < picture.Width; sx++ {
					share := cover * overlap(left, right, float64(sx))
					if share == 0 {
						continue
					}

					at := int(picture.Pixels[sy*picture.Width+sx]) * 3
					red += share * float64(picture.Palette[at])
					green += share * float64(picture.Palette[at+1])
					blue += share * float64(picture.Palette[at+2])
					weight += share
				}
			}

			if weight > 0 {
				out[y*screenWidth+x] = grb332(red/weight, green/weight, blue/weight)
			}
		}
	}

	return out
}

// overlap is how much of the pixel starting at `at` falls inside [from, to).
func overlap(from, to, at float64) float64 {
	low, high := max(from, at), min(to, at+1)
	if high <= low {
		return 0
	}

	return high - low
}

// grb332 is a screen 8 byte: three bits of green, three of red and two of blue,
// in that order, which is the order the V9938 reads them in and not a choice.
func grb332(red, green, blue float64) byte {
	return byte(int(green)>>5)<<5 | byte(int(red)>>5)<<2 | byte(int(blue)>>6)
}
