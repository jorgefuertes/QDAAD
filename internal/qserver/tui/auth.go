package tui

import (
	"errors"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/qserver/store"
)

// The first two screens: which language, and who you are.
//
// In that order, and the order is the point. Everything after this is in the
// player's own language, including the words "name" and "password", so asking
// which language has to come before asking anything else.

// Languages are the ones offered, which is what the catalogue holds something
// in. A server with only Spanish adventures does not ask.
func ChooseLanguage(to Terminal, offered []language.Language) (language.Language, bool) {
	switch len(offered) {
	case 0:
		// Nothing to play in any language. Said in Spanish, which is the
		// default and all there is to go on.
		m := newMenu(to, language.LanguageSpanish)
		m.heading(m.t.welcome)
		m.problem(m.t.nothingHere)

		return language.LanguageSpanish, false

	case 1:
		// One language is not a question.
		return offered[0], true
	}

	// Drawn in both, because the player has not told us which they read yet.
	m := newMenu(to, language.LanguageSpanish)
	m.heading("QDAAD")

	choices := make([]choice, 0, len(offered))
	for _, l := range offered {
		choices = append(choices, choice{label: inOwnLanguage(l)})
	}

	chosen := m.ask("Idioma / Language", choices)
	if chosen == chosenGone {
		return language.LanguageSpanish, false
	}

	return offered[chosen], true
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

	for {
		m.heading(m.t.welcome)
		m.line("%s", m.t.chooseAt)
		m.blank()

		chosen := m.ask(m.t.choose,
			[]choice{{label: m.t.signIn}, {label: m.t.signUp}},
			m.t.quit)

		switch chosen {
		case chosenGone:
			return nil, false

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
			// The only extra is "leave".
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
		m.problem(reason(err))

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
		m.problem(reason(err))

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
			m.problem(reason(err))
		}

		return nil, false, false
	}

	m.blank()
	m.line("%s, %s.", m.t.signedUp, user.Name)

	return &Player{Name: user.Name, Language: l}, true, false
}

// reason is an error as a player should read it.
//
// The store's errors are written to be read — "a name is 3 to 24 letters,
// digits, spaces…" — so what this does is take off the sentinel in front,
// which is for code and not for people.
func reason(err error) string {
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
