package screen

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Where a saved position goes: a "saves" folder beside the adventure.
//
// Beside it and not somewhere of the system's own, because an adventure file
// is one file a person was handed and a saved game belongs with it: copy the
// .qdb and its saves folder to another machine and the games are still there.
// It is made the first time something is saved and not before, so an adventure
// nobody has saved leaves nothing behind.
//
// The name is the player's, checked by the machine before it gets here — see
// vm.Store — so what arrives is letters, digits, underscores and hyphens and
// cannot climb out of the folder. The suffix is this side's: a file called
// what the player typed with ".save" after it.
type saveFolder struct{ dir string }

// SavesSuffix is what a saved position is called, after the name the player
// gave it.
const SavesSuffix = ".save"

// Saves says where positions are kept, which is a folder beside the file the
// adventure came out of.
//
// Said nothing, there is nowhere: the machine then leaves SAVE and LOAD doing
// nothing, which is what they did before there was anywhere to put one.
func (s *Screen) Saves(beside string) {
	s.saves = &saveFolder{dir: filepath.Join(filepath.Dir(beside), "saves")}
}

// Save is vm.Store: keep a position, overwriting one of the same name.
func (s *Screen) Save(name string, position []byte) error {
	if s.saves == nil {
		return errors.New("this adventure has nowhere to save")
	}

	if err := os.MkdirAll(s.saves.dir, 0o755); err != nil {
		return err
	}

	return os.WriteFile(s.saves.at(name), position, 0o644)
}

// Load is vm.Store: bring one back.
func (s *Screen) Load(name string) ([]byte, error) {
	if s.saves == nil {
		return nil, errors.New("this adventure has nowhere to save")
	}

	return os.ReadFile(s.saves.at(name))
}

// Full is vm.Store: whether a failure was the disk running out, which is the
// one DAAD has a message of its own for.
//
// Asked of the error rather than of the disk, because the only moment that
// matters is the one where the write did not fit: a check beforehand would be
// a different question answered a moment too early.
func (s *Screen) Full(err error) bool {
	return errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EDQUOT)
}

// Saved is vm.Store: which positions there are, newest first.
//
// Newest first because that is the order a player thinks in — the one they
// want is almost always the last one they made — and because LOAD prints only
// the first ten of them.
//
// A folder that is not there is no positions and not an error: an adventure
// nobody has saved has none, which is a fact and not a failure.
func (s *Screen) Saved() []string {
	if s.saves == nil {
		return nil
	}

	entries, err := os.ReadDir(s.saves.dir)
	if err != nil {
		return nil
	}

	type kept struct {
		name string
		when time.Time
	}

	var found []kept

	for _, e := range entries {
		name, is := strings.CutSuffix(e.Name(), SavesSuffix)
		if !is || e.IsDir() {
			continue
		}

		info, err := e.Info()
		if err != nil {
			continue
		}

		found = append(found, kept{name: name, when: info.ModTime()})
	}

	slices.SortFunc(found, func(a, b kept) int { return b.when.Compare(a.when) })

	out := make([]string, 0, len(found))
	for _, k := range found {
		out = append(out, k.name)
	}

	return out
}

// Missing is vm.Store: whether a failure to load was there being no such
// position, which is what a player does by mistyping a name.
func (s *Screen) Missing(err error) bool { return errors.Is(err, os.ErrNotExist) }

// at is the file one position lives in.
//
// filepath.Base is belt and braces: the machine has already refused anything
// with a separator in it, and a name that reached here with one would write
// outside the folder.
func (s *saveFolder) at(name string) string {
	return filepath.Join(s.dir, filepath.Base(name)+SavesSuffix)
}
