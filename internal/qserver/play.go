package qserver

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/jorgefuertes/QDAAD/internal/catalogue"
	"github.com/jorgefuertes/QDAAD/internal/ddbfile"
	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/pack"
	"github.com/jorgefuertes/QDAAD/internal/qserver/tui"
	"github.com/jorgefuertes/QDAAD/internal/screen"
	"github.com/jorgefuertes/QDAAD/internal/session"
	"github.com/jorgefuertes/QDAAD/internal/vm"
)

// Playing one adventure, which is the same six calls qrun makes.
//
// Deliberately the same. qrun opens a release, hands the screen its drawings,
// its cover and its machine, and starts a machine on it; so does this. The
// only differences are where the saved games go and that it happens inside a
// loop instead of once.

// lobby is what a player does from the moment there is a screen until they go:
// choose a language, sign in, and then pick and play adventures until they
// have had enough.
//
// This runs on the goroutine Play gives it, inside the one Bubble Tea program
// the session owns. Everything it draws goes through the screen, and the
// screen is the one at the far end of the connection.
func (p *conn) lobby(console vm.Console) error {
	term, drawable := console.(tui.Terminal)
	if !drawable {
		// Cannot happen with screen.Screen, which has all nine methods. It is
		// checked rather than asserted because an interface that is wrong at
		// runtime is a panic in somebody's session.
		return fmt.Errorf("this console cannot draw a menu")
	}

	cat := p.server.catalogue()

	lang, chose := tui.ChooseLanguage(term, cat.Languages())
	if !chose {
		return nil
	}

	player, in := tui.SignIn(term, p.server.store(), lang)
	if !in {
		tui.Goodbye(term, nil)

		return nil
	}

	p.named(player.Name)
	p.server.cfg.Log.Info("[#%d] %s signed in as %s", p.id, p.remote, player.Name)

	for {
		chosen, picked := tui.ChooseAdventure(term, cat, player)
		if !picked {
			tui.Goodbye(term, player)

			return nil
		}

		tui.Loading(term, player, chosen.Entry)

		if err := p.one(player, chosen.Entry); err != nil {
			// One adventure that will not open or will not run is not the end
			// of the session: the player goes back to the menu and can pick
			// another, and the log says what happened.
			p.server.cfg.Log.Error("[#%d] %s: %v", p.id, chosen.Entry.Path, err)

			term.Print("\n  " + err.Error() + "\n")
			console.AnyKey()
		}
	}
}

// drawnWith is how this player's terminal turned out to draw pictures, for
// the log.
//
// It is the first thing to look at when somebody says the drawings are
// missing. Half blocks paint two coloured squares in a cell: a room survives
// that and the little drawings a text prints do not, because each of those is
// one cell and there is nothing a pair of squares can make of it. Kitty
// graphics, iTerm2 and sixel all draw them properly.
//
// A terminal that has not answered yet says so rather than being reported as
// half blocks, which would be a guess written down as a fact.
func (p *conn) drawnWith() string {
	protocol, said := p.screen.DrawsWith()
	if !said {
		return "nothing yet; the terminal has not answered"
	}

	switch protocol {
	case tea.ImageProtocolKitty:
		return "kitty graphics"
	case tea.ImageProtocolITerm2:
		return "iTerm2 inline images"
	case tea.ImageProtocolSixel:
		return "sixel"
	case tea.ImageProtocolHalfBlocks:
		return "half blocks, so the drawings in texts will be boxes"
	default:
		return fmt.Sprintf("image protocol %d", protocol)
	}
}

// quitWord is the order this adventure ends on, taken from its own
// vocabulary, or nothing where it has none of them.
//
// Asked of the database rather than assumed, because the word is the
// adventure's and not ours. The candidates are the ones DAAD's own templates
// use — FIN in the Spanish one, QUIT and END in the English — and an
// adventure that knows none of them gets nothing, which leaves Ctrl+C meaning
// quit. Sending a word the parser does not have would print "I do not
// understand" at somebody who asked to leave.
//
// The verb's number is not checked against the tables, and could not usefully
// be: which condact a verb reaches is the adventure's own processes, and an
// author who wired FIN to something else wired it there on purpose.
func quitWord(release *session.Release) string {
	words := map[string]bool{}

	for _, entry := range release.Database.Vocabulary() {
		// Verbs only. The same letters can be a noun elsewhere in the table
		// and a noun on its own is not an order.
		if entry.Kind == ddbfile.KindVerb {
			words[strings.ToUpper(entry.Word)] = true
		}
	}

	for _, candidate := range []string{"FIN", "QUIT", "END"} {
		if words[candidate] {
			return candidate
		}
	}

	return ""
}

