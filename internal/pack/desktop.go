package pack

import (
	"fmt"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/jorgefuertes/QDAAD/internal/runtime"
)

// The three releases that run on the machine this is being built on: ADP for
// Windows, macOS and Linux.
//
// ADP is the newer player — one binary for both languages, reading its system
// messages out of the database the way NEXTDAAD does — and on the desktop it is
// the only player there is. These are the same binaries DAAD READY ships, and
// the three releases are what its WINDOWS_EXPERIMENTAL.BAT,
// MACOS_EXPERIMENTAL.BAT and LINUX_EXPERIMENTAL.BAT build.
//
// A desktop build is a PC build. All three of those BATs call DRF and DRB with
// "pc vga256", so the database is the PC's, little-endian and word-aligned, and
// the pictures are the PC's 320x200 screens — see desktopimages.go, which is
// where that art turns into the archive ADP reads.
//
// What makes the packaging easy is that ADP finds everything for itself. It
// enumerates the directory it starts in, takes the first file that reads as a
// database (DetectDDBFiles, ddb_play.cpp:1578), and builds every other name
// from that one: the archive (ddb.cpp:825), the texts (ddb_xmsg.cpp:123), the
// font (src-sdl/video.cpp:2400-2408) and the cover (FindPCXIntroScreen,
// ddb_play.cpp:1306). So there is one name to choose and the rest follow it,
// which is why the kit calls everything after the adventure:
//
//	<NAME>.DDB   the database
//	<NAME>.DAT   the archive of illustrations
//	<NAME>.FNT   the font, when it is a proportional one
//	<NAME>.CHR   the font, when it is a plain charset, in an AMSDOS header
//	<NAME>.PCX   the cover, when there is one: copied, not converted
//	<NAME>.XMB   the texts the processes read off disk
const (
	desktopDatabase  = ".DDB"
	desktopPictures  = ".DAT"
	desktopFont      = ".FNT"
	desktopCharset   = ".CHR"
	desktopLoading   = ".PCX"
	desktopXMessages = ".XMB"
)

// The names of the three players in a release, and where macOS keeps its own.
const (
	desktopWindowsPlayer = ".EXE"
	// macOS does not rename the binary: the bundle is called after the
	// adventure and the executable inside it stays ADP, because that is what
	// the Info.plist names and the plist is what macOS reads.
	macOSBundle    = ".app"
	macOSPlayer    = macOSBundle + "/Contents/MacOS/ADP"
	macOSResources = macOSBundle + "/Contents/Resources/"
	macOSPlist     = macOSBundle + "/Contents/Info.plist"
	macOSIcon      = macOSResources + "ADP.icns"
	macOSHelper    = "OPEN_ON_MAC.command"
)

// WindowsRelease is a directory: the player, named after the adventure, and the
// files beside it.
func WindowsRelease(database []byte, opts Options) (*Release, error) {
	name := shortName(opts.Name)

	player, err := desktopPlayer(runtime.Windows)
	if err != nil {
		return nil, err
	}

	release := NewRelease(File{
		Name: name + desktopWindowsPlayer, Body: player, Exec: true,
		Note: "the player: run this",
	})

	if err := desktopGame(release, "", name, database, opts); err != nil {
		return nil, err
	}

	release.Owns(desktopOwns(name + desktopWindowsPlayer)...)

	return release, nil
}

