package pack

import (
	"encoding/base64"
	"strings"
)

// The AppDir a Linux release is, and the two scripts that go beside it.
//
// An AppDir is the staging layout AppImage builds from: a tree that looks like
// a tiny filesystem — usr/bin, usr/share — with an AppRun at the top that is
// what gets executed. appimagetool walks it and squashes it into one
// self-contained file, which is how a Linux game is handed over now that there
// is nowhere agreed to install one.
//
// All of this is DAAD READY's, out of package_linux_appdir.php, down to the
// paths and the wording. Two things are not: the bundle is written straight
// into the output directory rather than into a <NAME>-linux folder inside it,
// because -o already said where it goes; and the tar is qpack's --tar rather
// than something this does on its own.
const (
	appDirRoot = "AppDir"
	// appDirPlayer keeps the name ADP rather than taking the adventure's, which
	// the Windows and macOS releases do. It is what AppRun and the .desktop
	// file name, and both are DAAD READY's.
	appDirPlayer = "usr/bin/ADP"
	// appDirGame is where the adventure goes, and the path is not ours to
	// shorten: AppRun hands it to the player as the folder to change into, and
	// the two have to agree.
	appDirGame = "usr/share/daad-ready/game/"

	linuxRunner  = "RUN_ON_LINUX.sh"
	linuxBuilder = "BUILD_APPIMAGE_ON_LINUX.sh"
	linuxReadme  = "README-LINUX.txt"
)

// appRun is what an AppImage executes, and what makes the bundle work with no
// installer: it finds out where it is and starts the player in the game folder.
//
// ADP takes a path on the command line and changes into it before it looks for
// a database, so the whole of the wiring is that one argument.
func appRun() []byte {
	// The paths are relative to the AppDir, which is where AppRun sits.
	return script(
		`HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"`,
		`GAME_DIR="$HERE/`+strings.TrimSuffix(appDirGame, "/")+`"`,
		`exec "$HERE/`+appDirPlayer+`" "$GAME_DIR" "$@"`,
	)
}

// linuxRun plays the bundle without building anything, which is what somebody
// does first. It puts the executable bits back because an archive does not
// always keep them.
func linuxRun() []byte {
	return script(
		`HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"`,
		`chmod +x "$HERE/AppDir/AppRun" "$HERE/AppDir/usr/bin/ADP" 2>/dev/null || true`,
		`exec "$HERE/AppDir/AppRun" "$@"`,
	)
}

// linuxBuildAppImage turns the AppDir into the single file, when the machine
// has the tool. It looks for appimagetool beside itself first and on the PATH
// after, and says which it wanted when it finds neither: the tool is a 2 MB
// download and not something to bundle.
func linuxBuildAppImage(name string) []byte {
	return script(
		`HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"`,
		`APPDIR="$HERE/AppDir"`,
		`OUTPUT="`+name+`-x86_64.AppImage"`,
		`chmod +x "$APPDIR/AppRun" "$APPDIR/usr/bin/ADP" 2>/dev/null || true`,
		`if [ -x "$HERE/appimagetool-x86_64.AppImage" ]; then`,
		`    APPIMAGETOOL="$HERE/appimagetool-x86_64.AppImage"`,
		`elif command -v appimagetool >/dev/null 2>&1; then`,
		`    APPIMAGETOOL=appimagetool`,
		`else`,
		`    echo "appimagetool was not found. Copy appimagetool-x86_64.AppImage into this folder or install appimagetool on Linux." >&2`,
		`    exit 1`,
		`fi`,
		`ARCH=x86_64 "$APPIMAGETOOL" "$APPDIR" "$OUTPUT"`,
		`echo "Created $OUTPUT"`,
	)
}

// script is a shell script that stops at the first thing that fails.
func script(lines ...string) []byte {
	return []byte("#!/bin/sh\nset -e\n" + strings.Join(lines, "\n") + "\n")
}

// desktopEntry is what a menu reads to show the adventure: its name, what to
// run and which icon to show.
//
// Exec names ADP and not a path, because an AppImage runs it through AppRun and
// the name is all the entry is allowed to be sure of.
func desktopEntry(name string) []byte {
	return []byte(strings.Join([]string{
		"[Desktop Entry]",
		"Type=Application",
		"Name=" + name,
		"Exec=ADP",
		"Icon=" + name,
		"Categories=Game;AdventureGame;",
		"Terminal=false",
		"",
	}, "\n"))
}

// appDirIcon is one transparent pixel, and that is DAAD READY's own: a PNG of
// 68 bytes embedded in its packager.
//
// It is there because appimagetool refuses an AppDir with no icon, not because
// anybody wants to look at it. An adventure with artwork of its own would want
// a real one here, and nothing in this project has one to give.
func appDirIcon() []byte {
	const onePixel = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+kZk8AAAAASUVORK5CYII="

	// Decoded rather than written out as bytes so that the thing in the source
	// is the thing the kit has, and can be compared with it.
	out, err := base64.StdEncoding.DecodeString(onePixel)
	if err != nil {
		// A constant that does not decode is a typo in this file and nothing
		// a build could do about it.
		panic("the built-in AppDir icon is not base64: " + err.Error())
	}

	return out
}

// linuxNotes is the file somebody opens first, and it is the kit's own text.
// CRLF because it is a readme meant to survive being opened on Windows, which
// is where a lot of these get unpacked before they reach Linux.
func linuxNotes(name string) []byte {
	return []byte(strings.Join([]string{
		"Linux package for " + name,
		"",
		"Contents:",
		"- AppDir/: the staged application, with the ADP player and the adventure.",
		"- " + linuxRunner + ": runs the unpacked bundle directly on Linux.",
		"- " + linuxBuilder + ": builds the AppImage when appimagetool is available.",
		"",
		"On Linux:",
		"1. Extract this archive.",
		"2. Open a terminal in the extracted folder.",
		"3. Play it with: sh " + linuxRunner,
		"4. Or make a single file with: sh " + linuxBuilder,
		"",
		"If the second script says appimagetool is missing, copy",
		"appimagetool-x86_64.AppImage into this folder or install appimagetool,",
		"and run it again.",
		"",
	}, "\r\n"))
}
