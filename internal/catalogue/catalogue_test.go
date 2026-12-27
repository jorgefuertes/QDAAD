package catalogue

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/back"
	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/front/legacy"
	"github.com/jorgefuertes/QDAAD/internal/pack"
	"github.com/stretchr/testify/require"
)

// write puts a .qdb in a directory, with whatever its header should say and a
// body that is not a database.
//
// Good enough for everything that only reads the header, which is every test
// below bar the one that needs the archive opened. That one builds a real
// database — see realAdventure.
func write(t *testing.T, dir, name string, about pack.QDBAbout) {
	t.Helper()

	release := pack.NewRelease(pack.File{Name: "a.qrun", Body: []byte("not a database")})

	file, err := pack.QDB(release, "a", about)
	require.NoError(t, err)

	require.NoError(t, os.WriteFile(filepath.Join(dir, name), file, 0o600))
}

// said is a header from a current qpack: everything filled in.
func said(work, title string, part, parts int, m arch.Machine, sub string,
	l language.Language,
) pack.QDBAbout {
	return pack.QDBAbout{
		Work: work, Title: title, Part: part, Parts: parts,
		Machine: m, HasMachine: true, Subtarget: sub, Language: l,
	}
}

// The parts of one work are one work, and the machines it was built for are
// ports of it rather than adventures of their own.
//
// This is the whole job: the files say they are six things and a player should
// be offered one adventure with two parts and three editions.
func TestTheCatalogueGroupsThePartsOfAWorkTogether(t *testing.T) {
	dir := t.TempDir()
	const (
		ao  = "la-aventura-original"
		one = "La Aventura Original I: La Búsqueda"
		two = "La Aventura Original II: El Encuentro"
	)

	write(t, dir, "zx1.qdb", said(ao, one, 1, 2, arch.ZX, "plus3", language.LanguageSpanish))
	write(t, dir, "zx2.qdb", said(ao, two, 2, 2, arch.ZX, "plus3", language.LanguageSpanish))
	write(t, dir, "amiga1.qdb", said(ao, one, 1, 2, arch.AMIGA, "", language.LanguageSpanish))
	write(t, dir, "amiga2.qdb", said(ao, two, 2, 2, arch.AMIGA, "", language.LanguageSpanish))
	write(t, dir, "zx48.qdb", said(ao, one, 1, 2, arch.ZX, "48k", language.LanguageSpanish))

	// Another language is another game, however much of the title it shares.
	write(t, dir, "english.qdb", said(ao, "The Original Adventure", 1, 1,
		arch.ZX, "plus3", language.LanguageEnglish))

	cat, problems, err := Scan(dir, 0)
	require.NoError(t, err)
	require.Empty(t, problems)
	require.Equal(t, 6, cat.Len())

	require.Equal(t,
		[]language.Language{language.LanguageSpanish, language.LanguageEnglish},
		cat.Languages(), "Spanish first, because that is what this is for")

	// One work, titled for its first part: that is the one a player knows the
	// story by, and "El Encuentro" alone names nothing.
	works := cat.Works(language.LanguageSpanish)
	require.Len(t, works, 1)
	require.Equal(t, ao, works[0].Work)
	require.Equal(t, one, works[0].Title)
	require.Equal(t, 2, works[0].Parts)

	// Three editions of it, by name.
	ports := cat.Ports(language.LanguageSpanish, ao)
	require.Equal(t, []Port{
		{Machine: arch.AMIGA},
		{Machine: arch.ZX, Subtarget: "48k"},
		{Machine: arch.ZX, Subtarget: "plus3"},
	}, ports)

	// And the parts of one of them, in order whatever order they were found in.
	parts := cat.Parts(language.LanguageSpanish, ao, Port{Machine: arch.AMIGA})
	require.Len(t, parts, 2)
	require.Equal(t, 1, parts[0].Part)
	require.Equal(t, 2, parts[1].Part)

	// Nothing above was guessed at: every header said.
	for _, e := range cat.All() {
		require.False(t, e.Deduced.Any(), "%s: %+v", e.Path, e.Deduced)
	}
}

