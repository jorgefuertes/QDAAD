//go:build compare

// Holds our MSX2 pictures against imgwizard's, over the same screen dumps.
//
// It lives behind a build tag because it needs PHP with the gd extension and
// msx2daad's own converter out of work/, neither of which a plain "go test
// ./..." has. Run it with make compare-imgwizard, which finds both and sets
// IMGWIZARD.
//
// What it is checking is not the pixels — ZX0 carries those and compare-zx0
// checks the coder — but everything around them: where each chunk is cut, and
// the fifteen bytes of the command that draws the thing. A file that gets any
// of that wrong still looks like a picture to anything but the chip.
package pack

import (
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
		"0", "0", fmt.Sprint(msx2Width), fmt.Sprint(lines), "ZX0", "--fixed=0,0")
	cmd.Dir = dir
	// imgwizard shells out to a coder called "zx0" and takes what it leaves
	// beside the file. compare-imgwizard builds one out of Saukas' own source
	// and puts it here.
	//
	// The environment is rebuilt rather than appended to: a second PATH in the
	// list is not reliably the one that wins, and a coder that is not found is
	// not an error anybody sees — imgwizard reads the size of a file that was
	// never written, gets nothing, decides the chunk compressed beautifully
	// and takes more pixels in. Every fixture came out as one chunk of the
	// whole picture, which is what gave it away.
	cmd.Env = []string{}

	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "PATH=") {
			cmd.Env = append(cmd.Env, entry)
		}
	}

	cmd.Env = append(cmd.Env, "PATH="+os.Getenv("ZX0DIR")+":"+os.Getenv("PATH"))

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
// through what it looks like, so these are the shapes: flat, a gradient, every
// value there is, bands on black — and noise, which is the only one of the
// five that behaves like a real drawing once ZX0 is the compressor. The first
// four all compress so far that the reference's chunk search runs past what
// the engine can decompress; see the test below.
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

// widest is the most pixels any one data chunk of a file carries, which is
// what the engine's ZX0 decompressor has to find room for.
//
// It walks the chunks rather than trusting the header: type, extra header
// length, data length, and for a data chunk the uncompressed size sits two
// bytes into its extra header.
func widest(t *testing.T, file []byte) int {
	t.Helper()

	most, at := 0, len(msx2Magic)

	for at+5 <= len(file) {
		kind := file[at]
		extra := int(file[at+1]) | int(file[at+2])<<8
		data := int(file[at+3]) | int(file[at+4])<<8

		if kind == msx2ChunkCommandData && at+8 <= len(file) {
			most = max(most, int(file[at+6])|int(file[at+7])<<8)
		}

		at += 5 + extra + data
	}

	return most
}

// TestOurPicturesAreTheBytesImgwizardWrites is the comparison.
//
// Byte for byte, except where the reference writes a file the engine cannot
// read. ZX0 is decompressed into a strip of video memory 11264 bytes long and
// the caller has to keep every chunk under that — imgwizard's own decompressor
// says so in as many words — but its chunk search only enforces it for
// Pletter. A drawing that compresses very well makes that search keep taking
// more pixels into a chunk until the *compressed* size fills the buffer, which
// for a flat picture is tens of thousands of them.
//
// So when the reference's own output stays inside the scratch the two files
// have to match; when it does not, what is required instead is that ours
// stayed inside it. Three of these fixtures are in the second case and no real
// drawing has been.
func TestOurPicturesAreTheBytesImgwizardWrites(t *testing.T) {
	dir := t.TempDir()

	for _, fixture := range msx2Fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			file := screenDump(t, dir, fixture.name, fixture.pixel)

			ours, err := msx2Picture(file, msx2CompareLines)
			require.NoError(t, err)

			theirs := reference(t, dir, fixture.name, msx2CompareLines)

			require.LessOrEqual(t, widest(t, ours), msx2ScratchSize,
				"%s: we wrote a chunk the engine has no room to decompress", fixture.what)

			if theirs := widest(t, theirs); theirs > msx2ScratchSize {
				t.Logf("%s — %s: the reference asks the engine for %d bytes of a %d-byte "+
					"scratch, so ours is %d bytes and deliberately not the same file",
					fixture.name, fixture.what, theirs, msx2ScratchSize, len(ours))

				return
			}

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
