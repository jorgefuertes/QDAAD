package compile

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jorgefuertes/QDAAD/internal/back"
	"github.com/jorgefuertes/QDAAD/internal/build"
	"github.com/jorgefuertes/QDAAD/internal/console"
	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/front/legacy"
	"github.com/jorgefuertes/QDAAD/internal/util"
	"github.com/urfave/cli/v3"
)

// What the compiler can be asked to write. The database is the compiler's own
// output and the one every target has; a tape is that database with an
// interpreter and a loader around it, which only some machines know how to
// boot from.
const (
	formatDDB = "ddb"
	// formatBuild is the directory qpack reads: the database, what it was
	// built for, and the font if the adventure has one of its own. It is what
	// the compiler writes now that packaging is a tool of its own.
	formatBuild = "build"
	// formatQRun is the database in a container that states what the readers
	// of the old formats have to guess: where it was laid and which way round
	// its words go. See internal/pack/qrun.go.
	// formatDSK is a disk image the machine boots from, which on a Spectrum
	// means a 180K +3 disk. See internal/media/plus3disk.go.
	// formatDir is everything the machine needs, as files in a directory.
	//
	// It is the one format every machine can have, because it is the recipe
	// rather than a container for it — and a machine whose release really is
	// one file gets a directory with that file in it. See internal/pack/release.go.
)

func Command() *cli.Command {
	return &cli.Command{
		Name:    "compile",
		Usage:   "compile a .DDB database",
		Aliases: []string{"c"},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "machine",
				Category: "compiler flags",
				Aliases:  []string{"m"},
				Usage: "Target machine for the compiled database. " +
					"Valid values are: " + arch.MachineHumanList(),
			},
			&cli.StringFlag{
				Name:     "input",
				Category: "files",
				Aliases:  []string{"i"},
				Usage:    "Main source file to compile.",
			},
			&cli.StringFlag{
				Name:     "subtarget",
				Category: "compiler flags",
				Aliases:  []string{"s"},
				Usage: "Variant of the target machine, where it has one: " +
					"48k, 128k, plus3, next, uno or esxdos on a Spectrum, " +
					"text, cga, ega, vga or vga256 on a PC.",
			},
			&cli.StringFlag{
				Name:     "language",
				Category: "compiler flags",
				Aliases:  []string{"l"},
				Value:    "spanish",
				Usage:    "Language the interpreter speaks: english or spanish.",
			},
			&cli.StringSliceFlag{
				Name:     "define",
				Category: "compiler flags",
				Aliases:  []string{"D"},
				Usage:    "Extra symbol to define before reading the source. Repeatable.",
			},
			&cli.UintFlag{
				Name:     "version",
				Category: "compiler flags",
				Aliases:  []string{"v"},
				Value:    3,
				Usage:    "Database format to emit, 2 or 3.",
			},
			&cli.StringFlag{
				Name:     "output",
				Category: "files",
				Aliases:  []string{"o"},
				Usage:    "Output file for the compiled database, without extension.",
			},
			&cli.UintFlag{
				Name:     "part",
				Category: "compiler flags",
				Value:    1,
				Usage: "Which part of the adventure this is. A two-part release names " +
					"its files by part, and nothing in a database says which one it is.",
			},
			&cli.UintFlag{
				Name:     "parts",
				Category: "compiler flags",
				Usage: "How many parts the whole adventure has, which a part cannot " +
					"count by looking at itself. Overrides what the source said.",
			},
			&cli.StringFlag{
				Name:     "work",
				Category: "compiler flags",
				Usage: "Which adventure this is, as against which part of it: the " +
					"parts of one work have different titles and the same work. " +
					"Written the way a filename is. Overrides what the source said.",
			},
			&cli.StringFlag{
				Name:     "charset",
				Category: "files",
				Usage: "Character set to load with the game, 2048 bytes or that plus a " +
					"128-byte header. Without it the one built in is used, which is the " +
					"one every DAAD READY build loads.",
			},
			&cli.StringFlag{
				Name:     "format",
				Category: "files",
				Aliases:  []string{"f"},
				Value:    formatBuild,
				Usage: "What to write: " + formatBuild + " for a directory qpack can " +
					"package, or " + formatDDB + " for the database on its own. " +
					"Tapes, disks and the rest are qpack's job now.",
			},
		},
		Action: compileAction,
	}
}