// one opens an adventure and plays it to its end.
//
// The end is the adventure finishing, the player quitting it, or the player
// leaving altogether — and the first two come back here while the third does
// not, because the screen is gone and everything that waits on it says so.
func (p *conn) one(player *tui.Player, entry *catalogue.Entry) error {
	release, err := session.Open(entry.Path)
	if err != nil {
		return err
	}

	// What the release carries, the way qrun hands it over: the drawings by
	// name, the cover, and the machine's own screen.
	p.screen.Drawings(release.Files)

	// The screen it opens on, where it carries one. A release without a cover
	// is the usual case and ReadCover says so by giving back nothing.
	cover, err := screen.ReadCover(release.Files)
	if err != nil {
		return err
	}

	p.screen.Cover(cover)

	machine := arch.Machine(release.Database.Machine())

	if rows, cols, known := machine.TextSize(); known {
		pixels, _ := machine.ScreenPixels()
		p.screen.Machine(rows, cols, pixels)

		if font, carried := release.Files[pack.QRunCharsetName]; carried && cols > 0 {
			p.screen.Charset(font, pixels/cols)
		}
	}

	// And put back afterwards, whatever happens, so that the menu is drawn on
	// the terminal's own screen and not on the last machine's. Without this a
	// player who leaves a Spectrum game picks their next adventure inside a
	// 42-column box.
	defer p.screen.Machine(0, 0, 0)

	// What Ctrl+C means while this adventure is up: the order that ends it,
	// so that the game is left the way it expects to be left rather than by
	// the connection going away. Put back to nothing afterwards, where Ctrl+C
	// is the menu's to read.
	p.screen.Interrupt(quitWord(release))

	defer p.screen.Interrupt("")

	// The screen with its saved games in the database rather than in a folder
	// beside a file. It is what vm is handed, and vm finds the five methods of
	// a Store on it the same way it would find them on the screen.
	keep := newKeeper(p.screen, p.server.store(), player.Name, entry.Key().String(),
		fmt.Sprintf("session-%d", p.id))
	defer keep.stop()

	// No watcher: a trace is qtest's, the same way qrun passes none.
	machineVM, err := vm.New(release.Database, keep, nil)
	if err != nil {
		return err
	}

	machineVM.SetXMessages(release.XMessages)
	machineVM.SetPictures(release.Pictures())

	carried := p.carryOn(machineVM, keep, player, entry)

	p.server.cfg.Log.Info("[#%d] %s started %s, part %d, on a %s, drawing with %s%s",
		p.id, player.Name, entry.Work, entry.Part, entry.Port(), p.drawnWith(), carried)

	if err := machineVM.Run(); err != nil {
		return err
	}

	keep.stop()

	if said, wrong := keep.Trouble(); wrong {
		// Said once, at the end, rather than on every turn. A database that
		// will not take a position will not take the next one either, and a
		// player told so forty times learns nothing the first time did not
		// tell them.
		p.server.cfg.Log.Error("[#%d] %s: the game could not be saved: %s",
			p.id, player.Name, said)
	}

	// A game that was taken over by another connection ends here, and the
	// player is told why: without a word, a game that stopped at a prompt for
	// no visible reason is a game that looks broken.
	if keep.Lost() {
		p.server.cfg.Log.Info("[#%d] %s: another connection took %s over",
			p.id, player.Name, entry.Work)

		if term, drawable := any(p.screen).(tui.Terminal); drawable {
			tui.TakenOver(term, player)
		}

		return nil
	}

	p.server.cfg.Log.Info("[#%d] %s finished with %s, part %d after %d turns",
		p.id, player.Name, entry.Work, entry.Part, keep.turns.Load())

	return nil
}

// carryOn hands the machine the position this player was last at, where there
// is one and it still fits.
//
// What comes back is a phrase for the log, which is all the caller wants: the
// player is told by the adventure itself, which draws the room they are in as
// its first turn.
//
// A position that no longer fits is one whose adventure was rebuilt with a
// different number of objects. It is put aside rather than destroyed — a
// player who has to start again should not also lose the bytes — and the game
// begins from the beginning.
func (p *conn) carryOn(machine *vm.Machine, keep *keeper,
	player *tui.Player, entry *catalogue.Entry,
) string {
	position, found := keep.Resume()
	if !found {
		return ", a new game"
	}

	// Whether it fits is the machine's to say, and it says it by refusing:
	// vm.restore counts the objects and names both counts. Asked here rather
	// than after Run so that the refusal does not come back as a failed game.
	if objects := len(position) - 257; objects != machine.Objects() {
		why := fmt.Sprintf("rebuilt with %d objects and the position has %d",
			machine.Objects(), objects)

		p.server.cfg.Log.Warning("[#%d] %s: %s was %s, so the saved game was put aside",
			p.id, player.Name, entry.Work, why)

		if err := keep.Forget(why); err != nil {
			p.server.cfg.Log.Error("[#%d] the stale position could not be put aside: %v", p.id, err)
		}

		return ", starting again because the adventure was rebuilt"
	}

	machine.Continue(position)

	return ", carried on"
}
