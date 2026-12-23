// Command qtest plays .qtest scripts against a DAAD database.
//
// It is the other half of qrun, and they were one command for a while. The
// split is the one qdaad and qpack were given for the same reason: these are
// two jobs. One owns a terminal and a drawing loop and belongs to a person;
// this one is a batch tool whose whole output is a report and an exit code,
// and whose input is a script rather than a player.
//
// Nothing here draws. A script answers the adventure, so there is no console
// in this command at all — which is what the split bought: qrun stopped having
// to decide whether there was a person on the other end, and this stopped
// having to pretend there might be.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/jorgefuertes/QDAAD/internal/qtest"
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
		Version:     version.Version,
		Name:        "qtest",
		Usage:       "play .qtest scripts against a DAAD database",
		ArgsUsage:   "<script.qtest> [script.qtest...]",
		Description: testLanguage,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "input",
				Aliases: []string{"i"},
				Usage: "Database to play. Optional when every script names its own " +
					"with GAME; given here it wins over all of them.",
			},
			&cli.BoolFlag{
				Name: "show",
				Usage: "Print what the adventure says as well as what the steps did. " +
					"It is off by default because a test is about the steps.",
			},
			&cli.StringFlag{
				Name: "transcript",
				Usage: "Write everything the adventure said to this file. It is the first " +
					"thing to read when a step fails for a reason the report cannot show.",
			},
			&cli.IntFlag{
				Name: "seed",
				Usage: "Fix the dice, so that an adventure with a CHANCE or a RANDOM in it " +
					"plays the same game twice. It wins over a script's own SEED.",
			},
			&cli.StringFlag{
				Name: "images",
				Usage: "The directory the release's illustrations are in, so that a " +
					"PICTURE naming one that is not there fails the way it does on a " +
					"machine — which abandons the rest of its entry, and is how a " +
					"missing drawing takes a paragraph with it. Without this every " +
					"picture is taken to exist. The files are read by name: 046.scr, " +
					"046.pcx and 04664 are all drawing 46.",
			},
			&cli.StringFlag{
				Name:    "trace",
				Aliases: []string{"t"},
				Usage: "Write a trace of every condact, flag change and process call " +
					"to this file, or to - for standard error. A bare name with no " +
					"directory in it is written inside --trace-dir.",
			},
			&cli.IntFlag{
				Name:  "trace-limit",
				Value: vm.DefaultTraceLimit,
				Usage: "How many bytes a trace file may hold before it starts again from " +
					"the top. A trace is one line per condact and the usual reason to want " +
					"one is a loop that will not end, so left alone it fills a disk. Zero " +
					"removes the limit.",
			},
			&cli.StringFlag{
				Name:  "trace-dir",
				Value: session.DefaultTraceDir,
				Usage: "Where a --trace given as a bare name goes. It defaults to somewhere " +
					"with room, because a trace is the one thing this writes that grows and " +
					"a full disk is a worse failure than a missing trace.",
			},
		},
		Action: run,
	}
}

func run(_ context.Context, cmd *cli.Command) error {
	scripts := cmd.Args().Slice()
	if len(scripts) == 0 {
		return fmt.Errorf("nothing to run: name at least one .qtest script")
	}

	// A trace is only built if one was asked for. Given a watcher that writes
	// nowhere, a script's TRACE ON would look like it did something.
	var watch vm.Watcher

	if cmd.String("trace") != "" {
		built, closeWatch, err := session.Tracer(cmd.String("trace"), cmd.String("trace-dir"),
			int64(cmd.Int("trace-limit")))
		if err != nil {
			return err
		}

		defer closeWatch()

		watch = built
	}

	transcript, closeTranscript, err := session.TranscriptTo(cmd.String("transcript"))
	if err != nil {
		return err
	}

	defer closeTranscript()

	failed := 0

	for _, path := range scripts {
		ok, err := one(cmd, path, watch, transcript)
		if err != nil {
			return err
		}

		if !ok {
			failed++
		}
	}

	if failed == 0 {
		return nil
	}

	// A script that did not pass is a failure of the adventure or of the
	// script, and either way the caller's one job is to exit non-zero. An
	// error that is a broken program — a script that will not parse, a
	// database that will not open — comes back from one instead.
	if len(scripts) == 1 {
		return fmt.Errorf("%s did not pass", scripts[0])
	}

	return fmt.Errorf("%d of %d scripts did not pass", failed, len(scripts))
}

// one plays a single script. The boolean is whether it held; an error is a
// mistake in the test rather than a failure of the adventure, and the
// difference is worth keeping: one is fixed in the .qtest and the other in the
// game.
func one(cmd *cli.Command, path string, watch vm.Watcher, transcript io.Writer) (bool, error) {
	script, err := qtest.Parse(path)
	if err != nil {
		return false, err
	}

	where := cmd.String("input")
	if where == "" {
		where = script.Game
	}

	if where == "" {
		return false, fmt.Errorf("%s: %w", path, qtest.ErrNoDatabase)
	}

	db, xmb, err := session.Load(where)
	if err != nil {
		return false, err
	}

	options := qtest.Options{
		Report:     qtest.NewReport(writer(cmd)),
		Show:       cmd.Bool("show"),
		Transcript: transcript,
		Trace:      watch,
		XMessages:  xmb,
	}

	if cmd.IsSet("seed") {
		options.Seed, options.HasSeed = int64(cmd.Int("seed")), true
	}

	if cmd.IsSet("images") {
		if options.Pictures, err = session.Pictures(cmd.String("images")); err != nil {
			return false, err
		}

		options.HasPictures = true
	}

	return qtest.Play(db, script, options) == nil, nil
}

// writer is where a report goes. It is the command's own, so that a test can
// read what a person would have seen.
func writer(cmd *cli.Command) io.Writer {
	if out := cmd.Root().Writer; out != nil {
		return out
	}

	return os.Stdout
}
