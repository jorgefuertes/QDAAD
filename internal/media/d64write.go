package media

import "fmt"

// Writing a 1541 floppy, which is putting files onto a disk that already exists
// rather than making one.
//
// That is not a shortcut, it is the format. DAAD READY's C64 target starts from
// ASSETS\C64\C64_<LANG>.D64 and writes into it with VICE's c1541 — C64.BAT:49
// and :113-120 — and those templates are not blank disks: tracks 1-7 and 28-35
// are full of another disk's leftovers in blocks the map marks free, and the
// boot loader the release needs is already on them. A packer that formatted a
// disk from nothing would produce a release no byte of which could be held
// against a real one.
//
// The allocation below is the drive's own, derived block for block from
// Barron_C64.d64 against the template it was made from. See d64write_test.go.
const (
	d64Tracks        = 35
	d64BAMSector     = 0
	d64BAMEntry      = 4 // the first track's entry in the map
	d64BAMEntrySize  = 4
	d64BlockPayload  = d64SectorSize - 2 // the two bytes a block spends on its link
	d64Blocks        = 30                // the block count in a directory entry
	d64FileType      = 0x82              // a closed program file, the only kind here
	d64TypeMask      = 0x0F
	d64FileInterleav = 10 // sectors skipped between the blocks of a file
	d64DirInterleave = 3  // and between the sectors of the directory
)

// D64Write puts files onto an existing 1541 image.
//
// The files go on in the order they are given and not sorted, unlike
// Release.AsADF and Release.AsFloppy: on this machine the order IS the layout,
// because the drive allocates from wherever the last file left off, so two
// releases differing only in the order their files were handed over are two
// different disks.
//
// An empty label leaves the template's own, which is sixteen shifted spaces in
// everything DAAD READY ships — the kit never names its disks.
func D64Write(image []byte, files []File, label string) ([]byte, error) {
	if len(image) < d64Offset(d64DirTrack, d64DirSector)+d64SectorSize {
		return nil, fmt.Errorf("too short for a 1541 disk: %d bytes", len(image))
	}

	out := make([]byte, len(image))
	copy(out, image)

	disk := &d64Writer{data: out}

	if label != "" {
		if err := disk.label(label); err != nil {
			return nil, err
		}
	}

	for _, file := range files {
		if err := disk.add(file); err != nil {
			return nil, fmt.Errorf("%s: %w", file.Name, err)
		}
	}

	return out, nil
}

type d64Writer struct {
	data []byte
}

func (w *d64Writer) sector(track, sector int) []byte {
	off := d64Offset(track, sector)
	if off < 0 || off+d64SectorSize > len(w.data) {
		return nil
	}

	return w.data[off : off+d64SectorSize]
}

func (w *d64Writer) bam() []byte {
	return w.sector(d64DirTrack, d64BAMSector)
}

// free reports whether a block is available. A set bit means free, which is the
// way round that lets the drive count a track's free blocks by adding bits.
func (w *d64Writer) free(track, sector int) bool {
	entry := d64BAMEntry + (track-1)*d64BAMEntrySize

	return w.bam()[entry+1+sector/8]>>(sector%8)&1 == 1
}

func (w *d64Writer) take(track, sector int) {
	bam := w.bam()
	entry := d64BAMEntry + (track-1)*d64BAMEntrySize

	bam[entry+1+sector/8] &^= 1 << (sector % 8)
	bam[entry]--
}

func (w *d64Writer) label(name string) error {
	raw, err := petsciiName(name)
	if err != nil {
		return err
	}

	copy(w.bam()[d64DiskNameAt:d64DiskNameAt+d64NameLength], raw)

	return nil
}

