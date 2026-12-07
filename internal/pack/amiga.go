package pack

import (
	"fmt"

	"github.com/jorgefuertes/QDAAD/internal/runtime"
)

// An Amiga release, which is the Atari's with three differences and no fourth.
//
// The two machines are the same release in nearly every byte: the same
// big-endian database, the same sixteen colours out of four bitplanes, the same
// DAT5 archive with the same palette and the same ZX0, the same character set
// in a +3DOS header. What differs is the arrangement of the planes — see
// amigaPlanar — and these three names:
//
//	<NAME>              the interpreter, and an Amiga program has no extension
//	PART1.DDB           the database
//	PART1.CHR           the font, where the Atari says .CH0
//	PART1.DAT           the archive of illustrations
//	PART1.XMB           the texts the processes read off disk
//	s/startup-sequence  what AmigaDOS runs when the disk boots
//
// The startup-sequence is the third difference and the one with no counterpart
// at all. A TOS disk is a folder somebody double-clicks in; an AmigaDOS one
// boots and runs a script, so a release that is meant to come up by itself has
// to carry the one line that says what to run. DAAD READY writes exactly that:
// "echo %GAME% > RELEASE\AMIGA\s\startup-sequence".
//
// The interpreter is ADP, for the reason it is on the Atari: it is the newer
// player and the one DAAD READY's experimental target builds. The Amiga's own
// DAAMIGAEI3 is embedded too and has no release here yet.
//
// The cover goes in as PART1.SCR and the interpreter puts it up by itself.
// What differs from the Atari's is inside the file — see amigaCover — and not
// what has to happen around it.
const (
	amigaDatabase  = "PART1.DDB"
	amigaFont      = "PART1.FNT"
	amigaCharset   = "PART1.CHR"
	amigaPictures  = "PART1.DAT"
	amigaXMessages = "PART1.XMB"
	amigaLoading   = "PART1.SCR"
	amigaStartup   = "s/startup-sequence"
)

// AmigaRelease gathers what an Amiga build needs.
func AmigaRelease(database []byte, opts Options) (*Release, error) {
	_, interpreter, err := runtime.ADP(runtime.Amiga)
	if err != nil {
		return nil, err
	}

	companions, err := runtime.Companions(runtime.ST)
	if err != nil {
		return nil, err
	}

	// No extension, because an Amiga program has none: what makes a file a
	// program there is a bit in its header and not its name. Eight characters
	// all the same — AmigaDOS would take thirty, and the startup-sequence has
	// to name this exactly, so one rule for both machines is one thing fewer
	// to get wrong.
	name := shortName(opts.Name)

	release := NewRelease(
		File{Name: name, Body: interpreter, Note: "the interpreter: run this"},
		File{Name: amigaDatabase, Body: database, Note: "the adventure"},
	)

	font, fontName, err := amigaFontFile(opts.Charset, companions)
	if err != nil {
		return nil, err
	}

	release.Add(fontName, amigaFontNote(fontName), font)

	archive, err := amigaDAT5Archive(opts.Images, opts.Sounds, opts.Lines, opts.Progress)
	if err != nil {
		return nil, err
	}

	release.Add(amigaPictures, stArchiveNote(len(opts.Images)), archive)

	// The cover, which the interpreter puts up before anything else: it finds
	// it by counting the .scr files in the directory rather than by building a
	// name from the database's (ddb_play.cpp:2344).
	if len(opts.Loading) > 0 {
		cover, err := amigaCover(opts.Loading)
		if err != nil {
			return nil, fmt.Errorf("the cover: %w", err)
		}

		release.Add(amigaLoading, "shown before the adventure starts", cover)
	}

	if len(opts.XMessages) > 0 {
		release.Add(amigaXMessages,
			fmt.Sprintf("%d bytes of text the processes read off disk", len(opts.XMessages)),
			opts.XMessages)
	}

	// The one line AmigaDOS runs when the disk boots. It ends in a newline
	// because a script whose last line has none is a line AmigaDOS does not
	// run, which is a disk that boots to a prompt and says nothing.
	release.Add(amigaStartup, "what AmigaDOS runs when the disk boots",
		[]byte(name+"\n"))

	release.Owns(
		name, amigaDatabase, amigaFont, amigaCharset, amigaXMessages,
		amigaPictures, amigaLoading, amigaStartup,
	)

	return release, nil
}

// amigaFontFile picks the font and the name that decides how it is read.
//
// It is the Atari's choice with one name changed: ADP tries a SINTAC .FNT
// first on both machines and falls back to a plain charset, and DAAD READY
// writes that charset as PART1.CHR here where it writes PART1.CH0 there. The
// interpreter reads either (src-amiga/video.cpp:1499-1501); what is followed is
// what the kit writes.
func amigaFontFile(
	charset []byte, companions map[string][]byte,
) (body []byte, name string, err error) {
	body, name, err = stFontFile(charset, companions, false)
	if err != nil {
		return nil, "", err
	}

	if name == stCharset {
		name = amigaCharset
	}

	return body, name, nil
}

func amigaFontNote(name string) string {
	if name == amigaCharset {
		return "the character set, every glyph six pixels wide"
	}

	return "the character set, with a width for each glyph"
}
