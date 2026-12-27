// Package store is who plays here and where they had got to.
//
// Two kinds of thing, and they are kept together because they are keyed
// together: a player, and the positions that player has in each adventure. A
// position is the 257-odd bytes vm.position writes — every flag and where
// every object is — and nothing in here knows what is in them.
//
// # Why bbolt
//
// Because it is pure Go and the release cross-compiles to six platforms: a
// store that needed CGo would end the "download one file and run it" that the
// rest of this project is. SQLite in C is the obvious answer and that is why
// it is not the answer here.
//
// What is lost by not having SQL is reporting, and the trade is deliberate:
// everything this asks of a database is a lookup by a key it already knows.
// What a player is called, what their password hash is, what position they
// have in one adventure. There is no query in that.
//
// # What is never in here
//
// A password, in any form a password could be read back from. What is kept is
// a bcrypt hash, which is a thing to check an attempt against and not a thing
// to recover. The same goes for a reset code: the hash of one is kept, so that
// a stolen database does not hand anybody a live way in.
package store

import (
	"errors"
	"fmt"
	"time"
)

// Store is where players and their games are kept.
//
// An interface so that the rest of the server does not know it is bbolt, and
// so that what it promises can be read in one place: every method here is a
// sentence about what a player can do.
type Store interface {
	// CreateUser signs somebody up. The email may be empty, which costs them
	// the only way of getting a forgotten password back.
	CreateUser(name, email, password string) (*User, error)
	// Authenticate checks a name and a password, and says nothing about which
	// of the two was wrong.
	Authenticate(name, password string) (*User, error)
	// UserByName is a player by the name they signed up with, in any case.
	UserByName(name string) (*User, error)
	// SetPassword replaces one, for a player who knows the old one or who
	// redeemed a reset.
	SetPassword(name, password string) error
	// Seen records that a player was here, which is the one thing a server
	// writes about somebody without being asked.
	Seen(name string) error

	// Save keeps a position under a name, overwriting one of the same name.
	// The game is a catalogue.Key as a string: see Key.String.
	Save(user, game, name string, p Position) error
	// Load brings one back.
	Load(user, game, name string) (Position, error)
	// Saved is the positions a player has in one adventure, newest first.
	Saved(user, game string) ([]string, error)
	// Forget moves a position aside rather than destroying it, for the one
	// case that needs it: an adventure rebuilt with a different number of
	// objects, whose old position no longer fits anything.
	Forget(user, game, name, why string) error

	// Claim takes a game over for one session, and Holds says whether it is
	// still that session's. See Lease.
	Claim(user, game, session string) error
	Holds(user, game, session string) bool

	Close() error
}

// Lease is which session a game belongs to.
//
// # The case this exists for
//
// One player, two connections, one game. It happens: somebody reconnects
// before the old session has noticed its TCP is dead, or opens a second
// window and picks the same adventure again. Both would then be autosaving
// over the same key, turn about, and the game would fork and collapse into
// whichever wrote last — a player losing an afternoon with nothing said.
//
// # Why the newest wins
//
// Three answers were available and two are worse. Letting both write is the
// silent loss above. Refusing the second is maddening when the first is a dead
// connection that will not time out for another ten minutes, and the player is
// sitting in front of the second.
//
// So the newest takes it, which is what any game of the last twenty years
// does, and for the same reason: the player is a person and the new connection
// is the one they are at. The old one is told and sent back to the menu.
//
// Two different games at once are fine and are not this: a lease is per game,
// not per player.
type Lease struct {
	Session string    `json:"session"`
	Since   time.Time `json:"since"`
}

// User is a player.
//
// The name is kept twice on purpose: Name is what they typed and what they are
// shown, and the key they are stored under is that lowered. So "Queru" and
// "queru" cannot both sign up, and whoever got there first keeps their
// capitals.
type User struct {
	Name  string    `json:"name"`
	Email string    `json:"email,omitempty"`
	Hash  []byte    `json:"hash"`
	Made  time.Time `json:"made"`
	Seen  time.Time `json:"seen,omitempty"`
}

// Position is a saved game: when, how far in, and the bytes themselves.
//
// The bytes are vm.position's and are base64 in the JSON, which costs about
// four bytes for every three and buys a record a person can read with the
// tools they have. A bbolt page is four kibibytes and a position is three
// hundred-odd, so nothing about that is measurable.
type Position struct {
	At    time.Time `json:"at"`
	Turns int       `json:"turns,omitempty"`
	Body  []byte    `json:"body"`
}

// Autosave is the name the position taken every turn is kept under.
//
// Chosen to be unreachable rather than merely unlikely: vm.saveName is
// ^[A-Za-z0-9_-]{1,25}$, so a player cannot type an @ and cannot collide with
// this however hard they try. A named save and the autosave live in the same
// place and cannot stand on each other.
const Autosave = "@auto"

// What can go wrong, as sentinels rather than strings, so that nothing has to
// compare messages.
//
// ErrNoSuchUser and ErrWrongPassword are never told apart to a player — both
// come out as "that is not a name and a password I know" — because telling
// them apart is a way to find out who has an account here. They are told apart
// in the log.
var (
	ErrNoSuchUser     = errors.New("no such player")
	ErrWrongPassword  = errors.New("wrong password")
	ErrNameTaken      = errors.New("that name is taken")
	ErrEmailTaken     = errors.New("that address already has a player")
	ErrNoSuchPosition = errors.New("no such saved game")
	ErrBadName        = errors.New("that is not a name this takes")
	ErrBadEmail       = errors.New("that is not an address")
	ErrBadPassword    = errors.New("that is not a password this takes")
)

// Why a name or a password was refused, each wrapping its own kind.
//
// Two layers rather than one message, because the message is English — the
// code is — and a screen in another language has to be able to tell the whys
// apart to say them in its own. errors.Is still finds the kind, so a caller
// that only wants "bad name" is unaffected.
var (
	ErrNameShape = fmt.Errorf("%w: a name is 3 to 24 letters, digits, spaces, "+
		"underscores or hyphens, and starts with a letter or a digit", ErrBadName)
	ErrNameReserved  = fmt.Errorf("%w: that name is kept for the server", ErrBadName)
	ErrPasswordShort = fmt.Errorf("%w: at least %d characters", ErrBadPassword, MinPassword)
	ErrPasswordLong  = fmt.Errorf("%w: at most %d bytes, and an accented letter is two",
		ErrBadPassword, MaxPassword)
)
