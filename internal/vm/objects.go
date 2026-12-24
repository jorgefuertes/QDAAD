package vm

import "strings"

// What an adventure does with objects, which is most of what it does.
//
// These follow daad_condacts.c and daad_objects.c. The system messages they
// print are the ones the 1991 manual names in its description of each condact,
// and the numbers are not ours to choose: an adventure writes its own words
// into those slots and expects them back.
const (
	msgAlreadyHave  = 25 // "I already have the _."
	msgNoneHere     = 26 // "There isn't one of those here."
	msgTooMany      = 27 // "I can't carry any more things."
	msgCanSee       = 1  // "I can also see:"
	msgNowHave      = 36 // "I now have the _."
	msgDropped      = 39 // "I have dropped the _."
	msgTooHeavy     = 43 // "The _ weighs too much for me."
	msgNothingThere = 53 // "Nothing."
	// The five REMOVE prints, which are two pairs and an answer. 23 and 50 both
	// say "I am not wearing that" and the adventure writes them differently:
	// 50 names the object because the player named one, and 23 does not.
	msgNotWearingThat = 23 // "I'm not wearing that."
	msgTakenOff       = 38 // "I have taken off the _."
	msgCannotRemove   = 41 // "I cannot remove the _."
	msgHandsFull      = 42 // "I cannot remove the _. My hands are full."
	msgNotWearing     = 50 // "I am not wearing the _."
)

// carrying counts what the player holds, not counting what is worn. It is what
// flag 1 is supposed to hold, and recounting beats trusting the flag.
func (m *Machine) carrying() int {
	n := 0

	for _, o := range m.objects {
		if o.location == LocCarried {
			n++
		}
	}

	return n
}

// weightCarried is everything held and worn together, which is what the
// strength limit is measured against.
func (m *Machine) weightCarried() int {
	// Capped again after adding: each half is already inside a byte, and two
	// of those are not.
	return capWeight(m.weightAt(LocCarried, 0) + m.weightAt(LocWorn, 0))
}

// objectWeight is what an object really weighs, which for a container is
// itself plus what is in it.
//
// The exception is the one the manual spends a sentence on: a container of zero
// weight transmits zero weight for its contents as well as for itself. That is
// the magic bag, and it is why the check is on the container's own weight
// rather than on whether it holds anything.
//
// See getObjectWeight, work/msx2daad/src/daad/daad_getObjectWeight.c.
func (m *Machine) objectWeight(object int) int {
	if object < 0 || object >= len(m.objects) {
		return 0
	}

	return m.weighOne(object, 0)
}

// maxNesting is how deep a container may be looked into.
//
// The manual names the number — "nested containers stop adding their contents
// after ten levels" — and having it is not only fidelity. An object whose
// location is its own number is a container holding itself, which no author
// writes and a half-built database can easily contain; without a bound that
// is not a wrong total but a stack overflow.
const maxNesting = 10

func (m *Machine) weighOne(object, depth int) int {
	own := int(m.objects[object].weight)

	if own == 0 || !m.objects[object].container {
		return own
	}

	// Inside a container, the contents are the objects whose location is the
	// container's own number. That is the format's trick and the reason an
	// object number and a location share one byte.
	return capWeight(own + m.weightAt(byte(object), depth+1))
}

// weightAt sums what is in one place, going into the containers it finds.
func (m *Machine) weightAt(where byte, depth int) int {
	if depth >= maxNesting {
		return 0
	}

	total := 0

	for i, o := range m.objects {
		if o.location == where {
			total += m.weighOne(i, depth)
		}
	}

	return capWeight(total)
}

// capWeight keeps a total inside the byte a flag holds. The manual says the
// maximum "will not be exceeded" rather than that it wraps, and a weight that
// wrapped would read as light.
func capWeight(weight int) int {
	const most = 255

	return min(weight, most)
}

