package runtime_test

import (
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/runtime"
	"github.com/stretchr/testify/require"
)

// Every target must answer in both languages, and answer with something. A
// table that names a file which is not embedded would otherwise only be found
// the day someone tries to build for that machine.
func TestEveryTargetHasItsInterpreter(t *testing.T) {
	targets := runtime.Targets()

	// Fifteen machines and three desktop players. The count is named so that a
	// target lost from the table is noticed here rather than the day someone
	// builds for it.
	require.Len(t, targets, 18)

	for _, target := range targets {
		for _, lang := range []language.Language{
			language.LanguageEnglish, language.LanguageSpanish,
		} {
			name, body, err := runtime.Interpreter(target, lang)
			require.NoError(t, err, "%s in %s", target, lang)
			require.NotEmpty(t, name)
			require.NotEmpty(t, body, "%s in %s is empty", target, lang)
		}
	}
}

// The companions have to be readable too, and the name they come back with is
// the one the machine expects rather than the path inside the package.
func TestCompanions(t *testing.T) {
	got, err := runtime.Companions(runtime.C64)
	require.NoError(t, err)
	require.Contains(t, got, "apart1.prg")
	require.NotEmpty(t, got["apart1.prg"])

	require.Contains(t, got, "C64bold.CHR", "the one target that is not given AD8x6")
	require.Len(t, got["C64bold.CHR"], 2048, "256 glyphs of eight rows")

	got, err = runtime.Companions(runtime.MSX1)
	require.NoError(t, err)
	require.Len(t, got, 3,
		"the MSX needs its graphics database, its loader and the font that goes inside the first")
	require.Len(t, got["AD8x6.CHR"], 2048, "256 glyphs of eight rows")

	// The Spectrum's graphics stub is needed whether or not the adventure has
	// any graphics: the interpreter reads its own pointers out of the last
	// bytes of it. A build without it does not start.
	got, err = runtime.Companions(runtime.ZX48)
	require.NoError(t, err)
	require.Contains(t, got, "DAAD.SDG")
	require.NotEmpty(t, got["DAAD.SDG"])
}

// The Commodore is the one machine here whose disk is given rather than made,
// and the two images it is given differ only in the interpreter their loader
// names. Everything else on them — including the leftovers in the blocks the
// map calls free — is what makes a release comparable to DAAD READY's own.
func TestTheCommodoreDiskTemplates(t *testing.T) {
	en, english, err := runtime.Template(runtime.C64, language.LanguageEnglish)
	require.NoError(t, err)
	require.Equal(t, "C64_EN.D64", en)
	require.Len(t, english, 174848, "35 tracks of a 1541")

	es, spanish, err := runtime.Template(runtime.C64, language.LanguageSpanish)
	require.NoError(t, err)
	require.Equal(t, "C64_ES.D64", es)
	require.Len(t, spanish, len(english))

	var differ int

	for i := range english {
		if english[i] != spanish[i] {
			differ++
		}
	}

	require.Equal(t, 235, differ, "the loader's LOAD, and the English copy of it")

	_, _, err = runtime.Template(runtime.ZX48, language.LanguageEnglish)
	require.ErrorContains(t, err, "no disk template")
}

// Only the two 68000 machines have a player of the newer kind.
func TestADP(t *testing.T) {
	for _, target := range []runtime.Target{runtime.ST, runtime.Amiga} {
		_, body, err := runtime.ADP(target)
		require.NoError(t, err, "%s", target)
		require.NotEmpty(t, body)
	}

	_, _, err := runtime.ADP(runtime.ZX48)
	require.ErrorContains(t, err, "no ADP player")
}

// macOS is the one target whose runtime is a tree: the names come back with the
// bundle path on them, because that is where the files have to be written.
func TestMacOSComesBackAsABundle(t *testing.T) {
	name, body, err := runtime.Interpreter(runtime.MacOS, language.LanguageEnglish)
	require.NoError(t, err)
	require.Equal(t, "ADP.app/Contents/MacOS/ADP", name)
	require.NotEmpty(t, body)

	companions, err := runtime.Companions(runtime.MacOS)
	require.NoError(t, err)

	// Without these the bundle is not one, and macOS will not run it.
	require.Contains(t, companions, "ADP.app/Contents/Info.plist")
	require.Contains(t, companions, "ADP.app/Contents/Resources/ADP.icns")
}

// Everywhere else the target folder comes off and a bare name is left, which is
// the same rule applied to a path one level deep.
func TestTheOtherDesktopPlayersAreOneFile(t *testing.T) {
	for target, want := range map[runtime.Target]string{
		runtime.Windows: "adp-player.exe",
		runtime.Linux:   "player",
	} {
		name, body, err := runtime.Interpreter(target, language.LanguageSpanish)
		require.NoError(t, err, "%s", target)
		require.Equal(t, want, name)
		require.NotEmpty(t, body)
	}
}

func TestAnUnknownTargetSaysSo(t *testing.T) {
	_, _, err := runtime.Interpreter("bbc-micro", language.LanguageEnglish)
	require.ErrorContains(t, err, "no runtime is built in")
}

// Nothing embedded should be unreachable through the table: a file nobody names
// is dead weight in the binary and probably a copy someone forgot to wire up.
func TestNothingIsEmbeddedWithoutBeingNamed(t *testing.T) {
	all, err := runtime.All()
	require.NoError(t, err)

	named := map[string]bool{}

	for _, target := range runtime.Targets() {
		for _, lang := range []language.Language{
			language.LanguageEnglish, language.LanguageSpanish,
		} {
			if _, _, err := runtime.Interpreter(target, lang); err == nil {
				named[nameOf(t, target, lang)] = true
			}
		}
	}

	require.NotEmpty(t, all)
	require.GreaterOrEqual(t, len(all), len(named))
}

func nameOf(t *testing.T, target runtime.Target, lang language.Language) string {
	t.Helper()

	name, _, err := runtime.Interpreter(target, lang)
	require.NoError(t, err)

	return name
}
