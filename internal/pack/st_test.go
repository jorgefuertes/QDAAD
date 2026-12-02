package pack

import (
	"encoding/binary"
	"os"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/jorgefuertes/QDAAD/internal/runtime"
	"github.com/stretchr/testify/require"
)

// An Atari ST release is a directory of loose files under the names ADP opens,
// and the names come off DAAD READY's own ATARIST_EXPERIMENTAL.BAT rather than
// off a convention.
//
// What the database itself is held against is script/compare-drb.sh, which
// already builds "ST -": it is the one big-endian target the reference back end
// is compared on, so the bytes this release carries are the reference's.

func TestTheSTReleaseIsTheFilesTheInterpreterOpens(t *testing.T) {
	release, err := STRelease(someDatabase(), Options{
		Language:  language.LanguageSpanish,
		Name:      "prueba",
		XMessages: []byte("the texts"),
	})
	require.NoError(t, err)

	require.Equal(t,
		[]string{"PART1.DAT", "PART1.DDB", "PART1.FNT", "PART1.XMB", "PRUEBA.PRG"},
		release.sortedNames())
}

// The archive of illustrations is not optional and a release with no drawings
// carries an empty one: ADP stops at "File not found" without it and the
// Atari's own interpreter freezes on an empty GEM alert, both measured under
// Hatari with everything else in place.
//
// Which of the two archives it is, and what is in each, is stdat5_test.go and
// stimages_test.go. What this says is only that there is always one.
func TestAnSTReleaseAlwaysCarriesAnArchive(t *testing.T) {
	for _, classic := range []bool{false, true} {
		release, err := STRelease(someDatabase(), Options{
			Name: "AO", Classic: classic, Language: language.LanguageSpanish,
		})
		require.NoError(t, err)

		var archive []byte

		for _, f := range release.Files() {
			if f.Name == stPictures {
				archive = f.Body
			}
		}

		require.NotEmpty(t, archive, "classic: %v", classic)
	}
}

// The interpreter is ADP and not the Atari's own, and it goes out named after
// the adventure: a release has to leave one obvious thing to launch, and TOS
// gives eight characters to say it in.
func TestTheSTInterpreterIsADPNamedAfterTheAdventure(t *testing.T) {
	_, adp, err := runtime.ADP(runtime.ST)
	require.NoError(t, err)

	for name, want := range map[string]string{
		"prueba":            "PRUEBA.PRG",
		"La Aventura":       "LAAVENTU.PRG",
		"AO1":               "AO1.PRG",
		"":                  "GAME.PRG",
		"part-1_of_the_two": "PART1OFT.PRG",
	} {
		release, err := STRelease(someDatabase(), Options{Name: name})
		require.NoError(t, err)

		require.Contains(t, release.sortedNames(), want, "from %q", name)

		for _, f := range release.Files() {
			if f.Name == want {
				require.Equal(t, adp, f.Body, "it should be the ADP player")
			}
		}
	}

	// And not the classic interpreter, which is embedded too and is a different
	// release: it decides its font in the other order and always as a .CH0.
	_, classic, err := runtime.Interpreter(runtime.ST, language.LanguageSpanish)
	require.NoError(t, err)
	require.NotEqual(t, classic, adp)
}

// The font is two formats and the name is what picks between them, as on the PC
// — except that ADP tries the proportional PART1.FNT first, so that is what a
// source with no character set of its own gets.
func TestTheSTFontGoesInUnderTheNameThatSaysHowToReadIt(t *testing.T) {
	// Nothing declared: the PC's proportional font, which is what the .BAT
	// passes whenever it is there.
	release, err := STRelease(someDatabase(), Options{Name: "AO"})
	require.NoError(t, err)
	require.Contains(t, release.sortedNames(), "PART1.FNT")
	require.NotContains(t, release.sortedNames(), "PART1.CH0")

	// An eight-bit character set, which goes in under the other name.
	release, err = STRelease(someDatabase(), Options{
		Name:    "AO",
		Charset: make([]byte, charsetSize),
	})
	require.NoError(t, err)
	require.Contains(t, release.sortedNames(), "PART1.CH0")
	require.NotContains(t, release.sortedNames(), "PART1.FNT")

	// And something that is neither.
	_, err = STRelease(someDatabase(), Options{Name: "AO", Charset: make([]byte, 500)})
	require.ErrorContains(t, err, "SINTAC")
}

