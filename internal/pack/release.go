package pack

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/media"
)

// A release is what a machine needs in order to play, which is almost never
// one thing.
//
// Every machine DAAD targets wants the same handful: the database, an
// interpreter that can read it, a character set, a graphics block, and on the
// disk machines a loader to start the lot. The nine xREADME.TXT files that come
// with DAAD all say the same sentence — "add game DB, graphics, interpreter and
// charset on disk" — and what differs between them is the container, not the
// recipe.
//
// So this is the recipe, and the containers are written from it. A directory is
// the plainest of them and the one every machine can have: the files as they
// are, named as the machine expects them. A tape or a disk image is the same
// set put somewhere a real machine can boot from.
//
// Where a release really is one file — a 48K Spectrum tape holds the
// interpreter, the database and the graphics glued into one stream — it is a
// release of one, and writing it to a directory puts that file in it. That is
// not a special case to carry around: a caller asks for a directory and gets
// one, whatever the machine does inside.
type Release struct {
	files []File
	// owns are glob patterns naming the files a release for this machine
	// uses. See Owns.
	owns []string
}

// File is one named blob of a release. The name is the name the machine's own
// loader or interpreter expects, which is why it is not derived from anything:
// DAAD's loaders look for DISK, PART1.DDB and PART1.SDG, and no rule generates
// those from a target.
type File struct {
	Name string
	Body []byte
	// Note says what this file is for, in one short phrase, so that a person
	// looking at an unpacked release can tell the loader from the font.
	Note string
	// Exec asks for the executable bit, for the releases whose machine is the
	// one this runs on: a desktop player written without it does not start, and
	// neither does the shell script beside the macOS bundle. Nothing is lost
	// where the bit means nothing — a .TAP is a tape whatever its mode — but it
	// is asked for rather than given, because a directory of a PC release
	// marked executable says that DAAD.DDB is a program.
	Exec bool
}

// NewRelease gathers files in the order given, which is the order a listing
// shows them in and, on the tape machines, the order they are loaded.
func NewRelease(files ...File) *Release {
	return &Release{files: files}
}

// Add puts one more file at the end.
func (r *Release) Add(name, note string, body []byte) {
	r.files = append(r.files, File{Name: name, Body: body, Note: note})
}

// Owns says which names in a directory belong to a release for this machine,
// as the patterns filepath.Match takes. WriteDir clears the ones this build is
// not writing.
//
// It is a list and not a rule because the only thing that can know it is the
// packager that writes the names: an interpreter opens what it opens, and
// nothing about the release says which other names it would have opened
// instead.
//
// A machine that declares nothing keeps the old behaviour and clears nothing,
// which is the right answer where a build writes the same names every time: a
// rebuild overwrites them and there is nothing stale to leave.
func (r *Release) Owns(patterns ...string) { r.owns = append(r.owns, patterns...) }

// AsTZX turns a one-tape release into the same tape as a TZX.
//
// It is a conversion and not a second way of building, so the blocks are the
// ones already assembled and the two files load the same. A release of more
// than one file is not a tape and says so.
func (r *Release) AsTZX() (*Release, error) {
	if len(r.files) != 1 {
		return nil, fmt.Errorf(
			"a TZX is one tape and this release has %d files: it is not a tape build",
			len(r.files))
	}

	body, err := media.TZX(r.files[0].Body)
	if err != nil {
		return nil, err
	}

	return NewRelease(File{
		Name: strings.TrimSuffix(r.files[0].Name, ".tap") + ".tzx",
		Body: body,
		Note: r.files[0].Note + ", as a TZX",
	}), nil
}

// AsTarGz packs the whole release into one gzipped tar, under a folder of the
// given name.
//
// It is for the releases that are a folder of files rather than a container —
// the three desktop ones — because a folder is not a thing you can hand
// somebody. DAAD READY writes one too, from PHP's PharData, and for the same
// reason: it is what goes up for download.
//
// Everything is in a folder of its own inside the archive, which the kit's
// macOS one is not. Extracting that one spills a bundle, a script and a readme
// into whatever directory you were in; this one gives you a directory.
//
// The mode is the release's own: the files that asked to be executable are, and
// that is the whole point of doing it here rather than with the host's tar.
// This is the only format that carries a permission at all, and it is the
// format a macOS bundle has to arrive in to still be startable.
//
// The timestamp is media.Epoch, not the clock, for the reason that constant
// gives: a release that is not the same twice cannot be compared with anything.
func (r *Release) AsTarGz(folder string) ([]byte, error) {
	if err := validName(folder); err != nil {
		return nil, fmt.Errorf("%w: it is the folder the archive unpacks into", err)
	}

	var out bytes.Buffer

	zipped := gzip.NewWriter(&out)
	archive := tar.NewWriter(zipped)

	// The folder first, so that an extractor that honours entries in order
	// makes it before it writes into it.
	if err := archive.WriteHeader(&tar.Header{
		Name: folder + "/", Typeflag: tar.TypeDir, Mode: 0o755, ModTime: media.Epoch,
	}); err != nil {
		return nil, err
	}

	for _, f := range r.files {
		mode := int64(0o644)
		if f.Exec {
			mode = 0o755
		}

		if err := archive.WriteHeader(&tar.Header{
			Name:    folder + "/" + f.Name,
			Mode:    mode,
			Size:    int64(len(f.Body)),
			ModTime: media.Epoch,
		}); err != nil {
			return nil, err
		}

		if _, err := archive.Write(f.Body); err != nil {
			return nil, err
		}
	}

	if err := archive.Close(); err != nil {
		return nil, err
	}

	if err := zipped.Close(); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}