// note records an object as the one most recently referred to, filling in the
// flags that describe it. Every condact that touches an object ends this way.
func (m *Machine) note(object int) {
	// No object is an answer too, and it is the whole answer. The C builds the
	// block out of a null object of six zeros rather than leaving early —
	// nullObjFake, daad_init.c:14, and referencedObject, daad_objects.c:47 —
	// so the number says 255 and everything else says nothing at all.
	//
	// Leaving early instead leaves the last object's own numbers where the
	// next table reads them, and the table that reads them is La Aventura
	// Original's pirate. It asks WHATO for the object in the sentence, and a
	// sentence without one — "N", or anything with no noun in it — leaves 255
	// in flag 51 and falls through to the guard that is meant to stop it:
	// "NOTEQ 54 254 / NOTSAME 54 38 / DONE", which gives up unless the object
	// is carried or here. With flag 54 still holding the 254 of whatever was
	// last picked up, the guard passes, the pirate steals object 255, and says
	// so: "¡Te quito  y me voy a mi entrelazada guarida!", with a hole where
	// the name should be.
	if object < 0 || object >= len(m.objects) {
		m.setFlag(FlagCurObj, NoWord)
		m.setFlag(FlagCurObjLoc, 0)
		m.setFlag(FlagCurObjWei, 0)
		m.setFlag(FlagCurObjCon, 0)
		m.setFlag(FlagCurObjWR, 0)
		m.setFlag(FlagCurObjAtt, 0)
		m.setFlag(FlagCurObjAtt2, 0)

		return
	}

	o := m.objects[object]
	m.setFlag(FlagCurObj, byte(object))
	m.setFlag(FlagCurObjLoc, o.location)
	m.setFlag(FlagCurObjWei, o.weight)
	m.setFlag(FlagCurObjCon, boolFlag(o.container))
	m.setFlag(FlagCurObjWR, boolFlag(o.wearable))

	// The two halves of the extended attributes, and the order is the
	// reference's rather than the obvious one: flag 58 takes the second byte
	// of the pair and flag 59 the first. referencedObject, daad_objects.c:56-57,
	// which the sentence parser repeats for the second object at
	// daad_parser_sentences.c:223-224 with a comment saying it is deliberate.
	//
	// These two were simply missing. note stopped at 57, so any adventure
	// reading them saw whatever was there from before — which on a version 1
	// database is zero and right by accident, and on a version 2 one is the
	// last object looked at.
	m.setFlag(FlagCurObjAtt, byte(o.attributes>>8))
	m.setFlag(FlagCurObjAtt2, byte(o.attributes))
}

func boolFlag(b bool) byte {
	if b {
		return 128
	}

	return 0
}

// get is GET and the body of AUTOG: pick an object up, with the four refusals
// the manual lists, in the order it lists them.
func (m *Machine) get(object int) {
	if object < 0 || object >= len(m.objects) {
		m.say(m.texts.system, msgNoneHere, false)
		m.fail()

		return
	}

	m.note(object)

	switch at := m.objects[object].location; at {
	case LocCarried, LocWorn:
		m.say(m.texts.system, msgAlreadyHave, false)
		m.fail()

		return
	default:
		if at != m.flags[FlagPlayer] {
			m.say(m.texts.system, msgNoneHere, false)
			m.fail()

			return
		}
	}

	// Both halves are true weights, so picking up a full bag is refused for
	// what is in it. See daad_condacts.c:706, which is this same sum.
	if m.weightCarried()+m.objectWeight(object) > int(m.flags[FlagStrength]) {
		m.say(m.texts.system, msgTooHeavy, false)
		m.fail()

		return
	}

	if m.carrying() >= int(m.flags[FlagMaxCarried]) {
		m.say(m.texts.system, msgTooMany, false)
		m.fail()

		return
	}

	m.move(object, LocCarried)
	m.say(m.texts.system, msgNowHave, false)
	m.did()
}

// drop puts an object down where the player is.
func (m *Machine) drop(object int) {
	if object < 0 || object >= len(m.objects) {
		m.fail()

		return
	}

	m.note(object)
	m.move(object, m.flags[FlagPlayer])
	m.say(m.texts.system, msgDropped, false)
	m.did()
}

// remove is REMOVE and the body of AUTOR: take a worn object off into the
// hands, with the four refusals the manual lists, in the order it lists them.
//
// This used to be DESTROY. The table had
//
//	39: m.moveObject(a[0], LocNotCreated) // REMOVE... see below
//	43: m.moveObject(a[0], LocNotCreated) // DESTROY
//
// — the same line twice, and a "see below" with nothing below it — so taking
// off a coat threw the coat away. Nothing caught it because no walkthrough
// here takes anything off: La Aventura Original has one wearable object and
// the scripts never wear it.
//
// The order and the messages are _internal_remove, daad_condacts.c:843-866.
// What differs is what a refusal does to the entry: there it is NEWTEXT and
// DONE, which marks the turn done and pops the process, and here it is m.fail,
// which abandons the entry and lets the process carry on. That is the
// convention get and drop already follow in this file and not a choice made
// here; changing it is a different piece of work and would move every refusal
// in the package at once.
func (m *Machine) remove(object int) {
	if object < 0 || object >= len(m.objects) {
		m.fail()

		return
	}

	m.note(object)

	switch at := m.objects[object].location; {
	// In the hands or on the floor here: the player can see it and is not
	// wearing it, which is the refusal that names the object.
	case at == LocCarried || at == m.flags[FlagPlayer]:
		m.say(m.texts.system, msgNotWearing, false)

	case at != LocWorn:
		m.say(m.texts.system, msgNotWearingThat, false)

	case !m.objects[object].wearable:
		m.say(m.texts.system, msgCannotRemove, false)

	// Taking something off puts it in the hands, so it can be refused for the
	// same reason picking it up would be.
	case m.carrying() >= int(m.flags[FlagMaxCarried]):
		m.say(m.texts.system, msgHandsFull, false)

	default:
		m.move(object, LocCarried)
		m.setFlag(FlagCarried, byte(m.carrying()))
		m.say(m.texts.system, msgTakenOff, false)
		m.did()

		return
	}

	m.fail()
}

