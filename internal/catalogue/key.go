package catalogue

import (
	"strconv"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
)

// Key is what a saved game belongs to: an adventure, a part of it, and the
// build of that part.
//
// # Why it is not the file
//
// Because an adventure recompiled is the same adventure. A position is the
// flags and where the objects are — see vm.position — so it stops fitting when
// the number of objects changes and at no other time, and that is a thing
// vm.restore already notices and already says in those words. Keying on a hash
// of the file would throw a player's game away every time the adventure was
// rebuilt, which for anybody working on one is every few minutes.
//
// Nor is it the path. A file moved into another folder is still the game
// somebody is halfway through, and a catalogue that is rescanned has no
// business losing track of it.
//
// # Why the language and the subtarget are in it
//
// The same work in Spanish and in English is two games. The vocabularies
// differ, the objects are numbered differently, and a position restored across
// them would pass the count check and be nonsense.
//
// The subtarget is the arguable one and it is in for the same reason, only
// less certainly: a +3 build and a 48K build of one part are different
// databases — in La Aventura Original they do not even hold the same texts —
// and they may or may not have the same number of objects. Where they do, the
// count check would pass and a player would be resumed into the wrong build
// without a word. Starting again is the worse outcome of the two to be wrong
// about, so this errs that way and the menu can mark where a game is waiting.
type Key struct {
	Work      string
	Part      int
	Machine   arch.Machine
	Subtarget string
	Language  language.Language
}

// String is the key on one line, which is what a database is keyed by:
//
//	la-aventura-original/1/zx/plus3/spanish
//
// A build with no subtarget leaves the field empty rather than dropping it, so
// that the shape is the same for every key and nothing has to count slashes:
//
//	la-aventura-original/2/amiga//spanish
func (k Key) String() string {
	return strings.Join([]string{
		k.Work,
		strconv.Itoa(k.Part),
		strings.ToLower(k.Machine.String()),
		strings.ToLower(k.Subtarget),
		strings.ToLower(k.Language.String()),
	}, "/")
}

// Port is one build of a work: a machine and the variant of it, without the
// part or the language.
//
// It is what the menu asks about third — a player picks the adventure, then
// which machine's edition of it, then the part — so it is a type rather than
// two loose fields, because it is a map key and a thing to sort.
type Port struct {
	Machine   arch.Machine
	Subtarget string
}

// String names a port the way a player should see it, which is the machine's
// own name and the variant after it where there is one.
func (p Port) String() string {
	if p.Subtarget == "" {
		return p.Machine.String()
	}

	return p.Machine.String() + " " + p.Subtarget
}

// Key is what this entry's saved games are kept under.
func (e *Entry) Key() Key {
	return Key{
		Work:      e.Work,
		Part:      e.Part,
		Machine:   e.Machine,
		Subtarget: e.Subtarget,
		Language:  e.Language,
	}
}

// Port is the build this entry is of.
func (e *Entry) Port() Port {
	return Port{Machine: e.Machine, Subtarget: e.Subtarget}
}
