package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	bolt "go.etcd.io/bbolt"
	bolterrors "go.etcd.io/bbolt/errors"
)

// The buckets, and what each is keyed by.
//
// Flat and few. Everything here is a lookup by a key the caller already has,
// which is why a key-value store is enough: there is no question in this
// design that needs a query.
var (
	// bucketMeta holds the schema version, so that a database written by a
	// later version is refused rather than half read.
	bucketMeta = []byte("meta")
	// bucketUsers is NameKey -> User.
	bucketUsers = []byte("users")
	// bucketEmails is EmailKey -> NameKey, which is what makes an address
	// unique and what a password reset is looked up by.
	bucketEmails = []byte("emails")
	// bucketGames is NameKey -> a bucket per player, inside which
	// "<game>/<name>" -> Position. Nested so that everything one player has
	// can be walked, and dropped, without touching anybody else's.
	bucketGames = []byte("games")
	// bucketLeases is "<NameKey>/<game>" -> Lease: which session a game
	// belongs to. Flat, because it is only ever read and written by that one
	// key. See Lease.
	bucketLeases = []byte("leases")
)

var keySchema = []byte("schema")

// schema is the shape of what is written. Raised when a reader of this version
// could not make sense of what an older one wrote, which has not happened yet.
const schema = 1

// openTimeout is how long bbolt waits for the file lock.
//
// Without it the wait is forever, and a second server started on one state
// directory hangs in silence — which looks exactly like a server that is
// starting slowly. A second is long enough for a lock that is about to be
// released and short enough to be an error somebody can read.
const openTimeout = time.Second

// boltStore is a Store in a bbolt file.
type boltStore struct {
	db *bolt.DB
}

// Open reads the database, making it and its directory if they are not there.
func Open(path string) (Store, error) {
	if dir := filepath.Dir(path); dir != "" {
		// 0700, because what is in here is who plays and what their password
		// hashes are: not a secret exactly, and nobody else's business.
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
	}

	db, err := bolt.Open(path, 0o600, &bolt.Options{Timeout: openTimeout})
	if err != nil {
		if errors.Is(err, bolterrors.ErrTimeout) {
			return nil, fmt.Errorf(
				"%s is held by another qserver: one state directory, one server", path)
		}

		return nil, err
	}

	store := &boltStore{db: db}
	if err := store.prepare(); err != nil {
		_ = db.Close()

		return nil, err
	}

	return store, nil
}

// prepare makes the buckets and checks the schema.
func (s *boltStore) prepare() error {
	return s.db.Update(func(tx *bolt.Tx) error {
		for _, name := range [][]byte{
			bucketMeta, bucketUsers, bucketEmails, bucketGames, bucketLeases,
		} {
			if _, err := tx.CreateBucketIfNotExists(name); err != nil {
				return err
			}
		}

		meta := tx.Bucket(bucketMeta)

		switch said := meta.Get(keySchema); {
		case said == nil:
			return meta.Put(keySchema, []byte(fmt.Sprint(schema)))

		case string(said) != fmt.Sprint(schema):
			return fmt.Errorf(
				"this database is schema %s and this server reads schema %d", said, schema)
		}

		return nil
	})
}

func (s *boltStore) Close() error { return s.db.Close() }

// CreateUser signs somebody up.
//
// The name and the address are both claimed in one transaction, so two people
// signing up at the same moment cannot both get the name: bbolt gives one
// writer at a time and the loser sees what the winner wrote.
func (s *boltStore) CreateUser(name, email, password string) (*User, error) {
	name = strings.TrimSpace(name)
	if err := CheckName(name); err != nil {
		return nil, err
	}

	email, err := CheckEmail(email)
	if err != nil {
		return nil, err
	}

	// Hashed before the transaction opens, because it takes eighty
	// milliseconds and a write transaction is a lock on the whole database.
	hash, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &User{Name: name, Email: email, Hash: hash, Made: time.Now().UTC()}

	err = s.db.Update(func(tx *bolt.Tx) error {
		users, emails := tx.Bucket(bucketUsers), tx.Bucket(bucketEmails)

		if users.Get([]byte(NameKey(name))) != nil {
			return ErrNameTaken
		}

		if email != "" {
			if taken := emails.Get([]byte(EmailKey(email))); taken != nil {
				return ErrEmailTaken
			}

			if err := emails.Put([]byte(EmailKey(email)), []byte(NameKey(name))); err != nil {
				return err
			}
		}

		return put(users, NameKey(name), user)
	})
	if err != nil {
		return nil, err
	}

	return user, nil
}

