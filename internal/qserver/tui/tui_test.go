package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/catalogue"
	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/pack"
	"github.com/jorgefuertes/QDAAD/internal/qserver/store"
	"github.com/stretchr/testify/require"
)

func newStore(t *testing.T) store.Store {
	t.Helper()

	s, err := store.Open(filepath.Join(t.TempDir(), "qserver.db"))
	require.NoError(t, err)

	t.Cleanup(func() { require.NoError(t, s.Close()) })

	return s
}

// A heading is a title with a line under it that is as long as the title, in
// characters and not in bytes.
//
// "La Aventura Original" has no accent in it and "Información" does, and a rule
// drawn by counting bytes is a rule that overhangs by one per accent — on a
// screen of fixed-width characters, visibly.
func TestAHeadingIsUnderlinedToItsOwnWidth(t *testing.T) {
	f := newFake()
	m := newMenu(f, language.LanguageSpanish)

	m.heading("Información")

	// The clear is a form feed in the transcript, so the first line carries it.
	lines := strings.Split(strings.TrimRight(f.transcript(), "\n"), "\n")
	require.Len(t, lines, 3, "a blank, the title and the rule: %q", f.transcript())

	title := strings.TrimSpace(lines[1])
	rule := strings.TrimSpace(lines[2])

	require.Equal(t, "Información", title)
	require.Equal(t, strings.Repeat("-", 11), rule, "eleven characters, eleven hyphens")
	require.Equal(t, len([]rune(title)), len([]rune(rule)))
	require.Equal(t, 1, f.cleared, "a heading clears the screen it is at the top of")
}

// A menu takes the whole screen back before it clears it.
//
// What comes before one is an adventure, and an adventure arranges the screen
// to suit itself: La Aventura Original plays in a window of six lines at the
// foot, under its picture. DAAD's CLS clears the window that is current and
// nothing else, so a menu that only cleared would be drawn into that box with
// the room the player just left still above it.
func TestAMenuTakesTheWholeScreenBackBeforeClearingIt(t *testing.T) {
	f := newFake()
	f.width, f.height = 96, 38

	// What an adventure leaves behind: a small window, somewhere down the
	// screen, that is not window nought.
	f.Window(1)
	f.WinAt(18, 1)
	f.WinSize(6, 40)

	m := newMenu(f, language.LanguageSpanish)
	m.heading("Una Obra")

	require.Equal(t, 0, f.window, "the menu is drawn in window nought")
	require.Equal(t, [2]int{0, 0}, f.winAt, "at the top left")
	require.Equal(t, [2]int{38, 96}, f.winSize, "and as big as the terminal")

	// The order matters: the window has to be the whole screen before the
	// clear, or the clear only takes the adventure's box.
	said := f.transcript()
	require.Contains(t, said, "\f", "it should have cleared")
	require.Equal(t, 1, f.cleared)
}

// A choice is made by its number, and anything that is not one of them is said
// and asked again rather than taken for something.
func TestWhatIsNotAChoiceIsSaidAndAskedAgain(t *testing.T) {
	f := newFake("qué", "99", "0", "-1", "2")
	m := newMenu(f, language.LanguageSpanish)

	chosen := m.ask("Elija", []choice{{label: "Uno"}, {label: "Dos"}})

	require.Equal(t, 1, chosen, "the fifth answer is the second choice")
	require.Equal(t, 4, strings.Count(f.transcript(), m.t.notAnOption),
		"each of the four wrong answers should have been answered")
	f.used(t)
}