// The charset travels in a +3DOS header, which is what SPECFORM puts there and
// so what ADP is written to skip. Sixteen bytes of it say the whole story.
func TestTheSTCharsetCarriesAPlus3Header(t *testing.T) {
	release, err := STRelease(someDatabase(), Options{
		Name:    "AO",
		Charset: make([]byte, charsetSize),
	})
	require.NoError(t, err)

	var charset []byte

	for _, f := range release.Files() {
		if f.Name == "PART1.CH0" {
			charset = f.Body
		}
	}

	require.Len(t, charset, media.Plus3HeaderSize+charsetSize)
	require.Equal(t, []byte("PLUS3DOS"), charset[:8])
	require.Equal(t, byte(3), charset[15], "CODE")
	require.Equal(t, []byte{0x00, 0x08}, charset[16:18], "2048 bytes of glyphs")
	require.Equal(t, []byte{0x00, 0x40}, charset[18:20], "loading at 16384")
	require.Equal(t, []byte{0x00, 0x00}, charset[20:22],
		"the second parameter, which SPECFORM leaves at zero")

	// And the glyphs come through, which is the thing the header is around.
	require.Equal(t, make([]byte, charsetSize), charset[media.Plus3HeaderSize:])
}

// An adventure with no texts outside its database carries no .XMB, rather than
// an empty one for the interpreter to open and find nothing in.
func TestAnSTReleaseWithoutXMessagesCarriesNoXMB(t *testing.T) {
	release, err := STRelease(someDatabase(), Options{Name: "AO"})
	require.NoError(t, err)

	require.NotContains(t, release.sortedNames(), "PART1.XMB")
}

// The drawings and the loading screen are not written yet and the release says
// so by owning their names: a tree built when they are will not leave them
// behind, and a tree that has them from somewhere else gets them cleared.
func TestAnSTReleaseOwnsTheNamesItDoesNotWriteYet(t *testing.T) {
	release, err := STRelease(someDatabase(), Options{Name: "AO"})
	require.NoError(t, err)

	require.Subset(t, release.owns, []string{"PART1.DAT", "PART1.SCR", "PART1.CH0"})
}

// The cover goes in twice: inside the loader, which is what shows it, and as a
// PART1.SCR beside it, which is what the Atari's own interpreter opens.
//
// Nothing is left out and nothing is said about it, so a build with a cover is
// quiet. It was not always: before there was a loader, ADP could not show one
// and the build had to say so.
func TestTheCoverGoesInTwiceAndNothingIsLeftOut(t *testing.T) {
	cover := stFixture(t, stCanvasWidth, stCanvasHeight, 16,
		func(x, y int) int { return x / 20 })

	var said []string

	note := Notes(func(level Notice, what string) {
		if level == NoticeLeftOut {
			said = append(said, what)
		}
	})

	release, err := STRelease(someDatabase(), Options{
		Name: "AO", Loading: cover, Note: note,
	})
	require.NoError(t, err)

	require.Contains(t, release.sortedNames(), stLoading)
	require.Empty(t, said)

	// The file beside the loader is the DEGAS screen whole, cycling and all,
	// where the loader carries only the palette and the pixels.
	for _, f := range release.Files() {
		if f.Name == stLoading {
			require.Len(t, f.Body, stDegasSize)
		}
	}
}

// The cover is a DEGAS Elite file: a word of resolution, the palette with its
// nibbles turned round, the screen as the chip reads it, and the thirty-two
// bytes of colour cycling that everybody writes as zeros.
func TestTheCoverIsADegasScreen(t *testing.T) {
	cover, err := stDegas(stFixture(t, stCanvasWidth, stCanvasHeight, 16,
		func(x, y int) int { return x / 20 }))
	require.NoError(t, err)

	require.Len(t, cover, 32066)
	require.Equal(t, []byte{0x00, 0x00}, cover[0:2], "the 320x200 screen")
	require.Equal(t, make([]byte, stDegasCycling), cover[32034:])

	// The same palette the archive writes, in the same form.
	palette, screen, err := stCanvas(stFixture(t, stCanvasWidth, stCanvasHeight, 16,
		func(x, y int) int { return x / 20 }))
	require.NoError(t, err)

	want := make([]byte, stDegasPalette)
	stWritePalette(want, palette)

	require.Equal(t, want, cover[2:34])
	require.Equal(t, stPlanar(screen), cover[34:32034])
}

