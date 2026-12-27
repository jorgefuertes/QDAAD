// Command qpack turns compiled parts into something a machine will load.
//
// It is the second half of what used to be one command. qdaad compiles a
// source into a build directory; this reads those directories and writes the
// tape, the disk, or the loose files. The two were split because they are two
// jobs: compiling is about one source, and packaging is about a release, which
// may be of two parts and is always about a machine rather than a language.
//
// The name is packing and not linking on purpose. Linking already means
// something here — it is what the back end does to produce a database, and
// what script/compare-drb.sh checks — so a tool called qlinker would make the
// word mean two things in one project.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jorgefuertes/QDAAD/internal/back"
	"github.com/jorgefuertes/QDAAD/internal/build"
	"github.com/jorgefuertes/QDAAD/internal/console"
	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/pack"
	"github.com/jorgefuertes/QDAAD/internal/util"
	"github.com/jorgefuertes/QDAAD/internal/version"
	"github.com/urfave/cli/v3"
)

// What can be written. A directory is the one every machine can have, because
// it is the recipe rather than a container for it; the rest are containers a
// particular machine boots from.
//
// The last three are not machines. They are the computer this is running on,
// or another like it: ADP built for Windows, macOS or Linux, with a PC build
// around it. They are formats rather than targets because the machine is
// already the PC and what differs is which binary goes in and what folder it
// sits in — see pack.WindowsRelease.
const (
	formatDir     = "dir"
	formatTAP     = "tap"
	formatTZX     = "tzx"
	formatCDT     = "cdt"
	formatDSK     = "dsk"
	formatST      = "st"
	formatADF     = "adf"
	formatD64     = "d64"
	formatQRun    = "qrun"
	formatWindows = "win"
	formatMacOS   = "macos"
	formatLinux   = "linux"
)

