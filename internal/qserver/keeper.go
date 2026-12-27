package qserver

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jorgefuertes/QDAAD/internal/qserver/store"
	"github.com/jorgefuertes/QDAAD/internal/screen"
)

// Where a player's saved games go, which on a server is a database and not a
// folder beside a file.
//
// # How little this has to be
//
// A screen with five methods replaced. vm asks its console for a Store by
// type assertion and finds the five on whatever it is given, so embedding a
// *screen.Screen and writing those five over it is the whole of it: the other
// twenty — the printing, the windows, the pictures, the waiting — are the
// screen's own and are promoted untouched. internal/screen does not know this
// exists and nothing in it had to change.

// keeper is a screen whose saved positions live in the database under a
// player's name.
type keeper struct {
	*screen.Screen

	store store.Store
	user  string
	// game is the adventure these positions belong to: the work, the part and
	// the build, as one string. See catalogue.Key.
	game string
	// session is which connection this is, so that two of them on one game can
	// be told apart. See store.Lease.
	session string

	// lost is set when another session has taken this game over, which is what
	// stops this one writing on top of it.
	lost atomic.Bool

	// kept carries the position from the adventure's goroutine to the one that
	// writes it. One deep, because what is wanted is the newest and not all of
	// them.
	kept chan []byte
	// done is closed when the writer should stop.
	done     chan struct{}
	doneOnce sync.Once
	// wrote is closed by the writer when it has finished, so that a caller can
	// wait for the last position to be on disk.
	wrote chan struct{}

	// turns counts the positions kept, which is how far into the game a player
	// is and the one number worth showing them.
	turns atomic.Int64

	// trouble is what the writer could not do, kept so that a session can say
	// it once rather than on every turn.
	trouble atomic.Pointer[string]
}

// newKeeper wraps a screen, takes the game over for this session, and starts
// the goroutine that writes.
func newKeeper(s *screen.Screen, db store.Store, user, game, session string) *keeper {
	k := &keeper{
		Screen: s, store: db, user: user, game: game, session: session,
		kept:  make(chan []byte, 1),
		done:  make(chan struct{}),
		wrote: make(chan struct{}),
	}

	// Claimed now rather than at the first turn, so that a session being
	// displaced finds out before this one has written over anything.
	if err := db.Claim(user, game, session); err != nil {
		said := err.Error()
		k.trouble.Store(&said)
	}

	go k.writing()

	return k
}

// Lost says whether another connection has taken this game over.
//
// Asked by the session, which turns it into a sentence for the player and an
// end to the game — see conn.one. It is the one way a game ends that is
// nobody's mistake.
func (k *keeper) Lost() bool { return k.lost.Load() }

// Keep is vm.Keeper: the position at the top of a turn.
//
// It runs on the adventure's goroutine and must not hold it up, so the bytes
// go into a channel one deep and the turn carries on. Where one is already
// waiting it is thrown away and this one takes its place: what a player wants
// back is where they are now, and a position nobody wrote is replaced by a
// newer one a turn later.
//
// The failure that leaves is worth saying out loud: somebody cut off in the
// same instant as their last turn may come back one turn earlier. That is the
// right side to be wrong on. The other arrangement is a turn that waits for a
// disk, and a player who notices their game pausing has lost more than a turn.
func (k *keeper) Keep(position []byte) {
	k.turns.Add(1)

	// Copied, because vm says the bytes are the machine's own and the writer
	// reads them on another goroutine.
	kept := append([]byte(nil), position...)

	for {
		select {
		case k.kept <- kept:
			return
		default:
		}

		// Full: take out what is waiting and try again. The one taken out is
		// older than this one by a turn.
		select {
		case <-k.kept:
		default:
		}
	}
}

// writing is the goroutine that puts positions in the database.
func (k *keeper) writing() {
	defer close(k.wrote)

	for {
		select {
		case position := <-k.kept:
			k.write(position)

		case <-k.done:
			// Whatever is still waiting goes in before stopping: the last
			// turn a player took is the one they care about.
			select {
			case position := <-k.kept:
				k.write(position)
			default:
			}

			return
		}
	}
}

