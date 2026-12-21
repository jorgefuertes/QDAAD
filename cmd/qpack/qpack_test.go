package main

import (
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/build"
	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/stretchr/testify/require"
)

// A container belongs to a machine, and asking for the wrong one is refused
// with the right one named.
//
// The TAP is why this is here. It used to share a branch with the directory, so
// a CPC build asked for one got the Amstrad's single binary in a file called
// .tap — not a tape, and nothing said so until a 464 was asked to load it.
func TestAContainerIsRefusedForTheWrongMachine(t *testing.T) {
	for _, tc := range []struct {
		name, format string
		machine      arch.Machine
		says         string
	}{
		{"a TAP for a CPC", formatTAP, arch.CPC, "a TAP is a Spectrum tape"},
		{"a TZX for a CPC", formatTZX, arch.CPC, "a TZX is a Spectrum tape"},
		{"a CDT for a Spectrum", formatCDT, arch.ZX, "a CDT is an Amstrad tape"},
		{"a disk for a PC", formatDSK, arch.PC, "a directory of files and not a disk image"},
		// The Commodore is packaged and its floppy has a name of its own, so
		// asking for a .dsk is the Amstrad's habit and gets pointed at the
		// right flag rather than told the machine is not done.
		{"a disk for a C64", formatDSK, arch.C64, "a .d64 and not a .dsk"},
		{"a d64 for a Spectrum", formatD64, arch.ZX, "a .d64 is a Commodore floppy"},
		// The Plus/4 reads a 1541 too and is packaged now, so both of its
		// answers are the Commodore's: a .d64 is written and a .dsk is a
		// misremembered flag rather than a machine that is not done.
		{"a disk for a Plus/4", formatDSK, arch.CP4, "a CP4 floppy is a .d64 and not a .dsk"},
		// The Atari is packaged and its floppy is not written, which is neither
		// of the other two answers: "not packaged" would be wrong about the
		// machine and "not a container" wrong about the format.
		{"a disk for an Atari ST", formatDSK, arch.ST, "a ST floppy is a .ST image"},
		{"a tape for a PC", formatTAP, arch.PC, "a TAP is a Spectrum tape"},
		// The Next is the one that would otherwise be pointed at an Amstrad:
		// it is not a Spectrum to this packager, so the TAP branch's advice
		// about --format cdt would be the wrong advice twice over.
		{"a tape for a Next", formatTAP, arch.NEXT, "not a container: --format dir"},
		{"a TZX for a Next", formatTZX, arch.NEXT, "not a container: --format dir"},
		{"a disk for a Next", formatDSK, arch.NEXT, "not a container: --format dir"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := assemble(
				tc.format,
				build.Build{Machine: tc.machine},
				"AO",
				0,
				64,
				nil,
				false,
				false,
				false,
				nil,
			)
			require.ErrorContains(t, err, tc.says)
		})
	}
}

// The three desktop formats are not a machine and so cannot be refused for
// being the wrong one. What they ask for is the PC, because that is the screen,
// the font and the pictures a desktop release is made of, and the art in a tree
// is made for one machine at a time.
func TestADesktopReleaseWantsAPCBuild(t *testing.T) {
	for _, format := range []string{formatWindows, formatMacOS, formatLinux} {
		for _, machine := range []arch.Machine{arch.ZX, arch.CPC, arch.ST, arch.AMIGA} {
			_, err := assemble(format, build.Build{Machine: machine},
				"AO", 0, 64, nil, false, false, false, nil)
			require.ErrorContains(t, err, "-m pc -s vga256",
				"%s took a %s build", format, machine)
		}

		// And the PC it wants is the vga256 one, which is the only PC DAAD
		// READY builds for any of the three.
		_, err := assemble(format,
			build.Build{Machine: arch.PC, Subtarget: "EGA"},
			"AO", 0, 64, nil, false, false, false, nil)
		require.ErrorContains(t, err, "is the vga256 PC", "%s", format)

		_, err = assemble(format,
			build.Build{Machine: arch.PC, Subtarget: "vga256"},
			"AO", 0, 64, nil, false, false, false, nil)
		require.NoError(t, err, "%s", format)
	}
}

// --format takes a list, which is what lets the three desktop releases share
// the archive they all carry.
func TestTheFormatMayBeAList(t *testing.T) {
	got, err := wanted("win, macos ,linux")
	require.NoError(t, err)
	require.Equal(t, []string{formatWindows, formatMacOS, formatLinux}, got)
	require.Equal(t, 3, desktopCount(got))

	// One is still one.
	got, err = wanted(formatDir)
	require.NoError(t, err)
	require.Equal(t, []string{formatDir}, got)
	require.Zero(t, desktopCount(got))

	// Asking twice is a mistake rather than two identical releases over each
	// other.
	_, err = wanted("win,win")
	require.ErrorContains(t, err, "asked for twice")

	_, err = wanted(" , ")
	require.ErrorContains(t, err, "is empty")
}

// The shared archive goes to the releases it was built for and to no others: a
// tape and an Atari disk carry a different archive entirely.
func TestTheSharedArchiveOnlyGoesToTheDesktopFormats(t *testing.T) {
	archive := []byte("the desktop archive")

	for _, format := range []string{formatWindows, formatMacOS, formatLinux} {
		require.Equal(t, archive, archiveFor(format, archive), "%s", format)
	}

	for _, format := range []string{formatDir, formatTAP, formatDSK, formatST, formatADF} {
		require.Nil(t, archiveFor(format, archive), "%s", format)
	}
}

// And a format nobody has heard of names the ones there are.
func TestAnUnknownFormatSaysWhatThereIs(t *testing.T) {
	_, err := assemble("floppy", build.Build{Machine: arch.CPC}, "AO", 0, 64, nil, false, false, false, nil)
	require.ErrorContains(t, err, "is not a format")
}

// --compress belongs to one machine, and asking for it anywhere else is an
// error rather than a shrug: it asks for something visible, so a build that
// ignored it would look like a build where the compression did not work.
func TestCompressIsRefusedForAMachineThatDoesNotReadIt(t *testing.T) {
	for _, machine := range []arch.Machine{arch.PC, arch.ZX, arch.CPC, arch.PCW, arch.ST} {
		_, err := assemble(formatDir, build.Build{Machine: machine}, "AO", 0, 64, nil, false, true, false, nil)
		require.ErrorContains(t, err, "--compress is the Next's", "%s took it", machine)
	}
}

// And --classic belongs to the Atari ST, which is the one machine here
// with two archive formats to pick between. Asking for it anywhere else is the
// same kind of error and for the same reason: it asks for a different file.
func TestTheClassicIsRefusedForEveryOtherMachine(t *testing.T) {
	for _, machine := range []arch.Machine{arch.PC, arch.ZX, arch.CPC, arch.PCW, arch.NEXT} {
		_, err := assemble(formatDir, build.Build{Machine: machine}, "AO", 0, 64, nil, false, false, true, nil)
		require.ErrorContains(t, err, "--classic is the Atari ST's",
			"%s took it", machine)
	}

	// And the Atari takes it, which gives a different release: its own
	// interpreter, one per language, where ADP is one binary for both.
	_, err := assemble(formatDir,
		build.Build{Machine: arch.ST, Language: language.LanguageSpanish},
		"AO", 0, 64, nil, false, false, true, nil)
	require.NoError(t, err)
}
