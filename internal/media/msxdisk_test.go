package media

import (
	"encoding/binary"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The templates DAAD READY's two MSX targets copy, which is where the geometry
// was read from and so what it has to keep agreeing with.
const (
	msx1Template = "../../work/daad-ready/ASSETS/MSX/MSX1/MSX1.DSK"
	msx2Template = "../../work/daad-ready/ASSETS/MSX/MSX2/MSX2.DSK"
)

// TestOurParametersAreTheOnesTheMachineExpects holds the block we write against
// the ones on the disks the kit ships.
//
// Every field but the two that are nobody's business — the eight bytes of OEM
// and the code after the parameters — has to match, on both templates, because
// a reader works out where the directory and the data begin from these and
// nothing else. The one most worth pinning is the count of names: an Atari disk
// of exactly this size holds 224 and an MSX one 112, and taking the Atari's
// number moves every cluster on the disk by four sectors.
func TestOurParametersAreTheOnesTheMachineExpects(t *testing.T) {
	ours, err := MSXDisk([]File{{Name: "DAAD.DDB", Data: []byte("a database")}}, Epoch)
	require.NoError(t, err)

	for _, template := range []string{msx1Template, msx2Template} {
		theirs, err := os.ReadFile(template)
		if err != nil {
			t.Skipf("%s is not in the checkout: nothing to compare against", template)
		}

		for _, field := range []struct {
			what   string
			at     int
			length int
		}{
			{"bytes to a sector", 11, 2},
			{"sectors to a cluster", 13, 1},
			{"reserved sectors", 14, 2},
			{"tables", 16, 1},
			{"names in the root", 17, 2},
			{"sectors on the disk", 19, 2},
			{"the media descriptor", 21, 1},
			{"sectors to a table", 22, 2},
			{"sectors to a track", 24, 2},
			{"sides", 26, 2},
		} {
			require.Equal(t,
				theirs[field.at:field.at+field.length], ours[field.at:field.at+field.length],
				"%s: %s does not agree", template, field.what)
		}
	}
}

// And the descriptor goes in twice. A disk that said 0xF9 in the boot sector
// and 0xF0 at the head of its tables is one a checker calls corrupt.
func TestTheMediaDescriptorIsInBothPlaces(t *testing.T) {
	disk, err := MSXDisk([]File{{Name: "DAAD.DDB", Data: []byte("a database")}}, Epoch)
	require.NoError(t, err)

	require.Equal(t, byte(msxMedia), disk[21], "the boot sector")

	for copy := range fatCopies {
		at := (fatReserved + copy*3) * fatSectorSize
		require.Equal(t, byte(msxMedia), disk[at], "table %d", copy+1)
		require.Equal(t, []byte{0xFF, 0xFF}, disk[at+1:at+3], "the end markers of table %d", copy+1)
	}
}

// A disk to read carries no code, so a machine that finds it in the drive when
// it is switched on does not try to start it.
func TestADiskToReadHasNothingToRun(t *testing.T) {
	disk, err := MSXDisk([]File{{Name: "DAAD.DDB", Data: []byte("a database")}}, Epoch)
	require.NoError(t, err)

	// The MSX looks at the first byte for a jump. Ours is not one, which is
	// how a disk says it has no system on it.
	require.NotContains(t, []byte{0xEB, 0xE9}, disk[0])

	for _, b := range disk[30:fatSectorSize] {
		require.Zero(t, b, "there is something after the parameters")
	}
}

// The system goes on first, because the code in the boot sector looks for it
// in the first entries of the directory and the first clusters of the data.
func TestABootDiskPutsTheSystemFirst(t *testing.T) {
	boot := make([]byte, fatSectorSize)
	boot[0] = 0xEB
	boot[1] = 0xFE
	boot[2] = 0x90
	copy(boot[0x1E:], []byte("the machine's own code"))

	system := []File{
		{Name: "MSXDOS.SYS", Data: []byte("the system")},
		{Name: "COMMAND.COM", Data: []byte("the interpreter")},
	}
	ours := []File{{Name: "DAAD.DDB", Data: []byte("the adventure")}}

	disk, err := MSXBootDisk(boot, system, ours, Epoch)
	require.NoError(t, err)

	root := (fatReserved + fatCopies*3) * fatSectorSize

	for i, want := range []string{"MSXDOS  SYS", "COMMAND COM", "DAAD    DDB"} {
		at := root + i*fatDirEntrySize
		require.Equal(t, want, string(disk[at:at+11]), "name %d is in the wrong place", i+1)
	}

	// The code survives and the parameters are ours.
	require.Equal(t, []byte("the machine's own code"), disk[0x1E:0x1E+22])
	require.Equal(t, uint16(msxRootEntries), binary.LittleEndian.Uint16(disk[17:]))
	require.Equal(t, msxOEM, string(disk[3:11]), "the OEM is the writer's and not the template's")

	_, err = MSXBootDisk(make([]byte, 10), nil, ours, time.Now())
	require.ErrorContains(t, err, "a boot sector is 512 bytes")
}
