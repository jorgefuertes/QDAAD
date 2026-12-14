//go:build compare

// Holds our MSX2 pictures against imgwizard's, over the same screen dumps.
//
// It lives behind a build tag because it needs PHP with the gd extension and
// msx2daad's own converter out of work/, neither of which a plain "go test
// ./..." has. Run it with make compare-imgwizard, which finds both and sets
// IMGWIZARD.
//
// What it is checking is not the pixels — those travel whole — but everything
// around them: where a chunk is cut, which byte was picked as the escape, and
// the fifteen bytes of the command that draws the thing. A file that gets any
// of that wrong still looks like a picture to anything but the chip.
package pack

import (
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// The height DAAD READY gives a picture, which is IMGLINES and is 96 in every
// .BAT of the kit. Our own answer is each drawing's own height, which the
// reference cannot express, so the comparison is made on its terms.
const msx2CompareLines = 96

// reference runs imgwizard over a screen dump and comes back with the .IM8 it
// wrote.
func reference(t *testing.T, dir, name string, lines int) []byte {
	t.Helper()

	wizard := os.Getenv("IMGWIZARD")
	if wizard == "" {
		t.Skip("IMGWIZARD is not set: run make compare-imgwizard")
	}

	// It writes beside its input, under the input's name with the mode's
	// extension, and it takes the name rather than a path — so it runs in the
	// directory the fixture is in.
	cmd := exec.Command("php", wizard, "cx", name,
		"0", "0", fmt.Sprint(msx2Width), fmt.Sprint(lines), "RLE", "--fixed=0,0")
	cmd.Dir = dir

	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "imgwizard would not convert %s:\n%s", name, out)

	written := filepath.Join(dir, name[:len(name)-len(".SC8")]+msx2PictureSuffix)

	body, err := os.ReadFile(written)
	require.NoError(t, err)

	return body
}

// A screen dump, under the name imgwizard will read the mode out of.
func screenDump(t *testing.T, dir, name string, pixel func(x, y int) byte) []byte {
	t.Helper()

	file := make([]byte, msx2PictureFile)

	// The BSAVE header: the marker, where it was saved from, where it ended
	// and where to start it. Only the marker is ever looked at.
	file[0] = 0xFE
	file[3] = byte((msx2Width*msx2Height - 1) & 0xFF)
	file[4] = byte((msx2Width*msx2Height - 1) >> 8)

	screen := file[msx2BSaveHeader:]
	for y := range msx2Height {
		for x := range msx2Width {
			screen[y*msx2Width+x] = pixel(x, y)
		}
	}

	require.NoError(t, os.WriteFile(filepath.Join(dir, name), file, 0o644))

	return file
}

// The drawings, and what each one is for.
//
// A picture breaks this converter through the shape of its data and not
// through what it looks like, so these are the shapes: flat is all runs, a
// gradient and noise are no runs at all, one uses every value there is so that
// the escape byte has nowhere obvious to go, and bands on black is what a real
// drawing of 1989 looks like.
var msx2Fixtures = []struct {
	name  string
	what  string
	pixel func(x, y int) byte
}{
	{
		// Not compared against the reference, and the exception is the point.
		// A flat drawing compresses to almost nothing, so the chunk search
		// keeps taking more pixels in — and imgwizard caps that for Pletter
		// and not for ZX0, which would hand the engine a chunk far past the
		// 11264 bytes its decompressor has room for. Ours stops there, so the
		// two differ on purpose. See TestAChunkNeverOutgrowsTheScratch.
		"000.SC8", "one colour: the chunk search would run away",
		func(_, _ int) byte { return 0x25 },
	},
	{
		"001.SC8", "a gradient, which has a pattern in every direction",
		func(x, y int) byte { return byte(x*3 + y*5) },
	},
	{
		"002.SC8", "every value there is, and 255 used once",
		func(x, y int) byte {
			if x == 0 && y == 0 {
				return 255
			}

			return byte((x + y*7) % 255)
		},
	},
	{
		"003.SC8", "bands on black, which is what a drawing of 1989 looks like",
		func(x, y int) byte {
			if y%17 < 3 {
				return byte(x/8 + 1)
			}

			return 0
		},
	},
	{
		// The one that compares, and the one that is like a real drawing: the
		// others are patterns, and ZX0 eats a pattern. A dithered photograph
		// has no long matches in it, so the chunks come out the size a
		// bufferful of pixels makes them and the search behaves as it does on
		// the artwork a release actually carries.
		//
		// The numbers are a plain congruential generator, carried from pixel
		// to pixel so that two runs give the same file. Carried, and not
		// worked out from the position: a generator applied to an index is a
		// straight line, ZX0 finds it in a moment, and the fixture that was
		// meant to be the incompressible one came out at six per cent.
		"005.SC8", "noise, which is what the chunk search really meets",
		msx2Noise(),
	},
}