// Files is what the release holds, in order.
func (r *Release) Files() []File { return r.files }

// Single is the release's only file, for a format that is one.
//
// It refuses rather than picking, because a release of several written as one
// file would be a release with things missing and nothing said about it.
func (r *Release) Single() (File, error) {
	if len(r.files) != 1 {
		return File{}, fmt.Errorf("this release is %d files and cannot be written as one: %s",
			len(r.files), strings.Join(r.names(), ", "))
	}

	return r.files[0], nil
}

func (r *Release) names() []string {
	out := make([]string, 0, len(r.files))
	for _, f := range r.files {
		out = append(out, f.Name)
	}

	return out
}

// WriteDir writes the release into a directory, making it if it is not there,
// and comes back with the stale files it cleared out of the way.
//
// An existing directory is **not** emptied, and that is the cautious choice on
// purpose: the name given is somebody's own path, and a packager that cleared
// it would be a packager that can delete work. What it clears instead is only
// what Owns names — the files a release for this machine writes — and only the
// ones this build is not writing. A README, a note, a subdirectory, anything a
// person put there: untouched, because none of it is a name the interpreter
// would open.
//
// Leaving them is worse than it sounds, which is why this is here at all. A
// stale picture is not dead weight: the interpreter opens it by name and plays
// it, so a drawing deleted from a tree goes on appearing, and on a machine
// that probes several extensions for one picture an old file under a
// preferred extension hides the new one under a later one. NextDAAD's own
// authoring kit clears its RELEASE folder for exactly that reason, after a
// stale 001.NX2 shadowed a fresh 001.NXI — work/NextDAAD/sd/README.txt.
//
// A name may carry a folder — "DATA/GAME.DDB", which is where a NEXTDAAD
// release keeps everything that is not the interpreter — and what it may not do
// is leave the directory it was given. An absolute name, or one that climbs
// with "..", is refused: the names come from a machine's conventions, and no
// convention asks to write above the folder it was handed.
func (r *Release) WriteDir(dir string) (cleared []string, err error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	for _, f := range r.files {
		if err := validName(f.Name); err != nil {
			return nil, err
		}
	}

	cleared, err = r.clear(dir)
	if err != nil {
		return nil, err
	}

	for _, f := range r.files {
		at := filepath.Join(dir, filepath.FromSlash(f.Name))

		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			return nil, err
		}

		mode := os.FileMode(0o644)
		if f.Exec {
			mode = 0o755
		}

		if err := os.WriteFile(at, f.Body, mode); err != nil {
			return nil, err
		}

		// WriteFile only applies the mode when it creates the file, and a
		// rebuild writes over one that is already there. A player that lost
		// its bit between two builds is a release that does not start.
		if err := os.Chmod(at, mode); err != nil {
			return nil, err
		}
	}

	return cleared, nil
}

// validName rejects anything that is not a relative path inside the release.
//
// The separator is a slash whatever the host writes, because these names are a
// machine's own and not this one's: a card formatted on a Next spells its
// folders the way the interpreter asks for them.
func validName(name string) error {
	bad := fmt.Errorf("%q is not a file name", name)

	if name == "" || strings.HasPrefix(name, "/") || filepath.IsAbs(name) {
		return bad
	}

	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." {
			return bad
		}
	}

	return nil
}