// LinuxRelease is an AppDir: the layout an AppImage is built from, which is
// how a Linux game is handed over now that there is no one place to install it.
//
// It is DAAD READY's, laid out by package_linux_appdir.php — the player under
// usr/bin, the game under usr/share/daad-ready/game, and at the top an AppRun
// that starts the one with the other. AppRun is what an AppImage executes, and
// what makes the whole thing work without an installer: it works out where it
// is, and hands ADP the game folder as the path to change into.
//
//	AppDir/AppRun                              what an AppImage runs
//	AppDir/<NAME>.desktop                      what a desktop menu reads
//	AppDir/<NAME>.png, AppDir/.DirIcon         the icon, such as it is
//	AppDir/usr/bin/ADP                         the player
//	AppDir/usr/share/daad-ready/game/<NAME>.*  the adventure
//	RUN_ON_LINUX.sh                            plays it unpacked
//	BUILD_APPIMAGE_ON_LINUX.sh                 turns it into one file
//	README-LINUX.txt                           what to do with the above
//
// The two scripts are beside the AppDir rather than inside it, because they are
// about the bundle and not part of it: appimagetool packs what is in AppDir.
func LinuxRelease(database []byte, opts Options) (*Release, error) {
	name := shortName(opts.Name)

	player, err := desktopPlayer(runtime.Linux)
	if err != nil {
		return nil, err
	}

	release := NewRelease(
		File{
			Name: appDirRoot + "/" + appDirPlayer, Body: player, Exec: true,
			Note: "the player, under usr/bin as an AppDir wants it",
		},
		File{
			Name: appDirRoot + "/AppRun", Body: appRun(), Exec: true,
			Note: "what an AppImage runs: it starts the player in the game folder",
		},
		File{
			Name: appDirRoot + "/" + name + ".desktop", Body: desktopEntry(name),
			Note: "what a desktop menu reads",
		},
		File{Name: appDirRoot + "/" + name + ".png", Body: appDirIcon(), Note: "the icon"},
		File{Name: appDirRoot + "/.DirIcon", Body: appDirIcon(), Note: "the icon again, where appimagetool looks"},
		File{
			Name: linuxRunner, Body: linuxRun(), Exec: true,
			Note: "run this to play it without building anything",
		},
		File{
			Name: linuxBuilder, Body: linuxBuildAppImage(name), Exec: true,
			Note: "run this on Linux to get a single-file AppImage",
		},
		File{Name: linuxReadme, Body: linuxNotes(name), Note: "what to do with the two scripts"},
	)

	if err := desktopGame(release, appDirRoot+"/"+appDirGame, name, database, opts); err != nil {
		return nil, err
	}

	release.Owns(desktopOwns(appDirPlayer)...)
	release.Owns("AppRun", "*.desktop", "*.png", ".DirIcon",
		linuxRunner, linuxBuilder, linuxReadme)

	return release, nil
}

// MacOSRelease is an application bundle, which is the one release here that is
// a tree rather than a folder of files.
//
// The game goes inside it, in Contents/Resources, because that is the directory
// the player starts in: on this system and no other it changes into
// SDL_GetBasePath() before it looks for anything (src-sdl/player.cpp, under
// _OSX), and for a bundle that is Resources.
//
// Beside the bundle goes a shell script, which is DAAD READY's own
// (package_macos_app.php:86-98) and is not optional: a bundle that arrives as a
// download carries the quarantine flag, and macOS will not open it until
// somebody clears it.
func MacOSRelease(database []byte, opts Options) (*Release, error) {
	name := shortName(opts.Name)

	player, err := desktopPlayer(runtime.MacOS)
	if err != nil {
		return nil, err
	}

	companions, err := runtime.Companions(runtime.MacOS)
	if err != nil {
		return nil, err
	}

	icon, carried := companions["ADP.app/Contents/Resources/ADP.icns"]
	if !carried {
		return nil, fmt.Errorf("the built-in bundle icon is missing")
	}

	plist, err := macOSInfoPlist(companions, opts.Name)
	if err != nil {
		return nil, err
	}

	release := NewRelease(
		File{
			Name: name + macOSPlayer, Body: player, Exec: true,
			Note: "the player, inside the bundle",
		},
		File{Name: name + macOSPlist, Body: plist, Note: "what macOS reads to open it"},
		File{Name: name + macOSIcon, Body: icon, Note: "the icon"},
		File{
			Name: macOSHelper, Body: macOSOpener(name), Exec: true,
			Note: "run this first: it clears the quarantine flag and opens the bundle",
		},
	)

	if err := desktopGame(release, name+macOSResources, name, database, opts); err != nil {
		return nil, err
	}

	release.Owns(desktopOwns(macOSHelper)...)

	return release, nil
}

// DesktopArchive is the illustrations and samples of a desktop release.
//
// It is exported for one reason: the three desktop releases of a part carry the
// same archive, so a caller writing all three can build it once and hand it
// back through Options.Archive. That is the whole of the optimisation and it is
// worth about two thirds of what a desktop tree costs to build.
//
// Called with an Archive already set, it is what was given — which is what makes
// the sharing work and what makes it a cache rather than a guarantee.
func DesktopArchive(opts Options) ([]byte, error) {
	if len(opts.Archive) > 0 {
		return opts.Archive, nil
	}

	return desktopDAT5Archive(opts.Images, opts.Sounds, opts.Lines, opts.Progress)
}