// A saved game is found by what it is of, not by which file it came out of: an
// adventure recompiled, renamed or moved is the same adventure.
func TestAGameIsFoundByWhatItIsOfAndNotByItsFile(t *testing.T) {
	dir := t.TempDir()
	const ao = "la-aventura-original"

	write(t, dir, "whatever.qdb", said(ao, "La Aventura Original I: La Búsqueda",
		1, 2, arch.ZX, "plus3", language.LanguageSpanish))

	cat, _, err := Scan(dir, 0)
	require.NoError(t, err)

	key := Key{
		Work: ao, Part: 1, Machine: arch.ZX,
		Subtarget: "plus3", Language: language.LanguageSpanish,
	}

	found, ok := cat.Find(key)
	require.True(t, ok)
	require.Equal(t, filepath.Join(dir, "whatever.qdb"), found.Path)
	require.Equal(t, "la-aventura-original/1/zx/plus3/spanish", key.String())

	// The same work on another machine is another game and is not this one.
	_, ok = cat.Find(Key{
		Work: ao, Part: 1, Machine: arch.AMIGA, Language: language.LanguageSpanish,
	})
	require.False(t, ok)

	// And a build with no subtarget keeps the empty field rather than dropping
	// it, so every key has the same shape.
	require.Equal(t, "la-aventura-original/2/amiga//spanish", Key{
		Work: ao, Part: 2, Machine: arch.AMIGA, Language: language.LanguageSpanish,
	}.String())
}

// A header from before WORK existed gets one off its title, and the guess is
// marked as a guess.
func TestAnAdventureThatNeverSaidItsWorkGetsOneFromItsTitle(t *testing.T) {
	dir := t.TempDir()

	// No work, but the machine is said, so nothing has to be opened.
	write(t, dir, "one.qdb", pack.QDBAbout{
		Title: "La Aventura Original I: La Búsqueda", Part: 1,
		Machine: arch.ZX, HasMachine: true, Subtarget: "plus3",
	})
	write(t, dir, "two.qdb", pack.QDBAbout{
		Title: "La Aventura Original II: El Encuentro", Part: 2,
		Machine: arch.ZX, HasMachine: true, Subtarget: "plus3",
	})

	cat, problems, err := Scan(dir, 0)
	require.NoError(t, err)
	require.Empty(t, problems)

	// Two titles that share nothing after the numeral, filed as one work.
	works := cat.Works(language.LanguageSpanish)
	require.Len(t, works, 1)
	require.Equal(t, "la-aventura-original", works[0].Work)
	require.Equal(t, 2, works[0].Parts, "counted from the parts that are here")

	for _, e := range cat.All() {
		require.True(t, e.Deduced.Work, "%s: the work was guessed and should say so", e.Path)
		require.True(t, e.Deduced.Parts, "%s: the count was guessed too", e.Path)
		require.False(t, e.Deduced.Machine, "%s: the machine was said", e.Path)
	}
}

// What a title turns into, including the cases that are not La Aventura
// Original: the heuristic is the one piece of this that guesses.
func TestWhatAWorkIsCalledWhenNobodySaid(t *testing.T) {
	for _, c := range []struct{ title, want string }{
		{"La Aventura Original I: La Búsqueda", "la-aventura-original"},
		{"La Aventura Original II: El Encuentro", "la-aventura-original"},
		{"La Aventura Original 2: El Encuentro", "la-aventura-original"},
		{"Cozumel", "cozumel"},
		{"Los Pájaros de Bangkok", "los-p-jaros-de-bangkok"},
		{"  Jabato  ", "jabato"},
	} {
		require.Equal(t, c.want, workFromTitle(c.title, "/x/y.qdb"), c.title)
	}

	// With no title at all, the filename, which at least groups a file with
	// its neighbours.
	require.Equal(t, "qrun-play1", workFromTitle("", "/adventures/qrun-play1.qdb"))
}

// A file that is not an adventure is reported rather than passed over.
//
// Passing over would be the easy thing and the wrong one: a directory where
// one file is quietly missing from the menu is a directory nobody can debug.
func TestSomethingThatIsNotAnAdventureIsReportedAndNotSkipped(t *testing.T) {
	dir := t.TempDir()

	write(t, dir, "good.qdb", said("w", "A Work", 1, 1, arch.ZX, "", language.LanguageSpanish))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "bad.qdb"), []byte("GIF89a"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "notours.png"), []byte("\x89PNG"), 0o600))

	cat, problems, err := Scan(dir, 0)
	require.NoError(t, err)

	// The one that claims to be ours and is not.
	require.Len(t, problems, 1)
	require.Contains(t, problems[0].Path, "bad.qdb")
	require.ErrorIs(t, problems[0].Err, pack.ErrNotQDB)

	// The PNG is not reported, because it never said it was an adventure.
	require.Equal(t, 1, cat.Len())
}

// A file too big to read is refused by name rather than being inflated to find
// out what it is.
//
// OpenQDB has no ceiling of its own: it untars into memory, once per player
// who picks the adventure. The limit is where that is stopped.
func TestAFileTooBigToReadIsNotOffered(t *testing.T) {
	dir := t.TempDir()

	write(t, dir, "small.qdb", said("w", "A Work", 1, 1, arch.ZX, "", language.LanguageSpanish))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "huge.qdb"), make([]byte, 4096), 0o600))

	cat, problems, err := Scan(dir, 1024)
	require.NoError(t, err)
	require.Equal(t, 1, cat.Len())
	require.Len(t, problems, 1)
	require.Contains(t, problems[0].Err.Error(), "bigger than")
}

