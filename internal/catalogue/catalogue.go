// Package catalogue is a directory of adventure files, read as a menu.
//
// What it is for is the question a server has to answer before a player can
// play anything: here are three hundred .qdb files, which adventures are they,
// which of them are the same adventure in two languages or on six machines,
// and which are parts of one story. None of that is in a filename and all of
// it is in the header — see pack.QDBAbout — so this reads the front of every
// file it finds and builds the menu out of what they say.
//
// # Headers only
//
// A header is a dozen short lines at the front of a file whose archive is
// hundreds of kilobytes, and session.Peek reads the first and not the second.
// That is the whole reason this is cheap enough to do at startup over a
// directory nobody has counted.
//
// The exception is an adventure from before the header said what it was built
// for, which has to be opened to find out — the machine and the language are
// in byte 1 of the database. That is the expensive path and it is taken once
// per file, never per player, and said out loud in the log so that whoever
// runs the server knows which files to repackage. See deduce.go.
//
// # Nothing in here changes after a scan
//
// Every Entry is built during Scan and never written to again, so a server
// hands the same *Entry to forty players without a lock and a rescan builds a
// new catalogue beside the old one rather than editing it. A session that is
// already playing keeps the entry it started with, which is what makes
// swapping one in safe.
package catalogue

import (
	"cmp"
	"slices"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
)

// Entry is one adventure file, as its header says it is.
type Entry struct {
	// Path is where the file is, which is the only thing here that is not out
	// of the header.
	Path string
	// Size is how big it is, for the menu and for the log: a player choosing
	// an adventure over a slow link is choosing a download.
	Size int64

	Work      string
	Title     string
	Author    string
	Part      int
	Parts     int
	Language  language.Language
	Machine   arch.Machine
	Subtarget string

	// Deduced says which of the above the header did not say and this had to
	// work out. The menu can mark them and --scan-only prints them, because
	// what a deduction is is a guess that was right often enough: the thing to
	// do about one is to repackage the adventure so it says.
	Deduced Deduced

	// skip marks a file that read as a header and would not open as an
	// archive, which is found between the two passes of a scan and means the
	// entry never reaches the tree. Not exported: outside this package an
	// entry either is in the catalogue or is not.
	skip bool
}

// Deduced is which fields were worked out rather than read.
type Deduced struct {
	// Work was taken from the title, which is a heuristic and the one most
	// likely to be wrong.
	Work bool
	// Language and Machine were read out of the database, which is certain but
	// cost opening the archive.
	Language bool
	Machine  bool
	// Parts was counted from the parts that are here, which is right only if
	// they are all here.
	Parts bool
}

// Any says whether anything at all about this file had to be worked out.
func (d Deduced) Any() bool {
	return d.Work || d.Language || d.Machine || d.Parts
}

// Work is one adventure, with the parts and the ports it has.
//
// The title on it is the first part's, because that is the one a player knows
// the adventure by: "La Aventura Original I: La Búsqueda" names the story in a
// way "El Encuentro" does not.
type Work struct {
	Work  string
	Title string
	Parts int
}

// Catalogue is what a directory holds, in the shape the menu asks about it.
//
// The tree exists because it is the menu. Its four questions get asked once
// per player and they nest — a language, then a work in it, then a port of
// that work, then a part of that port — so filtering a flat slice four times
// over would be writing this tree inside a loop and throwing it away.
type Catalogue struct {
	// tree is language -> work -> the parts of it, by port.
	tree map[language.Language]map[string]*workNode
	// all is every entry, for counting and for --scan-only.
	all []*Entry
	// byKey is what Find uses, so that a saved game is matched back to the
	// adventure it belongs to without walking anything.
	byKey map[string]*Entry
}

type workNode struct {
	title string
	parts int
	ports map[Port][]*Entry
}

// Len is how many adventure files the catalogue holds.
func (c *Catalogue) Len() int { return len(c.all) }

// All is every entry, in the order they were found. For reports, not for the
// menu: the menu asks the four questions below.
func (c *Catalogue) All() []*Entry { return c.all }

// Languages are the ones something in here is written in, Spanish first.
//
// Spanish first and not sorted by name, because that is the order a Spanish
// adventure system offers them in and because the list is two long.
func (c *Catalogue) Languages() []language.Language {
	out := make([]language.Language, 0, len(c.tree))

	for _, l := range []language.Language{language.LanguageSpanish, language.LanguageEnglish} {
		if len(c.tree[l]) > 0 {
			out = append(out, l)
		}
	}

	return out
}

// Works are the adventures written in a language, by title.
func (c *Catalogue) Works(l language.Language) []Work {
	out := make([]Work, 0, len(c.tree[l]))

	for id, node := range c.tree[l] {
		out = append(out, Work{Work: id, Title: node.title, Parts: node.parts})
	}

	slices.SortFunc(out, func(a, b Work) int {
		return cmp.Or(
			strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)),
			strings.Compare(a.Work, b.Work),
		)
	})

	return out
}

// Ports are the machines one work has been built for, by name.
func (c *Catalogue) Ports(l language.Language, work string) []Port {
	node := c.tree[l][work]
	if node == nil {
		return nil
	}

	out := make([]Port, 0, len(node.ports))
	for port := range node.ports {
		out = append(out, port)
	}

	slices.SortFunc(out, func(a, b Port) int {
		return cmp.Or(
			strings.Compare(a.Machine.String(), b.Machine.String()),
			strings.Compare(a.Subtarget, b.Subtarget),
		)
	})

	return out
}

// Parts are the parts of one work on one machine, in order.
//
// More than one entry can carry the same part number, which is what happens to
// files from before the header said the subtarget: two ZX builds that differ
// only by it are indistinguishable and both land here. They are kept rather
// than one being dropped, in the order scan found them, so the menu can show
// both and a player can pick.
func (c *Catalogue) Parts(l language.Language, work string, port Port) []*Entry {
	node := c.tree[l][work]
	if node == nil {
		return nil
	}

	return node.ports[port]
}

// Find is the entry a saved game belongs to.
func (c *Catalogue) Find(k Key) (*Entry, bool) {
	e, found := c.byKey[k.String()]

	return e, found
}

// add files one entry into the tree. Scan's, and the only thing that writes
// to a catalogue.
func (c *Catalogue) add(e *Entry) {
	if c.tree == nil {
		c.tree = map[language.Language]map[string]*workNode{}
		c.byKey = map[string]*Entry{}
	}

	works := c.tree[e.Language]
	if works == nil {
		works = map[string]*workNode{}
		c.tree[e.Language] = works
	}

	node := works[e.Work]
	if node == nil {
		node = &workNode{ports: map[Port][]*Entry{}}
		works[e.Work] = node
	}

	// The title of the work is the first part's: that is the one a player
	// knows the story by. Until one turns up, whatever we have is better than
	// nothing.
	if node.title == "" || e.Part == 1 {
		node.title = e.Title
	}

	node.parts = max(node.parts, e.Parts, e.Part)
	node.ports[e.Port()] = append(node.ports[e.Port()], e)

	c.all = append(c.all, e)

	// First one wins. Two files that are the same adventure, the same part and
	// the same build are the same game, and a player resuming one should get
	// the one the menu offered first rather than whichever was walked last.
	if _, taken := c.byKey[e.Key().String()]; !taken {
		c.byKey[e.Key().String()] = e
	}
}
