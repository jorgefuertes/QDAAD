package pack

// The texts a Commodore release reads off the disk, which are the CPC's with
// their extension taken off.
//
// The interpreter builds the name itself and never asks where the file is.
// 0x0AFF fills three decimal digits into the template at 0x0BC6, which reads
// "00064" — that is the pictures' name — and the texts' template sits
// immediately behind it at 0x0BCB with two digits and nothing else. So a text
// file is called 00, 01, 02 and so on: no extension, because a 1541 name has no
// extension to give it. Barron's fifteen are 00 to 14.
//
// Where a file is cut is the linker's number and not ours: back.XMessageSlot
// says 2048 for this machine, the position in the file is the offset's low
// eleven bits, and internal/back pads every slot out so that cutting the body
// every slot bytes puts each message where its offset says it is.

import (
	"fmt"

	"github.com/jorgefuertes/QDAAD/internal/back"
	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
)

// c64XMessageFiles cuts an .XMB into the files the interpreter opens.
//
// None of them if the adventure has no texts outside its database, which is
// every adventure that ships here.
func c64XMessageFiles(opts Options) ([]File, error) {
	if len(opts.XMessages) == 0 {
		return nil, nil
	}

	slot := back.XMessageSlot(arch.C64, "")
	if slot <= 0 {
		return nil, fmt.Errorf("the C64 has no size for an xmessage file")
	}

	// Two digits of name and two bytes of offset run out together here, which
	// is why one number covers both: 0xFFFF reaches into the thirty-third file
	// of 2048 and the name would hold ninety-nine. The offset is the linker's
	// business and is checked there; this is the one the interpreter's own
	// arithmetic imposes.
	const mostFiles = 33

	files := make([]File, 0, (len(opts.XMessages)+slot-1)/slot)

	for at := 0; at < len(opts.XMessages); at += slot {
		number := at / slot
		if number >= mostFiles {
			return nil, fmt.Errorf(
				"the texts outside the database come to %d bytes, which is more than the "+
					"%d files of %d the interpreter can reach",
				len(opts.XMessages), mostFiles, slot)
		}

		files = append(files, File{
			Name: fmt.Sprintf("%02d", number),
			Body: opts.XMessages[at:min(at+slot, len(opts.XMessages))],
			Note: fmt.Sprintf("texts the processes read from disk, offsets %d to %d",
				at, min(at+slot, len(opts.XMessages))-1),
		})
	}

	return files, nil
}