// desktopPlayer is the binary, whichever of the three it is.
//
// The language is named and does not matter: ADP reads its system messages out
// of the database rather than carrying them, so both entries of the table point
// at the same file. Asking for one of them is still better than a lookup that
// would fail on a build whose language was never set.
func desktopPlayer(target runtime.Target) ([]byte, error) {
	_, body, err := runtime.Interpreter(target, language.LanguageEnglish)

	return body, err
}

// desktopGame adds the files ADP opens, under the folder the system keeps them
// in and the name it derives them from.
func desktopGame(
	release *Release, folder, name string, database []byte, opts Options,
) error {
	release.Add(folder+name+desktopDatabase, "the adventure", database)

	font, suffix, err := desktopFontFile(opts.Charset)
	if err != nil {
		return err
	}

	release.Add(folder+name+suffix, desktopFontNote(suffix), font)

	// A sample recorded at a rate the player does not have goes in at the
	// nearest it does, and nothing resamples the data — so it plays slow or
	// fast, and the release says nothing about it. ADP's own dmg warns about
	// this and so does this.
	if opts.Note != nil {
		for _, n := range sortedKeys(opts.Sounds) {
			if said := dat5ResampledNote(n, opts.Sounds[n]); said != "" {
				opts.Note(NoticeLeftOut, said)
			}
		}
	}

	// The archive, which a release carries whether it has illustrations or not:
	// an empty one is still a file the player opens before it will start.
	archive, err := DesktopArchive(opts)
	if err != nil {
		return err
	}

	release.Add(folder+name+desktopPictures, desktopArchiveNote(len(opts.Images)), archive)

	// The cover, which goes in as it came: a PCX of 256 colours is what ADP
	// reads here, and a PCX of 256 colours is what the PC's trees hold. It is
	// still parsed on the way through, because what a wrong one does is nothing
	// at all — the player looks for the file, fails to make sense of it and
	// starts without it.
	if len(opts.Loading) > 0 {
		if err := desktopCover(opts.Loading); err != nil {
			return fmt.Errorf("the loading screen: %w", err)
		}

		release.Add(folder+name+desktopLoading, "the cover, shown before anything else",
			opts.Loading)
	}

	// One file and not several, as on the PC and for the same reason: the block
	// size for this target is the whole 64 KB an XMES offset can name.
	if len(opts.XMessages) > 0 {
		release.Add(folder+name+desktopXMessages,
			fmt.Sprintf("%d bytes of text the processes read off disk", len(opts.XMessages)),
			opts.XMessages)
	}

	return nil
}

// desktopOwns is what a desktop release holds, so that a rebuild clears what it
// is no longer writing.
//
// By extension rather than by name, which is wider than the other targets' and
// deliberately so: every one of these names is built from the adventure's, so a
// build under a new name would otherwise leave a whole release behind — and ADP
// takes the first database it finds, which could be the old one.
//
// Both font names are in here and only one is ever written: the player tries
// the proportional one first, so a source that swapped a .FNT for a charset
// would go on reading the font it no longer declares.
func desktopOwns(player string) []string {
	return []string{
		player,
		"*" + desktopDatabase, "*" + desktopPictures, "*" + desktopFont,
		"*" + desktopCharset, "*" + desktopLoading, "*" + desktopXMessages,
	}
}

// desktopFontFile picks the font and the name that decides how it is read.
//
// The order is the PC's and so is the choice — the player tries .FNT before
// .CHR, as PCDAAD does — and what differs is the wrapper on the second one. A
// .CHR here is 2176 bytes and not 2048: ADP refuses any other size and skips
// the first 128 (SCR_LoadCharset, vid_font.cpp:18-24), which is a charset with
// an AMSDOS header on it, the way the PCW's release carries one.
func desktopFontFile(charset []byte) (body []byte, suffix string, err error) {
	companions, err := runtime.Companions(runtime.PC)
	if err != nil {
		return nil, "", err
	}

	font, name, err := pcFontFile(charset, companions)
	if err != nil {
		return nil, "", err
	}

	if name == pcFont {
		return font, desktopFont, nil
	}

	// The glyphs on their own first: a .CHR in a tree may already carry a
	// header, and two of them would be 2304 bytes and refused.
	glyphs, err := charsetGlyphs(font)
	if err != nil {
		return nil, "", err
	}

	// The load address the header declares is zero and means nothing, as the
	// PCW's does and for the same reason: nothing here loads a font anywhere,
	// the wrapper is a file format and not an instruction. See pcwCharsetLoad.
	header, err := media.AMSDOSHeader(pcLegacyFont, 0, 0, len(glyphs))
	if err != nil {
		return nil, "", err
	}

	return append(header, glyphs...), desktopCharset, nil
}

