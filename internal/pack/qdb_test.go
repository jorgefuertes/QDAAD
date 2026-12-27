package pack

import (
	"bytes"
	"io"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/stretchr/testify/require"
)

// A .qdb says what it is before anything opens it, the header ends where it
// says it ends, and what is behind that is still an archive.
func TestAQDBSaysWhatItIsAndCarriesTheRelease(t *testing.T) {
	release := NewRelease(File{Name: "AO1.qrun", Body: []byte("database"), Note: "the database"})
	release.Add("003.png", "a drawing", []byte("picture"))

	built := time.Unix(599616000, 0)

	file, err := QDB(release, "AO1", QDBAbout{
		Title: "La Aventura Original", Author: "Andrés Samudio",
		Company: "Aventuras AD", Copyright: "(C) 1989 Aventuras AD, S.L.",
		Part: 1, Compiler: "1.0.18", Built: built,
	})
	require.NoError(t, err)

	// The first line is the magic, and the names are in capitals.
	head, rest, found := strings.Cut(string(file), "\n"+QDBSeparator+"\n")
	require.True(t, found, "nothing ends the header")
	require.True(t, strings.HasPrefix(head, QDBMagic+"\n"))
	require.Contains(t, head, "TITLE: La Aventura Original")
	require.Contains(t, head, "BUILD TIMESTAMP: 599616000")
	require.Contains(t, head, "COMPILER: 1.0.18")

	// And the archive begins on the byte after that line, with no padding in
	// between.
	require.Equal(t, byte(0x1F), rest[0], "a gzip stream does not start there")

	about, files, err := OpenQDB(file)
	require.NoError(t, err)
	require.Equal(t, "La Aventura Original", about.Title)
	require.Equal(t, "Andrés Samudio", about.Author)
	require.Equal(t, 1, about.Part)
	require.Equal(t, built.Unix(), about.Built.Unix())

	require.Equal(t, []byte("database"), files["AO1.qrun"])
	require.Equal(t, []byte("picture"), files["003.png"])
}

// A field the adventure did not say is left out rather than written blank: a
// line reading "AUTHOR:" with nothing after it tells a reader less than no
// line at all.
func TestWhatTheAdventureDidNotSayIsNotWritten(t *testing.T) {
	file, err := QDB(NewRelease(File{Name: "a.qrun", Body: []byte("x")}), "a",
		QDBAbout{Title: "Sólo esto"})
	require.NoError(t, err)

	head, _, _ := strings.Cut(string(file), "\n"+QDBSeparator+"\n")
	require.Contains(t, head, "TITLE: Sólo esto")
	require.NotContains(t, head, "AUTHOR")
	require.NotContains(t, head, "PART")
	require.NotContains(t, head, "BUILD TIMESTAMP")
}

// A title with a colon in it is one field and not two, and one with a newline
// cannot end the header early.
func TestAValueIsOneLineWhateverIsInIt(t *testing.T) {
	file, err := QDB(NewRelease(File{Name: "a.qrun", Body: []byte("x")}), "a",
		QDBAbout{Title: "Parte I: La Búsqueda", Author: "uno\n---\ndos"})
	require.NoError(t, err)

	about, _, err := OpenQDB(file)
	require.NoError(t, err)
	require.Equal(t, "Parte I: La Búsqueda", about.Title)
	require.Equal(t, "uno --- dos", about.Author)
}

// A header as long as anybody cares to write is a header: there is no block to
// overrun any more.
func TestTheHeaderHasNoLength(t *testing.T) {
	title := strings.Repeat("largo ", 400)

	file, err := QDB(NewRelease(File{Name: "a.qrun", Body: []byte("x")}), "a",
		QDBAbout{Title: title})
	require.NoError(t, err)

	about, files, err := OpenQDB(file)
	require.NoError(t, err)
	require.Equal(t, strings.TrimSpace(title), about.Title)
	require.Equal(t, []byte("x"), files["a.qrun"])
}

