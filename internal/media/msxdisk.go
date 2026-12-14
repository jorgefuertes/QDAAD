package media

import (
	"fmt"
	"time"
)

// An MSX floppy, which is a FAT12 one and not a format of its own.
//
// That is worth saying plainly because it is the surprise of this machine: an
// MSX of 1985 wrote the same disks a PC did, so the writer above does nearly
// all of it and what follows is three numbers and a sector. The numbers are
// measured from DAAD READY's own templates and from msx2daad's, which agree:
//
//	1440 sectors of 512, two to a cluster, nine to a track, two sides
//	3    sectors to a file allocation table, and two of them
//	112  names in the root, where an Atari disk of the same size has 224
//	0xF9 as the media descriptor, where a PC writes 0xF0
//
// The two that matter are the last two. A reader works the directory's size out
// of the count, so 224 where the disk says 112 moves every cluster on the disk;
// and the descriptor is written twice, in the boot sector and again at the
// front of each table, where a mismatch is what a checker reports as a corrupt
// disk.
const (
	msxRootEntries = 112
	msxMedia       = 0xF9
	// msxOEM is the eight bytes nothing reads. Ours says what wrote the disk,
	// which is what every other tool puts there — the templates say "DSKTOOL "
	// and "DiskMgr1" for the same reason.
	msxOEM = "QDAAD   "
)

// MSXDisk writes a 720K MSX floppy with the files on it.
//
// It is a disk to read and not one to boot: the first sector carries the
// parameters a reader needs and no code, so a machine that finds it in the
// drive at power-on leaves it alone. That is what the release is — the player
// boots their own MSX-DOS and then runs the game, the way a PCW release is
// played off a CP/M disk — and it is why nothing of anybody's operating system
// is in it.
//
// MSXBootDisk is the other answer.
func MSXDisk(files []File, when time.Time) ([]byte, error) {
	return fat12Write(fat12Layout{
		sectors:        int(Floppy720K),
		clusterSectors: 2,
		rootEntries:    msxRootEntries,
		fatSectors:     3,
		media:          msxMedia,
		oem:            msxOEM,
	}, files, when)
}

// MSXBootDisk writes one that starts on its own.
//
// Three things make a disk bootable and none of them are ours: the code in the
// first sector, which the machine loads and runs; the system file that code
// goes looking for; and the command interpreter that file loads. They are
// handed in rather than kept here, because what they are is somebody else's
// software and whether to pass it on with an adventure is the packager's
// decision and not this function's.
//
// boot is the whole first sector. Its parameters are overwritten with this
// disk's own — see fatBoot — and its code is left alone.
//
// The system files go on the disk before anything else, and that is not for
// tidiness: the code in the boot sector looks for its system file in the first
// entries of the directory and loads it from the first clusters of the data
// area, so a disk that put the adventure first would be a disk that does not
// start.
func MSXBootDisk(boot []byte, system, files []File, when time.Time) ([]byte, error) {
	if len(boot) != fatSectorSize {
		return nil, fmt.Errorf("a boot sector is %d bytes and this one is %d",
			fatSectorSize, len(boot))
	}

	return fat12Write(fat12Layout{
		sectors:        int(Floppy720K),
		clusterSectors: 2,
		rootEntries:    msxRootEntries,
		fatSectors:     3,
		media:          msxMedia,
		oem:            msxOEM,
		boot:           boot,
	}, append(append([]File{}, system...), files...), when)
}
