package vm

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// SAVE and LOAD, which are RAMSAVE and RAMLOAD with a name and somewhere to
// put them.
//
// What is written is the same snapshot RAMSAVE takes — every flag and where
// every object is — because that is what a saved position is in this machine:
// the tables and the texts are in the database and do not change, so the game
// is the flags and the objects. do_SAVE writes the same two things.
//
// # The messages
//
// The manual's, and the numbers are its own rather than ours. SAVE "prints
// SM60 ('Type in name of file.') and the input routine is called to get the
// filename from the player. If the supplied filename is not acceptable SM59
// ('File name error.') is printed". LOAD asks the same way, and on failure the
// reference prints SM57 — the I/O error — puts the player at location zero and
// restarts.
//
// What is left out is the rest of the block, which is a machine of 1989 asking
// about its own hardware: 54 and 55 are "C" and "D", the answers to 62 "Tape
// or Disc?", 56 is "Disc not ready, press a key to retry" and 61 is "Prepare
// the tape". None of them has anything to ask about here.
//
// # Where it goes
//
// Not the machine's business. A Store is given one or it is not — see the
// interface — and a console without one leaves SAVE and LOAD doing nothing,
// which is what a walkthrough wants: a script cannot answer a question about a
// filename, and one that could would be testing the filesystem.
const (
	// msgNotFound is ours, because the reference has nothing better: a
	// position that is not there comes out of do_LOAD as "I/O error" and a
	// restarted game, and a player who mistypes a name should not lose the
	// one they were playing.
	//
	// Twenty-one is the slot, and which slot took finding. 53 was the obvious
	// guess — it is empty in every edition of La Aventura Original — and it
	// is wrong: the manual gives it to LISTAT, "if any objects are present
	// then they are listed, otherwise SM53 ('nothing.') is printed", and
	// msgNothingThere in objects.go has always been 53. Filled in, it printed
	// "file not found" on every turn with nothing on the floor.
	//
	// 21 is empty in all thirty-eight of this port's message files, no table
	// in any of them prints it, the manual never names it and nothing here
	// reads it. What DAAD meant it for is the score report — "has solved
	// n%" — which no interpreter in this project writes and no edition here
	// asks for.
	msgNotFound  = 21
	msgIOError   = 57
	msgDiskFull  = 58
	msgBadName   = 59
	msgSaveAsked = 60
)

// Store is somewhere a saved position can be kept.
//
// It is an extra and not part of Console for the reason Impatient is: most
// drivers have nowhere to put one. A script answers from a list and has no
// filesystem of its own; a player has the folder the adventure came out of.
type Store interface {
	// Save keeps a position under a name, overwriting one of the same name.
	Save(name string, position []byte) error
	// Load brings one back.
	Load(name string) ([]byte, error)
	// Full says whether an error from Save is the disk being out of room,
	// which is the one failure DAAD has a message of its own for: SM58.
	Full(err error) bool
	// Missing says whether an error from Load is there being no such
	// position, which is the one a player causes by mistyping and the one
	// that must not cost them the game they are in. See msgNotFound.
	Missing(err error) bool
	// Saved is the positions there are, newest first, for the list LOAD shows
	// before it asks which one.
	Saved() []string
}