// The choices that are not in the list are picked by a letter, so that "back"
// does not move when the list above it changes length.
func TestTheWayBackIsALetterAndNotANumber(t *testing.T) {
	f := newFake("b")
	m := newMenu(f, language.LanguageSpanish)

	chosen := m.ask("Elija", []choice{{label: "Uno"}}, m.t.back, m.t.quit)

	which, isExtra := extra(chosen)
	require.True(t, isExtra)
	require.Equal(t, 0, which, "b is the first extra, which is Volver")

	// And the second, by its own letter, in either case.
	f = newFake("Q")
	m = newMenu(f, language.LanguageSpanish)

	which, isExtra = extra(m.ask("Elija", []choice{{label: "Uno"}}, m.t.back, m.t.quit))
	require.True(t, isExtra)
	require.Equal(t, 1, which, "q is the second extra, which is Salir")
}

// A player who disconnects mid-question is a player who disconnected, and
// every screen has to come back rather than ask again for ever.
func TestAPlayerWhoGoesAwayMidQuestion(t *testing.T) {
	f := newFake() // no answers at all

	m := newMenu(f, language.LanguageSpanish)
	require.Equal(t, chosenGone, m.ask("Elija", []choice{{label: "Uno"}}))

	_, in := SignIn(newFake(), newStore(t), language.LanguageSpanish)
	require.False(t, in)

	_, in = SignIn(newFake("1"), newStore(t), language.LanguageSpanish)
	require.False(t, in, "it asked for a name and nobody was there")
}

// Signing up and then signing in, which is the whole of what a new player does.
func TestSigningUpAndThenIn(t *testing.T) {
	db := newStore(t)

	// Sign up: the second choice, a name, a password twice, an address.
	f := newFake("2", "Queru", "ábrete-sésamo", "ábrete-sésamo", "jorge@example.com")

	player, in := SignIn(f, db, language.LanguageSpanish)
	require.True(t, in, "the sign-up should have gone through: %s", f.last())
	require.Equal(t, "Queru", player.Name)
	require.Equal(t, language.LanguageSpanish, player.Language)
	f.used(t)

	// The password was never drawn where it was typed.
	require.NotContains(t, f.transcript(), "ábrete-sésamo")
	require.Contains(t, f.transcript(), strings.Repeat("*", 13))

	// And the address was, because it is not a secret and a player should be
	// able to see they typed it right.
	require.Contains(t, f.transcript(), "jorge@example.com")

	// Now sign in with it.
	again := newFake("1", "queru", "ábrete-sésamo")

	player, in = SignIn(again, db, language.LanguageSpanish)
	require.True(t, in, "%s", again.last())
	require.Equal(t, "Queru", player.Name, "the name they signed up with, not what they typed")
	again.used(t)
}

// A wrong password says the same thing as a name that is not here, because
// telling them apart is how somebody finds out who has an account.
func TestAWrongPasswordAndAnUnknownNameLookTheSame(t *testing.T) {
	db := newStore(t)

	_, err := db.CreateUser("Queru", "", "ábrete-sésamo")
	require.NoError(t, err)

	wrong := newFake("1", "queru", "no-es-esa")
	_, in := SignIn(wrong, db, language.LanguageSpanish)
	require.False(t, in)

	unknown := newFake("1", "nadie", "no-es-esa")
	_, in = SignIn(unknown, db, language.LanguageSpanish)
	require.False(t, in)

	// The same sentence, and neither says whether the account exists.
	said := texts[language.LanguageSpanish].wrong
	require.Contains(t, wrong.transcript(), said)
	require.Contains(t, unknown.transcript(), said)
	require.NotContains(t, unknown.transcript(), "nadie no")
}

