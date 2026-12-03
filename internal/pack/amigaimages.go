package pack

// How an Amiga keeps its pixels, which is the one thing about a sixteen-bit
// archive that is not shared with the Atari.
//
// Both machines draw sixteen colours out of four bitplanes and both hold them
// in a DAT5 the same way — the same header, the same table, the same palette of
// three bytes a colour, the same ZX0 behind it. What differs is the arrangement
// of the planes, and it is the arrangement each machine's chip reads:
//
//	the Atari  four plane words at a time, interleaved: P0 P0 P1 P1 P2 P2 P3 P3
//	the Amiga  one complete bitmap per plane, the four laid end to end
//
// Which is which was measured and not deduced. A picture whose first sixteen
// pixels are the numbers 0 to 15, written by ADP's own dmg with -mode planar4
// and no compression, comes back
//
//	plane 0  55 55   the odd pixels, 01010101
//	plane 1  33 33   pairs, 00110011
//	plane 2  0f 0f   fours, 00001111
//	plane 3  00 ff   and the top eight
//
// at forty bytes a row and ninety-six rows between one plane and the next. So
// the planes go in order, lowest bit first, and the bitmap of each is the whole
// picture before the next one starts.
func amigaPlanar(screen []byte, lines int) []byte {
	const rowBytes = stCanvasWidth / 8

	out := make([]byte, 0, rowBytes*lines*stPlanes)

	for plane := range stPlanes {
		for y := range lines {
			row := screen[y*stCanvasWidth:]

			for at := 0; at < stCanvasWidth; at += 8 {
				var packed byte

				for i := range 8 {
					packed = packed<<1 | row[at+i]>>plane&1
				}

				out = append(out, packed)
			}
		}
	}

	return out
}

// The cover, which an Amiga reads raw rather than as the IFF everybody writes.
//
// ADP takes either — its reader looks for an ILBM header first — and says in a
// comment of its own which it would rather have: "the raw format is the one the
// host player and test tooling also render (scrfile.cpp has no ILBM support),
// so it is the portable choice for 16-color screens"
// (src-amiga/video.cpp:1080-1083). So this writes the raw one, and what it is,
// is a DEGAS screen in shape and neither of its halves in content:
//
//	2      a resolution word, which is skipped
//	32     the palette, sixteen words of 0x0RGB
//	32000  the screen, one complete bitmap per plane
//
// The palette is not turned round. An Atari's is — a DEGAS file holds the low
// bit of each component leading, so that a program written for a three-bit ST
// goes on working on a four-bit STE — and the Amiga reader takes the nibbles as
// they lie: ((c >> 8) & 0x0F) * 0x11 is red, with nothing rotated
// (src-amiga/scr.cpp:303-309). Two machines, two files, one shape.
func amigaCover(file []byte) ([]byte, error) {
	palette, screen, err := stCanvas(file)
	if err != nil {
		return nil, err
	}

	out := make([]byte, 2, 2+stDegasPalette+stDegasScreen)

	for _, c := range palette {
		out = append(out, byte(c>>8), byte(c))
	}

	return append(out, amigaPlanar(screen, stCanvasHeight)...), nil
}
