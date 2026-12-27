// Package vm runs a DAAD database.
//
// It is an interpreter, not an emulator: it runs the adventure rather than a
// machine that runs the adventure. What it follows is msx2daad's engine, which
// is DAAD written in C by Natalia Pujol — work/msx2daad/src/daad_condacts.c and
// its neighbours — with NextDAAD's assembler as the tie-breaker where the C is
// unclear. The JavaScript port is not used as a source: it has bugs of its own,
// so it can confirm a reading and never decide one.
//
// One thing is done differently from every interpreter of the period, and on
// purpose. They walk the database in memory, so a process is a pair of pointers
// and a jump is pointer arithmetic. Here the database arrives already decoded —
// ddbfile.Reader hands back entries holding condacts holding operands — so a
// position is a pair of indices instead. It is the same machine and it cannot
// read off the end of a block.
//
// Nothing here knows what a terminal is. Output goes to a Console and input
// comes from one, so the same machine serves a person typing, a test asserting,
// and a program driving it. What it does as it goes is reported to a Watcher,
// which is what a debugger listens to.
package vm

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/jorgefuertes/QDAAD/internal/ddbfile"
)

// The flags DAAD gives a meaning to. The numbers are the format's and are not
// ours to choose; the names are the ones the 1991 manual uses.
//
// Only the ones this package needs by name are here. The rest are flags like
// any other and the adventure decides what they mean.
const (
	FlagDark       = 0  // non-zero when the game is dark; see also object 0
	FlagCarried    = 1  // how many objects the player is carrying, not counting worn
	FlagDarkF      = 28 // what the loop sets after working out whether it is dark here
	FlagGraphics   = 29 // what the machine can do; bit 7 is "there are graphics"
	FlagScore      = 30
	FlagTurns      = 31 // two bytes, little-endian, with 32
	FlagVerb       = 33 // the verb of the sentence being answered
	FlagNoun1      = 34
	FlagAdject1    = 35
	FlagAdverb     = 36
	FlagMaxCarried = 37 // how many objects can be carried at once
	FlagPlayer     = 38 // where the player is
	FlagInStream   = 41
	FlagPrompt     = 42
	FlagPrep       = 43
	FlagNoun2      = 44
	FlagAdject2    = 45
	FlagCPNoun     = 46 // the noun "it" currently stands for
	FlagCPAdject   = 47
	FlagTime       = 48
	FlagTimeFlags  = 49
	FlagDoallObj   = 50 // the object a DOALL loop is on
	FlagCurObj     = 51 // the last object GET, DROP, WEAR and friends touched
	FlagStrength   = 52 // the most weight the player can carry
	FlagObjFlags   = 53
	FlagCurObjLoc  = 54
	FlagCurObjWei  = 55
	FlagCurObjCon  = 56
	FlagCurObjWR   = 57
	FlagCurObjAtt  = 58 // the second of the object's two extended attribute bytes
	FlagCurObjAtt2 = 59 // and the first; the order is the reference's, not a slip
	FlagKey1       = 60
	FlagKey2       = 61
	FlagScreenMode = 62
	FlagCurWindow  = 63
)

// The markers that stand where a location would, which are the same four the
// format uses everywhere. They are repeated rather than imported so that this
// package reads without one.
const (
	LocNotCreated = 252
	LocWorn       = 253
	LocCarried    = 254
	LocHere       = 255
)

// NoWord is the word value that matches anything, in an entry and in a
// sentence alike.
const NoWord = 0xFF

// Console is everything the machine needs of the world outside it.
//
// It is small on purpose. A console interpreter, a test and a program driving
// the adventure from somewhere else differ in what they do with a line of
// text, not in what the machine asks of them.
type Console interface {
	// Print writes text where the player will see it. The machine has already
	// turned tokens and escapes into characters; what arrives is what should
	// appear, with "\n" for a new line.
	Print(text string)
	// Input asks the player for a line and gives back what was typed. The
	// second result is false when there is no more input, which ends the game
	// as surely as QUIT does.
	Input() (string, bool)
	// AnyKey waits for a keypress. A driver with nobody at the keyboard
	// returns straight away.
	AnyKey()
}