// Authenticate checks a name and a password.
//
// A name that is not here costs the same as one that is — see burnTime —
// because the difference in timing is otherwise a way to find out who has an
// account.
func (s *boltStore) Authenticate(name, password string) (*User, error) {
	user, err := s.UserByName(name)
	if err != nil {
		if errors.Is(err, ErrNoSuchUser) {
			burnTime(password)
		}

		return nil, err
	}

	if err := checkHash(user.Hash, password); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *boltStore) UserByName(name string) (*User, error) {
	var user User

	err := s.db.View(func(tx *bolt.Tx) error {
		return get(tx.Bucket(bucketUsers), NameKey(name), &user, ErrNoSuchUser)
	})
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *boltStore) SetPassword(name, password string) error {
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}

	return s.db.Update(func(tx *bolt.Tx) error {
		users := tx.Bucket(bucketUsers)

		var user User
		if err := get(users, NameKey(name), &user, ErrNoSuchUser); err != nil {
			return err
		}

		user.Hash = hash

		return put(users, NameKey(name), &user)
	})
}

// Seen records that a player was here.
//
// Through Batch rather than Update: it happens once a session and is worth
// nothing on its own, so there is no reason for it to take the write lock by
// itself when another writer is already holding it.
func (s *boltStore) Seen(name string) error {
	now := time.Now().UTC()

	return s.db.Batch(func(tx *bolt.Tx) error {
		users := tx.Bucket(bucketUsers)

		var user User
		if err := get(users, NameKey(name), &user, ErrNoSuchUser); err != nil {
			return err
		}

		user.Seen = now

		return put(users, NameKey(name), &user)
	})
}

// Save keeps a position.
//
// Batch and not Update, which is what Batch is for: the autosave writes one of
// these every turn, and forty players mid-turn are forty transactions that
// bbolt can coalesce into one. The function may be called more than once as a
// consequence, so nothing in it may be anything but a Put.
func (s *boltStore) Save(user, game, name string, p Position) error {
	if p.At.IsZero() {
		p.At = time.Now().UTC()
	}

	return s.db.Batch(func(tx *bolt.Tx) error {
		games, err := tx.Bucket(bucketGames).CreateBucketIfNotExists([]byte(NameKey(user)))
		if err != nil {
			return err
		}

		return put(games, gameKey(game, name), &p)
	})
}

func (s *boltStore) Load(user, game, name string) (Position, error) {
	var p Position

	err := s.db.View(func(tx *bolt.Tx) error {
		games := tx.Bucket(bucketGames).Bucket([]byte(NameKey(user)))
		if games == nil {
			return ErrNoSuchPosition
		}

		return get(games, gameKey(game, name), &p, ErrNoSuchPosition)
	})
	if err != nil {
		return Position{}, err
	}

	return p, nil
}

