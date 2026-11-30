package main

import (
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/build"
	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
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
		{"a disk for a C64", formatDSK, arch.C64, "the Spectrum, the CPC, the PCW, the PC and the Next"},
		{"a tape for a PC", formatTAP, arch.PC, "a TAP is a Spectrum tape"},
		// The Next is the one that would otherwise be pointed at an Amstrad:
		// it is not a Spectrum to this packager, so the TAP branch's advice
		// about --format cdt would be the wrong advice twice over.
		{"a tape for a Next", formatTAP, arch.NEXT, "not a container: --format dir"},
		{"a TZX for a Next", formatTZX, arch.NEXT, "not a container: --format dir"},
		{"a disk for a Next", formatDSK, arch.NEXT, "not a container: --format dir"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := assemble(tc.format, build.Build{Machine: tc.machine}, "AO", 0, 0, 64, nil, false, false)
			require.ErrorContains(t, err, tc.says)
		})
	}
}

// And a format nobody has heard of names the ones there are.
func TestAnUnknownFormatSaysWhatThereIs(t *testing.T) {
	_, err := assemble("floppy", build.Build{Machine: arch.CPC}, "AO", 0, 0, 64, nil, false, false)
	require.ErrorContains(t, err, "is not a format")
}

// --compress belongs to one machine, and asking for it anywhere else is an
// error rather than a shrug: it asks for something visible, so a build that
// ignored it would look like a build where the compression did not work.
func TestCompressIsRefusedForAMachineThatDoesNotReadIt(t *testing.T) {
	for _, machine := range []arch.Machine{arch.PC, arch.ZX, arch.CPC, arch.PCW} {
		_, err := assemble(formatDir, build.Build{Machine: machine}, "AO", 0, 0, 64, nil, false, true)
		require.ErrorContains(t, err, "--compress is the Next's", "%s took it", machine)
	}
}
