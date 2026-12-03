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
