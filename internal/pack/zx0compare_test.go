//go:build compare

// Holds our ZX0 streams against Einar Saukas' own coder, over the blocks a
// Spectrum build really carries.
//
// It lives behind a build tag because it needs a C compiler and the coder's
// source out of work/, neither of which a plain "go test ./..." has. Run it
// with make compare-zx0, which builds the bridge and sets ZX0REF.
//
// It is in internal/pack rather than internal/zx0 because the blocks are the
// point: a 48K build compresses the runs cutScreen takes out of a screen and a
// +3 build the whole screen plus3Crop blanks the bottom of, and neither of
// those is a thing a raw .scr file is. Checking the format against pictures
// nobody ships would prove less.
package pack

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jorgefuertes/QDAAD/internal/zx0"
)

// The screens every Spectrum tree in examples/ carries, which is what a build
// of La Aventura Original actually puts on a tape or a disk.
const (
	screenRoot = "../../examples/AO/ZXSpectrum/"
	screenGlob = screenRoot + "*/part*/gfx/scr/*.scr"
)

// The two formats Saukas' compress() writes, as its invert_mode takes them.
//
// They are named for which decoder reads them and not for which is older,
// because the other naming is what cost us a day. This file used to call mode
// 1 "classic" on the grounds that DCP passes it — and then NextDAAD's depacker
// asked in capitals for "ZX0 CLASSIC (v1)", which looked like the same thing
// and is the other one. Every picture in the first Next build came out blank.
//
// invertedMode is what the Spectrum and Amstrad interpreters here read: their
// decoder builds a new offset's high half by counting up from 0xFE, so it
// wants those bits complemented. classicMode is Saukas' own v1, which reads
// the value straight — NextDAAD's, and nothing else here.
const (
	invertedMode = "1"
	classicMode  = "0"
)

// TestEachDecoderReadsItsOwnModeAndNotTheOther pins which ZX0 is which.
//
// Saukas' compress() takes an invert_mode and the two modes are two formats.
// Both of them are written here now — the Spectrum and the Amstrad get one,
// the Next gets the other — so what has to be pinned is not "which one" but
// that each of ours reads the reference's matching mode and refuses the other.
//
// It asks rather than trusts the call sites because of what the answer costs:
// every picture on every tape, disk and card written here is a stream our
// coder wrote, so the mode is not a detail of the comparison, it is the ground
// the pictures stand on.
func TestEachDecoderReadsItsOwnModeAndNotTheOther(t *testing.T) {
	reference, _ := setUp(t)

	// A block with a run in it. The question is how an offset is coded, so a
	// block the coder finds no match in would not tell the modes apart.
	block := []byte("the same bytes over and over, the same bytes over and over")

	for _, tc := range []struct {
		name string
		mode string
		read func([]byte) ([]byte, error)
		deaf string
	}{
		{"the inverted mode", invertedMode, zx0.Decompress, classicMode},
		{"the classic mode", classicMode, zx0.DecompressClassic, invertedMode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			back, err := tc.read(reference(t, tc.mode, block))
			require.NoError(t, err, "unreadable, which leaves no format to write")
			require.Equal(t, block, back)

			// And the other mode is not, which is what makes the first a
			// choice and not a coincidence.
			back, err = tc.read(reference(t, tc.deaf, block))

			require.False(t, err == nil && bytes.Equal(block, back),
				"both modes read back, so this tells the two formats nothing apart")
		})
	}
}

// TestSaukasOwnStreamsReadBack is the check the rest of the ZX0 work rests on.
//
// Every other test of this format is our coder against our decoder, which
// proves they agree and not that either is right: a shared misreading of how
// an offset is coded passes a round trip and walks the interpreter off into
// memory. This one takes streams our code had no hand in writing, hands them
// to our decoder, and requires the bytes back. Passing it means the decoder is
// the format and not our idea of it — and since the coder's output round-trips
// through that same decoder, the coder is too.
func TestSaukasOwnStreamsReadBack(t *testing.T) {
	reference, blocks := setUp(t)

	for _, b := range blocks {
		t.Run(b.name, func(t *testing.T) {
			back, err := zx0.Decompress(reference(t, invertedMode, b.body))
			require.NoError(t, err, "our decoder would not read the reference's stream")
			require.Equal(t, b.body, back, "the reference's stream came back wrong")
		})
	}
}

// TestOurStreamsReadBack is the round trip again, over the same blocks: a
// safety net under the one above, so that a failure says which of the two
// halves moved.
func TestOurStreamsReadBack(t *testing.T) {
	_, blocks := setUp(t)

	for _, b := range blocks {
		t.Run(b.name, func(t *testing.T) {
			back, err := zx0.Decompress(zx0.Compress(b.body))
			require.NoError(t, err)
			require.Equal(t, b.body, back)
		})
	}
}