// The parts of one work are two titles and one work, and each part says how
// many there are: a reader holding both cannot tell they belong together by
// their titles, because they do not share one.
func TestTheHeaderSaysWhichWorkAndWhichPartOfIt(t *testing.T) {
	one := QDBAbout{Work: "la-aventura-original", Title: "La Aventura Original I: La Búsqueda", Part: 1, Parts: 2}
	two := QDBAbout{Work: "la-aventura-original", Title: "La Aventura Original II: El Encuentro", Part: 2, Parts: 2}

	for _, about := range []QDBAbout{one, two} {
		file, err := QDB(NewRelease(File{Name: "a.qrun", Body: []byte("x")}), "a", about)
		require.NoError(t, err)

		head, _, _ := strings.Cut(string(file), "\n"+QDBSeparator+"\n")
		require.Contains(t, head, "WORK: la-aventura-original")
		require.Contains(t, head, "PARTS: 2")

		// And WORK comes in front of the title it is the work of.
		require.Less(t, strings.Index(head, "WORK:"), strings.Index(head, "TITLE:"))

		read, _, err := OpenQDB(file)
		require.NoError(t, err)
		require.Equal(t, about.Work, read.Work)
		require.Equal(t, about.Part, read.Part)
		require.Equal(t, about.Parts, read.Parts)
	}
}

// What a part was built for used to be thrown away here, and two releases that
// differed only by the subtarget looked identical.
func TestTheHeaderSaysWhatItWasBuiltFor(t *testing.T) {
	for _, c := range []struct {
		machine   arch.Machine
		subtarget string
		language  language.Language
		says      string
	}{
		{arch.ZX, "+3", language.LanguageSpanish, "MACHINE: zx"},
		{arch.AMIGA, "", language.LanguageEnglish, "MACHINE: amiga"},
		// The PC is the one that matters: its identifier is 0x00, so it is the
		// zero value of arch.Machine and reads like a header that never said.
		{arch.PC, "vga256", language.LanguageSpanish, "MACHINE: pc"},
	} {
		file, err := QDB(NewRelease(File{Name: "a.qrun", Body: []byte("x")}), "a", QDBAbout{
			Machine: c.machine, HasMachine: true, Subtarget: c.subtarget, Language: c.language,
		})
		require.NoError(t, err)

		head, _, _ := strings.Cut(string(file), "\n"+QDBSeparator+"\n")
		require.Contains(t, head, c.says)

		about, _, err := OpenQDB(file)
		require.NoError(t, err)
		require.True(t, about.HasMachine, "%s said nothing about its machine", c.says)
		require.Equal(t, c.machine, about.Machine)
		require.Equal(t, c.subtarget, about.Subtarget)
		require.Equal(t, c.language, about.Language)
	}
}

// And the other side of that trap: nought is a machine, so "no machine" has to
// be a different answer from "the PC".
func TestAHeaderThatNeverSaidTheMachineIsNotAPCOne(t *testing.T) {
	file, err := QDB(NewRelease(File{Name: "a.qrun", Body: []byte("x")}), "a",
		QDBAbout{Title: "Sin máquina"})
	require.NoError(t, err)

	head, _, _ := strings.Cut(string(file), "\n"+QDBSeparator+"\n")
	require.NotContains(t, head, "MACHINE")

	about, _, err := OpenQDB(file)
	require.NoError(t, err)
	require.False(t, about.HasMachine)

	// The language is the other way round, and deliberately: there are two of
	// them and no third state, so a header always says one and a header that
	// did not reads as Spanish.
	require.Contains(t, head, "LANGUAGE: spanish")
	require.Equal(t, language.LanguageSpanish, about.Language)
}

// A value this version cannot read leaves the field unsaid rather than guessed
// at. An adventure whose header is wrong about one thing is still an adventure.
func TestAMachineTheHeaderDoesNotKnowIsNotAMachine(t *testing.T) {
	file := []byte(QDBMagic + "\nMACHINE: zx128\nLANGUAGE: galés\nTITLE: Algo\n" + QDBSeparator + "\n")

	about := readQDBHead(file[:len(file)-len(QDBSeparator)-2])
	require.Equal(t, "Algo", about.Title)
	require.False(t, about.HasMachine, "zx128 is not a machine we know")
	require.Equal(t, language.LanguageSpanish, about.Language, "galés is not one either")
}