func main() {
	cmd := &cli.Command{
		Version:   version.Version,
		Name:      "qpack",
		Usage:     "package compiled parts into a tape, a disk or a directory",
		ArgsUsage: "<build directory> [second build directory]",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "format",
				Aliases: []string{"f"},
				Value:   formatDir,
				Usage: "What to write: " + formatDir + " for everything the machine " +
					"needs as files, " + formatTAP + ", " + formatTZX + " or " +
					formatCDT + " for a tape, " + formatDSK + ", " + formatST + ", " +
					formatADF + " or " + formatD64 + " for a disk, " +
					formatWindows + ", " + formatMacOS + " or " + formatLinux +
					" for a PC build around ADP, which runs here, or " + formatQRun +
					" for a container our own interpreter reads without guessing " +
					"at anything. Several, separated by commas, write several " +
					"releases out of one build — and the three desktop ones " +
					"then share the archive they all carry instead of " +
					"compressing it three times. With more than one, --output " +
					"takes the format as a suffix.",
			},
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Where to write it. Without this the build directory's own name is used.",
			},
			&cli.StringFlag{
				Name:  "name",
				Usage: "The name the machine shows while loading, and the name of the files on a disk.",
			},
			&cli.StringFlag{
				Name: "title",
				Usage: "What the adventure is called, for the header of a " + pack.QDBSuffix +
					". The source may say it already — \"; qdaad: title=\" — and this " +
					"wins over that.",
			},
			&cli.StringFlag{
				Name:  "author",
				Usage: "Who wrote it. As --title, and the source says it with \"; qdaad: author=\".",
			},
			&cli.StringFlag{
				Name:  "company",
				Usage: "Who published it. As --title.",
			},
			&cli.StringFlag{
				Name:  "copyright",
				Usage: "The copyright line, as it should be read. As --title.",
			},
			&cli.StringFlag{
				Name: "work",
				Usage: "Which adventure this is, as against which part of it: the " +
					"parts of one work have different titles and the same work. " +
					"As --title, and the source says it with \"; qdaad: work=\".",
			},
			&cli.UintFlag{
				Name: "parts",
				Usage: "How many parts the whole adventure has, which a part cannot " +
					"count by looking at itself. As --title.",
			},
			&cli.BoolFlag{
				Name: "tar",
				Usage: "Also write the release as one file beside it, under a " +
					"folder of its own. For the releases that are a folder rather " +
					"than a container and so have nothing to hand somebody: a tar " +
					"is the one format that carries the executable bit a macOS " +
					"bundle needs to still open after a download, and DAAD READY " +
					"writes one too. Not for qrun, whose release is one file " +
					"already.",
			},
			&cli.IntFlag{
				Name:  "lines",
				Value: 0,
				Usage: "How many pixel rows of each picture to carry, for the " +
					"machines that carry them whole. Zero, which is the default, " +
					"carries each picture down to its own last row with a pixel " +
					"in it. It is worth setting on an Amstrad and nowhere else: " +
					"nothing compresses a CPC picture, so a tall one is sixteen " +
					"kilobytes of a disk with a hundred and seventy-eight, and " +
					"the 96 lines DAAD's own IMGLINES defaults to are 96 because " +
					"that is the most that lets two bands share a record. On a PC " +
					"and on an esxDOS Spectrum it is what makes a release the " +
					"bytes SCRMAKER writes, since that tool crops every drawing " +
					"to one height.",
			},
			&cli.IntFlag{
				Name:  "ram",
				Value: 64,
				Usage: "How much memory the machine has, in kilobytes. Only the " +
					"Amstrad reads it, and only to decide where the pictures go: " +
					"64 keeps them in what is left above the game, which is about " +
					"a dozen of them, and 128 puts them in a 6128's four spare " +
					"banks, where a whole adventure fits and no drive or tape is " +
					"touched once it is running. A 128 release will not run on a " +
					"464 or a 664.",
			},
			&cli.BoolFlag{
				Name: "boot",
				Usage: "Make a disk that starts on its own. Only the Amstrad PCW " +
					"reads it: a release of 1989 is files on a plain CP/M disk and " +
					"the player boots a system disk, swaps and types DAAD, and this " +
					"puts CP/M on the disk instead so that it comes up by itself. " +
					"It costs about a quarter of the disk and hands out Amstrad's " +
					"CP/M with the adventure, which is why it is asked for.",
			},
			&cli.BoolFlag{
				Name: "compress",
				Usage: "Pack the pictures with ZX0. Only the Next reads it, and " +
					"only that machine has the choice: every other one here either " +
					"compresses because its interpreter cannot read a picture any " +
					"other way, or cannot at all. A card has no room to run out of, " +
					"so what this buys is loading speed — about a fifth of the size " +
					"on La Aventura Original's drawings — against a stream format " +
					"the interpreter cannot check, which is why it is asked for.",
			},
			&cli.BoolFlag{
				Name: "classic",
				Usage: "Put the illustrations in the archive DAAD's own interpreters " +
					"read rather than the one ADP does. Only the Atari ST has two, " +
					"and they are not interchangeable: DSTEI3.PRG plays the classic " +
					"one and stops on the other, and ADP on an Atari walks off into " +
					"low memory on the classic one — on ours and on the one inside " +
					"The Secret of Barron Wood's own disk alike. A release carries " +
					"ADP, so this is for building for the Atari's own interpreter.",
			},
			&cli.StringFlag{
				Name:    "loading",
				Aliases: []string{"l"},
				Usage: "A screen to show while the rest loads, as the 6912 bytes of " +
					"a Spectrum's video memory. The build directory may carry one " +
					"already — the source names it with \"; qdaad: loading=\" — and " +
					"this wins over that one. On an Amstrad the colours come with " +
					"it: a .pal of the same name beside it, which is what qundaad " +
					"writes.",
			},
		},
		Action: run,
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		console.Sayln(console.LevelError, console.ErrStyle.Render(err.Error()))
		os.Exit(1)
	}
}

