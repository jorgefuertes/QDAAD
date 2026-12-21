// Package runtime carries the interpreters a compiled adventure needs to run,
// built into the binary so that emitting a tape or a disk takes nothing but
// this program.
//
// These are the version 3 interpreters DAAD READY ships, not the ones of the
// 1991 release. The two generations are not interchangeable — DS48IS.P3F is of
// 1991 and DS48IS3.BIN is version 3, and the 3 in the name is the difference —
// and only the later ones read a database this compiler writes. The originals
// stay in work/ as reference material; it is one of them the vector engine was
// read out of.
//
// DAAD was placed in the public domain by Andrés Samudio, who founded Aventuras
// AD. The interpreters are distributed as binaries: their sources were never
// released.
//
// Three of these are not a machine's interpreter but ADP, a separate project by
// José Luis Cebrián at https://github.com/jlcebrian/ADP, built for Windows,
// macOS and Linux. DAAD READY ships those binaries too, and they are what the
// desktop releases are built around.
package runtime

import (
	"embed"
	"fmt"
	"io/fs"
	"slices"
	"sort"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
)

// The targets are listed one by one rather than embedding the whole tree, so
// that a folder added to assets/ and named nowhere is a build error here
// instead of dead weight in the binary.
//
// The three desktop players are 3,6 MB of the lot and were behind a build tag
// for a while, which meant the releases that need them did not exist in any
// build anybody made. They are in.
//
//go:embed assets/zx assets/zx48 assets/zx128 assets/zxplus3 assets/zxuno
//go:embed assets/zxesxdos assets/cpc assets/c64 assets/cp4 assets/msx1
//go:embed assets/msx assets/msx2 assets/pcw assets/st assets/amiga assets/pc
//go:embed assets/nextdaad
//go:embed assets/windows assets/linux assets/macos
var assets embed.FS

// sources is where read looks.
var sources = []fs.FS{assets}

// Target names one machine to emit for.
//
// It is not arch.Machine, and it cannot be: five of these are the same machine.
// A 48K Spectrum, a 128K, a +3, a ZX-Uno and an esxDOS all write ZX in byte 1
// of the database, and each one needs a different interpreter. What tells them
// apart is the target, which is what the build asks for.
type Target string

const (
	ZX48     Target = "zx48"
	ZX128    Target = "zx128"
	ZXPlus3  Target = "zxplus3"
	ZXUno    Target = "zxuno"
	ZXesxDOS Target = "zxesxdos"
	CPC      Target = "cpc"
	C64      Target = "c64"
	CP4      Target = "cp4"
	MSX1     Target = "msx1"
	MSX2     Target = "msx2"
	PCW      Target = "pcw"
	ST       Target = "st"
	Amiga    Target = "amiga"
	PC       Target = "pc"
	NextDAAD Target = "nextdaad"
	// And the three that are not machines at all: ADP built for the computer
	// the author is sitting at.
	Windows Target = "windows"
	Linux   Target = "linux"
	MacOS   Target = "macos"
)

// Runtime is everything a target needs to have a game built for it.
type Runtime struct {
	// Interpreter is the file the machine runs. One per language, because the
	// system messages the interpreter carries are written into it.
	interpreter map[language.Language]string
	// Companions travel beside the interpreter: loaders, fonts, the graphics
	// stub. They do not depend on the language.
	companions []string
	// Templates is the container a release is written into, for the machine
	// whose disk comes with the kit rather than being made here. Per language,
	// because what is already on it names the interpreter.
	templates map[language.Language]string
	// ADP is the newer player, where one exists. It is a separate program and
	// not a drop-in replacement, so a caller has to ask for it.
	adp string
}

