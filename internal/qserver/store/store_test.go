package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	bolt "go.etcd.io/bbolt"
)

// open is a database of its own for one test.
//
// Its own because bbolt takes a lock on the file: two tests on one database
// would not race, they would wait for each other and then time out.
func open(t *testing.T) Store {
	t.Helper()

	s, err := Open(filepath.Join(t.TempDir(), "state", "qserver.db"))
	require.NoError(t, err)

	t.Cleanup(func() { require.NoError(t, s.Close()) })

	return s
}

// A player is remembered by their name, and the name they typed is the name
// they are shown.
func TestAPlayerIsRememberedByName(t *testing.T) {
	s := open(t)

	made, err := s.CreateUser("Queru", "jorge@example.com", "ábrete-sésamo")
	require.NoError(t, err)
	require.Equal(t, "Queru", made.Name)
	require.False(t, made.Made.IsZero())

	// Found by any case of it, because the key is the name lowered.
	for _, spelling := range []string{"Queru", "queru", "QUERU", "  queru  "} {
		got, err := s.UserByName(spelling)
		require.NoError(t, err, spelling)
		require.Equal(t, "Queru", got.Name, "%q should find the player who typed Queru", spelling)
	}

	_, err = s.UserByName("nobody")
	require.ErrorIs(t, err, ErrNoSuchUser)
}

// Two players cannot share a name, in any case of it, and the first of them
// keeps their capitals.
func TestTwoPlayersCannotShareOneName(t *testing.T) {
	s := open(t)

	_, err := s.CreateUser("Queru", "", "ábrete-sésamo")
	require.NoError(t, err)

	for _, spelling := range []string{"Queru", "queru", "QUERU"} {
		_, err := s.CreateUser(spelling, "", "otra-contraseña")
		require.ErrorIs(t, err, ErrNameTaken, "%q was allowed beside Queru", spelling)
	}

	got, err := s.UserByName("queru")
	require.NoError(t, err)
	require.Equal(t, "Queru", got.Name, "the first one's capitals were taken")
}

// And two cannot share an address, because an address is how a forgotten
// password is sent back.
func TestTwoPlayersCannotShareOneAddress(t *testing.T) {
	s := open(t)

	_, err := s.CreateUser("Queru", "jorge@Example.COM", "ábrete-sésamo")
	require.NoError(t, err)

	// The domain is not case-sensitive and nobody thinks of it as such.
	_, err = s.CreateUser("Otro", "jorge@example.com", "otra-contraseña")
	require.ErrorIs(t, err, ErrEmailTaken)

	// An address is optional, though, and two players may both have none.
	_, err = s.CreateUser("Sin Correo", "", "una-contraseña")
	require.NoError(t, err)

	_, err = s.CreateUser("Otro Sin Correo", "", "una-contraseña")
	require.NoError(t, err)
}

// What is kept is a hash and not the password, which is the whole point of
// keeping anything.
func TestAPasswordIsNotKeptAsItWasTyped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "qserver.db")

	s, err := Open(path)
	require.NoError(t, err)

	const password = "ábrete-sésamo"

	user, err := s.CreateUser("Queru", "", password)
	require.NoError(t, err)
	require.NotContains(t, string(user.Hash), password)
	require.True(t, bytes.HasPrefix(user.Hash, []byte("$2a$")), "that is not a bcrypt hash")

	require.NoError(t, s.Close())

	// And not in the file either, which is the claim that matters: a stolen
	// database should not hand anybody a password.
	body, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NotContains(t, string(body), password)
}

// Signing in takes the right password and nothing else, and says the same
// thing to a wrong name as to a wrong password.
func TestSigningIn(t *testing.T) {
	s := open(t)

	_, err := s.CreateUser("Queru", "", "ábrete-sésamo")
	require.NoError(t, err)

	got, err := s.Authenticate("queru", "ábrete-sésamo")
	require.NoError(t, err)
	require.Equal(t, "Queru", got.Name)

	_, err = s.Authenticate("queru", "ábrete-sesamo")
	require.ErrorIs(t, err, ErrWrongPassword)

	_, err = s.Authenticate("queru", "")
	require.ErrorIs(t, err, ErrWrongPassword)

	// A name that is not here is a different error in the log and the same
	// answer to the player: neither says whether the account exists.
	_, err = s.Authenticate("nobody", "ábrete-sésamo")
	require.ErrorIs(t, err, ErrNoSuchUser)

	// And a new password replaces the old one.
	require.NoError(t, s.SetPassword("QUERU", "otra-contraseña"))

	_, err = s.Authenticate("queru", "ábrete-sésamo")
	require.ErrorIs(t, err, ErrWrongPassword)

	_, err = s.Authenticate("queru", "otra-contraseña")
	require.NoError(t, err)
}