func run(_ context.Context, cmd *cli.Command) error {
	console.Banner("QPACK", console.TitleStyle)

	dirs := cmd.Args().Slice()
	if len(dirs) == 0 {
		return errors.New("nothing to package: name a build directory that qdaad wrote")
	}

	parts := make([]build.Build, 0, len(dirs))

	for _, dir := range dirs {
		b, err := build.Read(dir)
		if err != nil {
			return err
		}

		parts = append(parts, b)
	}

	// Two parts that disagree about the machine would make a disk rather than
	// an error: one that boots, loads the first part, and does something
	// unaccountable when the player asks for the second.
	if err := build.SameAdventure(parts); err != nil {
		return fmt.Errorf("these are not two parts of one adventure: %w", err)
	}

	if len(parts) > 1 {
		return fmt.Errorf(
			"%d parts given, and only one can be packaged so far: a two-part release "+
				"needs a loader that asks which part, which is not written yet", len(parts))
	}

	name := cmd.String("name")
	if name == "" {
		name = strings.ToUpper(filepath.Base(strings.TrimSuffix(dirs[0], string(filepath.Separator))))
	}

	// The flag wins over what the build carries, the same way the compiler's
	// --charset wins over what the source says: the picture belongs to the
	// adventure nearly always, and "nearly" is why there is a flag.
	loadingPalette := []byte(nil)

	if path := cmd.String("loading"); path != "" {
		loading, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		parts[0].Loading = loading

		// The Amstrad's screens carry no colours of their own, so they travel
		// as a pair: qundaad writes loading.scr and loading.pal beside each
		// other and this picks the second one up without being told twice.
		beside := strings.TrimSuffix(path, filepath.Ext(path)) + ".pal"
		if palette, err := os.ReadFile(beside); err == nil {
			loadingPalette = palette
		}
	}

	formats, err := wanted(cmd.String("format"))
	if err != nil {
		return err
	}

	console.Sayln(console.LevelInfo, "Packaging ", console.PathStyle.Render(dirs[0]),
		" for a ", console.BoldStyle.Render(parts[0].Machine.Model(parts[0].Subtarget)),
		console.MutedStyle.Render(" as "+strings.Join(formats, ", ")))

	// Timed here rather than inside: what a person waits for is the packaging,
	// and nearly all of it is one picture after another going through ZX0.
	started := time.Now()

	// Which is the whole reason the archive is built here when more than one
	// desktop release is asked for: those three carry the same one, byte for
	// byte, and building it once rather than three times is most of what a
	// desktop tree costs. See pack.DesktopArchive.
	var shared []byte

	if desktopCount(formats) > 1 {
		if shared, err = pack.DesktopArchive(pack.Options{
			Images: parts[0].Images, Sounds: parts[0].Sounds,
			Lines: cmd.Int("lines"), Progress: progress(),
		}); err != nil {
			return err
		}
	}

	for _, format := range formats {
		release, err := assemble(format, parts[0], name,
			cmd.Int("lines"), cmd.Int("ram"), loadingPalette,
			cmd.Bool("boot"), cmd.Bool("compress"), cmd.Bool("classic"), shared)
		if err != nil {
			return err
		}

		// With one format the output is where it was asked for. With several
		// it cannot be, so each takes its format as a suffix — the shape the
		// tarball already uses.
		at := cmd.String("output")
		if len(formats) > 1 && at != "" {
			at += "-" + format
		}

		out, err := write(cmd, format, at, dirs[0], parts[0], release)
		if err != nil {
			return err
		}

		if cmd.Bool("tar") {
			tarball, err := writeTar(out, format, release)
			if err != nil {
				return err
			}

			notes()(pack.NoticeSaid, "and as "+tarball)
		}

		report(format, parts[0], name, out, release, time.Since(started))
	}

	return nil
}

// wanted is the formats asked for, which may be a list.
//
// A list is for the releases that share their work: the three desktop ones
// carry the same archive and building them in one go runs the pictures through
// ZX0 once instead of three times. Nothing stops any other combination; it just
// saves nothing.
func wanted(asked string) ([]string, error) {
	var out []string

	for _, name := range strings.Split(asked, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}

		if slices.Contains(out, name) {
			return nil, fmt.Errorf("%q is asked for twice", name)
		}

		out = append(out, name)
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("--format is empty: it names what to write")
	}

	return out, nil
}

// archiveFor hands the shared archive to the formats it belongs to and to no
// others: it is the desktop one, and a tape or an Atari disk carries a
// different archive entirely.
func archiveFor(format string, archive []byte) []byte {
	if isDesktop(format) {
		return archive
	}

	return nil
}

// desktopCount is how many of the formats are the ones that share an archive.
func desktopCount(formats []string) int {
	n := 0

	for _, format := range formats {
		if isDesktop(format) {
			n++
		}
	}

	return n
}

// writeTar puts the release beside itself as a gzipped tar.
//
// Only for the formats that are a folder: a tape or a disk image is already one
// file somebody can send, and wrapping it would be wrapping a wrapper.
//
// The name follows DAAD READY's — <NAME>-macos.tar.gz — because that is what
// the download is called on the other side, and the folder inside is the same
// one the release was written to, so extracting it gives a directory rather
// than a handful of loose files.
//
// The name is taken from the output directory rather than from --name, so that
// what comes out of the archive is called what the person asked the release to
// be called.
func writeTar(out, format string, release *pack.Release) (string, error) {
	if format != formatDir && !isDesktop(format) {
		return "", fmt.Errorf(
			"--tar is for the releases that are a folder, and a %s is one file already",
			format)
	}

	folder := filepath.Base(out) + "-" + format

	body, err := release.AsTarGz(folder)
	if err != nil {
		return "", err
	}

	at := filepath.Join(filepath.Dir(out), folder+".tar.gz")

	return at, os.WriteFile(at, body, 0o644)
}