// Impatient is a console that can be told to stop waiting, which is what a
// TIME is for: the adventure says how long the player gets, and when the time
// is up the tables run on without an order.
//
// It is an extra rather than part of Console because most drivers have no
// clock worth the name — a script of commands answers at once, by definition —
// and a console that cannot do this is not broken, it just never times out.
type Impatient interface {
	// InputWithin is Input with a deadline. expired says the wait ran out;
	// the line is then meaningless and the game has not ended.
	InputWithin(limit time.Duration) (line string, more, expired bool)
}

// Illustrator is a console with somewhere to put a drawing.
//
// It is an extra rather than part of Console for the reason Impatient is: most
// drivers have no screen, and a transcript is not a place to put a picture. A
// console that cannot do this is told in words instead — "[PICTURE 46]" on a
// line of its own, which is what every driver got before there was one that
// could, and what a walkthrough reads.
type Illustrator interface {
	// Picture shows the drawing a PICTURE names. Whether it is still on the
	// screen a turn later is the console's own business: DAAD leaves one up
	// until something else is drawn over it.
	Picture(number int)
	// Glyph says the console can draw the little pictures an adventure puts
	// in the middle of a sentence, so that they are marked rather than named.
	// See Glyph and expand.
	Glyph() bool
}

// Glyph is the rune that stands for one of the drawings a "#g" run puts in
// the middle of a sentence, so that it takes one cell as it does on the
// machine.
//
// A private-use code point and not the character itself: "Una llave#g,-#t" is
// a key drawn across two cells, and the comma and the hyphen are the slots the
// drawing lives in rather than punctuation. Printed as themselves they read as
// a typo; named as "[UDG:44]" they take eight cells for something that takes
// one, which moves every word after them.
//
// The number is the character's code point, which is the slot in the font. The
// drawings are in the top half of it — see internal/screen, which is what
// turns one of these back into a picture.
const Glyph = 0xE000

// GlyphOf is the slot a glyph rune stands for, and whether it is one.
func GlyphOf(r rune) (byte, bool) {
	if r < Glyph || r > Glyph+0xFF {
		return 0, false
	}

	return byte(r - Glyph), true
}

// Pauser is a console that can make the player wait.
//
// PAUSE is the one condact whose whole effect is time passing. An adventure
// uses it to let something be read before the next thing writes over it: the
// death of La Aventura Original prints three messages two and three seconds
// apart and then clears the screen for the skull, and run with no wait at all
// the three never existed.
//
// It is an extra rather than part of Console for the reason Impatient is, and
// more so: a script has no eyes. qtest answers every PAUSE at once and should,
// because a walkthrough that honoured them would spend its run asleep — the
// first part of this adventure alone would stop for a minute and a half.
type Pauser interface {
	// Pause waits, or comes back early if the player has gone.
	Pause(d time.Duration)
}

