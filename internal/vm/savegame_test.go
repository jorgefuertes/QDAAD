package vm_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// filing is a player with somewhere to put a saved position: a vm.Store.
//
// Named for what it does and not "filing", which is the console that wants
// a position kept as the game goes. Those are two different interfaces and
// one of them is this one.
type filing struct {
	script

	kept  map[string][]byte
	order []string
	fail  error
	full  bool
}

func newFiling(lines ...string) *filing {
	return &filing{script: script{lines: lines}, kept: map[string][]byte{}}
}

func (k *filing) Save(name string, position []byte) error {
	if k.fail != nil {
		return k.fail
	}

	if _, had := k.kept[name]; !had {
		k.order = append([]string{name}, k.order...)
	}

	k.kept[name] = position

	return nil
}

func (k *filing) Load(name string) ([]byte, error) {
	position, there := k.kept[name]
	if !there {
		return nil, errNoPosition
	}

	return position, nil
}

func (k *filing) Full(error) bool        { return k.full }
func (k *filing) Missing(err error) bool { return errors.Is(err, errNoPosition) }

// errNoPosition is a name nothing was ever saved under.
var errNoPosition = errors.New("no such position")

func (k *filing) Saved() []string { return k.order }

// A position saved under a name comes back under it.
//
// What a saved game is in this machine is every flag and where every object
// is: the tables and the texts are in the database and do not change. So this
// moves, saves, moves again and loads, and the flag that says where the player
// is has to be the one that was saved.
func TestAPositionIsKeptAndComesBack(t *testing.T) {
	player := newFiling("sv", "aqui", "s", "ld", "aqui", "fin", "s")

	said := playWith(t, savingSource(t), player)

	require.Contains(t, player.kept, "aqui", "nothing was saved")

	// Every flag, a count, and where each object is. The template has one.
	require.Len(t, player.kept["aqui"], 256+1+1)
	require.NotContains(t, said, "Nombre de fichero no válido")
}

// A name the filesystem would read as a path is refused with the message the
// manual names, and nothing is written.
func TestANameThatIsAPathIsRefused(t *testing.T) {
	for _, name := range []string{"../fuera", "con espacio", "", strings.Repeat("x", 26)} {
		t.Run(name, func(t *testing.T) {
			player := newFiling("sv", name, "fin", "s")

			said := playWith(t, savingSource(t), player)

			require.Empty(t, player.kept, "%q was written", name)
			require.Contains(t, said, "Nombre de fichero no válido", "%q was taken", name)
		})
	}

	// And twenty-five of them is still a name.
	player := newFiling("sv", strings.Repeat("x", 25), "fin", "s")
	playWith(t, savingSource(t), player)
	require.Len(t, player.kept, 1)
}

// A disk with no room says so, and anything else says what went wrong.
//
// The message of 1989 was all a machine could say; the reason under it is for
// a player who can do something about it.
func TestWhatSaveSaysWhenItCannot(t *testing.T) {
	full := newFiling("sv", "lleno", "fin", "s")
	full.fail, full.full = errors.New("no space left on device"), true

	said := playWith(t, savingSource(t), full)
	require.Contains(t, said, "El disco o el directorio puede estar lleno")
	require.NotContains(t, said, "Error de entrada/salida")

	other := newFiling("sv", "roto", "fin", "s")
	other.fail = errors.New("permission denied")

	said = playWith(t, savingSource(t), other)
	require.Contains(t, said, "Error de entrada/salida")
	require.Contains(t, said, "permission denied", "the reason was not printed")
}

// LOAD prints what there is before it asks which, newest first and ten at
// most: a player who has been away does not remember what they called it.
func TestLoadListsWhatThereIs(t *testing.T) {
	player := newFiling("ld", "una", "fin", "s")
	for _, name := range []string{
		"doce", "once", "diez", "nueve", "ocho", "siete",
		"seis", "cinco", "cuatro", "tres", "dos", "una",
	} {
		require.NoError(t, player.Save(name, make([]byte, 257)))
	}

	said := playWith(t, savingSource(t), player)

	// The last one saved comes first, with a blank line on either side of the
	// list and one space between the names, and the first two never appear.
	require.Contains(t, said, "\nuna dos tres")
	require.Contains(t, said, "nueve diez\n\n")
	require.NotContains(t, said, "doce")
	require.NotContains(t, said, "once")
}

// A name that was never saved under is a typing mistake and nothing worse:
// it is said and the game carries on.
//
// The reference has nothing better — a position that is not there comes out
// of do_LOAD as "I/O error" and a restarted game — and losing the game you
// are in because you mistyped a filename is not a thing to be faithful to.
// System message 53 is empty in every edition and in the template, which is
// why it was free to take.
func TestANameThatWasNeverSavedUnder(t *testing.T) {
	player := newFiling("ld", "ninguna", "fin", "s")

	said := playWith(t, savingSource(t), player)

	require.Contains(t, said, "Fichero no encontrado")
	require.NotContains(t, said, "Error de entrada/salida")
}

// A position that is there and will not be read ends the game rather than
// leaving it half restored, which is what the reference does: the message,
// the player at location zero and a restart.
func TestAPositionThatWillNotBeRead(t *testing.T) {
	player := newFiling("ld", "rota", "fin", "s")
	player.kept["rota"] = []byte("esto no es una partida")
	player.order = []string{"rota"}

	said := playWith(t, savingSource(t), player)

	require.Contains(t, said, "Error de entrada/salida")
	require.Contains(t, said, "not a saved position")
}

// A console with nowhere to keep one leaves both condacts doing nothing, and
// says nothing about it: that is what qtest gets, and a walkthrough cannot
// answer a question about a filename.
func TestWithNowhereToSaveNothingIsAsked(t *testing.T) {
	said := transcript(t, savingSource(t), "sv", "fin", "s")

	require.NotContains(t, said, "Nombre del fichero")
	require.NotContains(t, said, "Error de entrada/salida")
}

// savingSource is the template, which already has both: SAVE and LOAD are in
// its vocabulary at 26 and 27 and its response table answers "SV" and "LD"
// with them. Nothing has to be put in to test them.
//
// The one thing put in is system message 21, which the template leaves empty
// and the example trees give to a position that is not there. It is written
// here rather than assumed, so that what this file asserts is a message it can
// point at — and 53, which was the first guess, is left alone: that one is
// LISTAT's "nothing." and printing a filename error there is what it did.
func savingSource(t *testing.T) string {
	t.Helper()

	return sourceWith(t, templateSource(t), `/21 "" ; *Ha resuelto un`,
		`/21 "Fichero no encontrado."`)
}