// dropAll is DROPALL: everything held or worn goes to the floor, with nothing
// said about any of it.
func (m *Machine) dropAll() {
	for i, o := range m.objects {
		if o.location == LocCarried || o.location == LocWorn {
			m.move(i, m.flags[FlagPlayer])
		}
	}

	m.did()
}

// whatO is WHATO: work out which object the sentence is talking about, and
// leave it in flag 51.
//
// The noun alone is not enough when two objects share it — a bottle and a
// bottle of water — so an adjective narrows it. What decides between the rest
// is nearness: something carried or worn answers before something merely lying
// in the room, which is why "drop bottle" never reaches for the one on the
// floor.
func (m *Machine) whatO() {
	noun, adjective := m.flags[FlagNoun1], m.flags[FlagAdject1]

	best, bestRank := -1, 0

	for i, o := range m.objects {
		if o.noun != noun {
			continue
		}

		if adjective != NoWord && o.adjective != adjective && o.adjective != NoWord {
			continue
		}

		rank := 0

		switch o.location {
		case LocCarried, LocWorn:
			rank = 3
		case m.flags[FlagPlayer]:
			rank = 2
		default:
			rank = 1
		}

		if rank > bestRank {
			best, bestRank = i, rank
		}
	}

	// Nothing found goes through note like everything else: saying so is five
	// flags and not one.
	m.note(best)
}

// listObjects is LISTOBJ and LISTAT: name everything in a place.
//
// What it prints is the objects' own descriptions run together with commas,
// which is what the interpreters do and why an object's text reads as a
// fragment rather than a sentence.
func (m *Machine) listObjects(where byte, header bool) {
	var found []string

	for i, o := range m.objects {
		if o.location != where {
			continue
		}

		if i < len(m.texts.objects) {
			found = append(found, strings.TrimSpace(expand(m.texts.objects[i], m.glyphs)))
		}
	}

	if len(found) == 0 {
		if header {
			m.say(m.texts.system, msgNothingThere, false)
		}

		return
	}

	if header {
		m.say(m.texts.system, msgCanSee, false)
	}

	m.console.Print(strings.Join(found, ", ") + ".\n")
	m.did()
}

// DOALL, which turns one command into one per object.
//
// "coger todo" is not a condact that picks everything up: it is a loop. DOALL
// remembers where it stands, finds an object in the place its operand names,
// puts that object's noun into the sentence, and lets the rest of the entry
// run as though the player had named it. Running off the end of the table
// comes back here for the next one instead of returning.
//
// Two details are the reference's rather than anything one would invent. The
// object named by the second noun is skipped, which is how "coge todo excepto
// la lámpara" works without a word for "except". And the counter starts at
// the null word, so that adding one to it gives object zero.
func (m *Machine) doall(where byte) {
	f := m.top()

	f.doallEntry = f.entry
	f.doallCondact = f.condact
	f.doallWhere = where

	m.setFlag(FlagDoallObj, NoWord)

	if m.doallSearch() {
		return
	}

	// Nothing to do it to, which is not the same as having finished: the
	// entry never ran even once, so nothing was done and the sentence is
	// cleared rather than answered.
	f.doallCondact = -1
	m.newText()
	m.done = false
	m.continuing = false
	m.pop()
}

// doallSearch finds the next object of the loop and puts it in the sentence.
// It reports whether there was one.
func (m *Machine) doallSearch() bool {
	f := m.top()

	where := f.doallWhere
	if where == LocHere {
		where = m.flags[FlagPlayer]
	}

	// Adding one to the null word is how the first time round starts at
	// object zero, so it has to wrap the way a byte does.
	const wrap = 0x100

	for n := (int(m.flags[FlagDoallObj]) + 1) % wrap; n < len(m.objects); n++ {
		o := m.objects[n]

		if o.location != where {
			continue
		}

		// The one the player asked to leave out.
		if o.noun == m.flags[FlagNoun2] && o.adjective == m.flags[FlagAdject2] {
			continue
		}

		m.setFlag(FlagDoallObj, byte(n))
		m.setFlag(FlagNoun1, o.noun)
		m.setFlag(FlagAdject1, o.adjective)

		f.entry = f.doallEntry
		f.condact = f.doallCondact
		f.running = true

		return true
	}

	return false
}

