package pack

import (
	"fmt"

	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/jorgefuertes/QDAAD/internal/runtime"
)

// An Atari ST release, which is a directory of loose files like the PC's and
// the Next's: TOS has a filesystem, so there is no loader, no memory map and no
// paging. What the packaging is, is putting the right bytes in the names the
// interpreter opens.
//
// The interpreter is ADP and not the Atari's own DSTEI3.PRG. ADP is the newer
// player — one binary for both languages, reading its system messages out of
// the database the way NEXTDAAD does — and it is what DAAD READY's
// ATARIST_EXPERIMENTAL.BAT builds. The classic interpreter decides its font in
// the other order and always as a .CH0, so it is a second path and not a flag
// on this one.
//
// The names are DAAD READY's, read off ATARIST_EXPERIMENTAL.BAT:140-216,
// except for the two at the bottom, which are ours:
//
//	<NAME>.PRG  what is launched
//	PART1.DDB   the database, big-endian and word-aligned
//	PART1.FNT   the font, when it is a proportional one
//	PART1.CH0   the font, when it is a plain charset: in a +3DOS header
//	PART1.DAT   the archive of illustrations — see stDAT5Archive
//	PART1.XMB   the texts the processes read off disk
//	PART1.SCR   the cover, when there is one: a DEGAS screen
//	ADP.PRG     the interpreter, when a loader is what is launched
//
// What <NAME>.PRG is depends on the cover. Without one it is the interpreter,
// because there is nothing to do first. With one it is the loader — see
// stLoader — which puts the picture up, waits for a key and runs the
// interpreter in its place, and that is why the interpreter then needs a name
// of its own.
//
// What is not here is the floppy. A .ST is a 720K FAT12 image and there is no
// writer for one yet — only the reader in media.FAT12 — so a release is the
// directory, which Hatari runs as it stands:
//
//	hatari --memsize 1 --machine st --fast-boot 1 \
//	    --harddrive <the directory> --auto 'C:\<NAME>.PRG'
const (
	stDatabase   = "PART1.DDB"
	stFont       = "PART1.FNT"
	stCharset    = "PART1.CH0"
	stXMessages  = "PART1.XMB"
	stPictures   = "PART1.DAT"
	stLoading    = "PART1.SCR"
	stExecutable = ".PRG"
)

// stCharsetAt is where SPECFORM is told to load the font, and so what the
// +3DOS header of a PART1.CH0 says: ATARIST_EXPERIMENTAL.BAT:148 passes
// -a 16384. Nothing on a 68000 loads anything there; it is the address the
// Spectrum's font sits at, carried along with the file format.
const stCharsetAt = 16384

// STRelease gathers what an Atari ST build needs.
func STRelease(database []byte, opts Options) (*Release, error) {
	// The interpreter, which is where the two releases part company.
	//
	// ADP is one binary for both languages — it reads its system messages out
	// of the database, as NEXTDAAD does — and the Atari's own is one per
	// language, because it carries them. Whichever it is, the name it has in
	// the checkout is not the name it goes out under: a release needs one
	// obvious thing to launch, named after the adventure, in eight characters
	// because TOS gives eight.
	interpreter, err := stInterpreterFor(opts)
	if err != nil {
		return nil, err
	}

	companions, err := runtime.Companions(runtime.ST)
	if err != nil {
		return nil, err
	}

	// The cover decides what is named after the adventure.
	//
	// Without one there is nothing to do before the adventure starts, so the
	// interpreter is the thing to launch and takes the name. With one, the
	// loader takes it — it is what the player runs — and the interpreter goes
	// out as ADP.PRG, which is the name the loader Pexecs.
	var cover []byte

	launch, note := interpreter, "the interpreter: run this"

	// And no loader for the classic release, which needs none: that
	// interpreter opens the cover itself, before anything else.
	if len(opts.Loading) > 0 && !opts.Classic {
		cover, err = stDegas(opts.Loading)
		if err != nil {
			return nil, fmt.Errorf("the loading screen: %w", err)
		}

		if launch, err = stLoader(cover); err != nil {
			return nil, fmt.Errorf("the loading screen: %w", err)
		}

		note = "run this: it shows the cover and then starts the adventure"
	}

	release := NewRelease(
		File{Name: shortName(opts.Name) + stExecutable, Body: launch, Note: note},
		File{Name: stDatabase, Body: database, Note: "the adventure"},
	)

	if cover != nil {
		release.Add(stInterpreter, "the interpreter, which the loader runs", interpreter)
	}

	font, fontName, err := stFontFile(opts.Charset, companions, opts.Classic)
	if err != nil {
		return nil, err
	}

	release.Add(fontName, stFontNote(fontName), font)

	// The archive of drawings, which a release carries whether it has any or
	// not: an empty one is still a file the interpreter opens before it will
	// start.
	//
	// DAT5 by default, because a release carries ADP and ADP cannot read the
	// other one on an Atari — see stDAT5Archive, which has the measurement. The
	// classic archive goes with the classic interpreter and with nothing else.
	archive, err := stDAT5Archive(opts.Images, opts.Lines, opts.Progress)
	if opts.Classic {
		archive, err = stArchive(opts.Images, opts.Lines, opts.Progress)
	}
	if err != nil {
		return nil, err
	}

	release.Add(stPictures, stArchiveNote(len(opts.Images)), archive)

	// And the cover as a file of its own, which is a second copy of what the
	// loader already carries.
	//
	// It is there for the Atari's own interpreter, which opens a PART1.SCR
	// before anything else — the edition of 1989 carries one of 32066 bytes and
	// that is what it is for. A classic release has no loader and this is the
	// only cover it gets; an ADP one carries it as well, 32 KB nobody opens,
	// so that the two directories hold the same names.
	if cover != nil {
		release.Add(stLoading, "the cover, for the Atari's own interpreter", cover)
	}

	// One file and not several, as on the PC and for the same reason: the block
	// size for this target is the whole 64 KB an XMES offset can name.
	if len(opts.XMessages) > 0 {
		release.Add(stXMessages,
			fmt.Sprintf("%d bytes of text the processes read off disk", len(opts.XMessages)),
			opts.XMessages)
	}

	// What an ST release holds, so that a rebuild clears what it is no longer
	// writing. Both font names are in here and only one is ever written: a
	// source that swapped a proportional font for a charset would otherwise
	// leave the old one behind, and the interpreter tries PART1.FNT first.
	release.Owns(
		"*"+stExecutable, stInterpreter, stDatabase, stFont, stCharset,
		stXMessages, stPictures, stLoading,
	)

	return release, nil
}

