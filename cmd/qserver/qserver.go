// Command qserver serves adventures over SSH.
//
// It is qrun for more than one person. The same interpreter, the same screen
// and the same .qdb files, with a server in front of them: a player connects,
// picks a language, signs in, picks an adventure out of whatever the directory
// holds, and plays it on their own terminal with their own saved games.
//
// The SSH server is its own rather than the machine's, which is the decision
// the rest follows from. Accounts here are the game's — a name, a password, an
// address to send a new one to — and not the host's, so playing does not mean
// having a shell, and a new player signs up without anybody being telephoned.
//
// Nothing in here knows how to interpret an adventure. internal/vm does that
// and has done since before this existed, which is why this is a server and
// not a second interpreter: it hands vm a console and a place to keep a
// position, and the console happens to be at the far end of a connection.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/jorgefuertes/QDAAD/internal/catalogue"
	"github.com/jorgefuertes/QDAAD/internal/qserver"
	"github.com/jorgefuertes/QDAAD/internal/qserver/store"
	"github.com/jorgefuertes/QDAAD/internal/version"
	"github.com/jorgefuertes/QDAAD/pkg/log"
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
		Name:    "qserver",
		Usage:   "serve adventures over SSH",
		Description: "A directory of .qdb files is read for what their headers say, " +
			"and what they say is the menu: a language, an adventure, which machine's " +
			"edition of it, and which part.\n\n" +
			"Only the front of each file is read, so a directory nobody has counted " +
			"costs an open and a few kilobytes apiece.",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "adventures",
				Aliases:  []string{"a"},
				Required: true,
				Usage:    "Directory read, recursively, for the adventures to serve.",
			},
			&cli.IntFlag{
				Name:  "max-adventure-size",
				Value: catalogue.DefaultLimit,
				Usage: "The biggest file the catalogue will look at, in bytes. A .qdb is " +
					"inflated into memory to be played, once per player who picks it.",
			},
			&cli.BoolFlag{
				Name: "scan-only",
				Usage: "Read the directory, print what is in it, and stop. What a player " +
					"would be offered, and what had to be guessed at.",
			},
			&cli.StringFlag{
				Name:    "listen",
				Aliases: []string{"l"},
				Value:   ":2222",
				Usage: "Address to listen on. Not port 22, because a default that needs " +
					"a privilege is a default that ends up running as root.",
			},
			&cli.StringFlag{
				Name:    "state",
				Aliases: []string{"s"},
				Value:   "./qserver-state",
				Usage:   "Directory the host key and the database of players live in.",
			},
			&cli.StringFlag{
				Name:  "database",
				Usage: "Who plays here and where they had got to. Default <state>/qserver.db.",
			},
			&cli.StringFlag{
				Name:  "host-key",
				Usage: "The server's own identity. Made on the first start. Default <state>/host_ed25519.",
			},
			&cli.IntFlag{
				Name:  "max-sessions",
				Value: 32,
				Usage: "How many players at once. A full server says so and hangs up.",
			},
			&cli.IntFlag{
				Name:  "max-per-host",
				Value: 4,
				Usage: "How many of those may come from one address, so that nobody takes every seat.",
			},
			&cli.DurationFlag{
				Name:  "idle-timeout",
				Value: 30 * time.Minute,
				Usage: "How long a connection may say nothing. Generous on purpose: an " +
					"adventure waiting at its prompt is idle, and so is a player reading.",
			},
			&cli.StringFlag{
				Name:  "images",
				Value: "auto",
				Usage: "How pictures are drawn: auto, kitty, iterm2, sixel or half-blocks. " +
					"Auto asks the terminal, which is right nearly always; name one when " +
					"the asking does not get through and the drawings in texts come out " +
					"as boxes.",
			},
			&cli.StringFlag{
				Name:  "log-level",
				Value: "info",
				Usage: "debug, info, warning or error.",
			},
			&cli.BoolFlag{
				Name: "allow-root",
				Usage: "Run as root anyway. This listens on a socket and reads files " +
					"somebody else wrote, so it would rather not.",
			},
		},
		Action: run,
	}
}

// logger hands pkg/log to the server, which asks for an interface so that a
// test can hold what was said.
type logger struct{}

func (logger) Debug(format string, args ...any)   { log.Debug(format, args...) }
func (logger) Info(format string, args ...any)    { log.Info(format, args...) }
func (logger) Warning(format string, args ...any) { log.Warning(format, args...) }
func (logger) Error(format string, args ...any)   { log.Error(format, args...) }

// levels are what --log-level takes, by the names pkg/log prints.
var levels = map[string]log.LogLevel{
	"debug": log.DebugLevel, "info": log.InfoLevel,
	"warning": log.WarningLevel, "warn": log.WarningLevel,
	"error": log.ErrorLevel,
}

