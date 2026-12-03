package media

import (
	"encoding/binary"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Writing an Amiga floppy, which is AmigaDOS and nothing like the Atari's.
//
// The ST took MS-DOS disks whole, so its image is a FAT12 with a BIOS
// parameter block in it. An Amiga disk is its own thing from the first byte:
// 1760 blocks of 512, the filesystem rooted in the middle of them rather than
// at the front, no table of allocations but a bitmap of free blocks, and names
// found through a hash rather than by reading a directory.
//
//	0, 1   the boot block, 1024 bytes across two, with its own checksum
//	880    the root, which is the middle of the disk so that the head is never
//	       far from it
//	881    the bitmap: one bit a block, set when the block is free
//	rest   headers and data, allocated from the front
//
// Old File System and not Fast: a data block carries 24 bytes of header and 488
// of payload, where FFS gives the whole 512 to the data. OFS is what a 1989
// Amiga booted and what ADP's own dsk writes, and the header is what makes a
// disk readable when a block goes bad — each one says which file it belongs to
// and where it sits in it.
//
// Everything is big-endian, which for once needs no saying: the machine is.
const (
	adfBlocks     = adfDoubleDen / adfBlockSize // 1760, which is 880K
	adfBitmap     = adfRootBlock + 1
	adfFirstBlock = 2 // the boot block is not in the bitmap
	adfOFSPayload = adfBlockSize - 24

	adfTypeHeader    = 2
	adfTypeData      = 8
	adfTypeExtension = 16
	adfSecRoot       = 1
	adfSecDir        = 2
	adfSecFile       = 0xFFFFFFFD // -3, the secondary type of a file
)

// adfBoot is the boot block of a disk that starts on its own: "DOS" and a zero
// for the Old File System, the checksum, the root block at 880, and the code
// that opens dos.library and asks it to run what the disk says.
//
// It is ADP's, which is AmigaDOS's own — tool_dsk.cpp:30-37 — and it is written
// out rather than assembled because there is nothing here to assemble: the two
// library names at the end are the whole of what it does.
var adfBoot = []byte{
	0x44, 0x4F, 0x53, 0x00, 0xE3, 0x3D, 0x0E, 0x73, 0x00, 0x00, 0x03, 0x70,
	0x43, 0xFA, 0x00, 0x3E, 0x70, 0x25, 0x4E, 0xAE, 0xFD, 0xD8, 0x4A, 0x80,
	0x67, 0x0C, 0x22, 0x40, 0x08, 0xE9, 0x00, 0x06, 0x00, 0x22, 0x4E, 0xAE,
	0xFE, 0x62, 0x43, 0xFA, 0x00, 0x18, 0x4E, 0xAE, 0xFF, 0xA0, 0x4A, 0x80,
	0x67, 0x0A, 0x20, 0x40, 0x20, 0x68, 0x00, 0x16, 0x70, 0x00, 0x4E, 0x75,
	0x70, 0xFF, 0x4E, 0x75, 0x64, 0x6F, 0x73, 0x2E, 0x6C, 0x69, 0x62, 0x72,
	0x61, 0x72, 0x79, 0x00, 0x65, 0x78, 0x70, 0x61, 0x6E, 0x73, 0x69, 0x6F,
	0x6E, 0x2E, 0x6C, 0x69, 0x62, 0x72, 0x61, 0x72, 0x79, 0x00,
}

// adfEpoch is where an Amiga counts its days from, which is neither 1970 nor
// 1980: the machine was designed in 1978 and so was its calendar.
var adfEpoch = time.Date(1978, time.January, 1, 0, 0, 0, 0, time.UTC)

// ADFDisk lays out an Amiga floppy and the files on it.
//
// A name with a slash in it goes in a directory, which is made on the way: a
// release carries s/startup-sequence and nothing else nested, and AmigaDOS will
// not boot without that one.
func ADFDisk(files []File, label string, when time.Time) ([]byte, error) {
	out := make([]byte, adfBlocks*adfBlockSize)

	copy(out, adfBoot)
	adfBootChecksum(out[:2*adfBlockSize])

	disk := &adfWriter{out: out, free: adfFirstBlock, when: when}

	// The root and the bitmap are taken before anything else, which is what
	// puts everything a release carries in front of them: a header allocated
	// from block 2 upward is a head that never travels.
	disk.taken = map[int]bool{adfRootBlock: true, adfBitmap: true}

	root := adfDir{block: adfRootBlock}

	for _, f := range sortedByName(files) {
		where, name := &root, f.Name

		if at := strings.LastIndex(name, "/"); at >= 0 {
			under, err := disk.directory(&root, name[:at])
			if err != nil {
				return nil, err
			}

			where, name = under, name[at+1:]
		}

		if err := disk.file(where, name, f.Data); err != nil {
			return nil, err
		}
	}

	disk.writeRoot(&root, label)
	disk.writeBitmap()

	return disk.out, nil
}

// adfDir is a directory being built: where its block is and what is in its hash
// table, which is filled in once every name is known.
type adfDir struct {
	block int
	hash  [adfHashSize]int
	chain []adfChain
	named map[string]*adfDir
}

// adfChain is one name that hashed onto another: a header that has to point at
// whatever was in the slot before it. Two names in seventy-two slots collide
// often enough that a release of six hits it.
type adfChain struct{ block, next int }

type adfWriter struct {
	out   []byte
	free  int
	taken map[int]bool
	when  time.Time
	err   error
}

// block hands out the next free one, from the front of the disk.
//
// Not AmigaDOS's own order, which keeps headers in a zone behind the root so
// that a directory scan is a couple of track reads. That is a decision about
// where a head travels on a machine with a floppy in it, and it costs nothing
// to leave to somebody who has one: any free block is a correct block, and what
// this writes mounts either way.
func (w *adfWriter) block() int {
	for w.free < adfBlocks {
		at := w.free
		w.free++

		if !w.taken[at] {
			w.taken[at] = true

			return at
		}
	}

	if w.err == nil {
		w.err = fmt.Errorf("the release does not fit on an 880K floppy")
	}

	return 0
}

func (w *adfWriter) at(block int) []byte {
	return w.out[block*adfBlockSize : (block+1)*adfBlockSize]
}

// directory finds or makes the one a path names, one level at a time.
func (w *adfWriter) directory(root *adfDir, path string) (*adfDir, error) {
	where := root

	for _, name := range strings.Split(path, "/") {
		if name == "" {
			continue
		}

		if where.named == nil {
			where.named = map[string]*adfDir{}
		}

		if next, known := where.named[name]; known {
			where = next

			continue
		}

		at := w.block()
		if w.err != nil {
			return nil, w.err
		}

		next := &adfDir{block: at}
		where.named[name] = next

		if err := adfLink(where, name, at); err != nil {
			return nil, err
		}

		w.writeDir(next, name, where.block)
		where = next
	}

	return where, nil
}

// file writes one, its data blocks and the header that lists them.
func (w *adfWriter) file(where *adfDir, name string, data []byte) error {
	header := w.block()
	if w.err != nil {
		return w.err
	}

	if err := adfLink(where, name, header); err != nil {
		return err
	}

	// The data blocks, which are a chain as well as a list: the header names
	// them from the top of its table down, and each one names the next. Two
	// ways of saying the same thing, and AmigaDOS writes both.
	var blocks []int

	for at := 0; at < len(data); at += adfOFSPayload {
		blocks = append(blocks, w.block())
	}

	if w.err != nil {
		return w.err
	}

	for i, at := range blocks {
		payload := data[i*adfOFSPayload:]
		if len(payload) > adfOFSPayload {
			payload = payload[:adfOFSPayload]
		}

		next := 0
		if i+1 < len(blocks) {
			next = blocks[i+1]
		}

		block := w.at(at)

		binary.BigEndian.PutUint32(block[0:], adfTypeData)
		binary.BigEndian.PutUint32(block[4:], uint32(header))
		binary.BigEndian.PutUint32(block[8:], uint32(i+1))
		binary.BigEndian.PutUint32(block[12:], uint32(len(payload)))
		binary.BigEndian.PutUint32(block[16:], uint32(next))
		copy(block[24:], payload)

		adfChecksum(block, 20)
	}

	// A header lists seventy-two data blocks and no more, which is 34 KiB of
	// an Old File System file. An archive of illustrations is two hundred, so
	// the rest go in extension blocks: the same table again, chained off the
	// header, each one saying which file it belongs to.
	lists := [][]int{}
	for at := 0; at < len(blocks); at += adfHashSize {
		lists = append(lists, blocks[at:min(at+adfHashSize, len(blocks))])
	}

	if len(lists) == 0 {
		lists = append(lists, nil)
	}

	extensions := make([]int, len(lists)-1)
	for i := range extensions {
		extensions[i] = w.block()
	}

	if w.err != nil {
		return w.err
	}

	for i, list := range lists[1:] {
		next := 0
		if i+1 < len(extensions) {
			next = extensions[i+1]
		}

		block := w.at(extensions[i])

		binary.BigEndian.PutUint32(block[0:], adfTypeExtension)
		binary.BigEndian.PutUint32(block[4:], uint32(header))
		binary.BigEndian.PutUint32(block[8:], uint32(len(list)))
		adfList(block, list)
		binary.BigEndian.PutUint32(block[500:], uint32(header))
		binary.BigEndian.PutUint32(block[504:], uint32(next))
		binary.BigEndian.PutUint32(block[508:], adfSecFile)

		adfChecksum(block, 20)
	}

	block := w.at(header)

	binary.BigEndian.PutUint32(block[0:], adfTypeHeader)
	binary.BigEndian.PutUint32(block[4:], uint32(header))
	binary.BigEndian.PutUint32(block[8:], uint32(len(lists[0])))

	if len(blocks) > 0 {
		binary.BigEndian.PutUint32(block[16:], uint32(blocks[0]))
	}

	adfList(block, lists[0])

	if len(extensions) > 0 {
		binary.BigEndian.PutUint32(block[504:], uint32(extensions[0]))
	}

	binary.BigEndian.PutUint32(block[324:], uint32(len(data)))
	adfName(block, name)
	adfDate(block[420:], w.when)
	binary.BigEndian.PutUint32(block[500:], uint32(where.block))
	binary.BigEndian.PutUint32(block[508:], adfSecFile)

	adfChecksum(block, 20)

	return nil
}

func (w *adfWriter) writeDir(dir *adfDir, name string, parent int) {
	block := w.at(dir.block)

	binary.BigEndian.PutUint32(block[0:], adfTypeHeader)
	binary.BigEndian.PutUint32(block[4:], uint32(dir.block))
	adfName(block, name)
	adfDate(block[420:], w.when)
	binary.BigEndian.PutUint32(block[500:], uint32(parent))
	binary.BigEndian.PutUint32(block[508:], adfSecDir)
}

// writeRoot fills the root block in, and the hash tables of every directory
// under it: a name cannot go in one until every name is known, because two that
// hash alike are a chain and the second has to point at the first.
func (w *adfWriter) writeRoot(root *adfDir, label string) {
	w.writeHashes(root)

	block := w.at(root.block)

	binary.BigEndian.PutUint32(block[0:], adfTypeHeader)
	binary.BigEndian.PutUint32(block[12:], adfHashSize)
	binary.BigEndian.PutUint32(block[312:], ^uint32(0)) // the bitmap is valid
	binary.BigEndian.PutUint32(block[316:], adfBitmap)

	adfName(block, label)
	adfDate(block[472:], w.when) // last altered
	adfDate(block[484:], w.when) // and made
	binary.BigEndian.PutUint32(block[508:], adfSecRoot)

	adfChecksum(block, 20)
}

func (w *adfWriter) writeHashes(dir *adfDir) {
	block := w.at(dir.block)

	for i, at := range dir.hash {
		if at != 0 {
			binary.BigEndian.PutUint32(block[24+i*4:], uint32(at))
		}
	}

	// And the chains, which go in the headers rather than in the table — so
	// each one is a block already written, and its checksum has to be done
	// again over the field that just changed.
	for _, link := range dir.chain {
		if link.next == 0 {
			continue
		}

		header := w.at(link.block)

		binary.BigEndian.PutUint32(header[496:], uint32(link.next))
		adfChecksum(header, 20)
	}

	for _, under := range dir.named {
		w.writeHashes(under)
		adfChecksum(w.at(under.block), 20)
	}
}

// writeBitmap says which blocks are free, which is every one nothing was put
// in. A set bit is a free block and the first of them is block 2, because the
// boot block is not in the map at all.
func (w *adfWriter) writeBitmap() {
	block := w.at(adfBitmap)

	for at := adfFirstBlock; at < adfBlocks; at++ {
		if w.taken[at] {
			continue
		}

		i := at - adfFirstBlock
		word := 4 + i/32*4

		value := binary.BigEndian.Uint32(block[word:])
		binary.BigEndian.PutUint32(block[word:], value|1<<(i%32))
	}

	adfChecksum(block, 0)
}

// adfList writes the data blocks a header or an extension names, from the top
// of its table down, which is AmigaDOS's own way round.
func adfList(block []byte, blocks []int) {
	for i, at := range blocks {
		binary.BigEndian.PutUint32(block[24+(adfHashSize-1-i)*4:], uint32(at))
	}
}

// adfLink puts a name in a directory's hash table, chaining it behind whatever
// was there: two names that hash alike are a list, and a new one goes at the
// front of it.
func adfLink(dir *adfDir, name string, block int) error {
	if len(name) > 30 {
		return fmt.Errorf("%q is longer than the thirty characters a name has", name)
	}

	// The chain is written into the block itself, which the caller has already
	// put on the disk: what was in the slot becomes what this one points at.
	at := adfHash(name)

	dir.chain = append(dir.chain, adfChain{block: block, next: dir.hash[at]})
	dir.hash[at] = block

	return nil
}

// adfHash is the Amiga's own, and the reason a directory needs no reading: the
// name says which of the seventy-two slots to look in.
func adfHash(name string) int {
	hash := uint32(len(name))

	for _, c := range []byte(strings.ToUpper(name)) {
		hash = (hash*13 + uint32(c)) & 0x7FF
	}

	return int(hash % adfHashSize)
}

// adfChecksum is the sum of every long of a block, negated, written where the
// block keeps it.
func adfChecksum(block []byte, at int) {
	binary.BigEndian.PutUint32(block[at:], 0)

	var sum uint32

	for i := 0; i < len(block); i += 4 {
		sum += binary.BigEndian.Uint32(block[i:])
	}

	binary.BigEndian.PutUint32(block[at:], -sum)
}

// adfBootChecksum is the boot block's, and it is not the same arithmetic: the
// carry out of each addition is added back in, which is a ones' complement sum
// and what the ROM checks before it will run anything.
func adfBootChecksum(block []byte) {
	binary.BigEndian.PutUint32(block[4:], 0)

	var sum uint32

	for i := 0; i < len(block); i += 4 {
		value := binary.BigEndian.Uint32(block[i:])

		before := sum
		sum += value

		if sum < before {
			sum++
		}
	}

	binary.BigEndian.PutUint32(block[4:], ^sum)
}

// adfName writes a name where a header keeps it: a length and thirty bytes.
func adfName(block []byte, name string) {
	if len(name) > 30 {
		name = name[:30]
	}

	block[432] = byte(len(name))
	copy(block[433:], name)
}

// adfDate writes one where a header keeps it: days since 1978, minutes since
// midnight, and fiftieths of a second.
func adfDate(into []byte, when time.Time) {
	since := when.Sub(adfEpoch)

	days := int(since.Hours()) / 24
	midnight := when.Sub(time.Date(when.Year(), when.Month(), when.Day(), 0, 0, 0, 0, when.Location()))

	binary.BigEndian.PutUint32(into[0:], uint32(days))
	binary.BigEndian.PutUint32(into[4:], uint32(int(midnight.Minutes())))
	binary.BigEndian.PutUint32(into[8:], uint32(int(midnight.Seconds())%60*50))
}

func sortedByName(files []File) []File {
	out := append([]File(nil), files...)

	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })

	return out
}