// A sign-up that is refused says why in words a player can act on, and asks
// again rather than ending the session.
func TestASignUpThatIsRefusedSaysWhy(t *testing.T) {
	db := newStore(t)

	_, err := db.CreateUser("Queru", "", "ábrete-sésamo")
	require.NoError(t, err)

	// A name somebody has.
	taken := newFake("2", "queru")
	_, in := SignIn(taken, db, language.LanguageSpanish)
	require.False(t, in)
	require.Contains(t, taken.transcript(), texts[language.LanguageSpanish].taken)

	// A name that is not one. The reason is the store's own and reads as a
	// sentence: three to twenty-four characters.
	short := newFake("2", "ab")
	_, in = SignIn(short, db, language.LanguageSpanish)
	require.False(t, in)
	require.Contains(t, short.transcript(), "24")

	// Two passwords that are not the same.
	mismatch := newFake("2", "Alguien", "ábrete-sésamo", "ábrete-sesamo")
	_, in = SignIn(mismatch, db, language.LanguageSpanish)
	require.False(t, in)
	require.Contains(t, mismatch.transcript(), texts[language.LanguageSpanish].noMatch)

	// A password too short to be one.
	weak := newFake("2", "Alguien", "corta")
	_, in = SignIn(weak, db, language.LanguageSpanish)
	require.False(t, in)
	require.Contains(t, weak.transcript(), "8")
}

// One language is not a question, and two are asked in both.
func TestChoosingALanguage(t *testing.T) {
	// One: nothing is asked and nothing is drawn.
	f := newFake()

	got, ok := ChooseLanguage(f, []language.Language{language.LanguageEnglish})
	require.True(t, ok)
	require.Equal(t, language.LanguageEnglish, got)
	require.Empty(t, f.transcript())

	// Two: asked in both, because the player has not said which they read.
	both := newFake("2")

	got, ok = ChooseLanguage(both, []language.Language{
		language.LanguageSpanish, language.LanguageEnglish,
	})
	require.True(t, ok)
	require.Equal(t, language.LanguageEnglish, got)
	require.Contains(t, both.transcript(), "Idioma / Language")
	require.Contains(t, both.transcript(), "Español")
	require.Contains(t, both.transcript(), "English")

	// None: said, rather than a server that silently has nothing.
	empty := newFake()
	_, ok = ChooseLanguage(empty, nil)
	require.False(t, ok)
	require.Contains(t, empty.transcript(), texts[language.LanguageSpanish].nothingHere)
	require.Equal(t, 1, empty.keys, "it waits for the player to have read it")
}

// Picking an adventure out of the catalogue: a work, a machine, a part.
func TestPickingAnAdventure(t *testing.T) {
	cat := catalogueOf(t,
		adventure{
			work: "la-aventura-original", title: "La Aventura Original I: La Búsqueda",
			part: 1, parts: 2, machine: arch.ZX, sub: "plus3",
		},
		adventure{
			work: "la-aventura-original", title: "La Aventura Original II: El Encuentro",
			part: 2, parts: 2, machine: arch.ZX, sub: "plus3",
		},
		adventure{
			work: "la-aventura-original", title: "La Aventura Original I: La Búsqueda",
			part: 1, parts: 2, machine: arch.AMIGA,
		},
	)

	player := &Player{Name: "Queru", Language: language.LanguageSpanish}

	// One work, so no question about that. Two machines, then two parts.
	f := newFake("2", "2")
	f.width, f.height = 120, 50

	chosen, ok := ChooseAdventure(f, cat, player)
	require.True(t, ok, "%s", f.last())
	require.Equal(t, 2, chosen.Entry.Part)
	require.Equal(t, arch.ZX, chosen.Entry.Machine)
	f.used(t)

	// The machines are offered by name, in order.
	require.Contains(t, f.transcript(), "AMIGA")
	require.Contains(t, f.transcript(), "ZX plus3")
}