// about is what the header of a .qdb says: what the source declared, with
// anything named on the command line winning over it.
//
// The same way round as --loading and for the same reason: the source knows
// what the adventure is, and the person packaging knows what this particular
// build of it is for.
func about(cmd *cli.Command, b build.Build) pack.QDBAbout {
	pick := func(flag, said string) string {
		if value := cmd.String(flag); value != "" {
			return value
		}

		return said
	}

	return pack.QDBAbout{
		Title:     pick("title", b.About.Title),
		Author:    pick("author", b.About.Author),
		Company:   pick("company", b.About.Company),
		Copyright: pick("copyright", b.About.Copyright),
		Work:      pick("work", b.About.Work),
		Part:      b.Part,
		Parts:     cmp.Or(int(cmd.Uint("parts")), b.About.Parts),

		// What it was built for comes from the build and has no flag of its
		// own. The other fields are what the adventure is and a person
		// packaging may know better; these are what this particular database
		// actually is, and a flag that could disagree with it would be a way
		// to write a header that lies about which interpreter to run.
		Language:   b.Language,
		Machine:    b.Machine,
		HasMachine: true,
		Subtarget:  b.Subtarget,

		Compiler: version.Version,
		Built:    time.Now(),
	}
}

// report is the table printed after a release is written, in the shape qundaad
// prints its own: what was built, for what, and how big it came out.
func report(
	format string, b build.Build, name, out string, release *pack.Release, took time.Duration,
) {
	console.Sayln(console.LevelOk, "Written to ", console.PathStyle.Render(out))
	console.Sayln(console.LevelInfo, "Packaging report:")

	t := console.NewTable().Horizontal(true)
	t.Row("Machine", b.Machine.Model(b.Subtarget))
	t.Row("Format", format)
	t.Row("Name", name)
	t.Row("Database", util.HumanBytes(int64(len(b.Database))))

	if len(b.Images) > 0 {
		t.Row("Pictures", strconv.Itoa(len(b.Images)))
	}

	if len(b.XMessages) > 0 {
		t.Row("Texts outside it", util.HumanBytes(int64(len(b.XMessages))))
	}

	t.Row("Files", strconv.Itoa(len(release.Files())))
	t.Row("Written", util.HumanBytes(int64(release.Total())))
	t.Row("Took", util.HumanDuration(took))
	t.Print()

	// Which file is which, for a release of several. One file has its own line
	// above and a table of one row would say it twice.
	if len(release.Files()) > 1 {
		files := console.NewTable().Header("File", "Size", "What it is")
		for _, f := range release.Files() {
			files.Row(f.Name, util.HumanBytes(int64(len(f.Body))), f.Note)
		}

		files.Print()
	}
}

