package pack

import (
	"strings"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/jorgefuertes/QDAAD/internal/runtime"
	"github.com/stretchr/testify/require"
)

// The three desktop releases, which are ADP with a PC build around it.
//
// What the archive they carry is held against is script/compare-dmg.sh, which
// builds the same pictures with ADP's own dmg and compares the header, every
// entry of the table and every picture as the reference's own code decodes it.
// What these say is what the release is made of and under which names.

// someOptions is the least a desktop release needs, and the picture in it is
// deliberately tiny.
//
// These tests are about names, folders and permissions, and every one of them
// builds a whole release — which means running the archive's pictures through
// ZX0. A full 320x200 screen is 64000 bytes of eight planes to the coder, and
// at a dozen tests that was a hundred seconds here and past the 300 the test
// runner allows per package on a slower machine. It cost a release build.
//
// Sixteen by eight says everything about a name that a whole screen does.
// What the pictures themselves are held against is desktopimages_test.go and
// script/compare-dmg.sh.
func someOptions(t *testing.T) Options {
	t.Helper()

	return Options{
		Language: language.LanguageSpanish,
		Name:     "AO1",
		Images:   map[int][]byte{3: pcx(t, 16, 8, 1)},
	}
}

func TestTheWindowsReleaseIsThePlayerAndTheFilesItOpens(t *testing.T) {
	release, err := WindowsRelease(someDatabase(), someOptions(t))
	require.NoError(t, err)

	require.Equal(t,
		[]string{"AO1.DAT", "AO1.DDB", "AO1.EXE", "AO1.FNT"},
		release.sortedNames())
}

// Linux is an AppDir, which is the layout an AppImage is built from: a tree
// that looks like a filesystem, with an AppRun at the top that starts the
// player in the game folder.
func TestTheLinuxReleaseIsAnAppDir(t *testing.T) {
	release, err := LinuxRelease(someDatabase(), someOptions(t))
	require.NoError(t, err)

	require.Equal(t, []string{
		"AppDir/.DirIcon",
		"AppDir/AO1.desktop",
		"AppDir/AO1.png",
		"AppDir/AppRun",
		"AppDir/usr/bin/ADP",
		"AppDir/usr/share/daad-ready/game/AO1.DAT",
		"AppDir/usr/share/daad-ready/game/AO1.DDB",
		"AppDir/usr/share/daad-ready/game/AO1.FNT",
		"BUILD_APPIMAGE_ON_LINUX.sh",
		"README-LINUX.txt",
		"RUN_ON_LINUX.sh",
	}, release.sortedNames())
}

// AppRun is the whole of the wiring, and the two paths in it have to agree with
// where the release actually put things: it hands ADP the game folder as the
// path to change into, and ADP looks for a database there.
func TestAppRunStartsThePlayerInTheGameFolder(t *testing.T) {
	run := string(appRun())

	require.Contains(t, run, `GAME_DIR="$HERE/usr/share/daad-ready/game"`)
	require.Contains(t, run, `exec "$HERE/usr/bin/ADP" "$GAME_DIR" "$@"`)

	// And the paths are the ones the files went to, not a second spelling of
	// them: a bundle whose AppRun points somewhere else starts and finds
	// nothing.
	release, err := LinuxRelease(someDatabase(), someOptions(t))
	require.NoError(t, err)

	names := release.sortedNames()
	require.Contains(t, names, "AppDir/usr/bin/ADP")
	require.Contains(t, names, "AppDir/usr/share/daad-ready/game/AO1.DDB")
}

// The scripts and the player are programs; the adventure is data.
func TestOnlyTheLinuxScriptsAndPlayerAreExecutable(t *testing.T) {
	release, err := LinuxRelease(someDatabase(), someOptions(t))
	require.NoError(t, err)

	want := map[string]bool{
		"AppDir/usr/bin/ADP": true, "AppDir/AppRun": true,
		linuxRunner: true, linuxBuilder: true,
	}

	for _, f := range release.Files() {
		require.Equal(t, want[f.Name], f.Exec, "%s", f.Name)
	}
}

// appimagetool refuses an AppDir with no icon, so there is one, and it is the
// single transparent pixel DAAD READY embeds in its own packager.
func TestTheAppDirCarriesAnIcon(t *testing.T) {
	icon := appDirIcon()

	require.Equal(t, []byte{0x89, 'P', 'N', 'G'}, icon[:4])
	require.Len(t, icon, 68)
}

