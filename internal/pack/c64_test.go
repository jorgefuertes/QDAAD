package pack

import (
	"os"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/stretchr/testify/require"
)

const c64Barron = "../../work/aventuras/The_Secret_Of_Barron_Wood/Barron_C64.d64"

func c64Options() Options {
	return Options{Language: language.LanguageEnglish}
}

// The release against The Secret of Barron Wood as DAAD READY built it.
//
// Three things are held against it and the fourth is said rather than checked.
//
// The names and the order, which are the whole shape of a release on this
// machine: a 1541 allocates from where the last file stopped, so a release in
// another order is another disk. The font, byte for byte, because APART1 is
// built the same way at both ends — apart1.prg with C64bold.CHR spliced into
// its middle. And the two bytes in front of the database, which are DRB's -ch.
//
// Not comparable: the interpreter and the database. Theirs is a 10958-byte
// build of EDI and ours is 11143, a different build of the same thing; and the
// database belongs to another adventure, which is what compare-drb holds. Their
// text files are ragged where ours are padded — drb.php:481-492 closes each one
// short and internal/back pads every slot out — so the sizes differ too, and
// that is why the disk itself is compared in internal/media against the files
// read off this same image rather than against ones built here.
func TestTheRealCommodoreReleaseAgrees(t *testing.T) {
	raw, err := os.ReadFile(c64Barron)
	if err != nil {
		t.Skipf("%s is not in the checkout: nothing to compare against", c64Barron)
	}

	disk, err := media.NewD64(raw)
	require.NoError(t, err)

	onDisk, err := disk.Files()
	require.NoError(t, err)

	theirs := make([]string, 0, len(onDisk))
	for _, f := range onDisk {
		theirs = append(theirs, f.Name)
	}

	// Fifteen files of texts, because that is what Barron has. Ours are built
	// from whatever the build carries; the names are what is being checked.
	texts := make([]byte, 15*2048)

	release, err := C64Release([]byte{1, 2, 3}, Options{
		Language:  language.LanguageEnglish,
		XMessages: texts,
	})
	require.NoError(t, err)

	ours := make([]string, 0, len(release.Files()))
	for _, f := range release.Files() {
		ours = append(ours, f.Name)
	}

	// Theirs carries the two copies of the boot loader that are the template's
	// own and that no release writes again.
	require.Equal(t, []string{
		"DAAD", "APART1", "DAAD", "BPART1", "EDI",
		"00", "01", "02", "03", "04", "05", "06", "07",
		"08", "09", "10", "11", "12", "13", "14",
	}, theirs)

	// Ours carries two things the kit's does not: the BASIC program the player
	// runs and, where a build has one, the cover it puts up. Both go in front.
	// What is held against Barron is what follows them.
	require.Equal(t, "START", ours[0], "the loader, named after the release")
	require.Equal(t, []string{
		"APART1", "BPART1", "EDI",
		"00", "01", "02", "03", "04", "05", "06", "07",
		"08", "09", "10", "11", "12", "13", "14",
	}, ours[1:], "the names and the order the kit writes them in")

	// The font, which is the one file of the two releases built the same way.
	require.Equal(t, c64FileFrom(t, raw, "APART1"), bodyOf(t, release, "APART1"))

	// And the load address in front of the database, which is the same two
	// bytes whatever adventure is behind them.
	require.Equal(t,
		c64FileFrom(t, raw, "BPART1")[:2],
		bodyOf(t, release, "BPART1")[:2],
		"the Commodore header")
}

func bodyOf(t *testing.T, release *Release, name string) []byte {
	t.Helper()

	for _, f := range release.Files() {
		if f.Name == name {
			return f.Body
		}
	}

	t.Fatalf("%s is not in the release", name)

	return nil
}

// The header is two bytes and they are the machine's base address, which is
// where every pointer in the database is measured from. DRB takes it from the
// same table.
func TestTheCommodoreHeaderIsTheBaseAddress(t *testing.T) {
	got := c64Header([]byte{0xAA, 0xBB})

	require.Equal(t, uint16(0x3880), arch.C64.BaseAddress(""))
	require.Equal(t, []byte{0x80, 0x38, 0xAA, 0xBB}, got)
}

// The interpreter goes on under the name the boot loader ends with, which is
// not the name of the file it comes out of. Getting this wrong gives a disk
// that loads APART1 and then stops with FILE NOT FOUND.
func TestTheCommodoreInterpreterTakesTheLoadersName(t *testing.T) {
	for lang, want := range map[language.Language]string{
		language.LanguageEnglish: "EDI",
		language.LanguageSpanish: "SDI",
	} {
		release, err := C64Release([]byte{1}, Options{Language: lang})
		require.NoError(t, err)

		names := make([]string, 0, 3)
		for _, f := range release.Files() {
			names = append(names, f.Name)
		}

		require.Equal(t, []string{"START", "APART1", "BPART1", want}, names, "%s", lang)
	}
}

