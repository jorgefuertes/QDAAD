package pack

import (
	"fmt"
	"sort"

	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/jorgefuertes/QDAAD/internal/runtime"
)

// An MSX release is a disk of files with MS-DOS names, and it is the 8-bit
// machine that needs the least inventing.
//
// An MSX of 1985 wrote FAT12 floppies — the same disks a PC wrote — so the
// container is the MSX2's and is already written and already held against the
// kit's own template. What differs is everything above it: this is DAAD's own
// Z80 interpreter and not msx2daad, so there is a loader, a graphics stub and a
// database laid at an address, the way the Spectrum and the Amstrad have.
//
// The names are not ours. msxdaad.com carries them as CP/M filenames at 0x00F1
// and opens them itself, and the interpreter carries its own three at 0xB446.
//
// # The map it builds
//
// msxdaad.com is a .COM, so MSX-DOS loads it at 0x0100; it copies itself up to
// 0xA500 to get out of its own way and then, at 0xA500 onwards:
//
//	DAAD.SC2   to 0xA625, shown and then forgotten — the loading screen
//	DAAD.MDG   to 0x0100 and then moved up against 0xB000
//	DAAD.DDB   to 0x0100, which is the base arch.MSX declares
//	DAAD.Z80   to 0xB000, and jumped to
//
// The database landing where the loader itself was is the whole reason for the
// relocation, and it is why the graphics stub is read to 0x0100 first and moved
// afterwards: there is one buffer and it is the one the database wants.
const (
	// msx1Loader is what MSX-DOS runs. It is written in capitals because a
	// CP/M directory is, and read out of the embedded assets in lower case
	// because that is how the kit ships it — see msx1LoaderAsset.
	msx1Loader      = "MSXDAAD.COM"
	msx1LoaderAsset = "msxdaad.com"
	// msx1Interpreter is DMSXIEF3.BIN under the name the loader opens.
	msx1Interpreter = "DAAD.Z80"
	msx1Database    = "DAAD.DDB"
	// msx1Graphics is the graphics stub with the adventure's font written into
	// it, which is the Amstrad's BLANK.GRA by another name. See msx1Graphics.
	msx1GraphicsName = "DAAD.MDG"
	// msx1Loading is the picture shown while the rest goes in: a BSAVE file of
	// the whole SCREEN 2 area, which 0xA672 blows into VRAM in one LDIRVM.
	msx1Loading = "DAAD.SC2"
	// msx1XMessages is the texts read off the disk, at 0xB451 of the
	// interpreter, which opens it itself.
	msx1XMessages = "0.XMB"
)

// Where the font goes in the graphics stub, which is the one thing about
// DAAD.MDG that has to be known rather than copied.
//
// MSX1.BAT:92-99 takes the first 218 bytes, then the character set, then the 34
// bytes from 2266, and the three add up to the 2300 the file is. It is the same
// shape as the Amstrad's BLANK.GRA and the Plus/4's apart1.prg: a stub with a
// font in the middle of it, shipped with DAAD's own and meant to be replaced.
const (
	msx1FontAt   = 218
	msx1FontSize = 2048
	msx1FontEnd  = msx1FontAt + msx1FontSize
)

// MSX1Release gathers an MSX build: the loader, the interpreter, the adventure,
// the graphics stub and the pictures, each under the name that opens it.
func MSX1Release(database []byte, opts Options) (*Release, error) {
	_, interpreter, err := runtime.Interpreter(runtime.MSX1, opts.Language)
	if err != nil {
		return nil, err
	}

	companions, err := runtime.Companions(runtime.MSX1)
	if err != nil {
		return nil, err
	}

	loader, carried := companions[msx1LoaderAsset]
	if !carried {
		return nil, fmt.Errorf("%s is not embedded: there is nothing to run", msx1Loader)
	}

	graphics, err := msx1Graphics(opts.Charset, companions)
	if err != nil {
		return nil, err
	}

	release := NewRelease(
		File{Name: msx1Loader, Body: loader, Note: "the loader MSX-DOS runs"},
		File{Name: msx1Interpreter, Body: interpreter, Note: "the interpreter, loaded at 0xB000"},
		File{Name: msx1Database, Body: database, Note: "the adventure, loaded at 0x0100"},
		File{
			Name: msx1GraphicsName, Body: graphics,
			Note: "graphics stub and font, moved up against the interpreter",
		},
	)

	if len(opts.Loading) > 0 {
		return nil, errNoMSX1Loading
	}

	// No header and no padding, for the reason every other target's xmessages
	// have none: the offset in each condact is a position in this file, so
	// anything in front of the first message puts every one of them out by
	// that much.
	if len(opts.XMessages) > 0 {
		release.Add(msx1XMessages,
			fmt.Sprintf("%d bytes of texts the processes read from the disk", len(opts.XMessages)),
			opts.XMessages)
	}

	// In number order, so that two builds of one adventure give the same disk.
	numbers := make([]int, 0, len(opts.Images))
	for n := range opts.Images {
		numbers = append(numbers, n)
	}

	sort.Ints(numbers)

	for i, n := range numbers {
		opts.Progress.at(i+1, len(numbers), fmt.Sprintf("picture %d", n))

		body, err := msx1Picture(opts.Images[n], opts.Lines)
		if err != nil {
			return nil, fmt.Errorf("picture %d: %w", n, err)
		}

		release.Add(msx1PictureName(n), fmt.Sprintf("picture %d", n), body)
	}

	// What a rebuild clears: the files a release for this machine writes, and
	// not the saved games beside them — the interpreter keeps those as UTO.SAV,
	// at 0xB45C. A picture left behind from a build that had it is opened by
	// name as readily as a fresh one.
	release.Owns(
		"*"+msx1PictureSuffix, msx1Loader, msx1Interpreter,
		msx1Database, msx1GraphicsName, msx1Loading, msx1XMessages,
	)

	return release, nil
}