// macOS is a bundle, and the game goes inside it: the player changes into
// SDL_GetBasePath() before it looks for anything, which for a bundle is
// Contents/Resources.
func TestTheMacOSReleaseIsABundleWithTheGameInside(t *testing.T) {
	release, err := MacOSRelease(someDatabase(), someOptions(t))
	require.NoError(t, err)

	require.Equal(t, []string{
		"AO1.app/Contents/Info.plist",
		"AO1.app/Contents/MacOS/ADP",
		"AO1.app/Contents/Resources/ADP.icns",
		"AO1.app/Contents/Resources/AO1.DAT",
		"AO1.app/Contents/Resources/AO1.DDB",
		"AO1.app/Contents/Resources/AO1.FNT",
		"OPEN_ON_MAC.command",
	}, release.sortedNames())
}

// The player and the script are programs and the rest is data. A bundle whose
// binary lost its bit does not open, and the script that would put it back
// cannot be run either.
func TestOnlyThePlayerAndTheOpenerAreExecutable(t *testing.T) {
	release, err := MacOSRelease(someDatabase(), someOptions(t))
	require.NoError(t, err)

	for _, f := range release.Files() {
		want := f.Name == "AO1.app/Contents/MacOS/ADP" || f.Name == macOSHelper
		require.Equal(t, want, f.Exec, "%s", f.Name)
	}
}

// The database and the texts travel under the player's name because that is how
// ADP finds them: it takes the first file that reads as a database and builds
// every other name from it.
func TestTheXMessagesGoUnderTheSameNameAsTheDatabase(t *testing.T) {
	opts := someOptions(t)
	opts.XMessages = []byte("the texts")

	release, err := WindowsRelease(someDatabase(), opts)
	require.NoError(t, err)

	require.Contains(t, release.sortedNames(), "AO1.XMB")
}

// A source that declares nothing gets the built-in proportional font, and one
// that declares a character set gets its own under the other name — which the
// player reads differently, and only at 2176 bytes.
func TestTheFontIsTheProportionalOneUnlessTheSourceSaysOtherwise(t *testing.T) {
	release, err := WindowsRelease(someDatabase(), someOptions(t))
	require.NoError(t, err)

	font := fileOf(t, release, "AO1"+desktopFont)
	require.Greater(t, len(font), 256+charsetSize, "a SINTAC font is widths and glyphs")

	opts := someOptions(t)
	opts.Charset = make([]byte, charsetSize)

	release, err = WindowsRelease(someDatabase(), opts)
	require.NoError(t, err)

	charset := fileOf(t, release, "AO1"+desktopCharset)
	require.Len(t, charset, media.AMSDOSHeaderSize+charsetSize,
		"ADP refuses any other size and skips the first 128")
}

// A charset that already carries a header is not given a second one: two of
// them would be 2304 bytes and refused.
func TestACharsetWithAHeaderIsNotWrappedTwice(t *testing.T) {
	opts := someOptions(t)
	opts.Charset = make([]byte, charsetHeader+charsetSize)

	release, err := WindowsRelease(someDatabase(), opts)
	require.NoError(t, err)

	require.Len(t, fileOf(t, release, "AO1"+desktopCharset),
		media.AMSDOSHeaderSize+charsetSize)
}

// The archive is not optional: the player opens it when a PICTURE asks for one,
// and a file that is not there is not an answer it has.
func TestADesktopReleaseAlwaysCarriesAnArchive(t *testing.T) {
	opts := someOptions(t)
	opts.Images = nil

	release, err := WindowsRelease(someDatabase(), opts)
	require.NoError(t, err)

	require.NotEmpty(t, fileOf(t, release, "AO1"+desktopPictures))
}

