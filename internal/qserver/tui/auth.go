package tui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/qserver/store"
)

// The first two screens: which language, and who you are.
//
// In that order, and the order is the point. Everything after this is in the
// player's own language, including the words "name" and "password", so asking
// which language has to come before asking anything else.

// speaks is the languages the menu itself is written in, in the order they are
// offered. See text.go, which is where a new one is added.
var speaks = []language.Language{language.LanguageSpanish, language.LanguageEnglish}

// ChooseLanguage is the first question of all: which language this player
// reads.
//
// Asked before anything else is drawn, and asked always — even on a server with
// adventures in one language — because it is the language of the screens and
// not only of the games: everything after this is in it, down to the words
// "name" and "password".
//
// The offered ones are what the catalogue holds something in, and a language
// the menu speaks that is not among them is shown and refused rather than left
// out. A player who picks it would get a menu they read and nothing in it to
// play, which is worse than being told there is nothing.
//
// That the two are one language — the screens' and the games' — is the thing
// this conflates, and it is deliberate for now: an English menu over a Spanish
// catalogue is a second language to carry about and nobody has asked for it.
func ChooseLanguage(to Terminal, offered []language.Language) (language.Language, bool) {
	// Drawn in Spanish, which is the default, because the player has not told
	// us which they read yet. The rows say it in their own language anyway.
	m := newMenu(to, language.LanguageSpanish)

	if len(offered) == 0 {
		// Nothing to play in any language at all.
		m.heading(m.t.welcome)
		m.problem(m.t.nothingHere)

		return language.LanguageSpanish, false
	}

	has := map[language.Language]bool{}
	for _, l := range offered {
		has[l] = true
	}

	choices := make([]choice, 0, len(speaks))

	for _, l := range speaks {
		c := choice{label: inOwnLanguage(l)}
		if !has[l] {
			c.cannot = true
			// In the language of the row and not of the screen, the same way
			// the label is: "English (sin aventuras)" is half a sentence in
			// each, and the person it is for reads the other half.
			c.note = say(l).noAdventures
		}

		choices = append(choices, c)
	}

	// Escape here is leaving: there is no screen before the first one.
	chosen := m.ask("QDAAD", []string{"Idioma / Language"}, choices)
	if chosen < 0 {
		return language.LanguageSpanish, false
	}

	return speaks[chosen], true
}

// inOwnLanguage is what a language is called in itself, which is how a person
// picking one out of a list recognises theirs. "Spanish" in a list means
// nothing to somebody who does not read English.
func inOwnLanguage(l language.Language) string {
	switch l {
	case language.LanguageSpanish:
		return "Español"
	case language.LanguageEnglish:
		return "English"
	default:
		return l.String()
	}
}

// SignIn is who the player is: an existing account or a new one.
//
// Returns the player and whether there is one. There is not when they left
// mid-question, which on a connection is a thing that happens at any moment.
func SignIn(to Terminal, db store.Store, l language.Language) (*Player, bool) {
	m := newMenu(to, l)

	// Leaving is a row here and nowhere else. This is the first screen a player
	// sees and the only one with nothing behind it, so it is the only one that
	// has to offer a way out; everywhere else escape goes back, and back from
	// here would be back to nothing.
	choices := []choice{
		{label: m.t.signIn},
		{label: m.t.signUp},
		{label: m.t.disconnect},
	}

	for {
		switch m.ask(m.t.welcome, nil, choices) {
		case 0:
			player, ok, gone := signIn(m, db, l)
			if gone {
				return nil, false
			}

			if ok {
				return player, true
			}

		case 1:
			player, ok, gone := signUp(m, db, l)
			if gone {
				return nil, false
			}

			if ok {
				return player, true
			}

		default:
			// The third row, escape, or the player having gone: all three are
			// the end of the session.
			return nil, false
		}
	}
}

