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
	"sort"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/catalogue"
	"github.com/jorgefuertes/QDAAD/internal/version"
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
		},
		Action: run,
	}
}

func run(_ context.Context, cmd *cli.Command) error {
	cat, problems, report, err := catalogue.ScanWithReport(
		cmd.String("adventures"), int64(cmd.Int("max-adventure-size")))
	if err != nil {
		return err
	}

	fmt.Print(describe(cat, problems, report))

	if !cmd.Bool("scan-only") {
		// The server itself is the next phase. Until then this says what it
		// would serve, which is better than starting something that cannot
		// listen yet.
		fmt.Println("\nThere is no listener yet. Use --scan-only to silence this.")
	}

	return nil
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