// add writes one file: its blocks, then the directory entry that finds them.
func (w *d64Writer) add(file File) error {
	blocks := (len(file.Data) + d64BlockPayload - 1) / d64BlockPayload
	if blocks == 0 {
		// A file of no bytes still takes a block, which is what the drive does
		// and what the block count in its entry then says.
		blocks = 1
	}

	name, err := petsciiName(file.Name)
	if err != nil {
		return err
	}

	// The slot is claimed first so that a disk with room for the blocks but no
	// room for the name fails before anything is written.
	entry, err := w.slot()
	if err != nil {
		return err
	}

	chain, err := w.allocate(blocks)
	if err != nil {
		return err
	}

	w.write(chain, file.Data)

	entry[d64Type] = d64FileType
	entry[d64FirstTrack] = byte(chain[0].track)
	entry[d64FirstSec] = byte(chain[0].sector)
	copy(entry[d64Name:d64Name+d64NameLength], name)
	entry[d64Blocks] = byte(blocks)
	entry[d64Blocks+1] = byte(blocks >> 8)

	return nil
}

type d64Block struct{ track, sector int }

// allocate reserves the blocks of a file, the way the drive does.
//
// The first one goes as near the directory as it can, because that is where the
// head already is: tracks are tried outward from eighteen, alternating below
// then above — 17, 19, 16, 20, 15, 21 and so on — and the lowest free sector on
// the first track with one is taken. This is why a file can land on track 14
// while track 22 is empty.
//
// After that the file stays on its track and skips ten sectors a block, which
// is the drive giving itself time to write one block before the next comes
// round. When the track fills the file moves one further away from eighteen in
// the direction it already took.
func (w *d64Writer) allocate(blocks int) ([]d64Block, error) {
	first, ok := w.firstFree()
	if !ok {
		return nil, fmt.Errorf("the disk is full")
	}

	chain := make([]d64Block, 0, blocks)
	at := first
	w.take(at.track, at.sector)
	chain = append(chain, at)

	for len(chain) < blocks {
		next, ok := w.nextFree(at)
		if !ok {
			if next, ok = w.nextTrack(at.track, first.track); !ok {
				return nil, fmt.Errorf("the disk is full: %d of %d blocks placed",
					len(chain), blocks)
			}
		}

		at = next
		w.take(at.track, at.sector)
		chain = append(chain, at)
	}

	return chain, nil
}

func (w *d64Writer) firstFree() (d64Block, bool) {
	for away := 1; away < d64Tracks; away++ {
		for _, track := range [2]int{d64DirTrack - away, d64DirTrack + away} {
			if track < 1 || track > d64Tracks {
				continue
			}

			for sector := range d64SectorsOn(track) {
				if w.free(track, sector) {
					return d64Block{track, sector}, true
				}
			}
		}
	}

	return d64Block{}, false
}

// nextFree is the next block of a file already started, on its own track.
func (w *d64Writer) nextFree(at d64Block) (d64Block, bool) {
	on := d64SectorsOn(at.track)

	sector := at.sector + d64FileInterleav
	if sector >= on {
		// Coming round the track loses a sector to the one the head is over, so
		// the drive steps back by one to keep the gaps even.
		sector -= on
		if sector > 0 {
			sector--
		}
	}

	for range on {
		if w.free(at.track, sector) {
			return d64Block{at.track, sector}, true
		}

		sector++
		if sector >= on {
			sector = 0
		}
	}

	return d64Block{}, false
}

// nextTrack is where a file goes when its track fills: one further out, the way
// it was already going.
func (w *d64Writer) nextTrack(from, started int) (d64Block, bool) {
	step := 1
	if started < d64DirTrack {
		step = -1
	}

	for track := from + step; track >= 1 && track <= d64Tracks; track += step {
		for sector := range d64SectorsOn(track) {
			if w.free(track, sector) {
				return d64Block{track, sector}, true
			}
		}
	}

	return d64Block{}, false
}