// Saved is what a player has in one adventure, newest first.
//
// Newest first because that is the order a player thinks of their own saves
// in, and because the list LOAD prints is capped at ten: the ten to show are
// the ten most recent, not the ten whose names sort first.
//
// The autosave is left out. It is the server's own and a player who typed its
// name could not have made it.
func (s *boltStore) Saved(user, game string) ([]string, error) {
	type saved struct {
		name string
		at   time.Time
	}

	var found []saved

	err := s.db.View(func(tx *bolt.Tx) error {
		games := tx.Bucket(bucketGames).Bucket([]byte(NameKey(user)))
		if games == nil {
			return nil
		}

		prefix := []byte(game + "/")

		cursor := games.Cursor()
		for k, v := cursor.Seek(prefix); k != nil && strings.HasPrefix(string(k), string(prefix)); k, v = cursor.Next() {
			name := strings.TrimPrefix(string(k), string(prefix))
			if name == Autosave || strings.HasPrefix(name, "@") {
				continue
			}

			var p Position
			if err := json.Unmarshal(v, &p); err != nil {
				// One unreadable record is not a reason to refuse the list:
				// the player still has the others and can still load them.
				continue
			}

			found = append(found, saved{name: name, at: p.At})
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	slices.SortFunc(found, func(a, b saved) int { return b.at.Compare(a.at) })

	names := make([]string, 0, len(found))
	for _, s := range found {
		names = append(names, s.name)
	}

	return names, nil
}

// Forget moves a position aside instead of destroying it.
//
// The case this exists for is an adventure rebuilt with a different number of
// objects: the position no longer fits anything and the player has to start
// again, which is bad enough without the bytes being thrown away. It is
// renamed under a key beginning with @, which no player can type, with a
// reason in the name so that whoever looks can tell why.
func (s *boltStore) Forget(user, game, name, why string) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		games := tx.Bucket(bucketGames).Bucket([]byte(NameKey(user)))
		if games == nil {
			return ErrNoSuchPosition
		}

		body := games.Get([]byte(gameKey(game, name)))
		if body == nil {
			return ErrNoSuchPosition
		}

		aside := fmt.Sprintf("@%s.%s.%d", strings.TrimPrefix(name, "@"), slug(why), time.Now().UTC().Unix())
		if err := games.Put([]byte(gameKey(game, aside)), body); err != nil {
			return err
		}

		return games.Delete([]byte(gameKey(game, name)))
	})
}

// Claim takes a game over for one session.
//
// The newest always wins; see Lease for why that is the right answer of the
// three available. Nothing here refuses, so there is no race to lose: the
// write is the claim.
func (s *boltStore) Claim(user, game, session string) error {
	lease := Lease{Session: session, Since: time.Now().UTC()}

	return s.db.Update(func(tx *bolt.Tx) error {
		return put(tx.Bucket(bucketLeases), leaseKey(user, game), &lease)
	})
}

// Holds says whether a game is still this session's.
//
// Asked before every write of an autosave, which is what makes it the
// heartbeat as well as the check: a session that has been taken over finds out
// at its next turn and there is nothing else to time out or poll.
//
// A game nobody has claimed is nobody's to lose, so that answers yes: it is
// what a lease that was never taken looks like, and refusing there would mean
// a player who cannot save because of a bookkeeping entry that does not exist.
func (s *boltStore) Holds(user, game, session string) bool {
	held := true

	_ = s.db.View(func(tx *bolt.Tx) error {
		var lease Lease

		if err := get(tx.Bucket(bucketLeases), leaseKey(user, game), &lease, errNoLease); err != nil {
			return nil
		}

		held = lease.Session == session

		return nil
	})

	return held
}

// errNoLease is a game nobody has claimed, which is not a failure.
var errNoLease = errors.New("no lease")

func leaseKey(user, game string) string { return NameKey(user) + "/" + game }

// gameKey is what a position is stored under inside a player's bucket: which
// adventure, then which save of it.
//
// One flat key rather than a bucket per adventure, because the only thing ever
// asked of it is "the saves of this game", and a cursor over a prefix answers
// that for the cost of a seek.
func gameKey(game, name string) string { return game + "/" + name }

// slug makes a reason safe to put in a key.
func slug(why string) string {
	if why == "" {
		return "stale"
	}

	keep := func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			return r
		case r >= 'A' && r <= 'Z':
			return r + 32
		default:
			return '-'
		}
	}

	return strings.Trim(strings.Map(keep, why), "-")
}

// put and get are the JSON either way, so that no caller writes a Marshal.
//
// JSON because it is in the standard library, because a field a later version
// does not know is skipped rather than fatal — the same forward compatibility
// pack.readQDBHead has — and because a dump of the database can be read with
// the eyes. gob would be smaller and only Go could read it.
func put(bucket *bolt.Bucket, key string, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return bucket.Put([]byte(key), body)
}

func get(bucket *bolt.Bucket, key string, into any, missing error) error {
	body := bucket.Get([]byte(key))
	if body == nil {
		return missing
	}

	return json.Unmarshal(body, into)
}