func run(_ context.Context, cmd *cli.Command) error {
	cat, problems, report, err := catalogue.ScanWithReport(
		cmd.String("adventures"), int64(cmd.Int("max-adventure-size")))
	if err != nil {
		return err
	}

	if cmd.Bool("scan-only") {
		fmt.Print(describe(cat, problems, report))

		return nil
	}

	if level, known := levels[strings.ToLower(cmd.String("log-level"))]; known {
		log.SetLevel(level)
	} else {
		return fmt.Errorf("%q is not a log level, it is debug, info, warning or error",
			cmd.String("log-level"))
	}

	log.SetOutput(os.Stdout)

	// It listens on a socket and reads files somebody else wrote. Neither of
	// those wants to be root, and a server that is root by accident is a
	// server nobody noticed was root.
	if os.Geteuid() == 0 && !cmd.Bool("allow-root") {
		return fmt.Errorf("this is running as root; use --allow-root if you mean it")
	}

	log.Info("%s", report)

	// What was guessed at and what is not being served, before anything
	// listens: both are things the person starting a server should see, and
	// neither is a reason not to start one.
	for _, line := range strings.Split(strings.TrimRight(deductions(cat)+notServed(problems), "\n"), "\n") {
		if line != "" {
			log.Warning("%s", line)
		}
	}

	if cat.Len() == 0 {
		return fmt.Errorf("%s holds no adventures, so there is nothing to serve",
			cmd.String("adventures"))
	}

	images, err := qserver.ParseImages(cmd.String("images"))
	if err != nil {
		return err
	}

	state := cmd.String("state")

	db, err := store.Open(pathOr(cmd.String("database"), filepath.Join(state, "qserver.db")))
	if err != nil {
		return err
	}

	defer func() { _ = db.Close() }()

	server, err := qserver.New(qserver.Config{
		Listen:      cmd.String("listen"),
		HostKey:     pathOr(cmd.String("host-key"), filepath.Join(state, "host_ed25519")),
		Catalogue:   cat,
		Store:       db,
		MaxSessions: cmd.Int("max-sessions"),
		MaxPerHost:  cmd.Int("max-per-host"),
		IdleTimeout: cmd.Duration("idle-timeout"),
		Images:      images,
		Log:         logger{},
	})
	if err != nil {
		return err
	}

	// One place that hears SIGINT and SIGTERM, and every session hears about
	// it from the server. Bubble Tea's own signal handler is turned off per
	// program for the same reason: forty programs each reacting to the
	// operator's Ctrl+C is forty answers to one question.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return server.ListenAndServe(ctx)
}

// pathOr is a flag that was given or a default built from another one.
func pathOr(said, fallback string) string {
	if said != "" {
		return said
	}

	return fallback
}

// describe writes the menu as a tree, which is the shape a player meets it in:
// a language, the works written in it, the machines each was built for, and the
// parts of each.
//
// A string rather than a writer, so that a test can hold it against what it
// expects without a file: what this prints is the only output the command has.
func describe(cat *catalogue.Catalogue, problems []catalogue.Problem,
	report catalogue.Report,
) string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "%s\n", report)

	for _, lang := range cat.Languages() {
		fmt.Fprintf(&sb, "\n%s\n", strings.ToUpper(lang.String()))

		for _, work := range cat.Works(lang) {
			fmt.Fprintf(&sb, "  %s  [%s]", work.Title, work.Work)

			if work.Parts > 1 {
				fmt.Fprintf(&sb, ", %d parts", work.Parts)
			}

			sb.WriteString("\n")

			for _, port := range cat.Ports(lang, work.Work) {
				fmt.Fprintf(&sb, "    %-28s %s\n", port, partsOf(cat.Parts(lang, work.Work, port)))
			}
		}
	}

	sb.WriteString(deductions(cat))
	sb.WriteString(notServed(problems))

	return sb.String()
}

// partsOf names which parts of a work are here on one machine, and marks the
// ones that are here twice.
//
// Twice happens to files from before the header said the subtarget: two ZX
// builds that differ only by it are indistinguishable, so both land under the
// same port and a player has to be offered both.
func partsOf(parts []*catalogue.Entry) string {
	seen := map[int]int{}
	order := make([]int, 0, len(parts))

	for _, e := range parts {
		if seen[e.Part] == 0 {
			order = append(order, e.Part)
		}

		seen[e.Part]++
	}

	sort.Ints(order)

	out := make([]string, 0, len(order))

	for _, n := range order {
		if seen[n] > 1 {
			out = append(out, fmt.Sprintf("part %d ×%d", n, seen[n]))

			continue
		}

		out = append(out, fmt.Sprintf("part %d", n))
	}

	return strings.Join(out, ", ")
}

// deductions says what was guessed at, which is the part of this report worth
// acting on: every line here is an adventure to repackage.
func deductions(cat *catalogue.Catalogue) string {
	var lines []string

	for _, e := range cat.All() {
		if !e.Deduced.Any() {
			continue
		}

		var what []string

		if e.Deduced.Work {
			what = append(what, "work="+e.Work)
		}

		if e.Deduced.Machine {
			what = append(what, "machine="+strings.ToLower(e.Machine.String()))
		}

		if e.Deduced.Language {
			what = append(what, "language="+strings.ToLower(e.Language.String()))
		}

		if e.Deduced.Parts {
			what = append(what, fmt.Sprintf("parts=%d", e.Parts))
		}

		lines = append(lines, fmt.Sprintf("  %s\n    %s\n", e.Path, strings.Join(what, "  ")))
	}

	if len(lines) == 0 {
		return ""
	}

	var sb strings.Builder

	fmt.Fprintf(&sb, "\nWORKED OUT, NOT READ (%d)\n", len(lines))
	sb.WriteString("  These headers did not say, so it was guessed or dug out of the database.\n")
	sb.WriteString("  Repackaging with a current qpack puts it in the header.\n")

	for _, line := range lines {
		sb.WriteString(line)
	}

	return sb.String()
}

// notServed is the files that claimed to be adventures and are not being
// offered, which is the other half of the report: a menu with something
// quietly missing from it is one nobody can debug.
func notServed(problems []catalogue.Problem) string {
	if len(problems) == 0 {
		return ""
	}

	var sb strings.Builder

	fmt.Fprintf(&sb, "\nNOT SERVED (%d)\n", len(problems))

	for _, p := range problems {
		fmt.Fprintf(&sb, "  %s\n    %s\n", p.Path, p.Err)
	}

	return sb.String()
}
