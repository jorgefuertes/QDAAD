package media_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/stretchr/testify/require"
)

const (
	c64Template = "../../work/daad-ready/ASSETS/C64/C64_EN.D64"
	c64Barron   = "../../work/aventuras/The_Secret_Of_Barron_Wood/Barron_C64.d64"
)

func readOrSkip(t *testing.T, path string) []byte {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("%s is not in the checkout: nothing to compare against", path)
	}

	return data
}

// The whole writer, against a disk VICE's c1541 made.
//
// Barron_C64.d64 is DAAD READY's own C64_EN.D64 with eighteen files written
// into it — the two images differ in 236 sectors and every one of them belongs
// to a written file or to the directory. So the eighteen can be read back out
// of the release, handed to D64Write in the order the kit wrote them, and the
// result held against the release.
//
// That is the only test of this writer worth having, and it is a strong one: it
// checks the track search, the ten-sector interleave, the move to the next
// track when one fills, the chaining, the reuse of the scratched slot, the
// three-sector step between directory sectors and the free counts in the map,
// all at once and against bytes nobody here wrote.
//
// There is no compare-c1541.sh for the same reason: this image IS a frozen
// c1541 run, over a more interesting set of files than fixtures would be.
//
// What is held back is the tail of each file's final block, past the length
// byte — eighteen files, eighteen partial last blocks, and the only eighteen
// sectors in the image that this cannot reproduce. Those tails are not empty on
// the release and they are not ours: each one carries text that continues its
// own file's, so it is what a longer earlier build of the same file left in
// those blocks. The drive writes the bytes it is given and no more, which is
// why a release can carry a previous one's remains at all, and why clearing
// them would be the wrong fix.
func TestTheRealCommodoreDiskAgrees(t *testing.T) {
	template := readOrSkip(t, c64Template)
	release := readOrSkip(t, c64Barron)

	require.Len(t, template, len(release), "both are 35-track images")

	// The order is the kit's: APART1, the database, the interpreter, then the
	// texts. C64.BAT:113-120 writes them in exactly this order, and on this
	// machine the order is the layout.
	want := []string{
		"APART1", "BPART1", "EDI",
		"00", "01", "02", "03", "04", "05", "06", "07",
		"08", "09", "10", "11", "12", "13", "14",
	}

	disk, err := media.NewD64(release)
	require.NoError(t, err)

	onDisk, err := disk.Files()
	require.NoError(t, err)

	byName := make(map[string][]byte, len(onDisk))
	for _, f := range onDisk {
		byName[f.Name] = f.Data
	}

	files := make([]media.File, 0, len(want))

	for _, name := range want {
		data, found := byName[name]
		require.True(t, found, "%s is on the release", name)

		files = append(files, media.File{Name: name, Data: data})
	}

	// The two copies of the loader are the template's own and are not written
	// again: the kit never touches them.
	require.Len(t, onDisk, len(want)+2, "the eighteen written files and two DAAD loaders")

	got, err := media.D64Write(template, files, "")
	require.NoError(t, err)

	tails := lastBlockTails(t, got, want)
	require.Len(t, tails, len(want), "one partial last block per file")

	for at := 0; at+d64Sector <= len(got); at += d64Sector {
		upTo := d64Sector
		if used, partial := tails[at]; partial {
			upTo = used
		}

		require.Equal(t, release[at:at+upTo], got[at:at+upTo],
			"sector at %#x, as far as the file in it reaches", at)
	}
}

const d64Sector = 256

// lastBlockTails finds, for every named file, the offset of its final block and
// how much of that block the file actually reaches. Everything past that is the
// drive's business and nobody's data.
func lastBlockTails(t *testing.T, image []byte, names []string) map[int]int {
	t.Helper()

	out := make(map[int]int, len(names))

	for _, name := range names {
		at, used := lastBlockOf(t, image, name)
		require.Less(t, used, d64Sector, "%s ends mid-block", name)

		out[at] = used
	}

	return out
}

// lastBlockOf walks a file's chain to its end and returns where that block
// starts in the image and how many of its bytes the file uses.
func lastBlockOf(t *testing.T, image []byte, name string) (int, int) {
	t.Helper()

	entry := directoryEntryOf(t, image, name)
	track, sector := int(entry[3]), int(entry[4])

	for range len(image) / d64Sector {
		at := d64SectorOffset(track, sector)
		block := image[at : at+d64Sector]

		if block[0] == 0 {
			return at, 2 + int(block[1]) - 1
		}

		track, sector = int(block[0]), int(block[1])
	}

	t.Fatalf("the chain of %s loops", name)

	return 0, 0
}