// clear removes the files this machine's releases use and this one does not
// write. It runs before the writing so that a name this build does write is
// never deleted and put back.
//
// It looks in the folders this release writes into and nowhere else, so a
// NEXTDAAD build cleans its own DATA and leaves everything beside it alone.
// Walking the whole tree would reach a folder that belongs to somebody —
// another game's, on a card where each one gets its own.
func (r *Release) clear(root string) ([]string, error) {
	if len(r.owns) == 0 {
		return nil, nil
	}

	writing := make(map[string]bool, len(r.files))
	folders := map[string]bool{".": true}

	for _, f := range r.files {
		writing[f.Name] = true
		folders[path.Dir(f.Name)] = true
	}

	var cleared []string

	for folder := range folders {
		entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(folder)))
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}

			return nil, err
		}

		for _, e := range entries {
			name := path.Join(folder, e.Name())

			// A folder is never ours to remove: a multi-part NEXTDAAD release
			// keeps a part's assets in one, and a card holds a game per folder.
			if e.IsDir() || writing[name] || !r.ours(e.Name()) {
				continue
			}

			if err := os.Remove(filepath.Join(root, filepath.FromSlash(name))); err != nil {
				return nil, err
			}

			cleared = append(cleared, name)
		}
	}

	sort.Strings(cleared)

	return cleared, nil
}

// ours reports whether a name is one a release for this machine writes.
//
// Case-insensitively, because these directories live on the card and the disk
// of a machine whose filesystem does not care: a 001.nxi left by one tool and
// a 001.NXI written by another are one file to the interpreter.
func (r *Release) ours(name string) bool {
	for _, pattern := range r.owns {
		if ok, err := filepath.Match(strings.ToUpper(pattern), strings.ToUpper(name)); ok && err == nil {
			return true
		}
	}

	return false
}

// Listing describes the release for a person, one line per file.
//
// It is printed after a build rather than written into the directory. A README
// in there would end up on the disk image beside the game, and a 48K Spectrum
// has better uses for 180 bytes.
func (r *Release) Listing() string {
	var sb strings.Builder

	width := 0
	for _, f := range r.files {
		if len(f.Name) > width {
			width = len(f.Name)
		}
	}

	for _, f := range r.files {
		fmt.Fprintf(&sb, "  %-*s  %7d  %s\n", width, f.Name, len(f.Body), f.Note)
	}

	return sb.String()
}

// Total is how many bytes the release comes to, which on the machines with a
// disk is the number that decides whether it fits on one.
func (r *Release) Total() int {
	total := 0
	for _, f := range r.files {
		total += len(f.Body)
	}

	return total
}

// sortedNames is for tests and messages that want the names regardless of load
// order.
func (r *Release) sortedNames() []string {
	out := r.names()
	sort.Strings(out)

	return out
}

// AsADF writes a release onto an 880K Amiga floppy.
//
// The label is what the disk is called, which on an Amiga is not decoration:
// AmigaDOS puts it on the Workbench under the icon and a player who swaps disks
// reads it. DAAD READY calls its own after the adventure.
func (r *Release) AsADF(name, label string) (*Release, error) {
	files := make([]media.File, 0, len(r.files))
	for _, f := range r.files {
		files = append(files, media.File{Name: f.Name, Data: f.Body})
	}

	body, err := media.ADFDisk(files, label, media.Epoch)
	if err != nil {
		return nil, err
	}

	return NewRelease(File{
		Name: name, Body: body,
		Note: "880K floppy: it boots and runs the adventure by itself",
	}), nil
}

// AsD64 writes a release into a 1541 disk image.
//
// It takes the image rather than making one, which is this machine's whole
// difference from the two above: a Commodore release is DAAD READY's own
// template with the files written into it, leftovers in the free blocks and
// all. See runtime.Template and media.D64Write.
//
// And unlike its two neighbours it does not sort. On a 1541 the order the files
// are handed over is the layout of the disk, because the drive allocates from
// wherever the last one left off — so sorting here would not tidy a directory,
// it would move every block.
func (r *Release) AsD64(template []byte) ([]byte, error) {
	files := make([]media.File, 0, len(r.files))
	for _, f := range r.files {
		files = append(files, media.File{Name: f.Name, Data: f.Body})
	}

	return media.D64Write(template, files, "")
}

// AsFloppy writes a release onto a 720K floppy, which is what an Atari reads.
//
// It is a conversion and not a second way of building, the way AsTZX is: the
// files are the ones already gathered, and what this adds is the filesystem
// around them. Sorted by name, because a directory with no order in it is a
// directory whose order is whatever the packager happened to do.
//
// The date is fixed rather than taken from the clock. Two builds of one
// adventure an hour apart would otherwise differ in eight bytes a file, which
// is the kind of difference that makes a comparison useless.
func (r *Release) AsFloppy(name string) (*Release, error) {
	files := make([]media.File, 0, len(r.files))
	for _, f := range r.files {
		files = append(files, media.File{Name: f.Name, Data: f.Body})
	}

	body, err := media.FAT12Disk(media.Floppy720K, media.SortedFiles(files), media.Epoch)
	if err != nil {
		return nil, err
	}

	return NewRelease(File{
		Name: name, Body: body,
		Note: "720K floppy: put it in drive A and run the program on it",
	}), nil
}