// newText is NEWTEXT: forget the rest of the sentence, so that what the player
// typed after this point is not answered twice.
func (m *Machine) newText() {
	for _, flag := range []int{
		FlagVerb, FlagNoun1, FlagAdject1, FlagAdverb,
		FlagPrep, FlagNoun2, FlagAdject2,
	} {
		m.setFlag(flag, NoWord)
	}
}

// The object a message is about, which is what "_" and "@" stand for.
//
// Both name the object flag 51 holds, and the only difference between them is
// the capital: "@" starts a sentence and "_" does not. What makes it more than
// a substitution is that the article changes with it — an object is written
// down indefinite, "Una linterna", and read out definite, "la linterna" — so
// "Has cogido _." comes out as "Has cogido la linterna.".
//
// Spanish changes the article and English drops it, which is why this needs to
// know which language the database was built for. See
// daad_msg.c:107-136, printObjectMsgModif.
func (m *Machine) objectName(capital bool) string {
	n := int(m.flags[FlagCurObj])
	if n < 0 || n >= len(m.texts.objects) {
		return ""
	}

	// A name is read into a sentence, so whatever ended the line it was
	// written on is not part of it.
	name := strings.TrimRight(expand(m.texts.objects[n], m.glyphs), " .\n")

	switch article, rest := splitArticle(name, m.spanish); {
	case article == "":
		return rest
	case capital:
		return strings.ToUpper(article[:1]) + article[1:] + rest
	default:
		return article + rest
	}
}

// splitArticle takes the indefinite article off a name and says what definite
// one belongs in its place. An empty article means there was none to change,
// or that the language does not use one here.
func splitArticle(name string, spanish bool) (article, rest string) {
	lower := strings.ToLower(name)

	// Both keep the two letters after the article, which is why "una" gives
	// back an "l" and not a "la": the "a" of "una" is the one that stays.
	// That is the reference's own trick and it is cheaper than it looks —
	// "Una linterna" becomes "la linterna" by writing one character.
	const kept = 2

	if spanish {
		switch {
		case strings.HasPrefix(lower, "una "):
			return "l", name[kept:]
		case strings.HasPrefix(lower, "un "):
			return "el", name[kept:]
		}

		return "", name
	}

	// English has nothing to put back: "a lantern" is read as "lantern".
	switch {
	case strings.HasPrefix(lower, "an "):
		return "", name[len("an "):]
	case strings.HasPrefix(lower, "a "):
		return "", name[len("a "):]
	}

	return "", name
}

// ramSave and ramLoad are RAMSAVE and RAMLOAD: the whole state of the game put
// away in memory and brought back.
//
// They were a no-op here, filed under "things a console has no use for"
// alongside CLS and INK, and that was the wrong shelf: there is no screen and
// no file in either of them, only the flags and where every object is. La
// Aventura Original gives the player both — "GRABA RAM" and "CARGA RAM", in
// both parts of every tree — so the two commands did nothing at all and said
// nothing about it.
//
// What goes away is all 256 flags and every object's location, which is the
// whole of what a turn can change. See do_RAMSAVE, daad_condacts.c:2031-2041.
func (m *Machine) ramSave() {
	m.ram.flags = m.flags
	m.ram.locations = make([]byte, len(m.objects))

	for i, o := range m.objects {
		m.ram.locations[i] = o.location
	}

	m.ram.taken = true
}

// ramLoad puts it back, up to and including the flag named.
//
// The operand is the last flag to restore, so the ones above it survive: that
// is the manual's "can be used to preserve values over a restore", and it is
// why the adventure says RAMLOAD 248 rather than RAMLOAD 255 — the seven at
// the top are the screen and the keyboard, which belong to the machine and not
// to the turn being taken back.
//
// Nothing saved is nothing restored. The reference would copy its buffer
// whatever is in it, which at the start of a game is zeros, and zero flags
// means a dark room, no score, no location and no player; a game that answered
// CARGA RAM before GRABA RAM by ending itself would be worse than one that
// shrugs. See do_RAMLOAD, daad_condacts.c:2057-2069.
func (m *Machine) ramLoad(last byte) {
	if !m.ram.taken {
		return
	}

	// Through setFlag rather than over the array, so that a watcher sees every
	// one of them: putting the state back is exactly the moment somebody
	// reading a trace wants to know what changed.
	for i := range int(last) + 1 {
		m.setFlag(i, m.ram.flags[i])
	}

	for i, where := range m.ram.locations {
		if i < len(m.objects) {
			m.move(i, where)
		}
	}
}

// packAttributes turns the sixteen extra bits into the word they live in.
//
// The array is written highest bit first — index 0 is bit 15, which is the
// order the source's columns are in and the order ddbfile reads them — so this
// is the same loop as the compiler's packAttributes, in the other direction.
func packAttributes(bits [16]bool) uint16 {
	var packed uint16

	for i, on := range bits {
		if on {
			packed |= 1 << (len(bits) - 1 - i)
		}
	}

	return packed
}
