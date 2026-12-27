package session

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/ddbfile"
	"github.com/jorgefuertes/QDAAD/internal/pack"
)

// A release as qrun is handed one, which is a .qdb and nothing else.
//
// One file: a header that says what the adventure is — the title, who wrote
// it, which part, which version of the tools built it — and behind it the
// database, the texts that live outside it and a PNG a drawing. See pack.QDB.
//
// Only that. A folder of the same files would play just as well and is not
// accepted, which is a decision and not an omission: what a person is handed
// has to be able to say what it is before anything opens it, and a format with
// two shapes is a format whose second shape is the one that ends up in
// circulation. qpack writes one thing for this player and this player reads
// one thing.
//
// It is never unpacked. The largest release in the example trees is under half
// a megabyte, so it is read where it lies and the drawings are decoded out of
// memory.
type Release struct {
	Database  *ddbfile.Reader
	XMessages []byte

	// Files are the rest of the release by name, which for qrun is the
	// drawings and the cover.
	Files map[string][]byte

	// About is what the header says.
	About pack.QDBAbout
}

// Peek is what an adventure file says about itself, read from the front of it.
//
// The front and no more: a header is a dozen short lines and this opens the
// file, reads enough of it to find the end of them, and closes it again. What
// needs that is anything looking at more than one adventure at a time — see
// internal/catalogue, which does this to every file in a directory and would
// otherwise read every megabyte of them to print a menu.
func Peek(path string) (pack.QDBAbout, error) {
	about, _, err := peek(path)

	return about, err
}

// Head is the same thing as the block was written, for printing. See
// pack.ReadQDBHead for why both are wanted and neither comes from the other.
func Head(path string) (string, error) {
	_, head, err := peek(path)

	return head, err
}

func peek(path string) (pack.QDBAbout, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return pack.QDBAbout{}, "", err
	}

	defer func() { _ = file.Close() }()

	about, head, err := pack.ReadQDBHead(file)
	if err != nil {
		return pack.QDBAbout{}, "", fmt.Errorf("%s: %w", path, err)
	}

	return about, head, nil
}

// Open reads an adventure file.
//
// What decides is the first bytes and not the name: a file called anything
// that begins the way one of these does is one, and a file called .qdb that
// does not is refused as what it is.
func Open(path string) (*Release, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		if info, stat := os.Stat(path); stat == nil && info.IsDir() {
			return nil, fmt.Errorf(
				"%s is a directory and this plays one file: a %s, which is what "+
					"qpack -f qrun writes", path, pack.QDBSuffix)
		}

		return nil, err
	}

	about, files, err := pack.OpenQDB(body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	name, err := databaseIn(files)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	db, err := open(files[name])
	if err != nil {
		return nil, fmt.Errorf("%s: %s: %w", path, name, err)
	}

	// The texts that live outside the database, under the name the compiler
	// leaves them: beside it, same name, .xmb. Without them an adventure that
	// keeps a third of what it says outside comes out playable and short.
	return &Release{
		Database:  db,
		XMessages: files[strings.TrimSuffix(name, filepath.Ext(name))+".xmb"],
		Files:     files,
		About:     about,
	}, nil
}

// databaseIn is the one .qrun in a release.
//
// It refuses rather than picking when there is more than one, because two
// databases is two parts of an adventure and nothing here can know which was
// meant.
func databaseIn(files map[string][]byte) (string, error) {
	var found []string

	for name := range files {
		if strings.EqualFold(filepath.Ext(name), ".qrun") {
			found = append(found, name)
		}
	}

	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return "", errors.New(
			"no .qrun database in this adventure file: one is what qpack -f qrun writes")
	}

	sort.Strings(found)

	return "", fmt.Errorf("%d databases and nothing says which: %s",
		len(found), strings.Join(found, ", "))
}

// Pictures is which illustrations a release carries, by the number a PICTURE
// names them with.
//
// The number is the first three digits of the name, which is what the
// packagers write and what a condact carries. A release with none is not an
// error: it is an adventure that carries no drawings, and then every PICTURE
// fails — which is exactly what happens on the machine.
func (r *Release) Pictures() []int { return Numbered(r.Files) }

// Numbered is the same for any set of files, which is what a folder of
// drawings given on the command line is.
func Numbered(files map[string][]byte) []int {
	var numbers []int

	seen := map[int]bool{}

	for name := range files {
		if len(name) < 3 {
			continue
		}

		n, err := strconv.Atoi(name[:3])
		if err != nil || seen[n] {
			continue
		}

		seen[n] = true
		numbers = append(numbers, n)
	}

	return numbers
}