// saveName is what a filename may be: letters, digits, underscores and
// hyphens, between one and twenty-five of them.
//
// Ours rather than the manual's, which says only that an unacceptable name
// gets SM59 and leaves what is acceptable to each machine — "this is not
// checked on 8 bit machines, the file name is MADE acceptable!". What this
// refuses is everything that would make a name mean something to the
// filesystem rather than to the player: a slash, a dot, two dots, a leading
// dash.
//
// Twenty-five because the list LOAD prints has to fit on a screen that is
// forty columns on some of these machines, and because a name nobody can see
// the end of is a name nobody can type again.
var saveName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,25}$`)

// save is the SAVE condact.
func (m *Machine) save() {
	store, kept := m.console.(Store)
	if !kept {
		return
	}

	name, ok := m.filename()
	if !ok {
		return
	}

	if err := store.Save(name, m.position()); err != nil {
		// The disk being full is the one failure with a message of its own.
		// Everything else is "I/O error", and the reason is printed under it:
		// the message of 1989 was all a machine could say, and a player who
		// can read why has something to do about it.
		if store.Full(err) {
			m.say(m.texts.system, msgDiskFull, true)

			return
		}

		m.say(m.texts.system, msgIOError, false)
		m.console.Print(err.Error() + "\n")

		return
	}

	m.did()
}

// load is the LOAD condact.
//
// A position that will not come back ends the game rather than leaving it half
// restored: the message, the player at location zero and a restart, which is
// what do_LOAD does. Half a game is worse than a new one — the flags would be
// this game's and the objects the last one's.
func (m *Machine) load() {
	store, kept := m.console.(Store)
	if !kept {
		return
	}

	// What there is to load, before asking which. A player who has been away
	// a month does not remember what they called it, and there is no system
	// message for "your saved games" — so the names are the whole of it, in
	// the window the adventure is printing in, wrapped by it.
	m.listSaved(store)

	name, ok := m.filename()
	if !ok {
		return
	}

	position, err := store.Load(name)
	if err != nil {
		// A name that is not there is a typing mistake and nothing worse: say
		// so and let the player try again. Anything else is the file being
		// unreadable, and there the reference's answer stands.
		if store.Missing(err) {
			m.say(m.texts.system, msgNotFound, true)

			return
		}

		m.say(m.texts.system, msgIOError, false)
		m.console.Print(err.Error() + "\n")

		m.setFlag(FlagPlayer, 0)
		m.restart = true

		return
	}

	if err := m.restore(position); err != nil {
		m.say(m.texts.system, msgIOError, false)
		m.console.Print(err.Error() + "\n")

		m.setFlag(FlagPlayer, 0)
		m.restart = true

		return
	}

	m.did()
}

// listSaved prints the newest positions there are, or nothing where there are
// none: a blank line in front of a question is a line that says nothing.
//
// With a blank line on either side of it, because what comes before is the
// order the player typed and what comes after is a question: a list pressed
// against both reads as part of one or the other.
func (m *Machine) listSaved(store Store) {
	const most = 10

	saved := store.Saved()
	if len(saved) == 0 {
		return
	}

	m.console.Print("\n" + strings.Join(saved[:min(len(saved), most)], " ") + "\n\n")
}

// filename asks the player for one and checks it.
//
// The asking is the prompt's own and not a line of ours: SM60 is printed and
// the ordinary input routine is called, which is how the player gets their
// cursor in the window the adventure put it in.
func (m *Machine) filename() (string, bool) {
	m.say(m.texts.system, msgSaveAsked, false)

	name, more := m.console.Input()
	if !more {
		m.finished = true

		return "", false
	}

	if !saveName.MatchString(name) {
		m.say(m.texts.system, msgBadName, true)

		return "", false
	}

	return name, true
}

// position is the game as a saved one: every flag, and where every object is.
//
// The same two things RAMSAVE keeps, in the order the reference writes them,
// with a length in front of the objects so that a file written by one
// adventure is refused by another rather than read as if it fitted.
func (m *Machine) position() []byte {
	out := make([]byte, 0, len(m.flags)+len(m.objects)+1)
	out = append(out, m.flags[:]...)
	out = append(out, byte(len(m.objects)))

	for _, o := range m.objects {
		out = append(out, o.location)
	}

	return out
}

// restore puts one back.
func (m *Machine) restore(position []byte) error {
	const flags = 256

	if len(position) < flags+1 {
		return errors.New("this is not a saved position")
	}

	objects := int(position[flags])
	if objects != len(m.objects) || len(position) != flags+1+objects {
		return fmt.Errorf(
			"this position is of an adventure with %d objects and this one has %d",
			objects, len(m.objects))
	}

	// Through setFlag rather than over the array, for the reason ramLoad gives:
	// a watcher that is told nothing cannot show what a restore did.
	for n, value := range position[:flags] {
		m.setFlag(n, value)
	}

	for i, where := range position[flags+1:] {
		m.objects[i].location = where
	}

	return nil
}