// The disk is The Secret of Barron Wood as DAAD READY built it for the Atari: a
// 720K FAT12 image holding the four files of a classic release.
//
// Two things are held against it. The names and the shapes of a release, which
// are the same for ADP but for the interpreter — and the font, byte for byte,
// because PART1.CH0 is the one file of the two releases that is built the same
// way: the same AD8x6.CHR through the same SPECFORM -a 16384.
//
// The interpreter is not comparable: theirs is DSTEI3.PRG and ours is ADP. Nor
// is the database, which belongs to another adventure; what holds that is
// compare-drb.
func TestTheRealAtariDiskAgrees(t *testing.T) {
	const real = "../../work/aventuras/The_Secret_Of_Barron_Wood/Barron_AtariST.st"

	raw, err := os.ReadFile(real)
	if err != nil {
		t.Skipf("%s is not in the checkout: nothing to compare against", real)
	}

	disk, err := media.NewFAT12(raw)
	require.NoError(t, err)

	files, err := disk.Files()
	require.NoError(t, err)

	theirs := map[string][]byte{}
	for _, f := range files {
		theirs[f.Name] = f.Data
	}

	// flopgen writes nothing in the reserved-sector count and the filesystem
	// starts at sector 1 all the same. Said here because this is the disk the
	// fix in media.NewFAT12 was measured from: without it the directory reads
	// as empty, with no files and no error.
	require.Len(t, theirs, 4, "PART1.CH0, PART1.DAT, PART1.DDB and TEST.PRG")

	require.Contains(t, theirs, "PART1.DDB")
	require.Contains(t, theirs, "PART1.DAT", "the drawings, which this does not write yet")
	require.Contains(t, theirs, "TEST.PRG")

	// The font. Theirs is the kit's AD8x6.CHR under SPECFORM; ours is the same
	// charset through media.Plus3Charset, so the 128 bytes of header and the
	// 2048 of glyphs should be the same 2176.
	require.Len(t, theirs["PART1.CH0"], media.Plus3HeaderSize+charsetSize)

	glyphs := theirs["PART1.CH0"][media.Plus3HeaderSize:]

	release, err := STRelease(theirs["PART1.DDB"], Options{Name: "TEST", Charset: glyphs})
	require.NoError(t, err)

	ours := map[string][]byte{}
	for _, f := range release.Files() {
		ours[f.Name] = f.Body
	}

	require.Equal(t, theirs["PART1.CH0"], ours["PART1.CH0"],
		"the font, header and all")
	require.Equal(t, theirs["PART1.DDB"], ours["PART1.DDB"])
	require.Contains(t, ours, "TEST.PRG", "named as theirs is, from the same adventure")
}

// The loader, which is what a release with a cover is launched by.
//
// What holds its code is script/stloader/build.sh: it reassembles the source
// and compares the bytes with the ones embedded. What this holds is the program
// around them — a GEMDOS header, the cover in the two places the assembler put
// them, and nothing to relocate.
func TestTheLoaderIsAProgramWithTheCoverInside(t *testing.T) {
	cover, err := stDegas(stFixture(t, stCanvasWidth, stCanvasHeight, 16,
		func(x, y int) int { return x / 20 }))
	require.NoError(t, err)

	loader, err := stLoader(cover)
	require.NoError(t, err)

	text := stLoaderPixels + stDegasScreen

	require.Len(t, loader, stProgramHeader+text+4)
	require.Equal(t, []byte{0x60, 0x1A}, loader[0:2], "what says this is a program")
	require.Equal(t, text, int(binary.BigEndian.Uint32(loader[2:])), "the text")
	require.Equal(t, make([]byte, 20), loader[6:26], "no data, no bss, no symbols")
	require.Equal(t, []byte{0, 0, 0, 0}, loader[len(loader)-4:], "nothing to relocate")

	// The cover, where the assembler left room for it.
	body := loader[stProgramHeader : stProgramHeader+text]

	require.Equal(t, cover[2:2+stDegasPalette],
		body[stLoaderPalette:stLoaderPalette+stDegasPalette])
	require.Equal(t, cover[2+stDegasPalette:2+stDegasPalette+stDegasScreen],
		body[stLoaderPixels:])

	// And the name it runs is in the code, which is what the release writes the
	// interpreter under.
	require.Contains(t, string(body[:stLoaderPalette]), stInterpreter)
}

// A release with a cover is launched by the loader and carries the interpreter
// under the name the loader runs; one without is launched by the interpreter.
func TestACoverChangesWhatIsLaunched(t *testing.T) {
	cover := stFixture(t, stCanvasWidth, stCanvasHeight, 16,
		func(x, y int) int { return x / 20 })

	with, err := STRelease(someDatabase(), Options{Name: "AO", Loading: cover})
	require.NoError(t, err)
	require.Subset(t, with.sortedNames(), []string{"AO.PRG", stInterpreter, stLoading})

	without, err := STRelease(someDatabase(), Options{Name: "AO"})
	require.NoError(t, err)
	require.Contains(t, without.sortedNames(), "AO.PRG")
	require.NotContains(t, without.sortedNames(), stInterpreter)
	require.NotContains(t, without.sortedNames(), stLoading)

	// And the thing named after the adventure is a different program in each.
	launched := func(r *Release) []byte {
		for _, f := range r.Files() {
			if f.Name == "AO.PRG" {
				return f.Body
			}
		}

		return nil
	}

	require.NotEqual(t, launched(with), launched(without))
	require.Less(t, len(launched(with)), len(launched(without)),
		"the loader is smaller than the interpreter it runs")
}
