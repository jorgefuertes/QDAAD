package pack

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// entries reads the bank's index the way the Z80 walks it: four bytes a
// picture until the number is 0xFF.
func entries(bank cpcBank) map[int]int {
	out := map[int]int{}

	index := bank.resident[bank.entriesAt:]
	for at := 0; index[at] != cpcIndexEnd; at += cpcIndexRecord {
		out[int(index[at])] = int(index[at+1])<<16 | int(index[at+2]) | int(index[at+3])<<8
	}

	return out
}

// The index names what travelled, under its own number, pointing at its own
// bytes — and nothing else.
//
// There used to be a stand-in here — --generic — which named the ones that did
// not fit as well and pointed them at a drawing that did, so that every
// PICTURE succeeded and only the drawing was lost. It is gone with the flag: a
// picture that does not fit stops the build now, so a release never reaches a
// machine with anything to point elsewhere, and which drawings travel is the
// author's to decide rather than the packager's to paper over.
//
// Taken on a 64K machine, where most of them do not fit, because a bank with
// room for everything cannot tell the two behaviours apart.
func TestTheIndexNamesWhatTravelledAndNothingElse(t *testing.T) {
	opts := cpcBankOptions(40)
	opts.Memory = 64

	bank, err := cpcPictureBank(opts, 0x6000, false)
	require.NoError(t, err)
	require.NotEmpty(t, bank.left, "forty pictures do not fit in a 64K machine")

	index := entries(bank)
	require.Len(t, index, len(bank.carried), "the index names the ones that fitted")

	for _, number := range bank.left {
		require.NotContains(t, index, number, "picture %03d did not fit and is named", number)
	}

	// And no two share a place, which is what pointing at a stand-in looked
	// like. Two may still when they are the same drawing; these are forty
	// different ones.
	seen := map[int]int{}

	for number, at := range index {
		if other, twice := seen[at]; twice {
			t.Fatalf("pictures %03d and %03d are both at 0x%04X", other, number, at)
		}

		seen[at] = number
	}
}