func directoryEntryOf(t *testing.T, image []byte, name string) []byte {
	t.Helper()

	track, sector := 18, 1

	for track != 0 {
		at := d64SectorOffset(track, sector)
		block := image[at : at+d64Sector]

		for i := range 8 {
			entry := block[i*32 : (i+1)*32]

			var got string

			for _, c := range entry[5:21] {
				if c == 0xA0 {
					break
				}

				got += string(rune(c))
			}

			if got == name && entry[2] != 0 {
				return entry
			}
		}

		track, sector = int(block[0]), int(block[1])
	}

	t.Fatalf("%s is not in the directory", name)

	return nil
}

// d64SectorOffset is the test's own copy of the geometry, so that a mistake in
// the writer's cannot hide behind the same mistake here.
func d64SectorOffset(track, sector int) int {
	bands := [][2]int{{17, 21}, {24, 19}, {30, 18}, {35, 17}}

	offset, from := 0, 1

	for _, band := range bands {
		for tr := from; tr <= band[0]; tr++ {
			if tr == track {
				return (offset + sector) * d64Sector
			}

			offset += band[1]
		}

		from = band[0] + 1
	}

	return -1
}

// Round trip: what the writer puts on, the reader takes off.
func TestD64WriteRoundTrip(t *testing.T) {
	template := readOrSkip(t, c64Template)

	files := []media.File{
		{Name: "ONEBLOCK", Data: []byte("short")},
		{Name: "EXACT", Data: make([]byte, 254)},
		{Name: "OVER", Data: make([]byte, 255)},
		{Name: "BIG", Data: make([]byte, 254*40)},
	}

	for i := range files[3].Data {
		files[3].Data[i] = byte(i)
	}

	image, err := media.D64Write(template, files, "QDAAD")
	require.NoError(t, err)

	disk, err := media.NewD64(image)
	require.NoError(t, err)

	require.Equal(t, "QDAAD", disk.Name())

	back, err := disk.Files()
	require.NoError(t, err)

	byName := make(map[string][]byte, len(back))
	for _, f := range back {
		byName[f.Name] = f.Data
	}

	for _, want := range files {
		require.Equal(t, want.Data, byName[want.Name], want.Name)
	}
}

// The blocks the map says are free carry another disk's leftovers, and a
// release keeps them: that is what makes one comparable to the kit's. So the
// writer has to touch the blocks of its files and nothing else.
func TestD64WriteLeavesFreeBlocksAlone(t *testing.T) {
	template := readOrSkip(t, c64Template)

	image, err := media.D64Write(template, []media.File{
		{Name: "ONE", Data: make([]byte, 254*9)},
	}, "")
	require.NoError(t, err)

	disk, err := media.NewD64(image)
	require.NoError(t, err)

	files, err := disk.Files()
	require.NoError(t, err)

	var blocks int

	for _, f := range files {
		if f.Name == "ONE" {
			blocks = (len(f.Data) + 253) / 254
		}
	}

	require.Equal(t, 9, blocks)

	// Nine blocks of the file, plus the map and the directory sector its name
	// went into. Everything else is the template's.
	var changed int

	for at := 0; at+256 <= len(image); at += 256 {
		if string(image[at:at+256]) != string(template[at:at+256]) {
			changed++
		}
	}

	require.Equal(t, 11, changed, "nine blocks, the map and one directory sector")
}

// A name a 1541 cannot hold is refused rather than mangled: a release with a
// file the interpreter cannot open says nothing until it is played.
func TestD64WriteRefusesNamesItCannotWrite(t *testing.T) {
	template := readOrSkip(t, c64Template)

	for _, name := range []string{"", "lower", "WITH SPACE", "TOOLONGANAMEFORA1541"} {
		_, err := media.D64Write(template, []media.File{{Name: name}}, "")
		require.Error(t, err, "%q", name)
	}
}

// Filling the disk, which is the one case Barron cannot settle: it never fills
// a half. Both ways of running out are distinguished because they are fixed by
// different things — fewer bytes against fewer files.
func TestD64WriteFillsUpAndSaysSo(t *testing.T) {
	template := readOrSkip(t, c64Template)

	// The template leaves 662 blocks free outside the directory track. One file
	// asking for more than that cannot be placed.
	_, err := media.D64Write(template, []media.File{
		{Name: "TOOBIG", Data: make([]byte, 254*700)},
	}, "")
	require.ErrorContains(t, err, "full")

	// And the names run out before the blocks do: eighteen sectors of directory
	// hold 144, and the first is the map.
	many := make([]media.File, 0, 160)
	for i := range 160 {
		many = append(many, media.File{
			Name: fmt.Sprintf("F%03d", i),
			Data: []byte{byte(i)},
		})
	}

	_, err = media.D64Write(template, many, "")
	require.ErrorContains(t, err, "directory is full")
}
