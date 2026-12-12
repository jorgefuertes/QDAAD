package pack

import (
	"fmt"
	"sort"

	"github.com/jorgefuertes/QDAAD/internal/runtime"
)

// An esxDOS release is a tape and a handful of loose files, which is a shape no
// other Spectrum here has.
//
// esxDOS is not a Spectrum: it is the operating system a DivIDE or a DivMMC
// carries, an interface that gives a real 48K an SD or CF card. So the machine
// is the one that has always needed its pictures in memory, and suddenly it has
// a filesystem to read them from instead — which is the whole of what this
// target is for. The tape holds the interpreter, the database and the graphics
// stub; the pictures and the texts sit beside it, and the player copies them to
// the root of the card.
//
// That is ZXESXDOS.BAT, which writes its .TAP with daadmaker and copies the
// .ZX files and the .XMB into RELEASE\ZXESXDOS loose. There is no container to
// write because there is none: a card is a card, and the folder this release is
// written to is its root.

// The names esxDOS uses, and neither is a convention: both are strings inside
// the interpreter, at 0x03A4 and 0x03AA of DSESXDOSE3.BIN, and it opens them
// itself. "UTO.ZX" is the mould for a picture — see esxdosPictureName — and
// this is the other.
const esxdosXMessages = "0.XMB"

// zxESXDOS gathers an esxDOS release: the tape, the pictures as files, and the
// texts that are not in the database.
func zxESXDOS(database []byte, opts Options) (*Release, error) {
	// Built with no pictures in it, the same way the +3 is and for the same
	// reason: a 48K carries its pictures in memory and the index says where
	// each one landed, but here they are files on the card, so the index stays
	// empty and the interpreter goes and opens one.
	//
	// This is also what lifts the limit the 48K build lives under. There, the
	// pictures share what is left between the database and the graphics stub,
	// and an adventure of any size loses the last of them; here nothing of
	// them is in memory at all, so they all go and none are dropped.
	onTape := opts
	onTape.Images = nil

	tape, err := zxTape(runtime.ZXesxDOS, database, onTape)
	if err != nil {
		return nil, err
	}

	release := NewRelease(File{
		Name: opts.Name + ".tap",
		Body: tape,
		Note: "tape: BASIC loader, interpreter, database and graphics in one stream",
	})

	// In number order, so that two builds of one adventure give the same
	// directory.
	numbers := make([]int, 0, len(opts.Images))
	for n := range opts.Images {
		numbers = append(numbers, n)
	}

	sort.Ints(numbers)

	for i, n := range numbers {
		opts.Progress.at(i+1, len(numbers), fmt.Sprintf("picture %d", n))

		body, err := esxdosPicture(opts.Images[n], opts.Lines)
		if err != nil {
			return nil, fmt.Errorf("picture %d: %w", n, err)
		}

		release.Add(esxdosPictureName(n), fmt.Sprintf("picture %d, opened from the card", n), body)
	}

	// The texts that are not in the database, under the one name that will do.
	// A 48K tape has to refuse these — there is nowhere to read them from — and
	// this is the same machine with somewhere, which is the other thing the
	// card buys.
	//
	// No header and no padding: the offset in each condact was worked out by
	// the linker as a position in this file, so anything in front of the first
	// message puts every one of them out by that much.
	if len(opts.XMessages) > 0 {
		release.Add(esxdosXMessages,
			fmt.Sprintf("%d bytes of texts the processes read from the card", len(opts.XMessages)),
			opts.XMessages)
	}

	// The pictures and the texts, because a stale one of either is read as
	// readily as a fresh one: the interpreter opens 017.ZX by name, so a
	// drawing taken out of a tree goes on appearing until the file goes too.
	// ZXESXDOS.BAT does the same thing with "del RELEASE\ZXESXDOS\*.ZX".
	//
	// Not the tape, and not for want of a pattern. A release is written to the
	// root of somebody's card, where the saved games live — PLACEHOLD.SAV and
	// whatever the player typed — and where a second adventure may well have
	// been put. The reference leaves it alone too.
	release.Owns("*"+esxdosPictureSuffix, esxdosXMessages)

	return release, nil
}