// stInterpreterFor picks the player a release is built around.
func stInterpreterFor(opts Options) ([]byte, error) {
	if !opts.Classic {
		_, body, err := runtime.ADP(runtime.ST)

		return body, err
	}

	_, body, err := runtime.Interpreter(runtime.ST, opts.Language)

	return body, err
}

func stArchiveNote(pictures int) string {
	if pictures == 0 {
		return "the illustrations, empty where there are none"
	}

	return fmt.Sprintf("%d illustrations, sixteen colours apiece", pictures)
}

// stFontFile picks the font and the name that decides how it is read.
//
// It is the PC's choice in the other order and with a wrapper, which is why it
// is written out rather than taken from pcFontFile. ADP tries PART1.FNT before
// PART1.CH0, and DAAD READY gives it the proportional PC.FNT whenever that file
// is there — so the built-in default here is the proportional one, and a source
// that declares a character set gets its own, six pixels a glyph, under the
// other name.
//
// The .CH0 goes in wrapped in a +3DOS header because SPECFORM puts one there
// and ADP is therefore written to skip it. The .FNT does not: it is copied
// whole.
func stFontFile(
	charset []byte, companions map[string][]byte, classic bool,
) (body []byte, name string, err error) {
	// The widths and the glyphs, which is the least a SINTAC .FNT can be. Same
	// measurement as the PC's, and the same reason: a 2048-byte charset handed
	// over as a .FNT would be read from the wrong end.
	const sintacTail = 256 + charsetSize

	// The Atari's own interpreter has no .FNT in it at all: it opens a .CH0 and
	// stops without one, so a classic release always carries eight-bit glyphs,
	// its own or the built-in ones.
	if classic && len(charset) == 0 {
		built, carried := companions["AD8x6.CHR"]
		if !carried {
			return nil, "", fmt.Errorf("the built-in character set is missing")
		}

		charset = built
	}

	if !classic && len(charset) == 0 {
		built, carried := companions["PC.FNT"]
		if !carried {
			return nil, "", fmt.Errorf("the built-in PC font is missing")
		}

		return built, stFont, nil
	}

	if !classic && len(charset) >= sintacTail {
		return charset, stFont, nil
	}

	glyphs, err := charsetGlyphs(charset)
	if err != nil {
		return nil, "", fmt.Errorf(
			"an Atari ST font is either SINTAC's, at least %d bytes, or a plain charset: %w",
			sintacTail, err)
	}

	wrapped, err := media.Plus3Charset(stCharsetAt, glyphs)
	if err != nil {
		return nil, "", err
	}

	return wrapped, stCharset, nil
}

func stFontNote(name string) string {
	if name == stCharset {
		return "the character set, every glyph six pixels wide"
	}

	return "the character set, with a width for each glyph"
}
