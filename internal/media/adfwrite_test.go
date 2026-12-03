package media_test

import (
	"encoding/binary"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/stretchr/testify/require"
)

// The floppy an Amiga release travels on, which is AmigaDOS and nothing like
// the Atari's FAT12.
//
// What holds it against the reference is ADP's own dsk, which lists it and
// extracts it; what is here is the round trip — a disk written and read back by
// the reader beside it — and the shapes worth naming.

func TestAnAmigaFloppyReadsBackWhatWasWrittenToIt(t *testing.T) {
	files := []media.File{
		{Name: "AO1", Data: fill(0x11, 60556)},
		{Name: "PART1.DDB", Data: fill(0x22, 12762)},
		{Name: "PART1.CHR", Data: fill(0x33, 2176)},
		// Past the seventy-two blocks a header lists, so that the extension
		// blocks are exercised: 72 of 488 bytes is a little under 35 KiB.
		{Name: "PART1.DAT", Data: fill(0x44, 205688)},
		{Name: "s/startup-sequence", Data: []byte("AO1\n")},
	}

	disk, err := media.ADFDisk(files, "AO1", media.Epoch)
	require.NoError(t, err)
	require.Len(t, disk, 1760*512, "880 kilobytes")

	volume, err := media.NewADF(disk)
	require.NoError(t, err)

	back, err := volume.Files()
	require.NoError(t, err)

	byName := make(map[string][]byte, len(back))
	for _, f := range back {
		byName[f.Name] = f.Data
	}

	for _, f := range files {
		name := f.Name
		require.Contains(t, byName, name, "%s is not on the disk", name)
		require.Equal(t, f.Data, byName[name], "%s came back different", name)
	}
}

// The boot block is what the ROM reads first, and a disk whose checksum does
// not add up is a disk it will not boot from.
func TestAnAmigaFloppyBootsByItself(t *testing.T) {
	disk, err := media.ADFDisk(nil, "EMPTY", media.Epoch)
	require.NoError(t, err)

	require.Equal(t, "DOS", string(disk[0:3]))
	require.Equal(t, byte(0), disk[3], "the Old File System")
	require.Equal(t, uint32(880), binary.BigEndian.Uint32(disk[8:]), "where the root is")

	// The ones' complement sum of the whole 1024 bytes, carry folded back in,
	// which is what the ROM checks.
	var sum uint32

	for i := 0; i < 1024; i += 4 {
		value := binary.BigEndian.Uint32(disk[i:])

		before := sum
		sum += value

		if sum < before {
			sum++
		}
	}

	require.Equal(t, ^uint32(0), sum, "the boot block does not add up")
}

// The root block is in the middle of the disk, says how big its hash table is,
// and points at a bitmap it calls valid.
func TestTheRootBlockIsWhereAmigaDOSLooks(t *testing.T) {
	disk, err := media.ADFDisk(nil, "AO1", media.Epoch)
	require.NoError(t, err)

	root := disk[880*512:][:512]

	require.Equal(t, uint32(2), binary.BigEndian.Uint32(root[0:]), "a header block")
	require.Equal(t, uint32(72), binary.BigEndian.Uint32(root[12:]), "the hash table")
	require.Equal(t, ^uint32(0), binary.BigEndian.Uint32(root[312:]), "the bitmap is valid")
	require.Equal(t, uint32(881), binary.BigEndian.Uint32(root[316:]), "and it is here")
	require.Equal(t, uint32(1), binary.BigEndian.Uint32(root[508:]), "the root's own type")

	require.Equal(t, byte(3), root[432], "the label's length")
	require.Equal(t, "AO1", string(root[433:436]))

	// And the whole block adds up to nothing, which is what a checksum is here.
	var sum uint32

	for i := 0; i < 512; i += 4 {
		sum += binary.BigEndian.Uint32(root[i:])
	}

	require.Zero(t, sum, "the root block does not add up")
}

// A release that will not fit is refused rather than written short.
func TestAnAmigaFloppyRefusesWhatWillNotFit(t *testing.T) {
	_, err := media.ADFDisk(
		[]media.File{{Name: "BIG", Data: fill(0, 900*1024)}}, "FULL", media.Epoch)

	require.ErrorContains(t, err, "does not fit")
}

// And the same release twice is the same bytes.
func TestAnAmigaFloppyIsTheSameTwice(t *testing.T) {
	files := []media.File{
		{Name: "A", Data: fill(1, 5000)},
		{Name: "s/startup-sequence", Data: []byte("A\n")},
	}

	first, err := media.ADFDisk(files, "AO", media.Epoch)
	require.NoError(t, err)

	second, err := media.ADFDisk(files, "AO", media.Epoch)
	require.NoError(t, err)

	require.Equal(t, first, second)
}
