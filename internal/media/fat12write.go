package media

import (
	"encoding/binary"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Writing a floppy the Atari reads, which is a plain FAT12 and not anything of
// Atari's own: the ST took MS-DOS disks whole, which is why the reader above
// has a BIOS parameter block in it and no Atari in sight.
//
// The geometry is ADP's, because ADP's dsk is what DAAD READY's Atari target
// makes its .ST images with and so what a release is held against. For 720K —
// 1440 sectors of 512 — that works out as:
//
//	1    reserved sector, the boot sector itself
//	3    sectors to a file allocation table, and two of them
//	14   sectors of root directory, 224 names
//	1419 sectors of data, two to a cluster
//
// Those numbers are not the only ones a 720K disk can have and not the ones the
// edition of 1989 used — its disk has 112 names and five sectors to a table —
// but a disk is right or wrong by whether it mounts, and this is the shape the
// tool everybody uses writes.
const (
	fatSectorSize    = 512
	fatDirEntrySize  = 32
	fatReserved      = 1
	fatCopies        = 2
	fatFirstCluster  = 2
	fatEndOfChain    = 0xFFF
	fatMediaFloppy   = 0xF0
	fatBootSignature = 0xAA55
)

// Floppy is a size a floppy comes in, as the number of sectors on it.
type Floppy int

// The one DAAD READY's Atari target writes, and the one an ST came with.
const (
	Floppy720K Floppy = 1440
)

// FAT12Disk lays out a floppy and the files on it.
//
// The files go on in the order they are given, each from the first free
// cluster, which for a disk formatted a moment ago means one after another from
// the front. There are no directories: a DAAD release is a handful of files in
// the root and nothing has ever wanted more.
func FAT12Disk(size Floppy, files []File, when time.Time) ([]byte, error) {
	sectors := int(size)

	const (
		clusterSectors = 2
		rootEntries    = 224
		fatSectors     = 3
	)

	root := fatReserved + fatCopies*fatSectors
	data := root + rootEntries*fatDirEntrySize/fatSectorSize
	clusters := (sectors - data) / clusterSectors

	if len(files) > rootEntries {
		return nil, fmt.Errorf("a floppy holds %d names and this release has %d",
			rootEntries, len(files))
	}

	out := make([]byte, sectors*fatSectorSize)

	fatBoot(out, sectors, clusterSectors, rootEntries, fatSectors)

	// The first two entries of a table are not clusters: they hold the media
	// descriptor and a pair of end markers, which is how a reader tells a
	// formatted disk from a blank one.
	table := make([]uint16, clusters+fatFirstCluster)
	table[0] = 0xF00 | fatMediaFloppy
	table[1] = fatEndOfChain

	next := fatFirstCluster
	stamp := fatStamp(when)

	for i, f := range files {
		name, err := fatName(f.Name)
		if err != nil {
			return nil, err
		}

		entry := out[root*fatSectorSize+i*fatDirEntrySize:][:fatDirEntrySize]

		copy(entry, name)
		copy(entry[22:], stamp)
		binary.LittleEndian.PutUint32(entry[28:], uint32(len(f.Data)))

		if len(f.Data) == 0 {
			// A file of no bytes has no cluster to point at, and saying it
			// starts at one would be saying it starts at somebody else's.
			continue
		}

		binary.LittleEndian.PutUint16(entry[26:], uint16(next))

		for at := 0; at < len(f.Data); at += clusterSectors * fatSectorSize {
			if next >= len(table) {
				return nil, fmt.Errorf(
					"%s does not fit: a %dK floppy holds %d KiB and this release is more",
					f.Name, sectors/2, clusters*clusterSectors/2)
			}

			sector := data + (next-fatFirstCluster)*clusterSectors
			copy(out[sector*fatSectorSize:], f.Data[at:])

			if at+clusterSectors*fatSectorSize < len(f.Data) {
				table[next] = uint16(next + 1)
			} else {
				table[next] = fatEndOfChain
			}

			next++
		}
	}

	packed := fatTable(table, fatSectors*fatSectorSize)

	for copy := range fatCopies {
		at := (fatReserved + copy*fatSectors) * fatSectorSize
		copyBytes(out[at:], packed)
	}

	return out, nil
}

// fatBoot writes the BIOS parameter block, which is the whole of what a reader
// needs and most of what the sector holds.
//
// The jump at the front and the 0xAA55 at the end are an x86 program's, and
// neither machine that reads this disk is one: a 68000 ignores both and TOS
// reads the block between them. They go in because every tool writes them and a
// disk without them is one a PC will not touch.
func fatBoot(out []byte, sectors, clusterSectors, rootEntries, fatSectors int) {
	boot := out[:fatSectorSize]

	copy(boot, []byte{0xEB, 0x3C, 0x90})
	copy(boot[3:], "MSDOS5.0")

	binary.LittleEndian.PutUint16(boot[11:], fatSectorSize)
	boot[13] = byte(clusterSectors)
	binary.LittleEndian.PutUint16(boot[14:], fatReserved)
	boot[16] = fatCopies
	binary.LittleEndian.PutUint16(boot[17:], uint16(rootEntries))
	binary.LittleEndian.PutUint16(boot[19:], uint16(sectors))
	boot[21] = fatMediaFloppy
	binary.LittleEndian.PutUint16(boot[22:], uint16(fatSectors))
	binary.LittleEndian.PutUint16(boot[24:], 9) // sectors to a track
	binary.LittleEndian.PutUint16(boot[26:], 2) // and two sides
	binary.LittleEndian.PutUint32(boot[28:], 0) // nothing hidden in front
	binary.LittleEndian.PutUint32(boot[32:], 0) // and the count fits in a word

	boot[36] = 0x00 // the drive: zero is a floppy
	boot[38] = 0x29 // what says the three fields below are there

	binary.LittleEndian.PutUint32(boot[39:], 0x12345678)
	copy(boot[43:], "           ") // no label
	copy(boot[54:], "FAT12   ")

	binary.LittleEndian.PutUint16(boot[510:], fatBootSignature)
}

// fatTable packs the twelve-bit entries, which share bytes in pairs: the first
// of a pair keeps the low twelve bits of a word and the second the high twelve.
func fatTable(table []uint16, size int) []byte {
	out := make([]byte, size)

	for i, value := range table {
		at := i * 3 / 2

		if i%2 == 0 {
			out[at] = byte(value)
			out[at+1] = out[at+1]&0xF0 | byte(value>>8)&0x0F

			continue
		}

		out[at] = out[at]&0x0F | byte(value<<4)
		out[at+1] = byte(value >> 4)
	}

	return out
}

// fatName turns a name into the eleven bytes a directory entry holds it as:
// eight of name and three of extension, both padded with spaces and neither
// carrying the dot.
func fatName(name string) ([]byte, error) {
	out := []byte("           ")

	stem, extension, _ := strings.Cut(strings.ToUpper(name), ".")

	if stem == "" || len(stem) > 8 || len(extension) > 3 {
		return nil, fmt.Errorf("%q is not a name a floppy holds: eight and three", name)
	}

	copy(out, stem)
	copy(out[8:], extension)

	return out, nil
}

// fatStamp is the time a file was written, in the two words a directory entry
// keeps it in: seconds in twos, and years from 1980.
func fatStamp(when time.Time) []byte {
	out := make([]byte, 4)

	binary.LittleEndian.PutUint16(out, uint16(
		when.Hour()<<11|when.Minute()<<5|when.Second()/2))
	binary.LittleEndian.PutUint16(out[2:], uint16(
		(when.Year()-1980)<<9|int(when.Month())<<5|when.Day()))

	return out
}

// copyBytes is copy under another name, because the loop above shadows it.
func copyBytes(into, from []byte) { copy(into, from) }

// SortedFiles puts a release's files in the order they go on a disk, which is
// the order they are written and so the order a directory lists them.
func SortedFiles(files []File) []File {
	out := append([]File(nil), files...)

	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })

	return out
}

// Epoch is the date a file on a disk written here carries.
//
// A fixed one, and not the clock's. Two builds of one adventure an hour apart
// would differ in eight bytes a file otherwise, and a release that is not the
// same twice cannot be compared with anything — not with the last one, and not
// with what another tool wrote from the same sources.
//
// The day is the one DAAD's own manual carries on its title page.
var Epoch = time.Date(1991, time.June, 1, 0, 0, 0, 0, time.UTC)