// A directory with nothing in it is a catalogue with nothing in it, and not an
// error: a server told to serve an empty folder should say so itself.
func TestAnEmptyDirectoryIsAnEmptyCatalogue(t *testing.T) {
	cat, problems, err := Scan(t.TempDir(), 0)

	require.NoError(t, err)
	require.Empty(t, problems)
	require.Zero(t, cat.Len())
	require.Empty(t, cat.Languages())
}

// A directory that is not there is an error, which is the one case that does
// stop a scan: it is almost always a typo in the flag.
func TestADirectoryThatIsNotThere(t *testing.T) {
	_, _, err := Scan(filepath.Join(t.TempDir(), "nowhere"), 0)

	require.Error(t, err)
}

// An adventure from before the header said what it was built for is opened and
// asked, because the machine and the language are in byte 1 of the database.
//
// This is the only test here that needs a real database inside the .qdb, so it
// builds one: the source is the smallest one in the checkout and the linker is
// the same one qdaad uses.
func TestAnOldAdventureIsOpenedToFindOutWhatItIsFor(t *testing.T) {
	dir := t.TempDir()

	// A header as a qpack of before these fields wrote it: credits, a part,
	// and nothing about the build.
	old := pack.QDBAbout{
		Title: "La Aventura Original I: La Búsqueda",
		Part:  1,
		// Said in English so that the deduction has something to get wrong:
		// the zero value is Spanish, so a test built in Spanish would pass
		// whether the database was read or not.
		Author: "Andrés Samudio",
	}

	release := realAdventure(t, arch.AMIGA, language.LanguageEnglish)

	file, err := pack.QDB(release, "a", old)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "old.qdb"), file, 0o600))

	cat, problems, report, err := ScanWithReport(dir, 0)
	require.NoError(t, err)
	require.Empty(t, problems)
	require.Equal(t, 1, report.Opened, "the archive should have been opened once")

	require.Equal(t, 1, cat.Len())
	got := cat.All()[0]

	// Both read out of the database, and both marked as having been.
	require.Equal(t, arch.AMIGA, got.Machine)
	require.Equal(t, language.LanguageEnglish, got.Language)
	require.True(t, got.Deduced.Machine)
	require.True(t, got.Deduced.Language)

	// And it is filed under the language it turned out to be in, not under the
	// one the zero value would have made it.
	require.Equal(t, []language.Language{language.LanguageEnglish}, cat.Languages())

	// The subtarget is the one thing no database carries, so it stays empty
	// whatever the build was. Repackaging is the only fix and the report says
	// so.
	require.Empty(t, got.Subtarget)
}

// A file whose header reads and whose archive will not open is reported, not
// offered. A player who picked it would meet the same failure where there is
// nobody to tell.
func TestAnOldAdventureThatWillNotOpenIsReported(t *testing.T) {
	dir := t.TempDir()

	// No machine, so it is opened; and a body that is not a database, so
	// opening it fails.
	write(t, dir, "broken.qdb", pack.QDBAbout{Title: "Algo", Part: 1})

	cat, problems, err := Scan(dir, 0)
	require.NoError(t, err)
	require.Len(t, problems, 1)
	require.Contains(t, problems[0].Path, "broken.qdb")
	require.Zero(t, cat.Len(), "it is not in the menu")
}

// realAdventure builds a release with a database the reader will take, for the
// one test that needs the archive opened rather than the header read.
func realAdventure(t *testing.T, machine arch.Machine, lang language.Language) *pack.Release {
	t.Helper()

	source, err := filepath.Abs("../../script/sources/xmessages.sce")
	require.NoError(t, err)

	opts := legacy.Options{Machine: machine, Language: lang, Version: 3}

	db, _, err := legacy.Compile(source, opts)
	require.NoError(t, err, "the smallest source in the checkout will not compile")

	image, layout, err := back.LinkWithLayout(db, back.Options{
		Machine: opts.Machine, Subtarget: opts.Subtarget,
		Language: opts.Language, Version: opts.Version,
	})
	require.NoError(t, err)

	// The same arguments qpack hands it, so that what is tested is a release
	// the real packager would have written. See cmd/qpack, formatQRun.
	release, err := pack.QRunRelease(image,
		int(machine.BaseAddress(opts.Subtarget)), machine.IsBigEndian(),
		layout, pack.Options{Name: "a", Language: lang})
	require.NoError(t, err)

	return release
}