// TestOurStreamsAreTheReferenceStreams is the direction the other tests do not
// cover, and the one that matters to anything outside this package.
//
// The two above are a round trip and a read-of-his: they prove our decoder and
// our coder agree with each other, and that ours reads his. None of that says
// what a *third* decoder makes of what we write — and ours is a transcription
// of one particular decoder, so a shared misreading would pass both and still
// put a picture of noise on a real machine. There is no reference decompressor
// here to read our streams with, so the next best thing is to require that
// they are not ours at all: byte for byte, what Saukas' coder writes.
//
// That is a real requirement and not a happy accident. Our match finder was
// greedy once and his has always been a shortest path, so his streams were
// smaller; the parse was rewritten to match. If this ever fails, the question
// is not "is the stream still valid" — it is "which of the two formats are we
// writing", and the answer decides whether every picture on every card, tape
// and disk this writes comes out.
func TestOurStreamsAreTheReferenceStreams(t *testing.T) {
	reference, blocks := setUp(t)

	for _, b := range blocks {
		t.Run(b.name, func(t *testing.T) {
			require.Equal(t, reference(t, invertedMode, b.body), zx0.Compress(b.body),
				"the inverted mode")
			require.Equal(t, reference(t, classicMode, b.body), zx0.CompressClassic(b.body),
				"the classic mode")
		})
	}
}

// TestWhatOurCoderCostsAgainstSaukas reports and does not judge.
//
// It was written when our match finder was greedy and his was a shortest path,
// so his streams were smaller and the number said how much that cost. The
// parse was rewritten and the number is zero now, which the test above turns
// into a requirement — this one stays as the measurement that would show a
// drift coming before the equality breaks.
func TestWhatOurCoderCostsAgainstSaukas(t *testing.T) {
	reference, blocks := setUp(t)

	var raw, theirs, ours int

	worst, worstAt := 0, ""

	for _, b := range blocks {
		them := len(reference(t, invertedMode, b.body))
		us := len(zx0.Compress(b.body))

		raw += len(b.body)
		theirs += them
		ours += us

		if over := (us - them) * 100 / them; over > worst {
			worst, worstAt = over, b.name
		}
	}

	t.Logf("%d blocks, %d bytes raw", len(blocks), raw)
	t.Logf("reference %7d bytes, %d%% of raw", theirs, theirs*100/raw)
	t.Logf("ours      %7d bytes, %d%% of raw", ours, ours*100/raw)

	over := (ours - theirs) * 100 / theirs
	if worst == 0 {
		t.Logf("ours is %d%% over the reference, and no block is bigger than his", over)

		return
	}

	t.Logf("ours is %d%% over the reference, worst %d%% at %s", over, worst, worstAt)
}

// block is one of the things that reaches zx0.Compress in a real build.
type block struct {
	name string
	body []byte
}

// setUp finds the bridge and cuts the screens up the way the packagers do.
func setUp(t *testing.T) (func(*testing.T, string, []byte) []byte, []block) {
	t.Helper()

	bridge := os.Getenv("ZX0REF")
	if bridge == "" {
		t.Skip("ZX0REF is not set: run make compare-zx0, which builds the reference coder")
	}

	names, err := filepath.Glob(screenGlob)
	require.NoError(t, err)

	if len(names) == 0 {
		t.Skipf("no screens in %s", screenGlob)
	}

	sort.Strings(names)

	dir := t.TempDir()

	// The bridge takes two paths rather than a pipe, because that is what
	// Saukas' coder does: it sizes the input file to allocate for it.
	reference := func(t *testing.T, mode string, body []byte) []byte {
		t.Helper()

		in := filepath.Join(dir, "in.bin")
		out := filepath.Join(dir, "out.zx0")

		require.NoError(t, os.WriteFile(in, body, 0o600))

		output, err := exec.Command(bridge, mode, in, out).CombinedOutput()
		require.NoError(t, err, "the reference coder failed: %s", output)

		stream, err := os.ReadFile(out)
		require.NoError(t, err)
		require.NoError(t, os.Remove(out))

		return stream
	}

	var blocks []block

	for _, name := range names {
		screen, err := os.ReadFile(name)
		require.NoError(t, err)
		require.Len(t, screen, screenSize, "%s is not a Spectrum screen", name)

		// The tree, the part and the number, which is enough to find it again.
		short := strings.ReplaceAll(strings.TrimSuffix(
			strings.TrimPrefix(name, screenRoot), ".scr"), "/gfx/scr", "")

		lines := pictureLines(screen)

		// What a +3 build compresses: the whole screen, blanked below the
		// picture.
		blocks = append(blocks, block{
			name: short + "/plus3",
			body: plus3Crop(screen, lines),
		})

		// What a 48K build compresses: the runs of video memory, one stream
		// each.
		cut, err := cutScreen(screen, lines)
		require.NoError(t, err)

		for i, b := range cut {
			blocks = append(blocks, block{
				name: fmt.Sprintf("%s/48k-%02d", short, i),
				body: b.body,
			})
		}
	}

	return reference, blocks
}
