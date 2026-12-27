package qserver

import (
	"testing"
	"time"

	"github.com/jorgefuertes/QDAAD/internal/screen"
	"github.com/jorgefuertes/QDAAD/internal/vm"
	"github.com/stretchr/testify/require"
)

// position is what vm.position writes, with a flag set so that two of them can
// be told apart: 256 flags, a count, and a location apiece.
func position(where byte) []byte {
	out := make([]byte, 256+1+1)
	out[38] = where // FlagPlayer, which is where the player is
	out[256] = 1

	return out
}

const game = "la-aventura-original/1/zx/plus3/spanish"

// A keeper is a vm.Store and a vm.Keeper, which is what lets vm find all six
// methods on it without knowing a database exists.
func TestAKeeperIsWhatTheMachineAsksFor(t *testing.T) {
	k := newKeeper(screen.New(), newStore(t), "Queru", game)
	defer k.stop()

	require.Implements(t, (*vm.Console)(nil), k, "it has to be a console first")
	require.Implements(t, (*vm.Store)(nil), k)
	require.Implements(t, (*vm.Keeper)(nil), k)

	// And the screen's own methods are still there, promoted: a keeper that
	// stopped being a Display would be an adventure that cannot clear its
	// screen.
	require.Implements(t, (*vm.Display)(nil), k)
	require.Implements(t, (*vm.Impatient)(nil), k)
	require.Implements(t, (*vm.Illustrator)(nil), k)
	require.Implements(t, (*vm.Pauser)(nil), k)
}

// The position kept at the top of a turn is there to be carried on from.
func TestWhatWasKeptIsWhatComesBack(t *testing.T) {
	db := newStore(t)

	k := newKeeper(screen.New(), db, "Queru", game)

	// Nothing kept yet: there is nothing to carry on from, and that is not a
	// failure. It is what a new game looks like.
	_, found := k.Resume()
	require.False(t, found)

	k.Keep(position(7))
	k.stop()

	got, found := k.Resume()
	require.True(t, found)
	require.Equal(t, position(7), got)

	// By the player and the game, so another of either is another position.
	other := newKeeper(screen.New(), db, "Otro", game)
	defer other.stop()

	_, found = other.Resume()
	require.False(t, found, "one player's game came back for another")
}

// What is kept is the newest, which is the whole point of keeping one every
// turn.
//
// The channel between the adventure and the writer is one deep, so a turn that
// arrives while another is being written replaces it rather than queueing: a
// position nobody wrote is worth nothing once there is a newer one.
func TestTheNewestPositionIsTheOneThatIsKept(t *testing.T) {
	k := newKeeper(screen.New(), newStore(t), "Queru", game)

	for where := byte(1); where <= 50; where++ {
		k.Keep(position(where))
	}

	k.stop()

	got, found := k.Resume()
	require.True(t, found)
	require.Equal(t, position(50), got, "the last turn is not the one that was kept")

	// And every turn was counted, however few of them were written.
	require.Equal(t, int64(50), k.turns.Load())
}

// Stopping waits for the last position to be written, which is what makes
// "your game is saved" true when a server is going down.
func TestStoppingWaitsForTheLastPosition(t *testing.T) {
	k := newKeeper(screen.New(), newStore(t), "Queru", game)

	k.Keep(position(9))
	k.stop()

	// No sleeping and no polling: by the time stop returns it is on disk.
	got, found := k.Resume()
	require.True(t, found)
	require.Equal(t, position(9), got)

	// And stopping twice is safe, because a game ending and a server going
	// down can arrive together.
	k.stop()
}

// A position that no longer fits is put aside rather than destroyed.
func TestAStalePositionIsPutAside(t *testing.T) {
	db := newStore(t)

	k := newKeeper(screen.New(), db, "Queru", game)
	k.Keep(position(7))
	k.stop()

	require.NoError(t, k.Forget("rebuilt with 40 objects"))

	_, found := k.Resume()
	require.False(t, found, "it should not be carried on from any more")
}

// The named saves a player makes with SAVE live beside the autosave and cannot
// stand on it.
func TestNamedSavesAndTheAutosaveShareAPlace(t *testing.T) {
	k := newKeeper(screen.New(), newStore(t), "Queru", game)
	defer k.stop()

	k.Keep(position(7))

	require.NoError(t, k.Save("casa", position(3)))
	require.NoError(t, k.Save("bosque", position(4)))

	// The player's own, newest first, and not the server's.
	require.Equal(t, []string{"bosque", "casa"}, k.Saved())

	loaded, err := k.Load("casa")
	require.NoError(t, err)
	require.Equal(t, position(3), loaded)

	// A name nothing was saved under is the one failure that must not cost a
	// player the game they are in, and it says so in the way vm asks.
	_, err = k.Load("nada")
	require.Error(t, err)
	require.True(t, k.Missing(err), "a mistyped name should be survivable")
	require.False(t, k.Full(err))

	// And the autosave is still there under its own name, untouched by any of
	// it.
	k.stop()

	got, found := k.Resume()
	require.True(t, found)
	require.Equal(t, position(7), got)
}

// A database that will not take a position says so once, for the session to
// report, rather than stopping the game.
//
// A player mid-adventure whose server cannot write is better off playing on:
// the turn in front of them still works and the alternative is being thrown
// out of a game that was otherwise fine.
func TestADatabaseThatWillNotWriteIsReportedAndNotFatal(t *testing.T) {
	db := newStore(t)

	k := newKeeper(screen.New(), db, "Queru", game)

	// Closing it underneath is the bluntest way to make every write fail.
	require.NoError(t, db.Close())

	k.Keep(position(7))
	k.stop()

	said, wrong := k.Trouble()
	require.True(t, wrong, "a write that failed should have been noticed")
	require.NotEmpty(t, said)
}

// Keeping does not hold up the turn it was called from.
//
// It runs on the adventure's goroutine, and a turn that waited for a disk is a
// game that pauses where the player can feel it.
func TestKeepingDoesNotHoldUpTheTurn(t *testing.T) {
	k := newKeeper(screen.New(), newStore(t), "Queru", game)
	defer k.stop()

	started := time.Now()

	for where := byte(1); where <= 200; where++ {
		k.Keep(position(where))
	}

	// Two hundred turns' worth of keeping, none of which waited for a write.
	// The number is loose on purpose: what it catches is a Keep that became
	// synchronous, which would be hundreds of milliseconds and not one.
	require.Less(t, time.Since(started), time.Second,
		"keeping a position waited for the database")
}