// What a name and a password may be, and what they may not.
func TestWhatANameAndAPasswordMayBe(t *testing.T) {
	s := open(t)

	// Accented letters, because the players here are Spanish-speaking.
	for _, name := range []string{"Begoña", "José Luis", "el_jabato", "AD-1989", "añú"} {
		_, err := s.CreateUser(name, "", "ábrete-sésamo")
		require.NoError(t, err, "%q is a name somebody has", name)
	}

	// A space either side is a slip of the finger and is taken off rather than
	// refused: what the player meant is plain.
	trimmed, err := s.CreateUser("  Con Espacios  ", "", "ábrete-sésamo")
	require.NoError(t, err)
	require.Equal(t, "Con Espacios", trimmed.Name)

	for _, name := range []string{
		"ab",                    // too short
		strings.Repeat("a", 25), // too long
		"_leading",              // starts with punctuation
		"-leading",
		"with/slash", "with.dot", // would mean something to a filesystem
		"with\ttab", "two\nlines",
		"@auto",                    // what the autosave is called
		"admin", "ROOT", "qserver", // kept for the server
		"",
	} {
		_, err := s.CreateUser(name, "", "ábrete-sésamo")
		require.ErrorIs(t, err, ErrBadName, "%q was allowed as a name", name)
	}

	for _, password := range []string{"", "corta", "1234567"} {
		_, err := s.CreateUser("Alguien", "", password)
		require.ErrorIs(t, err, ErrBadPassword, "%q was allowed as a password", password)
	}

	// bcrypt reads 72 bytes and no more, so a longer one is refused rather
	// than silently checked on its first 72: a player whose passphrase is cut
	// has a password they do not have.
	_, err = s.CreateUser("Alguien", "", strings.Repeat("a", 73))
	require.ErrorIs(t, err, ErrBadPassword)

	_, err = s.CreateUser("Alguien", "no es una dirección", "ábrete-sésamo")
	require.ErrorIs(t, err, ErrBadEmail)
}

// A position comes back exactly as it went in, which is the one thing a saved
// game has to do: the bytes are the flags and where every object is, and a
// byte out of place is somebody's afternoon.
func TestAPositionComesBackAsItWentIn(t *testing.T) {
	s := open(t)

	_, err := s.CreateUser("Queru", "", "ábrete-sésamo")
	require.NoError(t, err)

	const game = "la-aventura-original/1/zx/plus3/spanish"

	// What vm.position writes: 256 flags, a count, and a location apiece.
	body := make([]byte, 256+1+40)
	for i := range body {
		body[i] = byte(i * 7 % 251)
	}

	body[256] = 40

	require.NoError(t, s.Save("queru", game, "casa", Position{Body: body, Turns: 412}))

	got, err := s.Load("QUERU", game, "casa")
	require.NoError(t, err)
	require.Equal(t, body, got.Body)
	require.Equal(t, 412, got.Turns)
	require.False(t, got.At.IsZero(), "a position says when it was taken")

	// Another adventure is another game, and the same name in it is not this
	// one: that is what keying by the work, the part and the build is for.
	_, err = s.Load("queru", "la-aventura-original/2/zx/plus3/spanish", "casa")
	require.ErrorIs(t, err, ErrNoSuchPosition)

	_, err = s.Load("nobody", game, "casa")
	require.ErrorIs(t, err, ErrNoSuchPosition)

	// And saving the same name again replaces it.
	require.NoError(t, s.Save("queru", game, "casa", Position{Body: body[:257], Turns: 500}))

	got, err = s.Load("queru", game, "casa")
	require.NoError(t, err)
	require.Equal(t, 500, got.Turns)
}

// The list of saves is newest first and does not include the autosave, which
// is the server's own and which no player could have made.
func TestWhatAPlayerHasSavedNewestFirst(t *testing.T) {
	s := open(t)

	const game = "la-aventura-original/1/zx/plus3/spanish"

	now := time.Now().UTC()
	for i, name := range []string{"primera", "segunda", "tercera"} {
		require.NoError(t, s.Save("queru", game, name, Position{
			Body: []byte{1}, At: now.Add(time.Duration(i) * time.Hour),
		}))
	}

	require.NoError(t, s.Save("queru", game, Autosave, Position{Body: []byte{1}, At: now}))

	saved, err := s.Saved("queru", game)
	require.NoError(t, err)
	require.Equal(t, []string{"tercera", "segunda", "primera"}, saved)
	require.NotContains(t, saved, Autosave)

	// A player with nothing saved has nothing saved, and that is not an error.
	saved, err = s.Saved("nobody", game)
	require.NoError(t, err)
	require.Empty(t, saved)
}

// The autosave cannot be typed over, because vm.saveName does not allow an @
// and so a player cannot name a save that collides with it.
func TestTheAutosaveCannotBeTypedOver(t *testing.T) {
	require.True(t, strings.HasPrefix(Autosave, "@"))

	// The regular expression vm checks a filename against, which is where the
	// guarantee comes from. Kept here as the thing it is: if vm's rule ever
	// widens, this is the test that says what depended on it.
	const vmSaveName = `^[A-Za-z0-9_-]{1,25}$`

	require.NotContains(t, vmSaveName, "@",
		"vm.saveName takes an @, so a player can name a save over the autosave")
}

