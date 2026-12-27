package qserver

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/jorgefuertes/QDAAD/internal/catalogue"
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

	// No watcher: a trace is qtest's, the same way qrun passes none.
	machineVM, err := vm.New(release.Database, p.screen, nil)
	if err != nil {
		return err
	}

	machineVM.SetXMessages(release.XMessages)
	machineVM.SetPictures(release.Pictures())

	p.server.cfg.Log.Info("[#%d] %s started %s, part %d, on a %s, drawing with %s",
		p.id, player.Name, entry.Work, entry.Part, entry.Port(), p.drawnWith())

	if err := machineVM.Run(); err != nil {
		return err
	}

	p.server.cfg.Log.Info("[#%d] %s finished with %s, part %d",
		p.id, player.Name, entry.Work, entry.Part)

	return nil
}
