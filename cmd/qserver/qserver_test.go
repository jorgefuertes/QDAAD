package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/catalogue"
	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/pack"
	"github.com/stretchr/testify/require"
)

// The command runs the way a person runs it, which is what command() being
// apart from main() is for.
func TestTheCommandReadsADirectoryAndStops(t *testing.T) {
	dir := t.TempDir()
	writeAdventure(t, dir, "one.qdb", pack.QDBAbout{
		Work: "la-aventura-original", Title: "La Aventura Original I: La Búsqueda",
		Part: 1, Parts: 2, Machine: arch.ZX, HasMachine: true, Subtarget: "plus3",
		Language: language.LanguageSpanish,
	})

	err := command().Run(context.Background(),
		[]string{"qserver", "--adventures", dir, "--scan-only"})
	require.NoError(t, err)
}

// A directory that is not there stops it, because it is almost always a
// mistyped flag and a server that started anyway would serve nothing and say
// nothing about why.
func TestADirectoryThatIsNotThereStopsIt(t *testing.T) {
	err := command().Run(context.Background(),
		[]string{"qserver", "--adventures", filepath.Join(t.TempDir(), "nowhere"), "--scan-only"})

	require.Error(t, err)
}

// And the directory is not optional: there is nothing for this to do without
// one.
func TestTheDirectoryIsNotOptional(t *testing.T) {
	err := command().Run(context.Background(), []string{"qserver", "--scan-only"})

	require.ErrorContains(t, err, "adventures")
}

// What the report says, which is the whole output of --scan-only and the only
// thing anybody looks at before starting a server.
func TestTheReportSaysWhatWouldBeServedAndWhatWouldNot(t *testing.T) {
	dir := t.TempDir()

	writeAdventure(t, dir, "zx1.qdb", pack.QDBAbout{
		Work: "la-aventura-original", Title: "La Aventura Original I: La Búsqueda",
		Part: 1, Parts: 2, Machine: arch.ZX, HasMachine: true, Subtarget: "plus3",
	})
	writeAdventure(t, dir, "zx2.qdb", pack.QDBAbout{
		Work: "la-aventura-original", Title: "La Aventura Original II: El Encuentro",
		Part: 2, Parts: 2, Machine: arch.ZX, HasMachine: true, Subtarget: "plus3",
	})

	// One that never said its work, so the report has something to tell the
	// operator to go and fix.
	writeAdventure(t, dir, "guess.qdb", pack.QDBAbout{
		Title: "Cozumel", Part: 1, Machine: arch.PC, HasMachine: true,
	})

	require.NoError(t, os.WriteFile(filepath.Join(dir, "bad.qdb"), []byte("GIF89a"), 0o600))

	cat, problems, report, err := catalogue.ScanWithReport(dir, 0)
	require.NoError(t, err)

	got := describe(cat, problems, report)

	require.Contains(t, got, "3 adventures in 2 works")
	require.Contains(t, got, "SPANISH")
	require.Contains(t, got, "La Aventura Original I: La Búsqueda  [la-aventura-original], 2 parts")
	require.Contains(t, got, "ZX plus3")
	require.Contains(t, got, "part 1, part 2")

	// The guess is named, with what to put in the header.
	require.Contains(t, got, "WORKED OUT, NOT READ (1)")
	require.Contains(t, got, "work=cozumel")

	// And the file that is not an adventure is named too, rather than being
	// missing from the menu with nothing said.
	require.Contains(t, got, "NOT SERVED (1)")
	require.Contains(t, got, "bad.qdb")

	// Nothing says anything was worked out about the two that said everything.
	require.NotContains(t, got, "zx1.qdb")
	require.NotContains(t, got, "zx2.qdb")
}

// Two builds of one part that differ only by a subtarget nobody recorded land
// under the same port, and the report says there are two rather than showing
// one and hiding the other.
func TestTwoBuildsOfOnePartAreBothShown(t *testing.T) {
	dir := t.TempDir()

	for _, name := range []string{"a.qdb", "b.qdb"} {
		writeAdventure(t, dir, name, pack.QDBAbout{
			Work: "w", Title: "A Work", Part: 1, Parts: 1,
			Machine: arch.ZX, HasMachine: true,
		})
	}

	cat, problems, report, err := catalogue.ScanWithReport(dir, 0)
	require.NoError(t, err)

	require.Contains(t, describe(cat, problems, report), "part 1 ×2")
}

func writeAdventure(t *testing.T, dir, name string, about pack.QDBAbout) {
	t.Helper()

	release := pack.NewRelease(pack.File{Name: "a.qrun", Body: []byte("not a database")})

	file, err := pack.QDB(release, "a", about)
	require.NoError(t, err)

	require.NoError(t, os.WriteFile(filepath.Join(dir, name), file, 0o600))
}