// assemble gathers what the asked-for format needs, as a release.
//
// Everything comes back as a release even when it is one file, so that there
// is one thing to write and --format dir works for every format without each
// one knowing about it.
func assemble(
	format string, b build.Build, name string, lines, memory int, loadingPalette []byte,
	boot, compress, classic bool, archive []byte,
) (*pack.Release, error) {
	// A flag the machine does not read is worth an error and not a shrug. This
	// one asks for something visible — smaller pictures, under different names
	// — so a build that quietly ignored it would look like a build where the
	// compression did not work, which is a long way from where the fault is.
	if compress && b.Machine != arch.NEXT {
		return nil, fmt.Errorf(
			"--compress is the Next's and this build is for a %s: every other machine "+
				"here either compresses its pictures because its interpreter cannot read "+
				"them any other way, or cannot compress them at all", b.Machine)
	}

	// And the same for the other archive, which is the Atari's and only the
	// Atari's: it is the one machine here with two interpreters that read
	// different files.
	if classic && b.Machine != arch.ST {
		return nil, fmt.Errorf(
			"--classic is the Atari ST's and this build is for a %s: no other "+
				"machine here has two archive formats to pick between", b.Machine)
	}

	opts := pack.Options{
		Language: b.Language, Subtarget: b.Subtarget, Name: name,
		Charset: b.Charset, Images: b.Images, Palettes: b.Palettes, Loading: b.Loading,
		Sounds: b.Sounds,
		// Only the desktop formats share one, and handing it to anything else
		// would be handing it an archive built for another machine.
		Archive:   archiveFor(format, archive),
		XMessages: b.XMessages, Lines: lines, Memory: memory,
		LoadingPalette: loadingPalette,
		Boot:           boot,
		Compress:       compress,
		Classic:        classic,
		Note:           notes(),
		Progress:       progress(),
	}

	switch format {
	case formatQRun:
		return pack.QRunRelease(b.Database, int(b.Machine.BaseAddress(b.Subtarget)),
			b.Machine.IsBigEndian(), back.Layout{Tokens: b.Tokens}, opts)

	// A directory is the recipe rather than a container for it, so every machine
	// that is packaged at all can have one.
	case formatDir:
		switch b.Machine {
		case arch.ZX:
			return pack.ZXRelease(b.Database, b.Subtarget, opts)
		case arch.CPC:
			return pack.CPCRelease(b.Database, opts)
		case arch.PCW:
			return pack.PCWRelease(b.Database, opts)
		// The PC has no container and a directory is not a second-best for it:
		// it is what DAAD READY ships, loose files with the names the
		// interpreter opens. See pack.PCRelease.
		case arch.PC:
			return pack.PCRelease(b.Database, b.Subtarget, opts)
		// And the Next of NEXTDAAD is the same answer again, more so: the
		// interpreter opens its assets by relative name, so the folder it was
		// launched from IS its asset directory. See pack.NextDAADRelease.
		case arch.NEXT:
			return pack.NextDAADRelease(b.Database, opts)
		// The Atari makes it four. A directory is all the ST has for now — its
		// floppy is a FAT12 image and nothing here writes one yet — and it is
		// not a stopgap: Hatari runs a directory as it stands with --harddrive.
		// See pack.STRelease.
		case arch.ST:
			return pack.STRelease(b.Database, opts)
		// And the Amiga, which is the Atari's release with its planes the other
		// way round and three names changed. See pack.AmigaRelease.
		case arch.AMIGA:
			return pack.AmigaRelease(b.Database, opts)
		// The MSX2 makes it seven, and it is the oldest machine here with a
		// filesystem: an MSX wrote the same FAT12 floppies a PC did, so its
		// release is loose files with MS-DOS names. See pack.MSX2Release.
		case arch.MSX2:
			return pack.MSX2Release(b.Database, opts)
		// And the MSX of 1985 beside it, which writes the same floppy from a
		// different interpreter: DAAD's own Z80 one, with a loader, a graphics
		// stub and a database laid at an address. See pack.MSX1Release.
		case arch.MSX:
			return pack.MSX1Release(b.Database, opts)
		// And the Commodore, where a directory means less than it does for any
		// of the others and is still worth having. Its files only exist inside
		// a disk image — nothing on a C64 reads a folder — so what this writes
		// is the eighteen files as c1541 was handed them, for looking at and
		// for feeding another tool, and not something an emulator will run.
		// The release is --format d64. See pack.C64Release.
		case arch.C64:
			return pack.C64Release(b.Database, opts)
		// And the Plus/4 beside it, which is the same interpreter assembled
		// somewhere else and so the same release under other names. See
		// pack.CP4Release.
		case arch.CP4:
			return pack.CP4Release(b.Database, opts)
		default:
			return nil, notPackaged(b.Machine)
		}

	// A TAP is a Spectrum tape and nothing else. It used to share a branch with
	// the directory, which meant a CPC build asked for one got the Amstrad's own
	// single binary in a file called .tap: not a tape, and not a thing that says
	// so until a 464 is asked to load it.
	case formatTAP:
		// The Next of NEXTDAAD writes ZX in no byte of anything and has no tape
		// to be: it is told apart here so that it gets its own answer rather
		// than being pointed at an Amstrad.
		if b.Machine == arch.NEXT {
			return nil, noContainer(b.Machine)
		}

		if b.Machine != arch.ZX {
			return nil, fmt.Errorf(
				"a TAP is a Spectrum tape, and this build is for a %s"+
					"\n\tan Amstrad tape is --format %s", b.Machine, formatCDT)
		}

		return pack.ZXRelease(b.Database, b.Subtarget, opts)

	// The Amstrad's tape is not the Spectrum's wrapped: the machine has a tape
	// format of its own, records and checksums and all, so it is built rather
	// than converted.
	case formatCDT:
		if b.Machine != arch.CPC {
			return nil, fmt.Errorf("a CDT is an Amstrad tape, and this build is for a %s",
				b.Machine)
		}

		body, err := pack.CPCTape(b.Database, opts)
		if err != nil {
			return nil, err
		}

		return pack.NewRelease(pack.File{
			Name: name + ".cdt", Body: body,
			Note: `tape for a 464: RUN"` + name + `"`,
		}), nil

	// A TZX is the tape that was going to be written anyway, wrapped. Building
	// it any other way would be a second assembly of the same blocks and a
	// second place for them to go wrong.
	case formatTZX:
		if b.Machine == arch.NEXT {
			return nil, noContainer(b.Machine)
		}

		if b.Machine != arch.ZX {
			return nil, fmt.Errorf("a TZX is a Spectrum tape, and this build is for a %s",
				b.Machine)
		}

		tape, err := pack.ZXRelease(b.Database, b.Subtarget, opts)
		if err != nil {
			return nil, err
		}

		return tape.AsTZX()

	// The Amiga's floppy, which boots and runs the adventure by itself: an
	// AmigaDOS disk carries a script saying what to start.
	case formatADF:
		if b.Machine != arch.AMIGA {
			return nil, fmt.Errorf(
				"an .adf is an Amiga floppy, and this build is for a %s", b.Machine)
		}

		release, err := pack.AmigaRelease(b.Database, opts)
		if err != nil {
			return nil, err
		}

		return release.AsADF(name+".adf", name)

	// The Atari's floppy: a 720K FAT12 image, which is an MS-DOS disk because
	// that is what an ST read.
	case formatST:
		if b.Machine != arch.ST {
			return nil, fmt.Errorf(
				"a .ST is an Atari floppy, and this build is for a %s", b.Machine)
		}

		release, err := pack.STRelease(b.Database, opts)
		if err != nil {
			return nil, err
		}

		return release.AsFloppy(name + ".st")

	// The Commodore's floppy, which is the one container here that is not
	// built but filled: DAAD READY's own template with the files written into
	// it. See pack.C64Disk.
	case formatD64:
		// Two machines write one, because a Plus/4 reads a 1541 as readily as
		// a Commodore does and the interpreter is the same program.
		var (
			body []byte
			err  error
		)

		switch b.Machine {
		case arch.C64:
			body, err = pack.C64Disk(b.Database, opts)
		case arch.CP4:
			body, err = pack.CP4Disk(b.Database, opts)
		default:
			return nil, fmt.Errorf(
				"a .d64 is a Commodore floppy, and this build is for a %s", b.Machine)
		}

		if err != nil {
			return nil, err
		}

		return pack.NewRelease(pack.File{
			Name: name + ".d64", Body: body,
			Note: `170K 1541 disk: LOAD"DAAD",8 and then RUN`,
		}), nil

	// ADP built for the computer this runs on. The three are one release in
	// three wrappers, and all three want a PC build: see pack.WindowsRelease.
	case formatWindows:
		if err := desktopBuild(b, formatWindows); err != nil {
			return nil, err
		}

		return pack.WindowsRelease(b.Database, opts)

	case formatMacOS:
		if err := desktopBuild(b, formatMacOS); err != nil {
			return nil, err
		}

		return pack.MacOSRelease(b.Database, opts)

	case formatLinux:
		if err := desktopBuild(b, formatLinux); err != nil {
			return nil, err
		}

		return pack.LinuxRelease(b.Database, opts)

	case formatDSK:
		var (
			body []byte
			note string
			err  error
		)

		switch b.Machine {
		case arch.ZX:
			body, err = pack.ZXDisk(b.Database, b.Subtarget, opts)
			note = "177K +3 disk, loaded from the +3's own menu"
		case arch.CPC:
			body, err = pack.CPCDisk(b.Database, opts)
			note = `180K CPC disk in DATA format: RUN"` + name + `"`
		case arch.PCW:
			body, err = pack.PCWDisk(b.Database, opts)
			note = "180K PCW disk in DATA format: boot CP/M, then type DAAD"

			if opts.Boot {
				note = "180K PCW disk with CP/M on it: it starts the adventure on its own"
			}
		// The MSX's floppy is a FAT12 one, which is the same disk the Atari
		// writes with a different directory and a different first sector.
		case arch.MSX2:
			body, err = pack.MSX2Disk(b.Database, opts)
			note = "720K MSX-DOS disk: boot MSX-DOS, then type MSX2DAAD"

			if opts.Boot {
				note = "720K MSX-DOS disk with the system on it: it starts the adventure on its own"
			}
		// The same floppy from the 1985 machine, where what MSX-DOS runs is a
		// loader rather than the interpreter itself.
		case arch.MSX:
			body, err = pack.MSX1Disk(b.Database, opts)
			note = "720K MSX-DOS disk: boot MSX-DOS, then type MSXDAAD"

			if opts.Boot {
				note = "720K MSX-DOS disk with the system on it: it starts the adventure on its own"
			}
		// The PC is packaged, and not into a disk image. It has a filesystem
		// and DAAD's answer for it is loose files, so there is no container to
		// write and nothing to put one in.
		case arch.PC:
			return nil, fmt.Errorf(
				"a PC release is a directory of files and not a disk image: --format %s",
				formatDir)
		// And the Next for the same reason: it reads a card, and a card holds
		// folders rather than disk images of other machines.
		case arch.NEXT:
			return nil, noContainer(b.Machine)
		// The Atari's floppy is neither a .dsk nor written yet.
		case arch.ST:
			return nil, noFloppyYet(b.Machine, ".ST")
		// And the Commodore's is written, under its own name: a 1541 image is
		// not a .dsk and never was.
		case arch.C64, arch.CP4:
			return nil, fmt.Errorf(
				"a %s floppy is a .d64 and not a .dsk: --format %s",
				b.Machine, formatD64)
		default:
			return nil, notPackaged(b.Machine)
		}

		if err != nil {
			return nil, err
		}

		return pack.NewRelease(pack.File{Name: name + ".dsk", Body: body, Note: note}), nil

	default:
		return nil, fmt.Errorf(
			"%q is not a format: it is %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s or %s",
			format, formatDir, formatTAP, formatTZX, formatCDT, formatDSK, formatST,
			formatADF, formatD64, formatWindows, formatMacOS, formatLinux, formatQRun)
	}
}