// Display is a console that is a screen rather than a stream of lines.
//
// It is what DAAD assumes and what nothing here could offer until there was a
// terminal under it. An adventure of 1989 does not print a paragraph and let it
// scroll: it puts a window where it wants one, clears it, moves the cursor to a
// line and a column and writes there, in two colours it chose. The title screen
// of La Aventura Original is twelve PRINTATs, and read as a stream they are one
// run-on sentence.
//
// Every method is one condact, and they are together in one interface rather
// than apart because they are one thing: a console either has a screen with
// windows on it or it has not, and the twelve that follow are meaningless on
// their own. A console without them is told in words — the condacts go back to
// doing nothing, which is what a walkthrough wants and what qtest gets.
//
// The numbers are the condacts' own operands, unchecked: a window number that
// is not one of the eight, a column past the edge, a colour above fifteen. What
// the machine does with a bad one is what the interpreter did, which is
// nothing, and where that is decided is the screen and not here.
type Display interface {
	// Window selects which of the eight is written into.
	Window(n int)
	// WinAt moves the current window, WinSize resizes it, and Centre puts it
	// in the middle of the screen across. All three put the cursor back at the
	// window's top left.
	WinAt(line, col int)
	WinSize(lines, cols int)
	Centre()
	// Cls clears the current window.
	Cls()
	// PrintAt moves the cursor, Tab moves it across only, and SaveAt and
	// BackAt keep one position between them.
	PrintAt(line, col int)
	Tab(col int)
	SaveAt()
	BackAt()
	// Ink is what text is written in, Paper what it is written on, and Border
	// what surrounds the screen.
	Ink(colour int)
	Paper(colour int)
	Border(colour int)
}

// Watcher is told what the machine does, for a debugger, a test or a
// transcript to listen to. Every method may be left empty.
//
// It is reported to rather than asked, and it cannot change what happens: a
// debugger that can alter the run by observing it is not showing the run.
type Watcher interface {
	// Condact is called before each one runs, with the process and entry it
	// belongs to.
	Condact(process, entry int, c ddbfile.Condact)
	// Flag is called when one changes, with what it held before.
	Flag(number int, was, now byte)
	// Process is called when one is pushed, and again with running false when
	// it is popped.
	Process(number int, running bool)
	// Moved is called when an object changes place.
	Moved(object int, from, to byte)
}

// CondactNamer is a watcher that would rather print "MESSAGE" than "op38".
//
// It is optional and separate from Watcher because only a trace wants it, and
// because the names cannot be handed over when a watcher is built: the flags
// are read before the database is opened. New calls Names on any watcher that
// has it, which is the one moment both are in hand. See Trace.Names.
type CondactNamer interface {
	Names(func(byte) string)
}

// NoWatcher ignores everything, which is what a run nobody is watching wants.
type NoWatcher struct{}

func (NoWatcher) Condact(int, int, ddbfile.Condact) {}
func (NoWatcher) Flag(int, byte, byte)              {}
func (NoWatcher) Process(int, bool)                 {}
func (NoWatcher) Moved(int, byte, byte)             {}

// object is one object's mutable state. Its name and weight come from the
// database and do not change; where it is does.
type object struct {
	location  byte
	weight    byte
	container bool
	wearable  bool
	noun      byte
	adjective byte
	// attributes are the sixteen extra bits version 2 added, as the word they
	// are stored in. A version 1 database has no table for them and they are
	// all zero. See note, which hands them to flags 58 and 59.
	attributes uint16
}

// frame is one process on the stack: which one, how far through it, and what a
// DOALL running inside it has to come back to.
//
// The C keeps pointers into the database for all of this. Indices say the same
// thing and cannot point between two condacts.
type frame struct {
	process int
	entry   int // which entry of that process
	condact int // which condact of that entry

	// running says whether the entry this frame points at has been matched
	// against the sentence and is being executed. A frame that is not running
	// has to find its next matching entry before anything happens, which is
	// what makes a process start at the first entry that answers rather than
	// at the first entry.
	//
	// It is the C's checkEntry, and leaving it out is not a small mistake: a
	// process would run its entry zero whatever the player typed. In La
	// Aventura Original that is "> AD _ MESSAGE 139", so every command
	// answered with the list of people who also worked on the game.
	running bool

	// doall is where a DOALL in this process sends execution back to, and -1
	// in the condact when there is no loop running. doallWhere is the place
	// it is going through, which the operand named and nothing else records.
	doallEntry   int
	doallCondact int
	doallWhere   byte
}

