package pack

// The release of a NEXTDAAD build, which is a directory and not a container.
//
// That is the format and not a fallback. The interpreter opens its database and
// every one of its assets by relative name, so the directory it was started
// from is its asset directory. There is nothing for a tape or a disk image to
// be, and nothing to pack the files into.
//
// What goes in it is the interpreter, named for the adventure, and a DATA
// folder with everything else. That is the kit's own layout since v0.12.0 and
// the reason for it is a card: copy one of these folders to the root and the
// game has its own, with one thing in it to launch and no eighty loose files
// around it.
//
// The interpreter finds DATA by itself and is not told. ddb_load_boot
// (src/main.asm:1793) opens GAME.DDB where it started, and only if that fails
// does it F_CHDIR into DATA and try again — so the chdir sticks and every
// asset after it is read from in there. Which is also why the flat layout the
// kit wrote until v0.12.0 still runs, and why this one needs no flag in the
// database to say which it is.
//
// Which also means nothing is ever left behind. A Spectrum tape runs out of
// memory and a +3 disk runs out of sectors, and both of those make this
// packager choose what to drop and say so; a card has neither limit. The one
// ceiling here is the database's own 64 KiB, and the compiler is what enforces
// that.

import (
	"errors"
	"fmt"

	"github.com/jorgefuertes/QDAAD/internal/runtime"
)

const (
	// nextDAADInterpreterExt is what the interpreter is called on the card,
	// behind the adventure's own name: a player looking at a card sees AO1.NEX
	// and knows what it is, where a folder of NEXTDAAD.NEX files tells them
	// only which interpreter every one of them uses. The kit names it the same
	// way, MYGAME.NEX.
	nextDAADInterpreterExt = ".NEX"
	// nextDAADData is the folder everything but the interpreter goes in. The
	// name is the interpreter's: dataDirName, src/main.asm.
	nextDAADData = "DATA"
	// nextDAADDatabase is the adventure. The interpreter opens exactly this,
	// built into a resident buffer at ddbName, src/errors.asm:99, and a
	// directory without it is error E1 on a magenta bar.
	nextDAADDatabase = "GAME.DDB"
	// nextDAADCharset is the font, 256 glyphs of eight rows. Optional: the
	// interpreter carries its own and falls back to it, which is why a
	// character set of the wrong length is refused here rather than written —
	// written, it would be refused at boot and the game would silently run in
	// the built-in font.
	nextDAADCharset = "FONT.CHR"
	// nextDAADCover is the title screen, which the interpreter puts up at boot
	// over the theme music without a condact asking it to. The extension is
	// the shape, as it is for every other picture here.
	nextDAADCover = "DAAD"
	// nextDAADXMessages is the text the processes read off the card. One file,
	// because a slot here is the whole 64 KiB an XMES offset can name.
	nextDAADXMessages = "0.XMB"
)

// NextDAADRelease gathers a NEXTDAAD build as the files that go on a card.
func NextDAADRelease(database []byte, opts Options) (*Release, error) {
	if len(database) == 0 {
		return nil, errors.New("there is no database to put on a card")
	}

	name, interpreter, err := runtime.Interpreter(runtime.NextDAAD, opts.Language)
	if err != nil {
		return nil, err
	}

	// Everything but the interpreter goes under DATA, which the interpreter
	// walks into by itself when the folder it started in has no database.
	data := func(file string) string { return nextDAADData + "/" + file }

	launch := shortName(opts.Name) + nextDAADInterpreterExt

	release := NewRelease(
		File{
			Name: launch,
			Body: interpreter,
			Note: fmt.Sprintf("the interpreter, which is %s: launch this", name),
		},
		File{Name: data(nextDAADDatabase), Body: database, Note: "the adventure"},
	)

	if len(opts.Charset) > 0 {
		glyphs, err := charsetGlyphs(opts.Charset)
		if err != nil {
			return nil, err
		}

		release.Add(data(nextDAADCharset), "the character set, every glyph eight rows", glyphs)
	}

	// The title screen, if the build has one. It is a picture like any other
	// and goes in whole: there is no text under it yet, so it is the one that
	// may use the full height of its shape.
	if len(opts.Loading) > 0 {
		cover, suffix, _, err := nextDAADPicture(opts.Loading, opts.Compress)
		if err != nil {
			return nil, fmt.Errorf("the title screen: %w", err)
		}

		release.Add(data(nextDAADCover+suffix),
			"shown at boot, before the adventure starts", cover)
	}

	built, names, numbers, err := nextDAADPictures(opts.Images, opts.Compress, opts.Note, opts.Progress)
	if err != nil {
		return nil, err
	}

	for _, number := range numbers {
		release.Add(data(names[number]), fmt.Sprintf("picture %d", number), built[number])
	}

	if len(opts.XMessages) > 0 {
		release.Add(data(nextDAADXMessages),
			fmt.Sprintf("%d bytes of text the processes read off the card", len(opts.XMessages)),
			opts.XMessages)
	}

	// What a NEXTDAAD folder holds, so that a rebuild clears what it is no
	// longer writing. This is the machine that most needs it: one picture has
	// six names here — the two widths, each raw, ZX0 under a double extension,
	// and ZX0 again under an 8.3 synonym — and the interpreter takes the first
	// it finds in that order. So a 001.NX2 left by a build that is gone hides
	// the 001.NXI this one wrote, and the game plays the old drawing.
	//
	// The list is the kit's own, out of the block BUILD.BAT runs over RELEASE\
	// before it writes anything. Audio and video are in it because the
	// interpreter opens those by name too, and a release of ours writing none
	// of them is exactly the case where somebody's stale ones would play.
	// What it does not name is a saved game. Those are "NAME.SAV", from
	// whatever the player typed (sav_fname, src/file.asm:378), and they land in
	// DATA beside the assets — a packager that cleared one would be a packager
	// that deletes somebody's progress. Neither does it name the files the
	// externs write there, GAME.HPR, GAME.HST and TRANS.TXT, nor anything else
	// a person chose to put beside the game.
	//
	// "*.NEX" rather than the one this build writes: the name follows the
	// adventure now, so a folder built once as AO1 and again as AO keeps both
	// interpreters and the player gets a choice of two things to launch.
	release.Owns(
		"*.NX2", "*.NXI", "*.NX3", "*.N2Z", "*.NXZ", "*.N3Z", "*.ZX0",
		"*.AKY", "*.AYS", "*.WAV", "*.VID",
		"GAME.DDB", "GAME?.DDB", "GAME.SFB", "0.XMB",
		"FONT.CHR", "FONT?.CHR", "POINTER.SPR", "POINTER?.SPR",
		"*"+nextDAADInterpreterExt,
	)

	return release, nil
}
