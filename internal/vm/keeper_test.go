package vm_test

import (
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/vm"
	"github.com/stretchr/testify/require"
)

// following is a console that wants the position kept as the game goes, which
// is what a server is: a player who is cut off should come back where they
// were.
type following struct {
	script

	kept [][]byte
	// asked is every line the machine read, and turns the ones that were the
	// top of a turn. The two differ by exactly the reads that are not turns,
	// which is what this is here to show.
	asked []string
	turns int
	// atTurn marks, for each line read, whether a position was kept just
	// before it.
	atTurn []bool

	keeping bool
}

func newFollowing(lines ...string) *following {
	return &following{script: script{lines: lines}}
}

func (f *following) Keep(position []byte) {
	f.turns++
	f.keeping = true

	// Copied, because the bytes are the machine's own and it says so.
	f.kept = append(f.kept, append([]byte(nil), position...))
}

// Input notes what was read and whether a Keep came immediately before it,
// which is how a test can say which reads were turns.
func (f *following) Input() (string, bool) {
	line, more := f.script.Input()

	if more {
		f.asked = append(f.asked, line)
		f.atTurn = append(f.atTurn, f.keeping)
	}

	f.keeping = false

	return line, more
}

// The position is kept at the top of every turn, and at no other time.
//
// The "no other time" is the half that is worth testing. A console sees Input
// for three different things — an order, the yes or no of a QUIT, and the
// filename a SAVE asks for — and cannot tell them apart, so an autosave hung
// off Input would fire on all three. waitForLine is only reached from the
// condact that reads an order, which is what makes it the turn boundary.
func TestThePositionIsKeptAtTheTopOfEveryTurnAndNowhereElse(t *testing.T) {
	// Orders, then a SAVE with the filename it asks for, then QUIT and the yes
	// it asks for. The filename and the yes are read through the same Input as
	// the orders and are the two that must not count.
	player := newFollowing("mirar", "mirar", "sv", "unapartida", "fin", "s")

	playWith(t, savingSource(t), player)

	// Said as what it is, line by line, rather than as a number: the count on
	// its own would pass for the wrong reason the day the adventure asks one
	// more question.
	turns := map[string]bool{}
	for i, line := range player.asked {
		turns[line] = turns[line] || player.atTurn[i]
	}

	require.True(t, turns["mirar"], "an order is the top of a turn")
	require.True(t, turns["sv"], "so is the order that starts a SAVE")
	require.True(t, turns["fin"], "and the one that ends the game")

	// The yes a QUIT asks for is read through the same Input as an order and
	// is not one. It is the case an autosave hung off Input would get wrong,
	// and the reason the hook is in waitForLine instead.
	require.False(t, turns["s"],
		"the yes a QUIT asks for was taken for a turn")

	// So there are fewer positions than lines read.
	require.Less(t, len(player.kept), len(player.asked),
		"every line read was treated as a turn, which is what Input would have given")

	// And every one of them is a position: the flags, a count, and a location
	// apiece. The template has one object.
	for i, position := range player.kept {
		require.Len(t, position, 256+1+1, "position %d", i)
	}
}

// A console that does not want them is not asked, which is what keeps a
// walkthrough from paying for a feature it has no use for.
func TestAConsoleThatKeepsNothingIsNotAsked(t *testing.T) {
	// script alone has no Keep, so the assertion in waitForLine never fires.
	// That the adventure plays through at all is the test.
	said := transcript(t, templateSource(t), "mirar", "fin", "s")

	require.NotEmpty(t, said)
}

// A game that is continued begins where it was left rather than at the start.
//
// This is what a player reconnecting to a server gets. It is LOAD without the
// asking: the same restore, applied before the first turn instead of during
// one.
func TestAGameThatIsContinuedBeginsWhereItWasLeft(t *testing.T) {
	// Play far enough to have a position that is not the starting one, and
	// keep the last of them.
	first := newFollowing("coger todo", "mirar", "fin", "s")
	playWith(t, savingSource(t), first)

	require.NotEmpty(t, first.kept)

	position := first.kept[len(first.kept)-1]

	// A fresh machine, told to carry on from it.
	second := newFollowing("mirar", "fin", "s")

	machine := machineFor(t, savingSource(t), second)
	machine.Continue(position)

	require.NoError(t, machine.Run())

	// What it began with is what the other one ended with.
	require.NotEmpty(t, second.kept)
	require.Equal(t, position, second.kept[0],
		"the first turn of the continued game is not the position it was given")
}

// An adventure rebuilt with a different number of objects says so rather than
// restoring half a game.
//
// The flags would be this game's and the objects the last one's, which is a
// state no adventure was ever in. The message names both counts, because what
// a player needs to hear is that their game belongs to another build.
func TestAnAdventureRebuiltWithMoreObjectsSaysSo(t *testing.T) {
	player := newFollowing("mirar", "fin", "s")

	machine := machineFor(t, savingSource(t), player)

	// A position of an adventure with forty objects, which this one is not.
	position := make([]byte, 256+1+40)
	position[256] = 40

	machine.Continue(position)

	err := machine.Run()
	require.ErrorContains(t, err, "40 objects")
	require.ErrorContains(t, err, "this one has 1")
}

// And one that is not a position at all is refused as that.
func TestSomethingThatIsNotAPosition(t *testing.T) {
	player := newFollowing("mirar", "fin", "s")

	machine := machineFor(t, savingSource(t), player)
	machine.Continue([]byte("not a position"))

	require.ErrorContains(t, machine.Run(), "not a saved position")
}

// Flag 29 is what the machine can do and not what the game was doing, so a
// position does not carry it from one console to another.
//
// A game saved where there are pictures and carried on where there are none
// would arrive with the graphics bit set, and the adventure would lay its
// screen out for a machine it is not on: La Aventura Original puts its text
// in a window under a picture that is never going to be drawn.
func TestTheGraphicsFlagIsTheConsolesAndNotTheGames(t *testing.T) {
	// A console that draws, playing far enough to keep a position.
	drawing := &illustrating{following: newFollowing("mirar", "fin", "s")}
	playWith(t, savingSource(t), drawing)

	require.NotEmpty(t, drawing.kept)
	require.NotZero(t, drawing.kept[0][vm.FlagGraphics],
		"a console that draws should have set the bit in the first place")

	// The same position carried on where nothing can be drawn.
	plain := newFollowing("mirar", "fin", "s")

	machine := machineFor(t, savingSource(t), plain)
	machine.Continue(drawing.kept[len(drawing.kept)-1])

	require.NoError(t, machine.Run())
	require.NotEmpty(t, plain.kept)
	require.Zero(t, plain.kept[0][vm.FlagGraphics],
		"the restored position brought a graphics bit from another console")
}

// illustrating is a following console that can also draw, for the flag 29 test.
type illustrating struct {
	*following
}

func (i *illustrating) Picture(int) {}
func (i *illustrating) Glyph() bool { return false }