// write lays the bytes into the chain, each block pointing at the next. On the
// last one the link is replaced by a zero and the index of the final byte in
// use, which is what tells the drive where the file stops.
func (w *d64Writer) write(chain []d64Block, data []byte) {
	for i, at := range chain {
		block := w.sector(at.track, at.sector)

		from := i * d64BlockPayload
		to := min(from+d64BlockPayload, len(data))

		part := data[min(from, len(data)):to]
		copy(block[2:], part)

		// What the last block does not reach is left as it was found, which is
		// the drive's own behaviour and not an oversight: it writes the bytes it
		// was given and nothing more, so the tail of a short final block still
		// holds whatever the template had there. Clearing it would be tidier and
		// would put every release out by those bytes.

		if i == len(chain)-1 {
			block[0] = 0
			block[1] = byte(len(part) + 1)

			continue
		}

		block[0] = byte(chain[i+1].track)
		block[1] = byte(chain[i+1].sector)
	}
}

// slot finds somewhere to put a name, chaining another directory sector on when
// the ones there are full.
//
// A scratched entry is reused rather than skipped, which is not a detail: both
// of DAAD READY's templates carry a deleted LS2 in the second slot of the first
// directory sector, and that is where a real release's APART1 sits.
func (w *d64Writer) slot() ([]byte, error) {
	track, sector := d64DirTrack, d64DirSector

	for seen := 0; ; seen++ {
		if seen > d64SectorsOn(d64DirTrack) {
			return nil, fmt.Errorf("the directory loops")
		}

		block := w.sector(track, sector)
		if block == nil {
			return nil, fmt.Errorf("the directory runs off the disk at track %d sector %d",
				track, sector)
		}

		for i := range d64EntriesBlock {
			entry := block[i*d64EntrySize : (i+1)*d64EntrySize]
			if entry[d64Type]&d64TypeMask == 0 {
				return entry, nil
			}
		}

		if block[0] != 0 {
			track, sector = int(block[0]), int(block[1])

			continue
		}

		next, err := w.growDirectory(sector)
		if err != nil {
			return nil, err
		}

		block[0], block[1] = byte(d64DirTrack), byte(next)
		track, sector = d64DirTrack, next
	}
}

// growDirectory takes another sector of track eighteen for names, three along
// from the last, and empties it.
func (w *d64Writer) growDirectory(after int) (int, error) {
	on := d64SectorsOn(d64DirTrack)

	for try, sector := 0, after+d64DirInterleave; try < on; try, sector = try+1, sector+1 {
		if sector >= on {
			sector -= on
		}

		if sector == d64BAMSector || !w.free(d64DirTrack, sector) {
			continue
		}

		w.take(d64DirTrack, sector)

		block := w.sector(d64DirTrack, sector)
		for i := range block {
			block[i] = 0
		}

		block[1] = 0xFF // the last sector of a directory says so

		return sector, nil
	}

	return 0, fmt.Errorf("the directory is full: a 1541 holds %d names",
		(on-1)*d64EntriesBlock)
}

// d64SectorsOn returns how many sectors a track holds.
func d64SectorsOn(track int) int {
	from := 1

	for _, band := range d64SectorsPerTrack {
		if track >= from && track <= band.upToTrack {
			return band.sectors
		}

		from = band.upToTrack + 1
	}

	return 0
}

// petsciiName turns a name into the sixteen bytes a directory entry holds,
// padded with the shifted spaces the drive pads with.
//
// Only the characters a DAAD release uses are accepted. Lowercase would land in
// the graphics half of the character set and come out as shapes, and the
// alternative — mangling it quietly — is how a release ends up with a file the
// interpreter cannot open.
func petsciiName(name string) ([]byte, error) {
	if name == "" {
		return nil, fmt.Errorf("a file on a 1541 needs a name")
	}

	if len(name) > d64NameLength {
		return nil, fmt.Errorf("a 1541 name is %d characters and %q is %d",
			d64NameLength, name, len(name))
	}

	out := make([]byte, d64NameLength)
	for i := range out {
		out[i] = d64NamePadding
	}

	for i := range len(name) {
		c := name[i]

		switch {
		case c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
			out[i] = c
		default:
			return nil, fmt.Errorf(
				"%q is not a name this writes: a 1541 name here is A-Z and 0-9,"+
					" and %q is neither", name, string(rune(c)))
		}
	}

	return out, nil
}