// The table is written out rather than worked out from the names. There is no
// pattern to deduce: DS48IS3.BIN, DCPCISF3.BIN, dc64isf3.prg, DMSXISF3.BIN and
// DPCWISF3.BIN all name the Spanish interpreter of their machine, and no rule
// generates the five.
var runtimes = map[Target]Runtime{
	ZX48: {
		interpreter: map[language.Language]string{
			language.LanguageEnglish: "zx48/DS48IE3.BIN",
			language.LanguageSpanish: "zx48/DS48IS3.BIN",
		},
		// DAAD.SDG is not optional and not only about graphics, whatever its
		// name says. See pack.ZX48, where what it holds is written out.
		// AD8x6.CHR is the font every ZX build of DAAD READY passes, and it
		// goes over the one the stub carries.
		companions: []string{"zx/DAAD.SDG", "zx/AD8x6.CHR"},
	},
	ZX128: {interpreter: map[language.Language]string{
		language.LanguageEnglish: "zx128/DS128KE3.BIN",
		language.LanguageSpanish: "zx128/DS128KS3.BIN",
	}},
	ZXPlus3: {interpreter: map[language.Language]string{
		language.LanguageEnglish: "zxplus3/DSP3E3.BIN",
		language.LanguageSpanish: "zxplus3/DSP3S3.BIN",
	}},
	ZXUno: {interpreter: map[language.Language]string{
		language.LanguageEnglish: "zxuno/DSZXUNOE3.BIN",
		language.LanguageSpanish: "zxuno/DSZXUNOS3.BIN",
	}},
	ZXesxDOS: {interpreter: map[language.Language]string{
		language.LanguageEnglish: "zxesxdos/DSESXDOSE3.BIN",
		language.LanguageSpanish: "zxesxdos/DSESXDOSS3.BIN",
	}},
	CPC: {
		interpreter: map[language.Language]string{
			language.LanguageEnglish: "cpc/DCPCIEF3.BIN",
			language.LanguageSpanish: "cpc/DCPCISF3.BIN",
		},
		companions: []string{"cpc/BLANK.GRA"},
	},
	C64: {
		interpreter: map[language.Language]string{
			language.LanguageEnglish: "c64/dc64ief3.prg",
			language.LanguageSpanish: "c64/dc64isf3.prg",
		},
		// apart1.prg is the code the boot loader pulls in first, and the
		// character set lives inside it: the release splices C64bold.CHR into
		// its middle. That font is not the kit's usual one — DAAD READY passes
		// AD8x6.CHR to every other target as FONT6 and this one alone gets
		// FONTB, which is eight pixels wide because forty columns of a 320-pixel
		// screen leave no room for anything cleverer. CONFIG.BAT:5,7.
		companions: []string{"c64/apart1.prg", "c64/C64bold.CHR"},
		// And the disk itself, which on this machine is a thing we are given
		// rather than a thing we make. See Template.
		templates: map[language.Language]string{
			language.LanguageEnglish: "c64/C64_EN.D64",
			language.LanguageSpanish: "c64/C64_ES.D64",
		},
	},
	CP4: {
		interpreter: map[language.Language]string{
			language.LanguageEnglish: "cp4/dcp4ief3.prg",
			language.LanguageSpanish: "cp4/dcp4isf3.prg",
		},
		// C64bold.CHR is the Commodore's folder and the font DAAD READY
		// passes to both machines as FONTB: forty columns of 320 pixels is
		// eight to a character, where every other target takes six.
		companions: []string{"cp4/apart1.prg", "c64/C64bold.CHR"},
		// The disk, which this machine is given rather than makes, for the
		// reason the Commodore's is: the image already carries the boot loader
		// the player types LOAD"DAAD",8 for, and that loader hardcodes the
		// names it pulls in. One file on it and everything else is written in.
		templates: map[language.Language]string{
			language.LanguageEnglish: "cp4/CP4_EN.D64",
			language.LanguageSpanish: "cp4/CP4_ES.D64",
		},
	},
	MSX1: {
		interpreter: map[language.Language]string{
			language.LanguageEnglish: "msx1/DMSXIEF3.BIN",
			language.LanguageSpanish: "msx1/DMSXISF3.BIN",
		},
		// DAAD.MDG is the graphics stub with a font in the middle of it, which
		// is the Amstrad's BLANK.GRA by another name, and msxdaad.com is the
		// .COM MSX-DOS runs: it relocates itself out of the way and loads the
		// other three files to the addresses the interpreter expects.
		//
		// AD8x6.CHR is the Spectrum's folder and the whole kit's font, for the
		// reason the MSX2 carries it: DAAD READY passes it to every target as
		// FONT6, this one included, and MSX1.BAT:92-99 writes it into the
		// middle of DAAD.MDG.
		companions: []string{"msx1/DAAD.MDG", "msx1/msxdaad.com", "zx/AD8x6.CHR"},
	},
	MSX2: {
		interpreter: map[language.Language]string{
			language.LanguageEnglish: "msx2/msx2daad_3.0.1_EN_SC8.com",
			language.LanguageSpanish: "msx2/msx2daad_3.0.1_ES_SC8.com",
		},
		// FONT.IM8 is the engine's own character set, already in the format it
		// reads, and GLUE.IM8 is the thirteen bytes that put the second half
		// of one off the bottom of the screen. Both are msx2daad's.
		//
		// And then MSX-DOS, which is nobody's here: an interpreter that is a
		// .COM file needs an operating system to be a .COM file for, and this
		// machine's belongs to ASCII and Microsoft. It travels for the same
		// reason the PCW carries Amstrad's CP/M — so that --boot can write a
		// disk that starts on its own — and for the same reason it is only
		// written when that is asked for.
		// AD8x6.CHR is the Spectrum's folder and the whole kit's font: DAAD
		// READY passes it to every target as FONT6, this one included, and it
		// is converted into FONT.IM8 at packaging time.
		companions: []string{
			"msx2/GLUE.IM8", "zx/AD8x6.CHR",
			"msx/MSXBOOT.BIN", "msx/MSXDOS.SYS", "msx/COMMAND.COM",
		},
	},
	PCW: {
		interpreter: map[language.Language]string{
			language.LanguageEnglish: "pcw/DPCWIEF3.BIN",
			language.LanguageSpanish: "pcw/DPCWISF3.BIN",
		},
		// An empty archive of illustrations, which a release carries whether it
		// has any or not: the interpreter opens the file when a PICTURE asks
		// for one and a file that is not there is not an answer it has. It is
		// the CPC's BLANK.GRA by another name, and it is DAAD READY's own —
		// lifted out of the PCW.DSK its PCW.BAT starts every release from.
		//
		// Six bytes of header and 256 empty slots of ten, which is where the
		// first illustration would begin at 2566. See docs §9.9.
		//
		// And a font, because a PCW release without one does not start — the
		// interpreter says "Falta el juego de caracters" and stops. It is the
		// Spectrum's own file and named as such rather than copied under
		// another name: PCW.BAT takes one out of ASSETS\CHARSET in the same
		// way, and there is one font here, not one per machine.
		companions: []string{"pcw/BLANK.DAT", "zx/AD8x6.CHR", "pcw/CPMBOOT.BIN", "pcw/J14SCPM3.EMS"},
	},
	ST: {
		interpreter: map[language.Language]string{
			language.LanguageEnglish: "st/DSTEI3.PRG",
			language.LanguageSpanish: "st/DSTSI3.PRG",
		},
		// The PC's proportional font, which is what ADP is given on this
		// machine: ATARIST_EXPERIMENTAL.BAT:144-146 copies ASSETS\CHARSET\PC.FNT
		// as PART1.FNT and only falls back to a six-pixel charset when it is not
		// there. Named as the PC's rather than copied under another name, as the
		// PCW's AD8x6.CHR is: there is one of these files, not one per machine.
		// And AD8x6.CHR for the other one, which reads a font only as a .CH0
		// and stops without — "Falta el set de caracteres". It is the
		// Spectrum's own file and named as such rather than copied under
		// another name, the way the PCW takes it: there is one of these, not
		// one per machine.
		companions: []string{"pc/PC.FNT", "zx/AD8x6.CHR"},
		adp:        "st/adp.prg",
	},
	Amiga: {
		interpreter: map[language.Language]string{
			language.LanguageEnglish: "amiga/DAAMIGAEI3",
			language.LanguageSpanish: "amiga/DAAMIGASI3",
		},
		adp: "amiga/ADP.EXE",
	},
	// The DOS interpreter is the same whatever the language: it reads its
	// messages from the database rather than carrying them.
	//
	// PC.FNT is the font, and it is the only proportional one in here: a
	// header, then 256 widths and the glyphs in its last 2304 bytes. Every
	// other machine's text is six pixels a glyph whatever the glyph.
	PC: {
		interpreter: map[language.Language]string{
			language.LanguageEnglish: "pc/PCDAAD.EXE",
			language.LanguageSpanish: "pc/PCDAAD.EXE",
		},
		companions: []string{"pc/PC.FNT"},
	},
	// One binary and no language variant, which no other target here manages:
	// a NEXTDAAD interpreter reads its system messages out of the database and
	// carries none of its own, so English and Spanish are the same file.
	//
	// This is v0.14.0-beta, and it wants a Next core of 3.03.03 or later: an
	// older one stops at the first frame with "NextDAAD needs core 3.03.03 or
	// later" on a magenta bar. That rules out ZEsarUX 13.0, whose tbblue is
	// older, so a release built here is testable on hardware or on CSpect
	// 4.5.9.0 and no longer in the emulator the rest of this project uses.
	NextDAAD: {
		interpreter: map[language.Language]string{
			language.LanguageEnglish: "nextdaad/NEXTDAAD.NEX",
			language.LanguageSpanish: "nextdaad/NEXTDAAD.NEX",
		},
	},
	// The desktop players, which are ADP itself rather than a machine's
	// interpreter: one binary for both languages, as on the Atari and the
	// Amiga, because it reads its system messages out of the database.
	//
	// What is embedded is **BETA0.3**, the newest DAAD READY carries. The file
	// names in the kit do not say which is newest and reading them the obvious
	// way gets it backwards: on macOS the bundle called ADP.app is 0.2d and the
	// newer one is ADP-EXPERIMENTAL.app, and on Windows player.exe is 0.2d
	// while adp-player.exe is BETA0.3. These were read out of the binaries, not
	// off the names. ADP moves at its own pace, so refreshing them is a job
	// somebody has to do by hand.
	Windows: {interpreter: both("windows/adp-player.exe")},
	// Stripped of its debug information before being embedded, which took it
	// from 1,8 MB to 399 KB. Nothing else about it was touched.
	Linux: {interpreter: both("linux/player")},
	// macOS is the one target whose runtime is a tree and not a file: the
	// binary is no use without the bundle around it.
	//
	// And it is **arm64 only**. The universal build in the kit is the older
	// 0.2d, so an Intel Mac is not served by this and would need that one.
	MacOS: {
		interpreter: both("macos/ADP.app/Contents/MacOS/ADP"),
		companions: []string{
			"macos/ADP.app/Contents/Info.plist",
			"macos/ADP.app/Contents/Resources/ADP.icns",
		},
	},
}