// isDesktop reports whether a format is one of the ADP releases.
func isDesktop(format string) bool {
	switch format {
	case formatWindows, formatMacOS, formatLinux:
		return true
	}

	return false
}

// desktopBuild says whether a build can go into one of the ADP releases.
//
// It has to be a PC one. ADP does read every machine's database — that is what
// it is for — but a desktop release is the PC's screen, the PC's font and the
// PC's pictures, which is what DAAD READY builds for all three systems and the
// only combination the art in a tree is made for. Handing it an Atari build
// would produce a release that starts and draws the wrong size of everything.
func desktopBuild(b build.Build, format string) error {
	if b.Machine != arch.PC {
		return fmt.Errorf(
			"a --format %s release is built around a PC database and this build is for a %s"+
				"\n\tcompile it with -m pc -s vga256", format, b.Machine)
	}

	switch strings.ToLower(b.Subtarget) {
	case "", "vga256":
		return nil
	}

	return fmt.Errorf(
		"a --format %s release is the vga256 PC, which is the one DAAD READY builds, and "+
			"this build is %q", format, b.Subtarget)
}

// notes draws what the packager says about the release while it builds it.
//
// What the notice decides is the colour of the caret and nothing else: a note
// that something was left out is a warning and reads as one at a glance, which
// is the whole reason it carries a level.
func notes() pack.Notes {
	return func(level pack.Notice, said string) {
		if level == pack.NoticeLeftOut {
			console.Sayln(console.LevelWarn, said)

			return
		}

		console.Sayln(console.LevelOk, said)
	}
}

