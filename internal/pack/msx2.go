package pack

import (
	"fmt"
	"sort"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/jorgefuertes/QDAAD/internal/runtime"
)

// An MSX2 release is a disk of files with MS-DOS names on it, and the machine
// is the surprise of this packager.
//
// An MSX of 1985 wrote FAT12 floppies — the same disks a PC wrote, with the
// same tables and the same eight-and-three names — so there is no format of
// its own to work out here and nothing of the loader-and-blocks the eight-bit
// machines need. The interpreter is a .COM file, the adventure is a file
// beside it, and MSX-DOS finds both by name.
//
// The interpreter is not DAAD's. It is msx2daad, by Natalia Pujol, which is
// DAAD written again in C — the same one internal/vm follows condact by
// condact — and the files it opens are its own: daad_platform_msx2.c:33 is the
// list, and it is read as eleven-byte CP/M names with the screen mode written
// into the extension.
const (
	msx2Interpreter = "MSX2DAAD.COM"
	msx2Database    = "DAAD.DDB"
	// msx2Font is the character set, in the same chunked format the pictures
	// are in rather than as a .CHR: the engine draws text by copying it out of
	// video memory, so the font has to get there the way a picture does.
	msx2Font = "FONT.IM8"
	// msx2XMessages is the texts read off the disk. DAAD READY renames the
	// .XMB the linker writes to this, which is the name the engine opens.
	msx2XMessages = "TEXTS.XDB"
	// msx2Loading is the picture shown while the rest goes in.
	msx2Loading = "LOADING.IM8"
	// msx2Startup is what MSX-DOS runs on a disk that starts by itself: eighty
	// columns, and then the adventure.
	msx2Startup = "AUTOEXEC.BAT"
)

// The system files, which are MSX-DOS's own and only go on a disk that was
// asked to start on its own. See runtime's note on them.
const (
	msx2System  = "MSXDOS.SYS"
	msx2Command = "COMMAND.COM"
)

// msx2Subtarget is the one of the twelve this packager builds: screen 8, six
// pixels to the character.
//
// The compiler takes all twelve because DRF does, and a database for any of
// them is a correct database — the mode is one byte of its header. A release
// is not: the screen mode is in the interpreter, which is a separate binary per
// screen in msx2daad's own build, and in the extension of every file it opens,
// .IM8 here. We embed the SC8 pair and convert the pictures to screen 8, so a
// build for screen 5 would come out as screen 8 files with a header asking for
// screen 5 — a disk that starts and returns to the command line without a word,
// which is the one failure on this machine with nothing on screen to explain
// it. DAAD READY has the same single answer and hardcodes it: MSX2.BAT:76 and
// :84 pass 8_6 to both DRF and DRB whatever else is asked for.
const msx2Subtarget = "8_6"

// MSX2Release gathers an MSX2 build: the interpreter, the adventure, the font
// and the pictures, each one a file under the name the engine opens.
func MSX2Release(database []byte, opts Options) (*Release, error) {
	if !strings.EqualFold(opts.Subtarget, msx2Subtarget) {
		named := opts.Subtarget
		if named == "" {
			named = "none, so the header carries the null character instead of a screen"
		}

		return nil, fmt.Errorf(
			"an MSX2 release is screen %s and this build asks for %s: compile it "+
				"with -s %s", msx2Subtarget, named, msx2Subtarget)
	}

	_, interpreter, err := runtime.Interpreter(runtime.MSX2, opts.Language)
	if err != nil {
		return nil, err
	}

	companions, err := runtime.Companions(runtime.MSX2)
	if err != nil {
		return nil, err
	}

	font, err := msx2Charset(opts.Charset, companions)
	if err != nil {
		return nil, err
	}

	release := NewRelease(
		File{
			Name: msx2Interpreter, Body: interpreter,
			Note: "msx2daad, the interpreter MSX-DOS runs",
		},
		File{Name: msx2Database, Body: database, Note: "the adventure"},
		File{Name: msx2Font, Body: font, Note: "the character set, as a picture"},
	)

	if len(opts.Loading) > 0 {
		picture, err := msx2Picture(opts.Loading, msx2Height)
		if err != nil {
			return nil, fmt.Errorf("the loading screen: %w", err)
		}

		release.Add(msx2Loading, "the picture shown while the rest loads", picture)
	}

	// No header and no padding, for the reason the +3's xmessages have none:
	// the offset in each condact is a position in this file, so anything in
	// front of the first message puts every one of them out by that much.
	if len(opts.XMessages) > 0 {
		release.Add(msx2XMessages,
			fmt.Sprintf("%d bytes of texts the processes read from the disk", len(opts.XMessages)),
			opts.XMessages)
	}

	numbers := make([]int, 0, len(opts.Images))
	for n := range opts.Images {
		numbers = append(numbers, n)
	}

	sort.Ints(numbers)

	// Several at a time, because this is the slow part of the whole packager.
	// A drawing goes through ZX0's shortest path several times over — once for
	// every size the chunk search tries — and that is seconds apiece rather
	// than the tenths a Spectrum screen costs. Part two has fifty-six of them.
	built, err := compressPictures(numbers, opts.Progress, func(n int) ([]byte, error) {
		return msx2Picture(opts.Images[n], opts.Lines)
	})
	if err != nil {
		return nil, err
	}

	for i, n := range numbers {
		release.Add(msx2PictureName(n), fmt.Sprintf("picture %d", n), built[i])
	}

	// What a rebuild clears: the files this machine's releases write, and not
	// the saved games beside them. The engine opens a picture by name, so one
	// left behind from a build that had it is drawn as readily as a fresh one.
	release.Owns(
		"*"+msx2PictureSuffix, msx2Interpreter, msx2Database,
		msx2XMessages, msx2Startup,
	)

	return release, nil
}

// MSX2Disk writes an MSX2 release onto a 720K floppy.
//
// Plain, it is a disk to read: the player boots their own MSX-DOS and runs the
// adventure, which is how a PCW release is played off a CP/M disk and for the
// same reason — the system is not ours to hand out.
//
// opts.Boot asks for one that starts by itself, and then it is: MSX-DOS, the
// command interpreter and a startup file go on in front of the adventure, and
// the first sector gets the code that loads them.
func MSX2Disk(database []byte, opts Options) ([]byte, error) {
	release, err := MSX2Release(database, opts)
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

	// Eighty columns first, because the engine draws its text into a screen 8
	// and the machine comes up in forty.
	system = append(system, media.File{
		Name: msx2Startup,
		Data: []byte("mode 80\r\n" + "msx2daad\r\n"),
	})

	boot, carried := companions["MSXBOOT.BIN"]
	if !carried {
		return nil, fmt.Errorf("the boot sector is not embedded")
	}

	return media.MSXBootDisk(boot, system, files, media.Epoch)
}