func compileAction(_ context.Context, cmd *cli.Command) error {
	console.Banner("QDAAD", console.TitleStyle)

	source := cmd.String("input")
	if source == "" {
		return errors.New("no source to compile: name one with -i")
	}

	if ext := path.Ext(source); ext != ".sce" && ext != ".dsf" && ext != ".DSF" {
		return fmt.Errorf("%q is not a source this reads", ext)
	}

	opts, err := options(cmd)
	if err != nil {
		return err
	}

	console.Sayln(console.LevelInfo, "Compiling ", console.PathStyle.Render(source),
		" for a ", console.BoldStyle.Render(opts.Machine.Model(opts.Subtarget)),
		console.MutedStyle.Render(fmt.Sprintf(" as a version %d database", opts.Version)))

	// Timed from here, which is where the work starts: what a person waits for
	// is the source being read and linked, not the flags being parsed.
	started := time.Now()

	db, read, err := legacy.Compile(source, opts)
	if err != nil {
		return err
	}

	image, layout, err := back.LinkWithLayout(db, back.Options{
		Machine:   opts.Machine,
		Subtarget: opts.Subtarget,
		Language:  opts.Language,
		Version:   opts.Version,
	})
	if err != nil {
		return err
	}

	format := cmd.String("format")

	out := cmd.String("output")
	if out == "" {
		out = strings.TrimSuffix(source, path.Ext(source))
	}

	// The flag wins over what the source says about itself. The source's own
	// answer is the right one nearly always — the font is part of the
	// adventure, not an opinion about the build — but "nearly" is why there is
	// a flag, and an override that can be overridden is no override.
	charsetPath := cmd.String("charset")
	if charsetPath == "" {
		charsetPath = read.Settings.Charset
	}

	var charset []byte

	if charsetPath != "" {
		if charset, err = os.ReadFile(charsetPath); err != nil {
			return err
		}
	}

	images, palettes, err := readPictures(read.Settings.Images)
	if err != nil {
		return err
	}

	sounds, err := readSounds(read.Settings.Sounds)
	if err != nil {
		return err
	}

	var loading []byte

	if read.Settings.Loading != "" {
		if loading, err = os.ReadFile(read.Settings.Loading); err != nil {
			return err
		}
	}

	switch format {
	case formatDDB:
		if path.Ext(out) == "" {
			out += "." + formatDDB
		}

		if err := os.WriteFile(out, image, 0o644); err != nil {
			return err
		}

		// A bare database is not the whole adventure when there are
		// xmessages: its processes name offsets in a file, so the file goes
		// beside it rather than being quietly dropped. The name the
		// interpreter opens is 0.XMB and the packager is what gives it that;
		// here it keeps the database's own name, because a directory of bare
		// builds would otherwise be a directory of files all called 0.XMB.
		beside := ""

		if len(layout.XMessages) > 0 {
			beside = strings.TrimSuffix(out, path.Ext(out)) + ".xmb"

			if err := os.WriteFile(beside, layout.XMessages, 0o644); err != nil {
				return err
			}
		}

		console.Sayln(console.LevelOk, "Written to ", console.PathStyle.Render(out))

		if beside != "" {
			console.Sayln(console.LevelOk, "Texts outside it to ",
				console.PathStyle.Render(beside))
		}

		report(opts, format, layout, image, 0, images, charset, loading, time.Since(started))

		return nil

	case formatBuild:
		b := build.Build{
			Machine:   opts.Machine,
			Subtarget: opts.Subtarget,
			Language:  opts.Language,
			Version:   opts.Version,
			Part:      part(cmd, read.Settings.Part),
			Tokens:    layout.Tokens,
			Database:  image,
			Charset:   charset,
			Loading:   loading,
			About: build.About{
				Title:     read.Settings.Title,
				Author:    read.Settings.Author,
				Company:   read.Settings.Company,
				Copyright: read.Settings.Copyright,
				// Said on the command line or said by the source, the flag
				// winning, which is the way round qpack's own --title works.
				// Nought and empty mean "not said" for both of these, so
				// cmp.Or is the whole of the rule.
				Work:  cmp.Or(cmd.String("work"), read.Settings.Work),
				Parts: cmp.Or(int(cmd.Uint("parts")), read.Settings.Parts),
			},
			Images:    images,
			Palettes:  palettes,
			Sounds:    sounds,
			XMessages: layout.XMessages,
		}

		if err := b.Write(out); err != nil {
			return err
		}

		console.Sayln(console.LevelOk, "Written to ", console.PathStyle.Render(out))
		report(opts, format, layout, image, b.Part, images, charset, loading, time.Since(started))

		return nil

	default:
		return fmt.Errorf("%q is not a format: it is %s or %s, and the rest is qpack's",
			format, formatBuild, formatDDB)
	}
}