// Machine runs one database.
type Machine struct {
	db *ddbfile.Reader

	processes [][]ddbfile.Entry
	texts     texts
	objects   []object
	conns     [][]ddbfile.Movement
	vocab     []ddbfile.VocabularyEntry

	flags [256]byte
	stack []frame

	// ram is what RAMSAVE put away, for RAMLOAD to put back. See ramSave.
	ram struct {
		taken     bool
		flags     [256]byte
		locations []byte
	}

	console Console
	watch   Watcher

	// done is the "something happened" that ISDONE asks about. Starting a
	// process clears it; see push.
	done bool
	// continuing is false once a condition in the current entry has failed,
	// which is how an entry gives up without ending the process.
	continuing bool
	// finished is set by QUIT and by running out of input, and is what stops
	// the machine rather than any process returning.
	finished bool
	// trouble is a condact that could not do its job, as opposed to one that
	// decided not to. It stops the machine, because what it means is that the
	// adventure asked for something this cannot give it — and an adventure
	// quietly missing a line of text is worse than one that stops and says
	// which line. Only XMES sets it so far: see exec, which is where it is
	// turned back into an error.
	trouble error
	// restart asks the loop to begin again from process zero.
	restart bool
	// inputs is how many lines the player has given, which is the only measure
	// of whether a turn got anywhere. See Run.
	inputs int

	// resume is a position to begin from rather than from the start of the
	// adventure, set by Continue and applied once by Run. Nothing after that
	// reads it.
	resume []byte

	// literal is the phrase the player put in quotes, kept back from the
	// sentence it was typed in so that PARSE 1 can have it.
	//
	// It is what talking to somebody is made of. DECIR "SIGUEME" is one line
	// holding two sentences for two different readers: the verb is the
	// player's, and the phrase is for whoever the verb hands it to. See
	// useLiteralSentence, daad_parser_sentences.c:272.
	literal string

	// indir carries what an INDIR condact left for the one after it.
	//
	// Bit 7 of an opcode makes the first operand indirect and there is nowhere
	// in the encoding to say the same of the second, so version 3 does it with
	// a condact: INDIR names a flag, and the interpreter writes that flag's
	// value over the second operand of whatever comes next. In a database that
	// is literally a poke into the process block, *(pPROC + 2) — see
	// do_INDIR, daad_condacts.c:2495. Here the condacts arrive decoded, so
	// what the poke would have changed is held until the next one runs.
	indir struct {
		pending bool
		value   byte
	}
	// spanish is what the database was built for, which decides how an
	// object's article is read out. See objectName.
	spanish bool

	// picture is the last one the adventure asked for, and pictured whether it
	// ever asked. There is no screen here, but what it asked for is still worth
	// knowing: it is the only way a test can tell that the right illustration
	// goes with the right room. See the PICTURE condact.
	picture  byte
	pictured bool

	// pictures is which illustrations the release carries, and knowsPictures
	// whether anybody said. Told nothing, every picture is taken to exist,
	// which is what this did before there was any way to say otherwise. See
	// SetPictures and the PICTURE condact.
	pictures      map[byte]bool
	knowsPictures bool

	// glyphs is whether the console can draw the little pictures a "#g" run
	// puts in a sentence, asked once when the machine is built. See Glyph.
	glyphs bool

	// random is the dice, made on first use. It is the machine's own rather
	// than the package-level one so that a run can be repeated: an adventure
	// with a CHANCE in it gives a different game every time, and a test that
	// cannot ask for the same game twice is a test that fails on its own
	// schedule. See SetSeed and dice.
	random *rand.Rand
}

// texts is the four tables, read once.
type texts struct {
	system    []string
	messages  []string
	objects   []string
	locations []string
	// xmessages is not a table and is not read once: it is the .XMB whole, the
	// bytes as they sit in the file. There is no index in it and no count — a
	// condact names an offset and the text there ends where it ends — so there
	// is nothing to read in advance. See XMES, and Reader.XMessage.
	xmessages []byte
}