func (k *keeper) write(position []byte) {
	// Whose game this is, asked before every write.
	//
	// That check is the heartbeat as well as the check, which is why there is
	// no timer anywhere: a session that has been taken over finds out at its
	// next turn, and one that never takes another turn never needed to know.
	if !k.store.Holds(k.user, k.game, k.session) {
		k.lost.Store(true)

		return
	}

	err := k.store.Save(k.user, k.game, store.Autosave, store.Position{
		At:    time.Now().UTC(),
		Turns: int(k.turns.Load()),
		Body:  position,
	})
	if err != nil {
		said := err.Error()
		k.trouble.Store(&said)
	}
}

// stop ends the writer and waits for the last position to be written.
//
// Called when a game ends, however it ends. The wait is short by construction
// — one write of a few hundred bytes — and it is what makes "your game is
// saved" true when a server is going down.
func (k *keeper) stop() {
	k.doneOnce.Do(func() { close(k.done) })

	<-k.wrote
}

// Trouble is what the writer could not do, or nothing.
//
// Said once by the session rather than on every turn: a database that cannot
// be written to will fail every time, and a player does not need to be told
// every turn.
func (k *keeper) Trouble() (string, bool) {
	said := k.trouble.Load()
	if said == nil {
		return "", false
	}

	return *said, true
}

// Resume is the position this player was last at, or nothing.
func (k *keeper) Resume() ([]byte, bool) {
	position, err := k.store.Load(k.user, k.game, store.Autosave)
	if err != nil {
		return nil, false
	}

	return position.Body, len(position.Body) > 0
}

// Forget puts the autosave aside, for a position that no longer fits the
// adventure it belongs to.
func (k *keeper) Forget(why string) error {
	return k.store.Forget(k.user, k.game, store.Autosave, why)
}

// The three waits of a console, written over the screen's own so that a game
// that has been taken over ends instead of carrying on.
//
// "There is nobody to ask" is how vm.Console spells the end of a game and is
// already handled everywhere: the machine sets finished, Run returns, and the
// session is back at its menu with the screen still up. Nothing had to be
// added to vm for this.
//
// What it costs is that the game ends at the next turn rather than at the
// moment it was taken: the player is sitting in Input and finds out when they
// press enter. Waking them sooner would mean reaching into the screen from
// here, and what they would get is the same end a moment earlier.

func (k *keeper) Input() (string, bool) {
	if k.Lost() {
		return "", false
	}

	return k.Screen.Input()
}

func (k *keeper) InputWithin(limit time.Duration) (string, bool, bool) {
	if k.Lost() {
		return "", false, false
	}

	return k.Screen.InputWithin(limit)
}

func (k *keeper) AnyKey() {
	if k.Lost() {
		return
	}

	k.Screen.AnyKey()
}

// The five of vm.Store, written over the screen's own.
//
// Named positions, which are the ones a player makes with SAVE. They live
// beside the autosave and cannot collide with it: vm.saveName is
// ^[A-Za-z0-9_-]{1,25}$ and store.Autosave begins with an @.

func (k *keeper) Save(name string, position []byte) error {
	return k.store.Save(k.user, k.game, name, store.Position{
		At: time.Now().UTC(), Turns: int(k.turns.Load()), Body: position,
	})
}

func (k *keeper) Load(name string) ([]byte, error) {
	position, err := k.store.Load(k.user, k.game, name)
	if err != nil {
		return nil, err
	}

	return position.Body, nil
}

// Full is whether a failure was the disk being out of room, which is the one
// DAAD has a message of its own for.
//
// Always no. bbolt grows a file by mapping more of it and says so in its own
// words, and what a player would be told either way is the reason underneath.
// Saying "the disk is full" about something else would be worse than saying
// nothing.
func (k *keeper) Full(error) bool { return false }

// Missing is whether a failure was there being no such position, which is the
// one a player causes by mistyping and the one that must not cost them the
// game they are in.
func (k *keeper) Missing(err error) bool {
	return errors.Is(err, store.ErrNoSuchPosition)
}

func (k *keeper) Saved() []string {
	saved, err := k.store.Saved(k.user, k.game)
	if err != nil {
		return nil
	}

	return saved
}