// A cover is not dropped in silence. This machine shows nothing before the
// adventure and DAAD READY converts no picture for it, so a tree that declares
// one has to hear about it.
func TestTheCommodoreCoverGoesWhereNothingElseLoads(t *testing.T) {
	cover := make([]byte, c64CoverSize)
	for i := range cover {
		cover[i] = byte(i)
	}

	cover[len(cover)-1] = 6 // the background the loader pokes

	opts := c64Options()
	opts.Loading = cover
	opts.Name = "AO1"

	release, err := C64Release([]byte{1}, opts)
	require.NoError(t, err)

	byName := map[string][]byte{}
	for _, f := range release.Files() {
		byName[f.Name] = f.Body
	}

	// Three files, each a program with its own load address, so the drive puts
	// every part where the chip is already looking and the loader copies
	// nothing. The addresses are the interpreter's own — SCRMAKER.PAS:38-40.
	for name, want := range map[string]int{
		c64CoverBitmap: c64CoverBitmapAt,
		c64CoverText:   c64CoverTextAt,
		c64CoverColour: c64CoverColourAt,
	} {
		body, there := byName[name]
		require.True(t, there, "%s", name)
		require.Equal(t, want, int(body[0])|int(body[1])<<8, "%s loads at", name)
	}

	require.Len(t, byName[c64CoverBitmap], c64CoverBitmapSize+2)
	require.Len(t, byName[c64CoverText], c64CoverTextSize+2)
	require.Len(t, byName[c64CoverColour], c64CoverColourSize+2)

	// And the program that puts it up, which is BASIC at 0x0801 and names all
	// three.
	loader := byName["AO1"]
	require.Equal(t, 0x0801, int(loader[0])|int(loader[1])<<8)

	for _, name := range []string{c64CoverBitmap, c64CoverText, c64CoverColour, "DAAD"} {
		require.Contains(t, string(loader), name, "the loader loads %s", name)
	}
}

// Without a cover the same program is three lines doing what the player would
// have typed, and nothing is said about a screen this machine never had.
func TestTheCommodoreLoaderWithoutACover(t *testing.T) {
	release, err := C64Release([]byte{1}, c64Options())
	require.NoError(t, err)

	loader := release.Files()[0]
	require.Equal(t, "START", loader.Name)
	require.Contains(t, string(loader.Body), "DAAD")
	require.NotContains(t, string(loader.Body), c64CoverBitmap)

	// 0x97 is POKE, and with no cover there is no chip to set up.
	require.NotContains(t, loader.Body, byte(0x97))
}

// A cover that is not one is refused rather than cut into three wrong files.
func TestTheCommodoreRefusesACoverItCannotCut(t *testing.T) {
	opts := c64Options()
	opts.Loading = make([]byte, 9009)

	_, err := C64Release([]byte{1}, opts)
	require.ErrorContains(t, err, "script/c64pic -cover")
}

// The texts are named in two digits with no extension, because a 1541 name has
// no extension to give them and the interpreter's template is two characters.
func TestTheCommodoreTextsAreNamedInTwoDigits(t *testing.T) {
	opts := c64Options()
	opts.XMessages = make([]byte, 3*2048)

	release, err := C64Release([]byte{1}, opts)
	require.NoError(t, err)

	names := make([]string, 0, 6)
	for _, f := range release.Files() {
		names = append(names, f.Name)
	}

	require.Equal(t, []string{"START", "APART1", "BPART1", "EDI", "00", "01", "02"}, names)

	// And they run out where the offset in a condact does, not where the name
	// would.
	opts.XMessages = make([]byte, 34*2048)
	_, err = C64Release([]byte{1}, opts)
	require.ErrorContains(t, err, "the interpreter can reach")
}

// The disk is the template with the release written into it, which is the one
// thing about this machine that is not like the others: every block the map
// calls free keeps what the kit left in it.
func TestTheCommodoreDiskIsTheTemplateFilled(t *testing.T) {
	disk, err := C64Disk([]byte{1, 2, 3}, c64Options())
	require.NoError(t, err)

	require.Len(t, disk, 174848, "35 tracks of a 1541")

	volume, err := media.NewD64(disk)
	require.NoError(t, err)

	files, err := volume.Files()
	require.NoError(t, err)

	names := make([]string, 0, len(files))
	for _, f := range files {
		names = append(names, f.Name)
	}

	// The loader was already there, twice, and is still there.
	require.Equal(t, []string{"DAAD", "START", "DAAD", "APART1", "BPART1", "EDI"}, names)

	for _, f := range files {
		if f.Name == "BPART1" {
			require.Equal(t, []byte{0x80, 0x38, 1, 2, 3}, f.Data)
		}
	}
}