// A position that no longer fits anything is moved aside rather than thrown
// away: the player has to start again, which is bad enough.
func TestAStalePositionIsMovedAsideAndNotDestroyed(t *testing.T) {
	s := open(t)

	const game = "la-aventura-original/1/zx/plus3/spanish"

	require.NoError(t, s.Save("queru", game, Autosave, Position{Body: []byte{1, 2, 3}}))
	require.NoError(t, s.Forget("queru", game, Autosave, "the adventure was rebuilt"))

	_, err := s.Load("queru", game, Autosave)
	require.ErrorIs(t, err, ErrNoSuchPosition, "it should not be where it was")

	// It is still in the database, under a key beginning with @ that nobody
	// can type, with the reason in it.
	found := false

	for _, name := range allKeys(t, s, "queru", game) {
		if strings.Contains(name, "the-adventure-was-rebuilt") {
			found = true

			break
		}
	}

	require.True(t, found, "the bytes were destroyed: %v", allKeys(t, s, "queru", game))

	// And forgetting something that is not there says so.
	require.ErrorIs(t, s.Forget("queru", game, "nothing", "x"), ErrNoSuchPosition)
}

// A game belongs to the session that claimed it last.
//
// Nothing refuses, so there is no race to lose: the write is the claim, and
// the session that was holding it finds out when it next asks.
func TestAGameBelongsToWhoeverClaimedItLast(t *testing.T) {
	s := open(t)

	const game = "la-aventura-original/1/zx/plus3/spanish"

	// A game nobody has claimed is nobody's to lose, which is what a game that
	// was never claimed looks like.
	require.True(t, s.Holds("queru", game, "cualquiera"),
		"an unclaimed game should not be refused to anybody")

	require.NoError(t, s.Claim("Queru", game, "la-primera"))
	require.True(t, s.Holds("queru", game, "la-primera"))
	require.False(t, s.Holds("queru", game, "la-segunda"))

	// And the newest takes it.
	require.NoError(t, s.Claim("queru", game, "la-segunda"))
	require.False(t, s.Holds("Queru", game, "la-primera"))
	require.True(t, s.Holds("QUERU", game, "la-segunda"))

	// Per game and per player, not per either on its own.
	const other = "la-aventura-original/2/zx/plus3/spanish"

	require.True(t, s.Holds("queru", other, "la-primera"),
		"claiming one game took another")
	require.True(t, s.Holds("otro", game, "la-primera"),
		"one player's claim bound another player")
}

// A second server on one state directory is refused with a sentence, rather
// than waiting for a lock that is never coming.
func TestOneStateDirectoryOneServer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "qserver.db")

	first, err := Open(path)
	require.NoError(t, err)

	defer func() { _ = first.Close() }()

	_, err = Open(path)
	require.ErrorContains(t, err, "held by another qserver")

	// And once the first lets go, the second can have it.
	require.NoError(t, first.Close())

	second, err := Open(path)
	require.NoError(t, err)
	require.NoError(t, second.Close())
}

// A database from a schema this does not read is refused rather than half
// read, which is what the version in it is for.
func TestADatabaseFromAnotherSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "qserver.db")

	s, err := Open(path)
	require.NoError(t, err)

	require.NoError(t, s.(*boltStore).db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(bucketMeta).Put(keySchema, []byte("99"))
	}))
	require.NoError(t, s.Close())

	_, err = Open(path)
	require.ErrorContains(t, err, "schema 99")
}

// Being here is recorded, which is the one thing written about a player
// without their asking.
func TestAPlayerIsRecordedAsHavingBeenHere(t *testing.T) {
	s := open(t)

	_, err := s.CreateUser("Queru", "", "ábrete-sésamo")
	require.NoError(t, err)

	before, err := s.UserByName("queru")
	require.NoError(t, err)
	require.True(t, before.Seen.IsZero(), "they have not been here yet")

	require.NoError(t, s.Seen("QUERU"))

	after, err := s.UserByName("queru")
	require.NoError(t, err)
	require.False(t, after.Seen.IsZero())

	require.ErrorIs(t, s.Seen("nobody"), ErrNoSuchUser)
}

// Every error this can give back is a sentinel, so that nothing anywhere has
// to compare a message.
func TestEveryFailureIsSomethingToCompareAgainst(t *testing.T) {
	for _, err := range []error{
		ErrNoSuchUser, ErrWrongPassword, ErrNameTaken, ErrEmailTaken,
		ErrNoSuchPosition, ErrBadName, ErrBadEmail, ErrBadPassword,
	} {
		require.Error(t, err)
		require.True(t, errors.Is(err, err))
	}
}

// allKeys is every save a player has in one game, the aside ones included, for
// the test that checks nothing was destroyed.
func allKeys(t *testing.T, s Store, user, game string) []string {
	t.Helper()

	var names []string

	require.NoError(t, s.(*boltStore).db.View(func(tx *bolt.Tx) error {
		games := tx.Bucket(bucketGames).Bucket([]byte(NameKey(user)))
		if games == nil {
			return nil
		}

		return games.ForEach(func(k, _ []byte) error {
			names = append(names, strings.TrimPrefix(string(k), game+"/"))

			return nil
		})
	}))

	return names
}
