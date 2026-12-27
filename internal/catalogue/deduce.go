package catalogue

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jorgefuertes/QDAAD/internal/definitions/arch"
	"github.com/jorgefuertes/QDAAD/internal/definitions/language"
	"github.com/jorgefuertes/QDAAD/internal/session"
)

// What has to be worked out about a file whose header did not say it, and how
// certain each answer is.
//
// There are three kinds here and they are worth telling apart, because what to
// do about them differs:
//
//   - The machine and the language are in the database and can be had back
//     exactly. The cost is opening the archive, which is the whole file and a
//     gzip, so it is done once per file at startup and never per player.
//   - The work is a guess off the title. It is right for the corpus this was
//     written against and it is still a guess, so it is marked as one and
//     --scan-only prints it: the answer to a deduced work is to repackage the
//     adventure with one.
//   - The subtarget cannot be had back at all. Nothing in a database
//     distinguishes a 48K build from a +3 one. A file from before the header
//     said it keeps an empty subtarget, which means two such builds of one
//     part collapse into one port with two entries behind it. They are both
//     kept — see Catalogue.Parts — because dropping one would hide an
//     adventure and the player can be shown both.
//
// The whole of this file is for files written by a qpack older than the header
// fields. A current release needs none of it.

// deduceFromDatabase opens an adventure and reads what its header did not say.
//
// Only called for entries that need it, and it is the expensive path: the file
// is read whole and the archive inflated, which for the largest release in the
// example trees is half a megabyte.
//
// What triggers it is the machine being unsaid, and the language is read on
// the same trip. That is not two decisions: a header cannot be asked whether
// it said the language, because there is no unsaid language — the zero value
// is Spanish and that is the point of it. What can be asked is whether the
// header is from before these fields existed, and MACHINE is the question that
// answers it, because the two were written in the same version. A file that
// does not say the one does not say the other.
func deduceFromDatabase(e *Entry) error {
	release, err := session.Open(e.Path)
	if err != nil {
		return err
	}

	if m := arch.Machine(release.Database.Machine()); m.Valid() {
		e.Machine = m
	}

	// The nibble is one bit wide and says whether the parser is the Spanish
	// one, which is the opposite way round from our numbering. See
	// back.languageBit, which is where it is written.
	if release.Database.Language() == spanishInADatabase {
		e.Language = language.LanguageSpanish
	} else {
		e.Language = language.LanguageEnglish
	}

	e.Deduced.Language = true

	return nil
}

// spanishInADatabase is what byte 1 of a DDB says for the Spanish parser.
const spanishInADatabase = 1

// romanOrArabic is the part number on the end of a title, which is what has to
// come off to leave the name of the work.
//
// "La Aventura Original I: La Búsqueda" and "La Aventura Original II: El
// Encuentro" are one work, and what makes them look like two is everything
// from the numeral onwards.
var romanOrArabic = regexp.MustCompile(`(?i)\s+(?:[IVXLC]+|[0-9]+)$`)

// notSlug is everything a work identifier may not hold.
var notSlug = regexp.MustCompile(`[^a-z0-9]+`)

// workFromTitle guesses which adventure a title is the title of.
//
// Cut at the first colon and take a trailing numeral off what is left, which
// turns both parts of La Aventura Original into la-aventura-original and is
// the case this exists for. A title with neither is its own work, which is the
// right answer for a one-part adventure and the only one available.
//
// It is a guess. Two unrelated adventures whose titles agree up to the colon
// would be filed as one work with two parts, and the player would be offered a
// part two that is somebody else's story. The answer to that is a header that
// says WORK, which is why this marks what it did.
func workFromTitle(title, path string) string {
	name, _, _ := strings.Cut(title, ":")
	name = romanOrArabic.ReplaceAllString(strings.TrimSpace(name), "")

	if slug := slugOf(name); slug != "" {
		return slug
	}

	// No title to go on. The filename is what is left, and a file called
	// qrun-play1.qdb at least groups with its neighbours.
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if slug := slugOf(base); slug != "" {
		return slug
	}

	// A file whose name slugs to nothing. Its own work under its own path,
	// which puts it in the menu as a one-off rather than losing it.
	return "work-" + slugOf(path)
}

// slugOf writes a name the way a filename is written: lower case, and hyphens
// where anything else was.
//
// The accents go rather than being folded to their letters, which costs
// "búsqueda" becoming "b-squeda" in a title that is only ever a fallback. The
// alternative is golang.org/x/text for one function in a path nothing takes
// when the header is right.
func slugOf(s string) string {
	return strings.Trim(notSlug.ReplaceAllString(strings.ToLower(s), "-"), "-")
}