// The cover goes in as it came, because a 256-colour PCX is what ADP reads and
// what the PC's trees hold. It is still read on the way through: what a wrong
// one does is nothing at all, and nothing at all is the hardest thing to debug.
func TestTheCoverIsCopiedAndTheWrongOneIsRefused(t *testing.T) {
	cover := pcxFixture(t, 7)

	opts := someOptions(t)
	opts.Loading = cover

	release, err := WindowsRelease(someDatabase(), opts)
	require.NoError(t, err)

	require.Equal(t, cover, fileOf(t, release, "AO1"+desktopLoading))

	opts.Loading = []byte("this is not a picture at all")
	_, err = WindowsRelease(someDatabase(), opts)
	require.ErrorContains(t, err, "the loading screen")

	// Bigger than the screen it is a cover for.
	opts.Loading = pcx(t, pcCanvasWidth, pcCanvasHeight+8, 3)
	_, err = WindowsRelease(someDatabase(), opts)
	require.ErrorContains(t, err, "at most a whole")
}

// The bundle is named after the adventure and so is what macOS shows, and the
// identifier has to differ between two of them or Launch Services treats two
// adventures as one application.
func TestTheBundleCarriesTheAdventuresName(t *testing.T) {
	release, err := MacOSRelease(someDatabase(), someOptions(t))
	require.NoError(t, err)

	plist := string(fileOf(t, release, "AO1"+macOSPlist))

	require.Contains(t, plist, "<key>CFBundleName</key>\n\t\t\t<string>AO1</string>")
	require.Contains(t, plist, "<string>com.qdaad.ao1</string>")
	require.NotContains(t, plist, "com.dummy",
		"the placeholder ADP ships would make every adventure the same application")

	// And the executable is still ADP: the bundle is renamed, the binary inside
	// it is not, because the plist is what names it.
	require.Contains(t, plist, "<key>CFBundleExecutable</key>\n\t\t\t<string>ADP</string>")
}

// A plist that stopped matching is a plist somebody refreshed, and a release
// built from it would go out with the wrong name on it rather than fail.
func TestARefreshedPlistIsNoticed(t *testing.T) {
	_, err := macOSInfoPlist(map[string][]byte{
		"ADP.app/Contents/Info.plist": []byte("<plist><dict></dict></plist>"),
	}, "AO1")
	require.ErrorContains(t, err, "has been refreshed")
}

// The script beside the bundle is what makes a downloaded one startable: the
// quarantine flag is what stops it opening and the bit is what an archive loses.
func TestTheOpenerClearsTheQuarantineAndOpensTheBundle(t *testing.T) {
	opener := string(macOSOpener("AO1"))

	for _, line := range []string{
		"#!/bin/sh",
		`xattr -dr com.apple.quarantine "AO1.app"`,
		`chmod +x "AO1.app/Contents/MacOS/ADP"`,
		`open "AO1.app"`,
	} {
		require.Contains(t, opener, line)
	}

	require.True(t, strings.HasSuffix(opener, "\n"))
}

// The name is the adventure's, through the same eight-character rule the Atari
// and the PC use: these releases sit in the same dist/ beside those and the
// name is what somebody reads to know what to launch.
func TestTheDesktopPlayerIsNamedAfterTheAdventure(t *testing.T) {
	for name, want := range map[string]string{
		"AO1":               "AO1.EXE",
		"La Aventura":       "LAAVENTU.EXE",
		"":                  "GAME.EXE",
		"part-1_of_the_two": "PART1OFT.EXE",
	} {
		opts := someOptions(t)
		opts.Name = name

		release, err := WindowsRelease(someDatabase(), opts)
		require.NoError(t, err)

		require.Contains(t, release.sortedNames(), want, "name: %q", name)
	}
}

// And the player itself is the binary that is built in, not something else of
// the right size.
func TestTheDesktopPlayersAreTheEmbeddedOnes(t *testing.T) {
	for target, release := range map[runtime.Target]func() (*Release, error){
		runtime.Windows: func() (*Release, error) {
			return WindowsRelease(someDatabase(), someOptions(t))
		},
		runtime.Linux: func() (*Release, error) {
			return LinuxRelease(someDatabase(), someOptions(t))
		},
	} {
		_, want, err := runtime.Interpreter(target, language.LanguageSpanish)
		require.NoError(t, err)

		built, err := release()
		require.NoError(t, err)

		require.Equal(t, want, built.Files()[0].Body, "%s", target)
	}
}

func fileOf(t *testing.T, release *Release, name string) []byte {
	t.Helper()

	for _, f := range release.Files() {
		if f.Name == name {
			return f.Body
		}
	}

	require.Failf(t, "missing file", "%s is not in the release: %v",
		name, release.sortedNames())

	return nil
}