// both is for a target whose player carries no system messages of its own and
// so is the same file in either language.
func both(path string) map[language.Language]string {
	return map[language.Language]string{
		language.LanguageEnglish: path,
		language.LanguageSpanish: path,
	}
}

// Interpreter returns the interpreter for a target and a language.
func Interpreter(t Target, lang language.Language) (name string, body []byte, err error) {
	r, known := runtimes[t]
	if !known {
		return "", nil, fmt.Errorf("no runtime is built in for %q", t)
	}

	path, ok := r.interpreter[lang]
	if !ok {
		return "", nil, fmt.Errorf("%s has no interpreter in %s", t, lang)
	}

	return read(path)
}

// Companions returns the files that travel beside the interpreter: loaders,
// fonts, the graphics stub. A target with none returns nothing and no error.
func Companions(t Target) (map[string][]byte, error) {
	r, known := runtimes[t]
	if !known {
		return nil, fmt.Errorf("no runtime is built in for %q", t)
	}

	out := make(map[string][]byte, len(r.companions))

	for _, path := range r.companions {
		name, body, err := read(path)
		if err != nil {
			return nil, err
		}

		out[name] = body
	}

	return out, nil
}

// Template returns the disk a release of this target is written into.
//
// Only the Commodores have one, and it is not a convenience: DAAD READY starts
// from ASSETS\C64\C64_<LANG>.D64 and writes into it with c1541 (C64.BAT:49),
// and those images are not blank. Tracks 1-7 and 28-35 hold another disk's
// leftovers in blocks the map says are free, and the 214-byte boot loader the
// release needs is already on them — twice on the English one, which is a wart
// of how the kit's copy was made and is kept because a real release carries it.
//
// The language chooses the image because the loader does: its last nine bytes
// are APART1EDI on one and APART1SDI on the other, which is the LOAD it ends
// with. Between them the two differ in 235 bytes and nothing else.
func Template(t Target, lang language.Language) (name string, body []byte, err error) {
	r, known := runtimes[t]
	if !known {
		return "", nil, fmt.Errorf("no runtime is built in for %q", t)
	}

	path, ok := r.templates[lang]
	if !ok {
		return "", nil, fmt.Errorf("%s has no disk template in %s", t, lang)
	}

	return read(path)
}

