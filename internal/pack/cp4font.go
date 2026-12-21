package pack

import "fmt"

// The character set of a Plus/4 release, which is not a file of its own: it
// lives inside apart1.prg, the code the boot loader pulls in before the
// interpreter.
//
// DAAD READY splices it with dd and copy — CP4.BAT:92-99 takes the first
// thirty-seven bytes, then the font, then everything from 2085 — so the font
// sits in a 2048-byte window with thirty-seven bytes in front of it and
// thirty-six behind. The three add up to the 2121 the file is.
//
// It is the Commodore's shape with other numbers: there the window opens at 16
// and here at 37, because the part header in front of it is longer. The
// Amstrad's BLANK.GRA and the MSX's DAAD.MDG are the same idea again.
const (
	cp4PartSize = 2121
	cp4FontAt   = 37
	cp4FontSize = 2048
	cp4FontEnd  = cp4FontAt + cp4FontSize
	// cp4StockFont is the kit's, and it is not AD8x6.CHR: DAAD READY passes
	// FONTB to this target and to the Commodore, and FONT6 to all the others
	// (CONFIG.BAT:5,7). Forty columns of a 320-pixel screen is eight pixels a
	// character, so the six-pixel font every other machine takes would come
	// out thin here, with two columns of nothing between every pair of
	// letters.
	cp4StockFont = "C64bold.CHR"
)

// cp4Charset puts a font inside apart1.prg and hands back the result.
//
// The adventure's own is used where there is one, because that is where the
// objects' icons live: the top half of a tree's .chr holds the UDG that the
// item descriptions print with #g, and falling back to the stock font turns
// those into whatever the stock font has at those codes. It is the inventory
// that shows it.
func cp4Charset(charset []byte, companions map[string][]byte) ([]byte, error) {
	part, carried := companions["apart1.prg"]
	if !carried {
		return nil, fmt.Errorf("the built-in apart1.prg is missing")
	}

	if len(part) != cp4PartSize {
		return nil, fmt.Errorf(
			"apart1.prg is %d bytes and the font is spliced into %d: %d",
			cp4PartSize, cp4PartSize, len(part))
	}

	if len(charset) == 0 {
		stock, carried := companions[cp4StockFont]
		if !carried {
			// The part's own font, which is a correct font and nobody's choice.
			return part, nil
		}

		charset = stock
	}

	if len(charset) < cp4FontSize {
		return nil, fmt.Errorf(
			"a character set is %d bytes and this one is %d", cp4FontSize, len(charset))
	}

	out := make([]byte, 0, len(part))
	out = append(out, part[:cp4FontAt]...)
	out = append(out, charset[:cp4FontSize]...)

	return append(out, part[cp4FontEnd:]...), nil
}