// progressWidth is how wide the line is drawn. Every line is drawn to the same
// width so that the next one covers the whole of the last, with no tail of a
// longer phrase left behind it.
const progressWidth = 52

// progress draws what the packager is working on, each line over the last, and
// rubs the line out when the work it was about is done.
//
// It goes to the error stream and only when there is a person on the other end
// of it. A log wants the result and not the sixty-seven lines it took to get
// there, and a progress line in a file is sixty-seven lines with carriage
// returns in them.
//
// The stream is taken now rather than read at every line, because console.Make
// points os.Stderr at the null device while it runs something: a line drawn
// through the name would land there instead of on the terminal.
func progress() pack.Progress {
	out := os.Stderr
	if !isTerminal(out) {
		return nil
	}

	caret := console.MutedStyle.Render(console.RightCaret)

	// "7 of 28" rather than "7/28", because the two numbers of a picture are
	// not the same number: the pictures are numbered as the adventure asks for
	// them and that numbering has holes, so picture 011 is the seventh of the
	// twenty-eight a part carries. A slash between them reads like a fraction
	// of something and invites being read as the picture's own number.
	return func(done, total int, what string) {
		count := fmt.Sprintf("%d of %d", done, total)

		// Padded by what the line shows and not by what it holds: the styling
		// is escape codes, which take plenty of string and no room on screen,
		// and the caret is three bytes of one column.
		shown := 1 + 1 + len(what) + 3 + len(count)

		// Nothing useful can be done about a progress line that cannot be
		// written, and it is the one line of the output nobody needs: what
		// matters is said again at the end, where a failure to write it is
		// worth reporting.
		_, _ = fmt.Fprintf(out, "\r%s %s   %s%*s", caret, what,
			console.MutedStyle.Render(count), max(progressWidth-shown, 0), "")

		if done >= total {
			_, _ = fmt.Fprintf(out, "\r%*s\r", progressWidth, "")
		}
	}
}