// New reads a database and gets it ready to run.
func New(r *ddbfile.Reader, console Console, watch Watcher) (*Machine, error) {
	if watch == nil {
		watch = NoWatcher{}
	}

	m := &Machine{db: r, console: console, watch: watch}

	// Asked once, because it cannot change: a console either has somewhere to
	// draw a glyph or it has not, and what it has decides whether the texts
	// come out marked or named. See Glyph.
	if screen, draws := console.(Illustrator); draws {
		m.glyphs = screen.Glyph()
	}

	// The one moment a watcher and a database are both in hand. Before this,
	// qrun has read its flags and not yet found its file.
	if namer, wants := watch.(CondactNamer); wants {
		namer.Names(m.condactName)
	}

	var err error

	if m.processes, err = r.Processes(); err != nil {
		return nil, fmt.Errorf("reading the processes: %w", err)
	}

	if m.conns, err = r.Connections(); err != nil {
		return nil, fmt.Errorf("reading the connections: %w", err)
	}

	if m.texts.system, err = r.SystemMessages(); err != nil {
		return nil, fmt.Errorf("reading the system messages: %w", err)
	}

	if m.texts.messages, err = r.Messages(); err != nil {
		return nil, fmt.Errorf("reading the messages: %w", err)
	}

	if m.texts.objects, err = r.ObjectTexts(); err != nil {
		return nil, fmt.Errorf("reading the object texts: %w", err)
	}

	if m.texts.locations, err = r.LocationTexts(); err != nil {
		return nil, fmt.Errorf("reading the location texts: %w", err)
	}

	objects, err := r.Objects()
	if err != nil {
		return nil, fmt.Errorf("reading the objects: %w", err)
	}

	m.objects = make([]object, len(objects))
	for i, o := range objects {
		m.objects[i] = object{
			location: o.InitialLocation, weight: o.Weight,
			container: o.Container, wearable: o.Wearable,
			attributes: packAttributes(o.Attributes),
			noun:       o.Noun, adjective: o.Adjective,
		}
	}

	m.vocab = r.Vocabulary()

	const spanish = 1

	m.spanish = r.Language() == spanish

	return m, nil
}

// condactName is what a trace calls an opcode, which is the database's own
// answer and not the catalogue's: a database of 1989 numbers its condacts
// differently, and Reader.Condact knows which table this one is read through.
//
// An opcode nothing knows keeps its number, because a trace of a database this
// cannot read is still the most useful thing on the screen at that moment.
func (m *Machine) condactName(opcode byte) string {
	if def, known := m.db.Condact(opcode); known && def.Name != "" {
		return def.Name
	}

	return fmt.Sprintf("op%d", opcode)
}

// Run starts the adventure and returns when it ends.
//
// What that means is the whole of the main loop, which in DAAD is four lines:
// clear the flags, empty the process stack, push process zero and run it. Every
// game loop a player would recognise is written in the database rather than
// here — see docs/DAAD_v2_v3_Research/07-daad-v3.md section 11.
func (m *Machine) Run() error {
	m.reset()

	// A game being carried on rather than started, which is what a player
	// reconnecting to a server is. After the reset, because the reset is what
	// decides the flags a fresh game begins with and this is replacing them.
	if m.resume != nil {
		position := m.resume
		m.resume = nil

		if err := m.restore(position); err != nil {
			return err
		}
	}

	// Turns that have gone round without the player saying anything. A RESTART
	// is how the loop asks for another go, and the one thing it cannot do is
	// ask forever: a turn that restarts without having read a line has changed
	// nothing that could make the next turn end differently.
	//
	// Left unguarded that is not a hang but a flood, because every one of those
	// turns prints the location first. One of them wrote 59 GB to a file that
	// had already been deleted, so nothing on disk showed it and only the
	// process holding it open did.
	spins := 0

	const spinLimit = 1000

	for !m.finished {
		before := m.inputs

		m.restart = false
		m.stack = m.stack[:0]
		m.push(0)

		if err := m.runStack(); err != nil {
			return err
		}

		// Only a RESTART asks for another turn of this loop. Anything else
		// that empties the stack has ended the game.
		if !m.restart {
			return nil
		}

		if m.inputs > before {
			spins = 0

			continue
		}

		if spins++; spins > spinLimit {
			return fmt.Errorf("the adventure restarted %d times without reading a line: "+
				"it is looping, and every turn of it prints", spins)
		}
	}

	return nil
}