// msx2Noise hands back a pixel function reading from one stream of numbers,
// taken in the order the screen is written.
func msx2Noise() func(x, y int) byte {
	state := uint32(1)
	seen := map[int]byte{}

	return func(x, y int) byte {
		at := y*msx2Width + x

		if b, already := seen[at]; already {
			return b
		}

		state = state*1664525 + 1013904223
		seen[at] = byte(state >> 24)

		return seen[at]
	}
}

// TestOurPicturesAreTheBytesImgwizardWrites is the comparison.
func TestOurPicturesAreTheBytesImgwizardWrites(t *testing.T) {
	dir := t.TempDir()

	for _, fixture := range msx2Fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			file := screenDump(t, dir, fixture.name, fixture.pixel)

			ours, err := msx2Picture(file, msx2CompareLines)
			require.NoError(t, err)

			theirs := reference(t, dir, fixture.name, msx2CompareLines)

			t.Logf("%s — %s: %d bytes", fixture.name, fixture.what, len(ours))

			require.Equal(t, len(theirs), len(ours), "%s: the files are different lengths", fixture.what)
			require.Equal(t, theirs, ours, "%s", fixture.what)
		})
	}
}

// TestOurCharsetIsDrawnWhereChr2pngDrawsIt holds the font bitmap against the
// reference's.
//
// It is the one step of the character set that is ours to get wrong. What
// follows it — the chunks, the compression, the command — is the picture path
// and is checked above; what comes before is a file being read. This is the
// arithmetic in between, and it is arithmetic nobody would arrive at twice by
// accident: the first sixteen glyphs dropped, and the two halves rotated
// sixteen places in opposite directions, each wrapping into the row above or
// below.
//
// chr2png.php is the only one of the kit's three font tools that still runs on
// a modern PHP. scrconv is of the PHP 5 era and stops at a static call into a
// class that is not static, which is why the step after this one is checked
// against imgwizard instead, by handing it our own screen dump.
func TestOurCharsetIsDrawnWhereChr2pngDrawsIt(t *testing.T) {
	wizard := os.Getenv("CHR2PNG")
	if wizard == "" {
		t.Skip("CHR2PNG is not set: run make compare-imgwizard")
	}

	charset := os.Getenv("CHARSET")

	chr, err := os.ReadFile(charset)
	if err != nil {
		t.Skipf("%s is not in the checkout: nothing to compare against", charset)
	}

	dir := t.TempDir()

	// It writes font0.png and font1.png into the directory it runs in, and
	// takes the charset as a path.
	cmd := exec.Command("php", wizard, charset)
	cmd.Dir = dir

	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "chr2png would not run:\n%s", out)

	glyphs, err := charsetGlyphs(chr)
	require.NoError(t, err)

	ours := msx2FontBitmap(glyphs)

	for _, half := range []struct {
		name  string
		from  int
		lines int
	}{
		{"font0.png", 0, msx2FontFirst},
		{"font1.png", msx2FontFirst, msx2FontSecond},
	} {
		file, err := os.Open(filepath.Join(dir, half.name))
		require.NoError(t, err)

		theirs, err := png.Decode(file)
		require.NoError(t, err)
		require.NoError(t, file.Close())

		differ := 0

		for y := range half.lines {
			for x := range msx2FontWidth {
				lit, _, _, _ := theirs.At(x, y).RGBA()

				want := byte(0)
				if lit > 0x7FFF {
					want = 0xFF
				}

				if ours[(half.from+y)*msx2FontWidth+x] != want {
					differ++
				}
			}
		}

		require.Zero(t, differ, "%s: %d of %d pixels are in the wrong place",
			half.name, differ, half.lines*msx2FontWidth)

		t.Logf("%s — %d pixels, every one where chr2png puts it",
			half.name, half.lines*msx2FontWidth)
	}
}

// And a drawing carried whole, because the last chunk of a picture is the one
// with the odd size and 96 lines may never produce a short one.
func TestAWholeScreenAgreesToo(t *testing.T) {
	dir := t.TempDir()

	file := screenDump(t, dir, "004.SC8", func(x, y int) byte { return byte((x ^ y) & 0xFF) })

	ours, err := msx2Picture(file, msx2Height)
	require.NoError(t, err)

	require.Equal(t, reference(t, dir, "004.SC8", msx2Height), ours)
}
