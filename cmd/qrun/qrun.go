// Command qrun plays a DAAD database on a screen.
//
// It is an interpreter rather than an emulator: there is no Spectrum behind
// it, only the adventure. What it runs is a database any of the compilers
// writes, and what it draws is the adventure's own screen — a window for the
// text, a window for the picture, a prompt.
//
// Running scripts is qtest's, and they were one command for a while. They are
// two jobs, the way qdaad and qpack are: this one owns a terminal and a
// drawing loop and belongs to a person, and the other is a batch tool whose
// whole output is a report and an exit code. The split is what let this stop
// deciding whether there was anybody on the other end of it.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/pack"
	"github.com/jorgefuertes/QDAAD/internal/screen"
	"github.com/jorgefuertes/QDAAD/internal/session"
	"github.com/jorgefuertes/QDAAD/internal/version"
	"github.com/jorgefuertes/QDAAD/internal/vm"
	"github.com/urfave/cli/v3"
)

func main() {
	if err := command().Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// command is what the flags and the action are, built apart from main so that
// a test can run the whole of it the way a person does.
func command() *cli.Command {
	return &cli.Command{
		Version: version.Version,
		Name:    "qrun",
		Usage:   "play a DAAD database on a screen",
		Description: "The adventure is drawn on the terminal and played from the keyboard, " +
			"inside a frame that says where the machine's screen ends.\n\n" +
			"How big a terminal it wants is the adventure's own and not a number " +
			"picked here: the machine it was built for, plus the two columns and " +
			"two rows the frame costs. One built for a Spectrum wants 44 by 26 and " +
			"one built for a PCW 92 by 34. Below that it says so and waits until " +
			"the window is made bigger, or until Ctrl+C.\n\n" +
			"To play a script instead of playing yourself, that is qtest.",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "input",
				Aliases:  []string{"i"},
				Required: true,
				Usage: "The adventure to play: a " + pack.QDBSuffix + " file, which is " +
					"what qpack -f qrun writes. One file for the lot — the database, " +
					"the texts kept outside it, the drawings and the cover — and the " +
					"only thing this reads.",
			},
			&cli.BoolFlag{
				Name: "info",
				Usage: "Print what the adventure file says about itself and stop: " +
					"the title, who wrote it, which part it is and which version of " +
					"these tools built it. Nothing is unpacked to answer it.",
			},
		},
		Action: run,
	}
}

func run(_ context.Context, cmd *cli.Command) error {
	if cmd.Bool("info") {
		head, err := session.Head(cmd.String("input"))
		if err != nil {
			return err
		}

		fmt.Println(head)

		return nil
	}

	adventure, err := session.Open(cmd.String("input"))
	if err != nil {
		return err
	}

	s := screen.New()
	s.Drawings(adventure.Files)

	// And where a saved position goes: a folder beside the file the adventure
	// came out of, so that the two travel together.
	s.Saves(cmd.String("input"))

	// The screen the release opens on, where it carries one. See
	// screen.CoverFor for why it is held rather than loaded behind.
	cover, err := screen.ReadCover(adventure.Files)
	if err != nil {
		return err
	}

	s.Cover(cover)

	// The screen of the machine this was built for, which is what the
	// adventure's windows are written against. See screen.Screen.Machine.
	machine := arch.Machine(adventure.Database.Machine())
	if rows, cols, known := machine.TextSize(); known {
		pixels, _ := machine.ScreenPixels()
		s.Machine(rows, cols, pixels)

		// And the font, for the drawings its texts print in the middle of a
		// sentence. As wide as a character of that machine, which is its
		// screen over the columns it holds — six on a Spectrum, eight on an
		// Amstrad — because a drawing is a character and sits in one cell.
		s.Charset(adventure.Files[pack.QRunCharsetName], pixels/cols)
	}

	return s.Play(func(c vm.Console) error {
		return play(adventure, c)
	})
}

// play builds the machine and runs it on the screen.
func play(adventure *session.Release, c vm.Console) error {
	// No watcher. A trace is qtest's: this is a player, and the one terminal
	// there is belongs to the drawing.
	machine, err := vm.New(adventure.Database, c, nil)
	if err != nil {
		return err
	}

	machine.SetXMessages(adventure.XMessages)

	// Which drawings the adventure carries, so that a PICTURE naming one it
	// has not got fails the way it does on a machine: the entry is abandoned,
	// and with it the paragraph that entry was going to print.
	machine.SetPictures(adventure.Pictures())

	return machine.Run()
}