// A file written before any of these fields existed still opens, because a key
// this version has never heard of is skipped and a key that is missing is a
// field nobody said.
func TestAHeaderFromAnOlderToolStillOpens(t *testing.T) {
	release, err := NewRelease(File{Name: "a.qrun", Body: []byte("database")}).AsTarGz("a")
	require.NoError(t, err)

	// The seven keys of the version that wrote it, and one it never had.
	old := QDBMagic + "\n" +
		"BUILD TIMESTAMP: 599616000\n" +
		"COMPILER: 1.0.18\n" +
		"TITLE: La Aventura Original I: La Búsqueda\n" +
		"PART: 1\n" +
		"AUTHOR: Andrés Samudio\n" +
		"SOMETHING WE NEVER WROTE: y algo más\n" +
		QDBSeparator + "\n"

	about, files, err := OpenQDB(append([]byte(old), release...))
	require.NoError(t, err)
	require.Equal(t, "La Aventura Original I: La Búsqueda", about.Title)
	require.Equal(t, 1, about.Part)
	require.Equal(t, []byte("database"), files["a.qrun"])

	// And everything it could not have said is unsaid, not wrong.
	require.Empty(t, about.Work)
	require.Zero(t, about.Parts)
	require.False(t, about.HasMachine)
}

// countingReader is a reader that remembers how much was taken out of it, for
// the test below: the claim is about what is *not* read, and nothing else can
// see that.
type countingReader struct {
	from io.Reader
	read int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.from.Read(p)
	c.read += n

	return n, err
}

// The header is read off the front of the file and the archive behind it is
// left alone, which is what lets a server say what three hundred adventures
// are without reading three hundred megabytes.
func TestAHeaderIsReadWithoutReadingTheFile(t *testing.T) {
	// Incompressible on purpose and seeded so it is the same every run: a
	// database of one repeated word gzips down to under a kilobyte, and a file
	// smaller than the ceiling proves nothing about the ceiling.
	body := make([]byte, 200<<10)

	dice := rand.New(rand.NewPCG(1989, 2026))
	for i := range body {
		body[i] = byte(dice.UintN(256))
	}

	release := NewRelease(File{Name: "a.qrun", Body: body})

	file, err := QDB(release, "a", QDBAbout{
		Title: "La Aventura Original I: La Búsqueda", Work: "la-aventura-original",
		Part: 1, Parts: 2, Machine: arch.ZX, HasMachine: true, Subtarget: "+3",
	})
	require.NoError(t, err)
	require.Greater(t, len(file), QDBHeadMax, "the file has to be bigger than the ceiling to prove anything")

	counting := &countingReader{from: bytes.NewReader(file)}

	about, head, err := ReadQDBHead(counting)
	require.NoError(t, err)
	require.Equal(t, "la-aventura-original", about.Work)
	require.Equal(t, arch.ZX, about.Machine)
	require.Contains(t, head, "SUBTARGET: +3")

	require.LessOrEqual(t, counting.read, QDBHeadMax,
		"%d bytes were read of a %d byte file", counting.read, len(file))

	// And what it says is what OpenQDB says, because they ask the same code
	// where the header ends.
	whole, _, err := OpenQDB(file)
	require.NoError(t, err)
	require.Equal(t, whole, about)
}

// A file that begins like one of these and never ends its header is refused
// for being that, and not mistaken for a file of another kind.
func TestAHeaderThatNeverEndsIsRefused(t *testing.T) {
	runaway := append([]byte(QDBMagic+"\n"),
		bytes.Repeat([]byte("TITLE: y sigue y sigue y sigue y sigue\n"), 4000)...)
	require.Greater(t, len(runaway), QDBHeadMax)

	_, _, err := ReadQDBHead(bytes.NewReader(runaway))
	require.ErrorIs(t, err, ErrHeaderTooLong)
	require.NotErrorIs(t, err, ErrNotQDB, "this is one of ours and something is wrong with it")

	// Whereas a short one that never ends is the ordinary "not one of these".
	_, _, err = ReadQDBHead(strings.NewReader(QDBMagic + "\nTITLE: y nada más\n"))
	require.ErrorIs(t, err, ErrNotQDB)
	require.NotErrorIs(t, err, ErrHeaderTooLong)

	// And something else entirely is refused before anything is parsed.
	_, _, err = ReadQDBHead(strings.NewReader("GIF89a and then some"))
	require.ErrorIs(t, err, ErrNotQDB)
}

// Something that is not one of these says so rather than being half read.
func TestSomethingElseIsNotAQDB(t *testing.T) {
	_, _, err := OpenQDB([]byte("GIF89a and then some"))
	require.ErrorIs(t, err, ErrNotQDB)

	// And one that begins right and never ends its header is not one either.
	_, _, err = OpenQDB([]byte(QDBMagic + "\nTITLE: y nada más\n"))
	require.ErrorIs(t, err, ErrNotQDB)
}
