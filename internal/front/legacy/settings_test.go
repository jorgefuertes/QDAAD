package legacy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// What a source says about how to build it.
//
// The font is the case this exists for. La Aventura Original draws the little
// icons beside its objects with glyphs of its own, and built with anybody
// else's they come out as "ßÊì" — an adventure that compiles, boots, plays,
// and is wrong, with nothing said. The font is part of the game rather than an
// opinion about the build, so the source is where it belongs.
func TestASourceSaysWhatToBuildItWith(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "game.sce")

	require.NoError(t, os.WriteFile(source, []byte(`
; -----------------------------------------------
; Decompiled by QUnDAAD from a tape
; qdaad: charset=gfx/chr/udg.chr
; -----------------------------------------------

/CTL
_
; qdaad: charset=no-se-lee-aqui.chr
`), 0o600))

	got, err := readHeaderSettings(source)
	require.NoError(t, err)

	// Resolved against the source and not against whatever directory the
	// compiler happened to be run from, so a decompiled adventure can be moved
	// around whole.
	require.Equal(t, filepath.Join(dir, "gfx/chr/udg.chr"), got.Charset)
}

// Which adventure a source is, and which part of it, said as settings.
//
// Nothing in a database says either, and a reader holding the two parts of La
// Aventura Original cannot tell they belong together: their titles are "La
// Búsqueda" and "El Encuentro" and they share none.
func TestASourceSaysWhichAdventureItIsPartOf(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "game.sce")

	require.NoError(t, os.WriteFile(source, []byte(
		"; qdaad: work=la-aventura-original\n"+
			"; qdaad: part=2\n"+
			"; qdaad: parts=2\n"+
			"; qdaad: title=La Aventura Original II: El Encuentro\n"), 0o600))

	got, err := readHeaderSettings(source)
	require.NoError(t, err)
	require.Equal(t, "la-aventura-original", got.Work)
	require.Equal(t, 2, got.Part)
	require.Equal(t, 2, got.Parts)
}

// Where a source says the same thing twice, the directive wins and the comment
// fills in around it.
//
// Worth its own test because the two ways in arrived at different times and
// the settings that have both are the only ones where the order is a question
// at all. Fixing it the wrong way round is invisible: the build succeeds and
// carries the value nobody looking at the source would expect.
func TestADirectiveWinsOverAHeaderComment(t *testing.T) {
	said := Settings{Work: "obra-por-directiva", Part: 1, Parts: 7}
	said.fillFrom(Settings{
		Work: "la-aventura-original", Part: 2, Parts: 2,
		Charset: "gfx/udg.chr", Title: "La Aventura Original I: La Búsqueda",
	})

	require.Equal(t, "obra-por-directiva", said.Work)
	require.Equal(t, 1, said.Part)
	require.Equal(t, 7, said.Parts)

	// And the comment is still the only place the rest is ever said.
	require.Equal(t, "gfx/udg.chr", said.Charset)
	require.Equal(t, "La Aventura Original I: La Búsqueda", said.Title)

	// Said in only one of the two, the one that said it is what counts.
	quiet := Settings{}
	quiet.fillFrom(Settings{Work: "la-aventura-original", Part: 2, Parts: 2})

	require.Equal(t, "la-aventura-original", quiet.Work)
	require.Equal(t, 2, quiet.Part)
	require.Equal(t, 2, quiet.Parts)

	// And an unsaid comment does not blank a path something else filled in.
	kept := Settings{Charset: "gfx/udg.chr"}
	kept.fillFrom(Settings{})

	require.Equal(t, "gfx/udg.chr", kept.Charset)
}

// Parts count from one. Nought is not the first part, it is nothing said, and
// a source that wrote it meant something else.
func TestAPartNumberCountsFromOne(t *testing.T) {
	dir := t.TempDir()

	for _, bad := range []string{"part=0", "parts=0", "part=-1", "part=dos"} {
		source := filepath.Join(dir, "game.sce")
		require.NoError(t, os.WriteFile(source, []byte("; qdaad: "+bad+"\n"), 0o600))

		_, err := readHeaderSettings(source)
		require.Error(t, err, "%q was accepted", bad)
	}
}

// Only the header is read. A setting a thousand lines into the tables would be
// a setting nobody finds, and looking for one would mean reading the whole
// source twice.
func TestSettingsPastTheHeaderAreNotSettings(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "game.sce")

	require.NoError(t, os.WriteFile(source, []byte(
		"/CTL\n_\n\n; qdaad: charset=tarde.chr\n"), 0o600))

	got, err := readHeaderSettings(source)
	require.NoError(t, err)
	require.Empty(t, got.Charset, "a setting below the header was obeyed")
}

// A source with none of these is every source written before they existed, and
// is not a problem.
func TestASourceWithNoSettingsIsFine(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "game.sce")

	require.NoError(t, os.WriteFile(source, []byte("; una aventura\n\n/CTL\n_\n"), 0o600))

	got, err := readHeaderSettings(source)
	require.NoError(t, err)
	require.Empty(t, got.Charset)
}

// A setting we do not understand is an error rather than something to skip.
//
// Silently ignoring it is the worst of the options: the source says what it
// wants, the build does something else, and the only sign is in the result —
// which is the exact failure this whole mechanism exists to stop happening.
func TestASettingWeDoNotKnowIsRefused(t *testing.T) {
	for _, line := range []string{
		"; qdaad: fuente=udg.chr",
		"; qdaad: charset",
		"; qdaad: charset=",
	} {
		dir := t.TempDir()
		source := filepath.Join(dir, "game.sce")

		require.NoError(t, os.WriteFile(source, []byte(line+"\n/CTL\n_\n"), 0o600))

		_, err := readHeaderSettings(source)
		require.Error(t, err, "line %q was accepted", line)
		require.Contains(t, err.Error(), "game.sce:1", "the error does not say where")
	}
}

// An absolute path is taken as given: somebody who wrote one meant it.
func TestAnAbsolutePathIsLeftAlone(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "game.sce")

	require.NoError(t, os.WriteFile(source,
		[]byte("; qdaad: charset=/opt/fuentes/udg.chr\n/CTL\n_\n"), 0o600))

	got, err := readHeaderSettings(source)
	require.NoError(t, err)
	require.Equal(t, "/opt/fuentes/udg.chr", got.Charset)
}