// options turns the flags into what the front end needs to know.
//
// The machine is not optional and has no default: a source branches on what it
// is being built for, so guessing one would quietly compile the wrong thing.
// report is the table printed after a build is written, in the shape qpack and
// qundaad print theirs: what was compiled, for what, and how big it came out.
//
// What goes in it is what the same adventure would be asked about afterwards —
// the counts a person checks against the game they know — and a row only
// appears when there is something to say: an adventure with no pictures says
// nothing about pictures rather than saying none.
func report(
	opts legacy.Options, format string, layout back.Layout, image []byte,
	part int, images map[int][]byte, charset, loading []byte, took time.Duration,
) {
	console.Sayln(console.LevelInfo, "Compilation report:")

	t := console.NewTable().Horizontal(true)
	t.Row("Machine", opts.Machine.Model(opts.Subtarget))
	t.Row("Language", opts.Language.String())
	t.Row("DAAD", fmt.Sprintf("v%d", opts.Version))
	t.Row("Format", format)

	if part > 0 {
		t.Row("Part", strconv.Itoa(part))
	}

	t.Row("Database", util.HumanBytes(int64(len(image))))
	t.Row("Laid at", fmt.Sprintf("0x%04X", opts.Machine.BaseAddress(opts.Subtarget)))
	t.Row("Tokens", strconv.Itoa(layout.Tokens))

	if len(images) > 0 {
		t.Row("Pictures", strconv.Itoa(len(images)))
	}

	if len(charset) > 0 {
		t.Row("Character set", util.HumanBytes(int64(len(charset))))
	}

	if len(loading) > 0 {
		t.Row("Loading screen", util.HumanBytes(int64(len(loading))))
	}

	if len(layout.XMessages) > 0 {
		t.Row("Texts outside it", util.HumanBytes(int64(len(layout.XMessages))))
	}

	t.Row("Took", util.HumanDuration(took))
	t.Print()
}

// part is which part of the adventure is being built: what --part says, or
// what the source said, the flag winning.
//
// IsSet rather than comparing against nought, because --part has a default of
// one and a flag that defaults to a legal value cannot be told from a flag
// somebody typed. Without that, a source saying it is part two would build as
// part one and nothing would say why.
func part(cmd *cli.Command, said int) int {
	if cmd.IsSet("part") || said < 1 {
		return int(cmd.Uint("part"))
	}

	return said
}

