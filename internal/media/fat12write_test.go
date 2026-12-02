package media_test

import (
	"encoding/binary"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/stretchr/testify/require"
)

// The floppy an Atari release travels on, which is a plain FAT12 image.
//
// What holds it against the reference is script/compare-dsk.sh, which writes
// the same files with ADP's own dsk and compares the disk byte for byte but for
// the date on each file. What is here is the round trip — a disk written and
// read back by the reader beside it — and the shapes worth naming.

func TestAFloppyReadsBackWhatWasWrittenToIt(t *testing.T) {
	files := []media.File{
		{Name: "AO1.PRG", Data: fill(0x11, 32206)},
		{Name: "PART1.DDB", Data: fill(0x22, 12742)},
		{Name: "PART1.CH0", Data: fill(0x33, 2176)},
		{Name: "PART1.DAT", Data: fill(0x44, 203296)},
		{Name: "SHORT.X", Data: []byte{0x55}},
		{Name: "EMPTY.BIN", Data: nil},
	}

	disk, err := media.FAT12Disk(media.Floppy720K, media.SortedFiles(files), media.Epoch)
	require.NoError(t, err)
	require.Len(t, disk, 1440*512, "720 kilobytes")

	volume, err := media.NewFAT12(disk)
	require.NoError(t, err)

	back, err := volume.Files()
	require.NoError(t, err)

	byName := make(map[string][]byte, len(back))
	for _, f := range back {
		byName[f.Name] = f.Data
	}

	require.Len(t, byName, len(files))

	for _, f := range files {
		require.Equal(t, len(f.Data), len(byName[f.Name]), "%s is a different length", f.Name)

		if len(f.Data) > 0 {
			require.Equal(t, f.Data, byName[f.Name], "%s came back different", f.Name)
		}
	}
}

// The parameter block is what every reader starts from, and the numbers in it
// are ADP's: a 720K disk formatted a dozen ways all mount, and this is the one
// the tool DAAD READY uses writes.
func TestAFloppyCarriesTheParameterBlockADPWrites(t *testing.T) {
	disk, err := media.FAT12Disk(media.Floppy720K, nil, media.Epoch)
	require.NoError(t, err)

	word := func(at int) int { return int(binary.LittleEndian.Uint16(disk[at:])) }

	require.Equal(t, []byte{0xEB, 0x3C, 0x90}, disk[0:3], "the jump an x86 would take")
	require.Equal(t, "MSDOS5.0", string(disk[3:11]))
	require.Equal(t, 512, word(11), "bytes to a sector")
	require.Equal(t, 2, int(disk[13]), "sectors to a cluster")
	require.Equal(t, 1, word(14), "the boot sector, reserved")
	require.Equal(t, 2, int(disk[16]), "two tables")
	require.Equal(t, 224, word(17), "names in the root")
	require.Equal(t, 1440, word(19), "sectors on the disk")
	require.Equal(t, 0xF0, int(disk[21]), "a floppy")
	require.Equal(t, 3, word(22), "sectors to a table")
	require.Equal(t, 9, word(24), "sectors to a track")
	require.Equal(t, 2, word(26), "and two sides")
	require.Equal(t, "FAT12   ", string(disk[54:62]))
	require.Equal(t, 0xAA55, word(510), "what a PC looks for")

	// And the tables start with the media descriptor and the end markers, which
	// is how a reader tells a formatted disk from a blank one.
	for _, at := range []int{512, 512 + 3*512} {
		require.Equal(t, []byte{0xF0, 0xFF, 0xFF}, disk[at:at+3])
	}
}

// A release that will not fit is refused with the arithmetic rather than
// written short: a disk whose last file is half there is one that mounts.
func TestAFloppyRefusesWhatWillNotFit(t *testing.T) {
	_, err := media.FAT12Disk(media.Floppy720K,
		[]media.File{{Name: "BIG.DAT", Data: fill(0, 800*1024)}}, media.Epoch)

	require.ErrorContains(t, err, "does not fit")
	require.ErrorContains(t, err, "BIG.DAT")
}

// Eight characters and three, which is what a directory entry holds.
func TestAFloppyRefusesANameItCannotHold(t *testing.T) {
	for _, name := range []string{"TOOLONGNAME.PRG", "NAME.LONG", ".PRG"} {
		_, err := media.FAT12Disk(media.Floppy720K,
			[]media.File{{Name: name, Data: []byte{0}}}, media.Epoch)

		require.ErrorContains(t, err, "eight and three", "from %q", name)
	}
}

// The date is fixed, so that two builds of one adventure are the same bytes.
func TestAFloppyIsTheSameTwice(t *testing.T) {
	files := []media.File{{Name: "A.PRG", Data: fill(1, 5000)}}

	first, err := media.FAT12Disk(media.Floppy720K, files, media.Epoch)
	require.NoError(t, err)

	second, err := media.FAT12Disk(media.Floppy720K, files, media.Epoch)
	require.NoError(t, err)

	require.Equal(t, first, second)
}

func fill(with byte, size int) []byte {
	out := make([]byte, size)
	for i := range out {
		out[i] = with
	}

	return out
}
