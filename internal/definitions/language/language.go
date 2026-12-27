// Package language is which of DAAD's two parsers an adventure is built for.
package language

import (
	"fmt"
	"strings"
)

// Language is the parser the interpreter runs, and there are two of them.
//
// # Why Spanish is the zero value
//
// Because this is a Spanish adventure system reimplemented, and a build that
// never said which language it is in is a build in Spanish. Every example tree
// here is La Aventura Original; the reference compiler was written in Madrid;
// the system messages, the vocabulary and the token table all start Spanish.
//
// There used to be an undefined at zero, and it was a third state that every
// reader had to check for. That is three answers to a two-answer question, and
// the checking is what goes wrong: a caller that forgets gets "Undefined",
// which is not a language and cannot be parsed back — Build.manifest wrote
// exactly that, and its own reader refused it.
//
// # These numbers are not a database's
//
// Byte 1 of a DDB carries one bit for this, Spanish being 1 and anything else
// 0, which is the opposite way round from the numbering here. Nothing casts
// between them: see back.languageBit, which maps them, and ddbfile.Reader,
// which gives the nibble back as the byte it is.
type Language uint8

const (
	LanguageSpanish Language = iota
	LanguageEnglish
)

func (l Language) String() string {
	switch l {
	case LanguageSpanish:
		return "Spanish"
	case LanguageEnglish:
		return "English"
	default:
		// Not reachable from Parse, and reachable from a cast. A number that
		// is not a language says so rather than reading as one.
		return fmt.Sprintf("Language(%d)", uint8(l))
	}
}

// Parse reads a name, and refuses one it does not know.
//
// Refuses rather than falling back, which is the difference between the two
// questions a caller can be asking. "The source said nothing" is answered by
// the zero value and costs no call at all; "the source said klingon" is a
// mistake to report, and a misspelt --language that quietly built in Spanish
// would be the kind of thing somebody finds out about from the result.
//
// The Language it returns alongside an error is the default, so a caller that
// means to carry on with it can.
func Parse(s string) (Language, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "spanish", "español", "espanol", "es":
		return LanguageSpanish, nil
	case "english", "en":
		return LanguageEnglish, nil
	default:
		return LanguageSpanish, fmt.Errorf("%q is not a language, it is english or spanish", s)
	}
}
