package pack

import (
	"fmt"
	"sort"

	"github.com/jorgefuertes/QDAAD/internal/runtime"
)

// A ZX-Uno release is the esxDOS release from another interpreter.
//
// The machine is an FPGA that is a Spectrum and rather more: it has a card
// reader with esxDOS on it, so the shape of the release is the card's — the
// tape beside the loose files it reads — and ZXUNO.BAT builds its .TAP with the
// same daadmaker call, in the same argument order, that ZX48.BAT and
// ZXESXDOS.BAT build theirs with. One argument differs, the interpreter.
//
// What the interpreter does differently is the pictures. It puts the SCLD into
// Timex hicolour and turns ULAplus on — out ($FF),2 and the 0xBF3B/0xFF3B pair
// at 0x6159 of DSZXUNOE3.BIN, undone again at 0x6194 — so a drawing takes an
// attribute for every scanline instead of one for every cell, and carries a
// palette of its own. Our drawings have a cell's worth of colour and no more,
// so the mode buys this art nothing it has not already got: what the machine
// buys an adventure is the card, which is the same thing esxDOS buys it. See
// zxunoimages.go.

// zxunoXMessages is the texts read off the card, and the name is not a
// convention: it is a string inside the interpreter, at 0x05CA of
// DSZXUNOE3.BIN, next to the "UTO.ZXU" at 0x05D0 that pictures are named from.
// esxDOS has the same pair at 0x03A4 and 0x03AA.
const zxunoXMessages = "0.XMB"

// zxUno gathers a ZX-Uno release: the tape, the pictures as files, and the
// texts that are not in the database.
func zxUno(database []byte, opts Options) (*Release, error) {
	// Built with no pictures in it, the same way esxDOS is and for the same
	// reason: a 48K carries its pictures in memory and the index says where each
	// one landed, but here they are files on the card, so the index stays empty
	// and the interpreter goes and opens one. It is also what lifts the 48K's
	// limit — nothing of them is in memory at all, so none are dropped.
	onTape := opts
	onTape.Images = nil

	tape, err := zxTape(runtime.ZXUno, database, onTape)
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

		body, err := zxunoPicture(opts.Images[n], opts.Lines)
		if err != nil {
			return nil, fmt.Errorf("picture %d: %w", n, err)
		}

		release.Add(zxunoPictureName(n),
			fmt.Sprintf("picture %d, in hicolour, opened from the card", n), body)
	}

	// The texts that are not in the database, under the one name that will do.
	// A 48K tape has to refuse these — there is nowhere to read them from — and
	// this is the same machine with somewhere.
	//
	// No header and no padding: the offset in each condact was worked out by the
	// linker as a position in this file, so anything in front of the first
	// message puts every one of them out by that much.
	if len(opts.XMessages) > 0 {
		release.Add(zxunoXMessages,
			fmt.Sprintf("%d bytes of texts the processes read from the card", len(opts.XMessages)),
			opts.XMessages)
	}

	// The pictures and the texts, because a stale one of either is read as
	// readily as a fresh one: the interpreter opens 017.ZXU by name, so a
	// drawing taken out of a tree goes on appearing until the file goes too.
	// ZXUNO.BAT does the same thing with "del RELEASE\ZXUNO\*.ZXU".
	//
	// Not the tape, for the reason zxESXDOS gives: a release is written to the
	// root of somebody's card, where the saved games live and where a second
	// adventure may well have been put. The reference leaves it alone too.
	release.Owns("*"+zxunoPictureSuffix, zxunoXMessages)

	return release, nil
}
