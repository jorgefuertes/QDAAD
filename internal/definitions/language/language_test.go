package language

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The zero value is Spanish and there is nothing else it could be: a build
// that never said which language it is in is a build in Spanish, and there is
// no third state for anybody to forget to check.
func TestWhatAnAdventureIsInUnlessItSaysOtherwise(t *testing.T) {
	var unsaid Language

	require.Equal(t, LanguageSpanish, unsaid)
	require.Equal(t, "Spanish", unsaid.String())

	// And a struct that holds one, which is the case that matters: every
	// reader of a header or a manifest gets this without asking.
	var carried struct{ Language Language }

	require.Equal(t, LanguageSpanish, carried.Language)
}

// A name this does not know is refused rather than quietly built in Spanish.
// The default is for what nobody said; a misspelt --language is a mistake, and
// one that would otherwise be found out about from the result.
func TestANameWeDoNotKnowIsRefused(t *testing.T) {
	for _, name := range []string{"klingon", "galés", "", "   ", "spanglish"} {
		got, err := Parse(name)

		require.Error(t, err, "%q was accepted as a language", name)
		require.ErrorContains(t, err, "english or spanish")
		require.Equal(t, LanguageSpanish, got, "the default comes back beside the error")
	}
}

// Both of them, by every name and in any case, because these arrive from a
// command line, a manifest and a .qdb header and each writes them its own way.
func TestTheTwoLanguagesByEveryNameTheyHave(t *testing.T) {
	for _, c := range []struct {
		names []string
		want  Language
	}{
		{[]string{"spanish", "Spanish", "SPANISH", "español", "espanol", "es", " es "}, LanguageSpanish},
		{[]string{"english", "English", "ENGLISH", "en"}, LanguageEnglish},
	} {
		for _, name := range c.names {
			got, err := Parse(name)

			require.NoError(t, err, "%q is a language", name)
			require.Equal(t, c.want, got, "%q", name)
		}
	}
}

// What String writes is what Parse reads, which is the property a manifest and
// a .qdb header both depend on: each writes the name and reads it back.
func TestANameSurvivesTheTripOutAndBack(t *testing.T) {
	for _, l := range []Language{LanguageSpanish, LanguageEnglish} {
		got, err := Parse(l.String())

		require.NoError(t, err, "%s does not read back", l)
		require.Equal(t, l, got)
	}
}