// ADP returns the newer player, for the targets that have one. It is a program
// of its own rather than a drop-in interpreter, so asking for it is deliberate.
func ADP(t Target) (name string, body []byte, err error) {
	r, known := runtimes[t]
	if !known {
		return "", nil, fmt.Errorf("no runtime is built in for %q", t)
	}

	if r.adp == "" {
		return "", nil, fmt.Errorf("%s has no ADP player", t)
	}

	return read(r.adp)
}

// Targets lists what can be emitted for, in a fixed order so that output does
// not shuffle between runs.
func Targets() []Target {
	out := make([]Target, 0, len(runtimes))
	for t := range runtimes {
		out = append(out, t)
	}

	slices.Sort(out)

	return out
}

// read pulls one file out and hands back the name it should be written under.
//
// That name is the path with the target's own folder taken off, which for
// almost everything leaves the bare file name — and for macOS leaves the whole
// bundle path, ADP.app/Contents/MacOS/ADP, which is what has to be written. One
// rule rather than a special case: a target may hand back a tree.
func read(path string) (string, []byte, error) {
	for _, src := range sources {
		body, err := fs.ReadFile(src, "assets/"+path)
		if err != nil {
			continue
		}

		return withoutTarget(path), body, nil
	}

	return "", nil, fmt.Errorf("the built-in %s is missing", path)
}

func withoutTarget(path string) string {
	if at := strings.IndexByte(path, '/'); at >= 0 {
		return path[at+1:]
	}

	return path
}

// All walks everything built in, which is what a test uses to check that the
// table and the files agree.
func All() ([]string, error) {
	var found []string

	for _, src := range sources {
		err := fs.WalkDir(src, "assets", func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if !d.IsDir() {
				found = append(found, path[len("assets/"):])
			}

			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	sort.Strings(found)

	return found, nil
}
