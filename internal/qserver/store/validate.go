package store

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
)

// What a name and an address may be.
//
// Both are checked here rather than at the screen, because the screen is one
// of the things that may ask and the database is the thing that has to hold:
// a rule enforced where it is typed is a rule that is not enforced.

// nameShape is three to twenty-four characters, starting with a letter or a
// digit, and after that letters, digits, spaces, underscores and hyphens.
//
// \p{L} and not [A-Za-z], because the players here are Spanish-speaking and a
// system that would not let somebody be called Begoña would be a system
// written by somebody who had not thought about it. The first character is
// narrower so that a name cannot begin with a space or lead with punctuation.
var nameShape = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} _-]{2,23}$`)

// reserved are the names nobody signs up as.
//
// Anything beginning with @ is already impossible — it is not in nameShape —
// and is listed for the reader: that is the prefix the autosave uses and no
// player should ever be able to look like one. The rest are the names
// somebody would pick to be mistaken for the server.
var reserved = map[string]bool{
	"admin": true, "administrator": true, "root": true, "system": true,
	"qdaad": true, "qserver": true, "operator": true, "moderator": true,
}

// CheckName says whether a name can be signed up with, and why not when it
// cannot.
//
// The reason is given back to the player, so it says what to do rather than
// what is wrong: "three to twenty-four characters" is something to act on and
// "does not match ^[\p{L}..." is not.
func CheckName(name string) error {
	name = strings.TrimSpace(name)

	if !nameShape.MatchString(name) {
		return fmt.Errorf("%w: a name is 3 to 24 letters, digits, spaces, "+
			"underscores or hyphens, and starts with a letter or a digit", ErrBadName)
	}

	if reserved[NameKey(name)] {
		return fmt.Errorf("%w: %q is kept for the server", ErrBadName, name)
	}

	return nil
}

// NameKey is the name a player is stored under: theirs, lowered.
//
// Lowered so that two people cannot be Queru and queru, and stored beside the
// name they typed so that the first of them keeps their capitals.
//
// # What this does not do
//
// Unicode normalisation. "José" written with a precomposed é and "José"
// written with an e and a combining accent are different strings here and
// would be two players. Closing that needs golang.org/x/text/unicode/norm,
// which is a dependency for a case that has not happened; it is written down
// so that whoever meets it knows it was known about rather than missed.
func NameKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// CheckEmail says whether an address is one, for the addresses that are given:
// it is optional, and an empty one is not an error.
//
// net/mail and not a regular expression. An expression for an email address is
// a classic mistake — the grammar is far wider than anybody's pattern — and
// the only real check is sending something to it, which the reset code is.
func CheckEmail(address string) (string, error) {
	address = strings.TrimSpace(address)
	if address == "" {
		return "", nil
	}

	parsed, err := mail.ParseAddress(address)
	if err != nil {
		return "", fmt.Errorf("%w: %s", ErrBadEmail, err)
	}

	return parsed.Address, nil
}

// EmailKey is the address an account is found by.
//
// The domain is lowered, because domains are not case-sensitive and nobody
// thinks of them as such. The local part is left exactly as it was: the RFC
// says it is case-sensitive, whatever every provider does about it, and
// lowering somebody's address is editing it.
func EmailKey(address string) string {
	at := strings.LastIndex(address, "@")
	if at < 0 {
		return strings.TrimSpace(address)
	}

	return address[:at] + strings.ToLower(address[at:])
}