func options(cmd *cli.Command) (legacy.Options, error) {
	machine, err := arch.Parse(cmd.String("machine"))
	if err != nil {
		return legacy.Options{}, err
	}

	lang, err := language.Parse(cmd.String("language"))
	if err != nil {
		return legacy.Options{}, err
	}

	opts := legacy.Options{
		Machine:   machine,
		Subtarget: cmd.String("subtarget"),
		Language:  lang,
		Version:   uint8(cmd.Uint("version")),
		Extra:     cmd.StringSlice("define"),
	}

	return opts, opts.Validate()
}

// readPictures loads the adventure's pictures out of the directory the source
// names, one file per picture, numbered.
//
// A source that names no directory has no pictures, which is nearly all of
// them: the eight-bit editions in the corpus illustrate with vector drawings
// that version 3 has no engine for, and the decompiler writes those out as
// screens precisely so that a build can carry them as bitmaps instead.
//
// Beside each picture there may be a .pal of the same number, and on the
// Amstrad there has to be: a mode 1 screen is two bits to the pixel and nothing
// in it says what those two bits are worth. A Spectrum screen carries its own
// attributes and the directory holds no .pal at all.
// readSounds takes the samples out of the directory the source named, one WAV
// per slot and named by its number, as the pictures are.
//
// A directory that was named and holds nothing is an error rather than a build
// with no sound in it: the source asked for samples and a silent release that
// said nothing would be the sort of thing found a week later.
func readSounds(dir string) (map[int][]byte, error) {
	if dir == "" {
		return nil, nil
	}

	sounds, err := numberedFiles(dir, ".wav")
	if err != nil {
		return nil, err
	}

	if len(sounds) == 0 {
		return nil, fmt.Errorf("%s holds no samples: they are named 000.wav and upwards", dir)
	}

	return sounds, nil
}

func readPictures(dir string) (pictures, palettes map[int][]byte, err error) {
	if dir == "" {
		return nil, nil, nil
	}

	if pictures, err = numberedFiles(dir, ".scr"); err != nil {
		return nil, nil, err
	}

	// A PC drawing is a PCX, because that is what DAAD's DOS tooling takes and
	// so what anybody drawing for it has on disk. It is the one target whose
	// pictures are not a dump of some video memory, so it is the one whose
	// files are not .scr — and the extension is all that says so, since from
	// here on a picture is bytes nobody looks inside until the packager does.
	if len(pictures) == 0 {
		if pictures, err = numberedFiles(dir, ".pcx"); err != nil {
			return nil, nil, err
		}
	}

	// And a PNG, which is qrun's: a terminal draws a picture by being handed
	// one, so a drawing meant for the console player is already in the format
	// that player sends. See pack.QRunPicture, which converts the other two into
	// exactly this.
	if len(pictures) == 0 {
		if pictures, err = numberedFiles(dir, ".png"); err != nil {
			return nil, nil, err
		}
	}

	if len(pictures) == 0 {
		return nil, nil, fmt.Errorf(
			"%s holds no pictures: they are named 000.scr and upwards, "+
				"000.pcx for a PC or 000.png for qrun", dir)
	}

	if palettes, err = numberedFiles(dir, ".pal"); err != nil {
		return nil, nil, err
	}

	for number := range palettes {
		if _, drawn := pictures[number]; !drawn {
			return nil, nil, fmt.Errorf(
				"%s holds %03d.pal and no %03d.scr: a palette is the colours of a picture",
				dir, number, number)
		}
	}

	return pictures, palettes, nil
}

// numberedFiles reads a directory's files of one extension, by the number they
// are named with.
func numberedFiles(dir, extension string) (map[int][]byte, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*"+extension))
	if err != nil || len(names) == 0 {
		return nil, err
	}

	out := make(map[int][]byte, len(names))

	for _, name := range names {
		number, err := strconv.Atoi(strings.TrimSuffix(filepath.Base(name), extension))
		if err != nil {
			return nil, fmt.Errorf("%s: a picture is named by its number: %w", name, err)
		}

		if out[number], err = os.ReadFile(name); err != nil {
			return nil, err
		}
	}

	return out, nil
}
