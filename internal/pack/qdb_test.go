package pack

import (
	"strings"
	"testing"
	"time"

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

// Something that is not one of these says so rather than being half read.
func TestSomethingElseIsNotAQDB(t *testing.T) {
	_, _, err := OpenQDB([]byte("GIF89a and then some"))
	require.ErrorIs(t, err, ErrNotQDB)

	// And one that begins right and never ends its header is not one either.
	_, _, err = OpenQDB([]byte(QDBMagic + "\nTITLE: y nada más\n"))
	require.ErrorIs(t, err, ErrNotQDB)
}