// reset puts the machine where initFlags and initializePROC leave it.
func (m *Machine) reset() {
	m.flags = [256]byte{}
	m.stack = m.stack[:0]
	m.done, m.finished = false, false

	// A half-finished indirection belongs to the condact that was going to
	// consume it, and that condact is not going to run now. inputs is left
	// alone on purpose: it counts the player, not the game, and the loop's
	// guard against restarting forever needs it to carry across. The dice are
	// left alone too: a seed is asked for from outside and a RESTART is not a
	// reason to go back on it.
	m.indir.pending = false
	m.picture, m.pictured = 0, false

	// What the machine can do. Bit 7 is "there are graphics", which the
	// interpreters set for themselves at startup — flags[fGFlags] = 0b10000000
	// in gfxSetScreenModeFlags — and which an adventure reads to lay its
	// screen out. Here it is whether the console can draw a picture at all.
	//
	// It is not decoration. La Aventura Original opens with "PRINTAT 11 26",
	// then "LT 29 128" and "PRINTAT 11 39": the first column is where the
	// question mark goes on a machine with graphics and the second where it
	// goes on the eighty-column text screen of an ST or an IBM, which are the
	// only two that leave the bit clear. Said nothing, every console got the
	// second.
	m.flags[FlagGraphics] = 0
	if _, draws := m.console.(Illustrator); draws {
		m.flags[FlagGraphics] = graphicsAvailable
	}
}

// graphicsAvailable is bit 7 of flag 29.
const graphicsAvailable = 0x80

func (m *Machine) push(process int) {
	m.watch.Process(process, true)

	// Starting a process forgets whatever was done before it, so that an
	// ISDONE after a PROCESS answers about that process and nothing else.
	//
	// It is the whole use of the condact. The main loop of La Aventura
	// Original asks "PROCESS 5 / ISDONE / REDO": if the response tables
	// answered the player, go round for the next order, and if they did not,
	// fall through to trying it as a movement and then to saying "No puedes
	// hacerlo". With done left standing, the loop's own turn counter two
	// entries earlier — "PLUS 31 1", an action like any other — made ISDONE
	// true for ever, so the fall-through never happened and every order the
	// tables had no answer for was met with silence.
	//
	// Four interpreters of the five clear it here: PCDAAD at condacts.pas:1375
	// and msx2daad at the foot of pushPROC, daad_condacts.c:126, with jDAAD
	// and ZXDAAD128 beside them. NextDAAD is the odd one and is odd on
	// purpose. Popping leaves it alone in all of them, which is what carries
	// the subprocess's answer back out. See
	// docs/DAAD_v2_v3_Research/05-flujo-ejecucion.md section 3.
	m.done = false

	// Entry -1 and not 0: the first thing the process does is step forward to
	// an entry that matches, and it has to be able to land on entry zero.
	m.stack = append(m.stack, frame{
		process: process, entry: -1, condact: 0,
		doallEntry: -1, doallCondact: -1,
	})
}

func (m *Machine) pop() {
	if len(m.stack) == 0 {
		return
	}

	m.watch.Process(m.top().process, false)
	m.stack = m.stack[:len(m.stack)-1]
}

func (m *Machine) top() *frame { return &m.stack[len(m.stack)-1] }

