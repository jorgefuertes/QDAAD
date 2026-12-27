package store

import (
	"fmt"
	"sync"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// What a password has to be, and what is kept instead of it.
//
// # Why bcrypt
//
// It arrives with the module the SSH server already brings, it is pure Go, and
// its hash carries its own cost — so raising that cost later goes on verifying
// every hash written before. CompareHashAndPassword is constant-time and does
// the salt itself, which are the two things a hand-rolled check gets wrong.
//
// argon2id is in the same module and is the better answer in 2026. The honest
// reason it is not used is that it asks the caller to choose a memory, a time
// and a parallelism and to encode them somewhere, and every one of those is a
// thing to get wrong in a game server. bcrypt asks for nothing and is wrong in
// no direction that matters here.
//
// What it costs is time on purpose: about sixty to eighty milliseconds a check
// on an ordinary machine. That is sixty to eighty milliseconds of the server's
// CPU that anybody can ask for by guessing, which is why the attempt limit in
// front of this is not optional.

// passwordCost is bcrypt's work factor.
//
// Its own default, which is ten. Measured rather than assumed is the right way
// to pick one — see the comment above about what a check costs — and ten is
// where to start measuring from.
const passwordCost = bcrypt.DefaultCost

// The length a password may be.
//
// Eight at the bottom because that is the shortest thing worth calling a
// password, and because this is a game: a rule that demands a symbol and a
// digit produces "Password1!" and a note beside the keyboard.
//
// Seventy-two at the top because that is bcrypt's own limit, in bytes. Past it
// the algorithm ignores what follows, so a longer one would be silently
// truncated — and a player whose 80-character passphrase is checked on its
// first 72 characters has a password they do not have. Said rather than cut.
const (
	minPassword = 8
	maxPassword = 72
)

// CheckPassword says whether one can be used, and why not when it cannot.
func CheckPassword(password string) error {
	if utf8.RuneCountInString(password) < minPassword {
		return fmt.Errorf("%w: at least %d characters", ErrBadPassword, minPassword)
	}

	// Bytes and not runes, because bcrypt's limit is bytes: a passphrase of
	// forty accented letters is eighty bytes and would be cut.
	if len(password) > maxPassword {
		return fmt.Errorf("%w: at most %d bytes, and accented letters are two apiece",
			ErrBadPassword, maxPassword)
	}

	return nil
}

// hashPassword is what is kept instead of a password.
func hashPassword(password string) ([]byte, error) {
	if err := CheckPassword(password); err != nil {
		return nil, err
	}

	return bcrypt.GenerateFromPassword([]byte(password), passwordCost)
}

// checkHash compares an attempt against what was kept.
//
// Any failure is ErrWrongPassword, including a hash that is not one: a record
// that cannot be checked is a record nobody can sign in against, and saying
// more than "wrong" to the player would be saying something about the account.
func checkHash(hash []byte, password string) error {
	if err := bcrypt.CompareHashAndPassword(hash, []byte(password)); err != nil {
		return ErrWrongPassword
	}

	return nil
}

// decoyHash is a real hash of a password nobody has, checked against when the
// name does not exist.
//
// Without it the two answers take different times — a name that exists costs a
// bcrypt verification and one that does not costs a map lookup — and that
// difference is a way to find out who has an account here. It is the standard
// mitigation and here it is nearly free.
//
// Built once and lazily, because building it costs the same as a check and a
// server that nobody signs in to wrongly should not pay for it at all.
var decoy = sync.OnceValue(func() []byte {
	hash, err := bcrypt.GenerateFromPassword([]byte("there is nobody of that name"), passwordCost)
	if err != nil {
		// GenerateFromPassword fails only on an impossible cost, and the cost
		// is a constant above. There is nothing to do about it and nobody to
		// report it to.
		panic(fmt.Sprintf("bcrypt will not hash at cost %d: %v", passwordCost, err))
	}

	return hash
})

// burnTime spends about what a real check spends, for a name that is not here.
func burnTime(password string) {
	_ = bcrypt.CompareHashAndPassword(decoy(), []byte(password))
}
