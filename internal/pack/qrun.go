package pack

import (
	"encoding/binary"
	"fmt"
	"sort"

	"github.com/jorgefuertes/QDAAD/internal/back"
)

// A container for qrun, which exists so that nothing has to be guessed.
//
// Reading a database of 1989 means working four things out that nobody wrote
// down: the address it was laid at, which way round its words go, whether the
// file is the database or merely contains one, and where the compression table
// stops. The reader deduces all four, and has to — a tape from 1989 is not
// going to start telling us.
//
// None of that applies to a database we write ten seconds earlier. So this
// says the three that are properties of the layout, and says them in front:
//
//	"QDB1"   four bytes, so that a file can be recognised rather than tried
//	version  one byte, this format's own and not the adventure's
//	flags    one byte, bit 0 set when the words are big-endian
//	base     two bytes, the address the database was laid at
//	tokens   one byte, how many entries the compression table has
//	spare    one byte, zero
//
// The token count is there because it is the one thing about a database that
// cannot be worked out from its own bytes. The header says where the table
// starts and nothing says where it stops: the table is pruned, so it is rarely
// the 128 a byte could name, and what follows it is a section the header
// describes by its index rather than by where its contents begin. The linker
// knows the number while it is writing it and had nowhere to put it.
//
// Ten bytes. What follows is the database exactly as the linker wrote it,
// untouched — this wraps, it does not re-encode, so every other tool still
// sees the same bytes and compare-drb still means what it meant.
const (
	QRunMagic   = "QDB1"
	QRunVersion = 2
	QRunHeader  = 10
)

// QRunBigEndian is the one flag there is so far.
const QRunBigEndian = 1

// QRun wraps a database for qrun, with what the linker knew while it wrote it.
func QRun(database []byte, base int, bigEndian bool, layout back.Layout) ([]byte, error) {
	if base < 0 || base > 0xFFFF {
		return nil, fmt.Errorf("a base address is two bytes and %d is not", base)
	}

	const mostTokens = 129 // the placeholder and the 128 a byte can name

	if layout.Tokens < 0 || layout.Tokens > mostTokens {
		return nil, fmt.Errorf("a compression table holds at most %d entries, not %d",
			mostTokens, layout.Tokens)
	}

	out := make([]byte, 0, QRunHeader+len(database))
	out = append(out, QRunMagic...)
	out = append(out, QRunVersion)

	var flags byte
	if bigEndian {
		flags |= QRunBigEndian
	}

	out = append(out, flags)
	out = binary.LittleEndian.AppendUint16(out, uint16(base))
	out = append(out, byte(layout.Tokens), 0)

	return append(out, database...), nil
}

// QRunRelease is everything qrun needs to play, which is three kinds of file.
//
// The database in the container above, the texts kept outside it if there are
// any, and a PNG a drawing. It is a folder and not an image of anything: the
// machine this release is for is a terminal, and a terminal has a filesystem.
//
// The shape is the desktop releases' — a directory of files beside each other,
// named after the adventure — because that is what a modern target looks like
// here and there is no reason for this one to invent a second answer.
func QRunRelease(
	database []byte, base int, bigEndian bool, layout back.Layout, opts Options,
) (*Release, error) {
	body, err := QRun(database, base, bigEndian, layout)
	if err != nil {
		return nil, err
	}

	release := NewRelease(File{
		Name: opts.Name + ".qrun", Body: body,
		Note: "database in our own container, for qrun",
	})

	// The texts that are not in it, under the name qrun looks for: beside the
	// database, same name, .xmb. Without it an adventure that keeps texts
	// outside comes out playable and short of a third of what it says.
	if len(opts.XMessages) > 0 {
		release.Add(opts.Name+".xmb",
			fmt.Sprintf("%d bytes of texts read from outside the database", len(opts.XMessages)),
			opts.XMessages)
	}

	// In number order, so that two builds of one adventure give the same
	// directory.
	// The screen shown before the adventure starts, which every other target
	// here carries too: a tape shows it while the rest loads and a desktop
	// release opens on it. There is nothing to load on a terminal, so qrun
	// holds it for three seconds instead.
	//
	// The whole screen and not trimmed to its last drawn row, which is what
	// QRunCover is for: a cover ends in black on purpose.
	if len(opts.Loading) > 0 {
		cover, err := QRunCover(opts.Loading, opts.LoadingPalette)
		if err != nil {
			return nil, fmt.Errorf("the loading screen: %w", err)
		}

		release.Add(QRunCoverName, "the cover, held for three seconds before the game", cover)
	}

	// The font, because the drawings an adventure puts in the middle of a
	// sentence live in it: the top half of a .chr is where "Una llave#g,-#t"
	// goes to find its key. Two kilobytes, and without them those two cells
	// are two empty boxes.
	if len(opts.Charset) > 0 {
		release.Add(QRunCharsetName,
			fmt.Sprintf("%d bytes of font, for the drawings in the texts", len(opts.Charset)),
			opts.Charset)
	}

	numbers := make([]int, 0, len(opts.Images))
	for n := range opts.Images {
		numbers = append(numbers, n)
	}

	sort.Ints(numbers)

	for i, n := range numbers {
		opts.Progress.at(i+1, len(numbers), fmt.Sprintf("picture %d", n))

		picture, err := QRunPicture(opts.Images[n], opts.Palettes[n])
		if err != nil {
			return nil, fmt.Errorf("picture %d: %w", n, err)
		}

		release.Add(QRunPictureName(n), fmt.Sprintf("picture %d, as a PNG", n), picture)
	}

	release.Owns("*"+QRunPictureSuffix, "*.qrun", "*.xmb", QRunCoverName, QRunCharsetName)

	return release, nil
}