// msx1Graphics writes the adventure's character set into the graphics stub.
//
// The stub ships with DAAD's own font and nobody ever sees it: every build of
// every machine replaces it, and on this one the replacement is 2048 bytes in
// the middle of a 2300-byte file. Without it the objects lose their icons —
// the little drawing after "Una botella" is two characters in the upper half of
// the adventure's own .chr — and what comes out instead is whatever sits at
// those codes, which reads as a text bug rather than a missing file.
func msx1Graphics(charset []byte, companions map[string][]byte) ([]byte, error) {
	stub, carried := companions[msx1GraphicsName]
	if !carried {
		return nil, fmt.Errorf("the built-in MSX graphics block is missing")
	}

	if len(stub) != msx1FontEnd+34 {
		return nil, fmt.Errorf(
			"%s is %d bytes and the font sits at %d: this is not the stub this writes into",
			msx1GraphicsName, len(stub), msx1FontAt)
	}

	if len(charset) == 0 {
		stockCharset, carried := companions["AD8x6.CHR"]
		if !carried {
			// The stub's own font, which is a correct font and nobody's choice.
			return stub, nil
		}

		charset = stockCharset
	}

	if len(charset) < msx1FontSize {
		return nil, fmt.Errorf(
			"a character set is %d bytes and this one is %d", msx1FontSize, len(charset))
	}

	out := make([]byte, 0, len(stub))
	out = append(out, stub[:msx1FontAt]...)
	out = append(out, charset[:msx1FontSize]...)
	out = append(out, stub[msx1FontEnd:]...)

	return out, nil
}

// There is no loading screen on this machine, and it is the loader's own
// arithmetic that says so rather than anything missing here.
//
// 0xA50C reads DAAD.SC2 to 0xA625 and 0xA672 then hands LDIRVM that buffer plus
// seven — BSAVE's header — a destination of 0 and a length of 0x3800, which is
// every table of a SCREEN 2 at once: the patterns at 0, the names at 0x1800,
// the sprites at 0x1B00 and the colours at 0x2000. So the file has to be 14343
// bytes and it has to sit from 0xA625 to 0xDE2C.
//
// It does not fit. **Measured on the machine**, under the MSX-DOS this writes
// and with the COMMAND.COM the kit's own MSX1.DSK carries: the BDOS entry at
// 0x0006 says the TPA ends at **0xD606**, which is 2086 bytes short. The load
// runs over the operating system and the next BDOS call — the CLOSE at 0xA597 —
// takes the machine with it: MSX-DOS prints its prompt, AUTOEXEC types MSXDAAD,
// and nothing happens ever again.
//
// It is not this packager's picture that is too big. Nothing fits: the length
// is the loader's constant and the address is the loader's constant, and both
// are in a binary we did not build. A screen cut down to what the TPA holds
// still gets 0x3800 bytes copied out of it, so the last two kilobytes of the
// colour table would come from whatever was in memory — which is a picture with
// its bottom third in the wrong colours, and that is worse than none.
//
// So a release refuses one rather than writing a disk that hangs. The kit makes
// it optional too — MSX1.BAT:116 only copies a DAAD.SC2 `if exist` — and the
// adventure wants nothing from it: the interpreter opens its own drawings and
// the title frame is picture 044, which is a drawing like any other.
var errNoMSX1Loading = fmt.Errorf(
	"an MSX release has no loading screen: the loader reads it to 0xA625 and " +
		"copies 0x3800 bytes, which needs memory to 0xDE2C, and the TPA ends at " +
		"0xD606 — the load runs over MSX-DOS and the machine hangs. " +
		"Build without the loading= declaration")

// MSX1Disk writes an MSX release onto a 720K floppy.
//
// Plain, it is a disk to read: the player boots their own MSX-DOS and runs
// MSXDAAD, which is how a PCW release is played off a CP/M disk and for the
// same reason — the system is not ours to hand out.
//
// opts.Boot asks for one that starts by itself, and then it is: MSX-DOS, the
// command interpreter and a startup file go on in front of the adventure, and
// the first sector gets the code that loads them.
func MSX1Disk(database []byte, opts Options) ([]byte, error) {
	release, err := MSX1Release(database, opts)
	if err != nil {
		return nil, err
	}

	files := make([]media.File, 0, len(release.Files())+3)
	for _, f := range release.Files() {
		files = append(files, media.File{Name: f.Name, Data: f.Body})
	}

	if !opts.Boot {
		return media.MSXDisk(files, media.Epoch)
	}

	// The system files are the MSX2's: one MSX-DOS serves both machines, which
	// is why runtime keeps them under a target of their own rather than under
	// either.
	companions, err := runtime.Companions(runtime.MSX2)
	if err != nil {
		return nil, err
	}

	system := make([]media.File, 0, 3)

	for _, name := range []string{msx2System, msx2Command} {
		body, carried := companions[name]
		if !carried {
			return nil, fmt.Errorf("%s is not embedded: there is no system to boot", name)
		}

		system = append(system, media.File{Name: name, Data: body})
	}

	// No "mode 80" here, unlike the MSX2: this interpreter draws its own text
	// into a SCREEN 2 and the machine's text mode is never seen.
	system = append(system, media.File{
		Name: msx2Startup,
		Data: []byte("msxdaad\r\n"),
	})

	boot, carried := companions["MSXBOOT.BIN"]
	if !carried {
		return nil, fmt.Errorf("the boot sector is not embedded")
	}

	return media.MSXBootDisk(boot, system, files, media.Epoch)
}