// A machine whose screen will not fit in the player's window is shown and
// refused, with what it needs and what the window is.
//
// Shown rather than hidden: a player who knows the Spectrum edition exists and
// cannot see it has no way of finding out why.
func TestAMachineThatWillNotFitIsShownAndRefused(t *testing.T) {
	cat := catalogueOf(t,
		adventure{work: "w", title: "Una Obra", part: 1, parts: 1, machine: arch.PCW},
		adventure{work: "w", title: "Una Obra", part: 1, parts: 1, machine: arch.ZX, sub: "plus3"},
	)

	player := &Player{Name: "Queru", Language: language.LanguageSpanish}

	// A window the Spectrum fits in and the PCW does not: a +3 wants 46 by 26
	// and a PCW 94 by 34, frames and all.
	f := newFake("1", "2")
	f.width, f.height = 80, 30

	chosen, ok := ChooseAdventure(f, cat, player)
	require.True(t, ok, "%s", f.last())
	require.Equal(t, arch.ZX, chosen.Entry.Machine, "the one that fits")
	f.used(t)

	said := texts[language.LanguageSpanish]
	require.Contains(t, f.transcript(), said.tooSmall)
	require.Contains(t, f.transcript(), "94×34", "it says what the machine needs")
	require.Contains(t, f.transcript(), "80×30", "and what the window is")

	// And the one that fits is offered without a word about size.
	require.NotContains(t, f.transcript(), "ZX plus3  ("+said.tooSmall)
}

// The commonest window there is, 80 by 25, fits nothing at all — and that is
// said once, at the top, rather than one refusal at a time.
//
// Worth a test of its own because it is the case everybody meets first. A +3
// screen is 24 rows and a PC's is 25, and both want two more for the frame, so
// an unresized terminal is refused by one row and by two. A player who is told
// that only by picking each edition in turn has no way of knowing the answer is
// to drag the window bigger.
func TestTheCommonestWindowFitsNothingAndSaysSo(t *testing.T) {
	cat := catalogueOf(t,
		adventure{work: "w", title: "Una Obra", part: 1, parts: 1, machine: arch.ZX, sub: "plus3"},
		adventure{work: "w", title: "Una Obra", part: 1, parts: 1, machine: arch.PC, sub: "vga256"},
	)

	player := &Player{Name: "Queru", Language: language.LanguageSpanish}

	// Nothing fits, so the only way on is out. The player is not trapped:
	// "back" and "leave" are always there.
	f := newFake("q")
	f.width, f.height = 80, 25

	_, ok := ChooseAdventure(f, cat, player)
	require.False(t, ok)

	said := texts[language.LanguageSpanish]
	require.Contains(t, f.transcript(), said.noneFit, "it should say so before the list")
	require.Contains(t, f.transcript(), "necesita 46×26, su ventana es de 80×25")
	require.Contains(t, f.transcript(), "necesita 57×27, su ventana es de 80×25")

	// Both are still listed, because a player should be able to see what is
	// here before going away to make room for it.
	require.Contains(t, f.transcript(), "ZX plus3")
	require.Contains(t, f.transcript(), "PC vga256")

	// And one row more is enough for the Spectrum, which is the whole point of
	// saying what it needs.
	bigger := newFake("2")
	bigger.width, bigger.height = 80, 26

	chosen, ok := ChooseAdventure(bigger, cat, player)
	require.True(t, ok, "%s", bigger.last())
	require.Equal(t, arch.ZX, chosen.Entry.Machine)
	require.NotContains(t, bigger.transcript(), said.noneFit)
}

// adventure is one .qdb to write, for the catalogues these tests need.
type adventure struct {
	work, title string
	part, parts int
	machine     arch.Machine
	sub         string
}

func catalogueOf(t *testing.T, each ...adventure) *catalogue.Catalogue {
	t.Helper()

	dir := t.TempDir()

	for i, a := range each {
		release := pack.NewRelease(pack.File{Name: "a.qrun", Body: []byte("not a database")})

		file, err := pack.QDB(release, "a", pack.QDBAbout{
			Work: a.work, Title: a.title, Part: a.part, Parts: a.parts,
			Machine: a.machine, HasMachine: true, Subtarget: a.sub,
			Language: language.LanguageSpanish,
		})
		require.NoError(t, err)

		name := filepath.Join(dir, string(rune('a'+i))+".qdb")
		require.NoError(t, os.WriteFile(name, file, 0o600))
	}

	cat, problems, err := catalogue.Scan(dir, 0)
	require.NoError(t, err)
	require.Empty(t, problems)

	return cat
}