// signIn asks for a name and a password.
//
// The three results are the player, whether they got in, and whether they went
// away: "did not get in" sends them back to the first screen and "went away"
// ends the session, and those are not the same thing.
func signIn(m *menu, db store.Store, l language.Language) (player *Player, ok, gone bool) {
	m.heading(m.t.signIn)

	name, more := m.askLine(m.t.name)
	if !more {
		return nil, false, true
	}

	password, more := m.askSecret(m.t.password)
	if !more {
		return nil, false, true
	}

	user, err := db.Authenticate(name, password)
	if err != nil {
		// One answer for a name that is not here and for a password that is
		// wrong. Telling them apart is how somebody finds out who has an
		// account on a server.
		m.problem(m.t.wrong)

		return nil, false, false
	}

	// Noted and not waited on: a player should not be kept at a door because
	// the disk is busy, and nothing depends on this having happened.
	_ = db.Seen(user.Name)

	m.blank()
	m.line("%s, %s.", m.t.welcomeBack, user.Name)

	return &Player{Name: user.Name, Language: l}, true, false
}

// signUp makes an account.
func signUp(m *menu, db store.Store, l language.Language) (player *Player, ok, gone bool) {
	m.heading(m.t.signUp)

	name, more := m.askLine(m.t.name)
	if !more {
		return nil, false, true
	}

	// Checked before the password is asked for, so that somebody whose name is
	// taken is told now rather than after typing a password twice.
	if err := store.CheckName(name); err != nil {
		m.problem(m.reason(err))

		return nil, false, false
	}

	if _, err := db.UserByName(name); err == nil {
		m.problem(m.t.taken)

		return nil, false, false
	}

	password, more := m.askSecret(m.t.password)
	if !more {
		return nil, false, true
	}

	if err := store.CheckPassword(password); err != nil {
		m.problem(m.reason(err))

		return nil, false, false
	}

	// Twice, because a password nobody can read as they type it is a password
	// that gets mistyped, and one mistyped at sign-up is an account its owner
	// can never get into.
	confirm, more := m.askSecret(m.t.again)
	if !more {
		return nil, false, true
	}

	if confirm != password {
		m.problem(m.t.noMatch)

		return nil, false, false
	}

	m.blank()
	m.line("%s", m.t.emailWhy)
	m.blank()

	email, more := m.askLine(m.t.email)
	if !more {
		return nil, false, true
	}

	user, err := db.CreateUser(name, email, password)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNameTaken):
			m.problem(m.t.taken)
		default:
			m.problem(m.reason(err))
		}

		return nil, false, false
	}

	m.blank()
	m.line("%s, %s.", m.t.signedUp, user.Name)

	return &Player{Name: user.Name, Language: l}, true, false
}

// reason is an error as a player should read it, in their own language.
//
// The store's errors are written to be read, and written in English, because
// the code is: a Spanish player told "a name is 3 to 24 letters" is looking at
// a hole in their own screen. So each sentinel has words here, and the error
// itself is the fallback for whatever has none — a database that will not
// open has no translation and should still say something.
//
// The order matters: ErrNameReserved wraps ErrBadName and ErrPasswordShort
// wraps ErrBadPassword, so the narrow ones have to be asked about first.
func (m *menu) reason(err error) string {
	switch {
	case errors.Is(err, store.ErrNameReserved):
		return m.t.reservedName
	case errors.Is(err, store.ErrNameTaken):
		return m.t.taken
	case errors.Is(err, store.ErrBadName):
		return m.t.badName
	case errors.Is(err, store.ErrPasswordShort):
		return fmt.Sprintf(m.t.shortPass, store.MinPassword)
	case errors.Is(err, store.ErrPasswordLong):
		return fmt.Sprintf(m.t.longPass, store.MaxPassword)
	case errors.Is(err, store.ErrEmailTaken):
		return m.t.emailTaken
	case errors.Is(err, store.ErrBadEmail):
		return m.t.badEmail
	}

	// Nothing here says it, so what the store said, without the sentinel in
	// front of it: that part is for code and not for people.
	said := err.Error()

	if _, after, found := strings.Cut(said, ": "); found {
		return capitalise(after)
	}

	return capitalise(said)
}

func capitalise(s string) string {
	if s == "" {
		return s
	}

	runes := []rune(s)
	runes[0] = []rune(strings.ToUpper(string(runes[0])))[0]

	return string(runes)
}