func desktopArchiveNote(pictures int) string {
	if pictures == 0 {
		return "the illustrations, empty where there are none"
	}

	// Eight planes rather than a colour count, because the two are not the same
	// thing here: every picture carries a palette of 256 and a drawing of
	// sixteen colours uses sixteen of them.
	return fmt.Sprintf("%d illustrations, eight planes apiece", pictures)
}

func desktopFontNote(suffix string) string {
	if suffix == desktopCharset {
		return "the character set, every glyph six pixels wide"
	}

	return "the character set, with a width for each glyph"
}

// desktopCover checks that the cover is a picture ADP will put up.
//
// The test it has to pass is four bytes of the header — 0x0A, run-length
// encoded, eight bits a pixel and one plane (HasPCXHeader, ddb_play.cpp:1286) —
// which is exactly what media.ReadPCX accepts and nothing else. The size is
// read for the same reason the PC's is: the screen is 320x200 and a bigger
// picture is not a cover for it.
func desktopCover(file []byte) error {
	image, err := media.ReadPCX(file)
	if err != nil {
		return err
	}

	if image.Width > pcCanvasWidth || image.Height > pcCanvasHeight {
		return fmt.Errorf("a cover is at most a whole %dx%d screen and this one is %dx%d",
			pcCanvasWidth, pcCanvasHeight, image.Width, image.Height)
	}

	return nil
}

// macOSInfoPlist is the bundle's own, with the adventure's name written into it.
//
// Two fields are changed and the rest is ADP's. The name is what the Dock and
// the menu bar show, and the identifier has to differ between bundles or macOS
// treats two adventures as one application — ADP's own says com.dummy.ADP.app,
// which is a placeholder and says so.
//
// The anchors are checked rather than assumed. These two bundles are refreshed
// by hand when ADP moves, and a plist that stopped matching would otherwise go
// out with somebody else's name on it.
func macOSInfoPlist(companions map[string][]byte, name string) ([]byte, error) {
	plist, carried := companions["ADP.app/Contents/Info.plist"]
	if !carried {
		return nil, fmt.Errorf("the built-in Info.plist is missing")
	}

	const (
		anchor  = "<key>CFBundleIdentifier</key>"
		dummy   = "<string>com.dummy.ADP.app</string>"
		bundles = "com.qdaad."
	)

	out := string(plist)

	for _, needed := range []string{anchor, dummy} {
		if !strings.Contains(out, needed) {
			return nil, fmt.Errorf(
				"the built-in Info.plist no longer holds %s: it has been refreshed and "+
					"this needs looking at", needed)
		}
	}

	out = strings.Replace(out, dummy,
		"<string>"+bundles+strings.ToLower(name)+"</string>", 1)

	out = strings.Replace(out, anchor,
		"<key>CFBundleName</key>\n\t\t\t<string>"+name+"</string>\n\t\t"+anchor, 1)

	return []byte(out), nil
}

// macOSOpener is the script that makes a downloaded bundle startable.
//
// It is DAAD READY's, line for line, and each line is there for a reason: the
// quarantine flag is what a bundle arrives with and what stops it opening, the
// executable bit is what a zip or a tar does not always keep, and open is how a
// bundle is started rather than a binary inside it.
func macOSOpener(name string) []byte {
	return []byte(strings.Join([]string{
		"#!/bin/sh",
		"set -e",
		`cd "$(dirname "$0")"`,
		`xattr -dr com.apple.quarantine "` + name + macOSBundle + `" 2>/dev/null || true`,
		`chmod +x "` + name + macOSPlayer + `" 2>/dev/null || true`,
		`open "` + name + macOSBundle + `"`,
		"",
	}, "\n"))
}