// isTerminal says whether there is a person on the other end of a file. A
// character device is a terminal; a redirected file or a pipe is not.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}

	return info.Mode()&os.ModeCharDevice != 0
}

func notPackaged(machine arch.Machine) error {
	if machine == arch.NEXT {
		return noContainer(machine)
	}

	return fmt.Errorf(
		"only the Spectrum, the CPC, the PCW, the PC, the Next, the Atari ST, "+
			"the Amiga, the MSX, the MSX2, the Commodore 64 and the Plus/4 are "+
			"packaged so far, "+
			"not the %s", machine)
}

// noContainer is the answer for a machine whose release is loose files, asked
// for as something it can be put inside.
//
// It is worth its own sentence rather than falling through to "not packaged":
// the build did work, and what is wrong is the format and not the machine.
func noContainer(machine arch.Machine) error {
	return fmt.Errorf(
		"a %s release is a folder you copy to a card and launch the interpreter from "+
			"inside, not a container: --format %s", machine, formatDir)
}

// noFloppyYet is the answer for a machine that is packaged and whose disk is
// not written yet.
//
// The third sentence of the three, and the one that says the least about the
// build and the most about this program: the release is right, the machine's
// own floppy is a format nothing here produces, and the directory it would have
// been put into is a release you can play.
func noFloppyYet(machine arch.Machine, extension string) error {
	return fmt.Errorf(
		"a %s floppy is a %s image and there is no writer for one here yet: "+
			"--format %s gives you the release, which an emulator will run as a folder",
		machine, extension, formatDir)
}

// write puts the release where it was asked for, as a directory or as the one
// file it holds, and says where that was: the name is worked out here and the
// report wants to show it.
func write(cmd *cli.Command, format, out, from string, b build.Build,
	release *pack.Release,
) (string, error) {
	if out == "" {
		out = strings.TrimSuffix(from, string(filepath.Separator)) + "-" + format
	}

	// A qrun release is one file and only ever one file: the header that says
	// what the adventure is, and the release behind it. There is no folder
	// form, because what a person is handed to play has to be able to say what
	// it is before anything opens it — and qrun reads nothing else. See
	// pack.QDB.
	if format == formatQRun {
		at := strings.TrimSuffix(out, filepath.Ext(out)) + pack.QDBSuffix

		body, err := pack.QDB(release, filepath.Base(strings.TrimSuffix(at, pack.QDBSuffix)),
			about(cmd, b))
		if err != nil {
			return "", err
		}

		return at, os.WriteFile(at, body, 0o644)
	}

	// A folder, for the formats that are one. The three desktop releases are
	// folders like the directory is — a player, the files it opens, and on
	// macOS a bundle around them — and not a container to be written as one
	// file.
	if format == formatDir || isDesktop(format) {
		cleared, err := release.WriteDir(out)
		if err != nil {
			return "", err
		}

		// Said out loud rather than done quietly. Deleting somebody's file is
		// not a thing to do in silence, and the reason it is done — a stale
		// drawing the interpreter would have played — is worth a line.
		if len(cleared) > 0 {
			notes()(pack.NoticeSaid, fmt.Sprintf(
				"cleared out of the way, left by an earlier build: %s",
				strings.Join(cleared, ", ")))
		}

		return out, nil
	}

	file, err := release.Single()
	if err != nil {
		return "", fmt.Errorf("%s: %w\n\tpackage it as --format %s instead", format, err, formatDir)
	}

	if filepath.Ext(out) == "" {
		out += "." + format
	}

	if err := os.WriteFile(out, file.Body, 0o644); err != nil {
		return "", err
	}

	return out, nil
}
