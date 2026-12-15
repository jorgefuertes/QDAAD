package pack

import "fmt"

// The character set of a Commodore release, which is not a file of its own: it
// lives inside apart1.prg, the code the boot loader pulls in before the
// interpreter.
//
// DAAD READY splices it with dd and copy — C64.BAT:100-106 takes the first
// sixteen bytes, then the font, then everything from 2064 — so the font sits in
// a 2048-byte window with sixteen bytes in front of it and thirty-six behind.
// What is in front is the load address and the twelve bytes of part header the
// loader reads; what is behind is the code that puts the font where the VIC can
// see it.
const (
	c64PartSize = 2100
	c64FontAt   = 16
	// c64StockFont is the kit's, and it is not AD8x6.CHR: DAAD READY passes
	// FONTB to this target and FONT6 to all the others (CONFIG.BAT:5,7). Forty
	// columns of a 320-pixel screen is eight pixels a character, so the
	// six-pixel font every other machine takes would come out thin here, with
	// two columns of nothing between every pair of letters.
	c64StockFont = "C64bold.CHR"
)

// c64Charset puts a font inside apart1.prg and hands back the result.
//
// The adventure's own is used where there is one, because that is where the
// objects' icons live: the top half of a tree's .chr holds the UDG that the
// item descriptions print with #g, and falling back to the stock font turns
// those into whatever the stock font has at those codes. It is the inventory
// that shows it.
func c64Charset(charset []byte, companions map[string][]byte) ([]byte, error) {
	part, carried := companions["apart1.prg"]
	if !carried {
		return nil, fmt.Errorf("the built-in apart1.prg is missing")
	}

	if len(part) != c64PartSize {
		return nil, fmt.Errorf(
			"apart1.prg is %d bytes and the font is spliced into %d: %d",
			c64PartSize, c64PartSize, len(part))
	}

	if len(charset) == 0 {
		stock, have := companions[c64StockFont]
		if !have {
			return nil, fmt.Errorf("the built-in %s is missing", c64StockFont)
		}

		charset = stock
	}

	glyphs, err := charsetGlyphs(charset)
	if err != nil {
		return nil, err
	}

	out := make([]byte, len(part))
	copy(out, part)
	copy(out[c64FontAt:c64FontAt+charsetSize], glyphs)

	return out, nil
}