// holds says whether f is still the frame on top.
//
// It cannot be a comparison against top(), because the thing it is asked about
// is a condact having changed the stack, and one of the ways it can change it
// is to empty it: the outermost process is allowed to return. La Aventura
// Original's second part does exactly that on its first turn, and asking for
// the frame afterwards read off the end of the slice and crashed.
func (m *Machine) holds(f *frame) bool {
	return len(m.stack) > 0 && m.top() == f
}

// dice is the machine's randomness, made on first use.
//
// Lazily rather than in New, because half the tests in this package build a
// Machine by hand with the two or three fields they are about — which is the
// right way to test a condact — and a nil generator would turn the first
// CHANCE any of them reached into a crash a long way from its cause.
func (m *Machine) dice() *rand.Rand {
	if m.random == nil {
		m.random = newDice(time.Now().UnixNano())
	}

	return m.random
}

// newDice is where a generator comes from, in one place so that the seeded and
// the unseeded kind cannot drift apart. See SetSeed.
//
//nolint:gosec // a game's dice, not cryptography
func newDice(seed int64) *rand.Rand { return rand.New(rand.NewSource(seed)) }

// setFlag is the only way a flag changes, so that a watcher sees every one.
func (m *Machine) setFlag(number int, value byte) {
	was := m.flags[number&0xFF]
	m.flags[number&0xFF] = value

	if was != value {
		m.watch.Flag(number&0xFF, was, value)
	}
}

// move is the only way an object changes place, for the same reason.
//
// Being sent "here" is resolved to the room the player is in, which is what
// makes it a place at all. 255 is not somewhere an object can be: it is the
// word for wherever the player is standing, and what gets left on that floor
// holds the room's own number — which is what at says, in so many words, two
// functions down. CREATE is the same movement with the flag written out, and
// PLACE with a 255 is the same thing said shorter.
//
// Resolving it here rather than in each condact is what closes it: PLACE, PUTO
// and SWAP are the three that can carry a 255 in from an operand and all three
// come through here. And it holds itself up — nothing stores a 255, so nothing
// can read one back.
//
// Both references store the 255 as it comes. msx2daad does
// (_internal_placeObject, daad_condacts.c:879) and NextDAAD calls it runtime
// error 2 outright, "object sent to location 255". Either way the object lands
// in a room that does not exist, where listObjects will not name it and get
// will not pick it up. The interpreter of 1989 cannot have done that: the
// second part of La Aventura Original leaves the dwarf's axe with "PLACE 14
// 255" so that the player can throw it back at him, and if that never worked
// the whole of its CARRIED 14 branch — a fifty-fifty, a latch and a count of
// dead dwarves — was dead code the day it shipped. Three adventures of the
// five use the idiom, thirteen times between them.
func (m *Machine) move(object int, to byte) {
	if object < 0 || object >= len(m.objects) {
		return
	}

	if to == LocHere {
		to = m.flags[FlagPlayer]
	}

	from := m.objects[object].location
	m.objects[object].location = to

	if from == to {
		return
	}

	m.watch.Moved(object, from, to)

	// Flag 1 is how many things the player is holding, and it is kept here
	// because here is the one place every object that moves passes through.
	//
	// It used to be kept by get, drop, dropAll and remove and by nobody else,
	// so CREATE, DESTROY, PLACE and PUTO left it as they found it: destroying
	// something the player was carrying left the count one too high, and from
	// then on the carrying limit was wrong by that much for the rest of the
	// game. The reference keeps it in _internal_placeObject
	// (daad_condacts.c:879-884), which is the same idea in the same place.
	//
	// It differs in that the reference adds and subtracts one and this counts
	// again. Counting is what carrying() exists for and what the other four
	// already did; what it buys is that a flag knocked out of step by anything
	// at all — an adventure writing to it, a condact nobody has written yet —
	// comes back into step at the next move rather than staying wrong.
	if from == LocCarried || to == LocCarried {
		m.setFlag(FlagCarried, byte(m.carrying()))
	}
}
