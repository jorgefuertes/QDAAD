package pack

// The pictures of a desktop release, which are the PC's own in the container
// ADP reads.
//
// Nothing about the drawing changes between the two. A desktop build is a PC
// build — DAAD READY's three desktop BATs all call DRF and DRB with "pc
// vga256" — so the screen is 320x200, the palette is 256 colours with DAAD's
// own sixteen at the bottom, and the shift that puts them there is
// pcScreen's. What differs is where the pixels end up: the PC writes one .MSD
// a drawing and ADP reads one archive.
//
// The mode is DAT5_COLORMODE_PLANAR8, which is eight complete bitplanes, and
// it is the mode the kit asks for: "-format=dat5 -mode=planar8" in all three
// of WINDOWS_EXPERIMENTAL.BAT:131, MACOS_EXPERIMENTAL.BAT:126 and
// LINUX_EXPERIMENTAL.BAT. Eight planes rather than the Amiga's four because
// ADP reads the colour mode as the screen it is to open: 320x200 of eight
// planes or more is a VGA and the same of four is a VGA16 (dmg.cpp:896-901),
// and a VGA16 would throw away 240 of the palette the PC's pictures carry.
//
// What the kit cannot do, and this does, is reserve the bottom of the palette.
// Its BATs pass "-remap=16-255" for exactly that, and the option is a no-op on
// input like ours: the remap is refused unless the image's palette fits in the
// range it names, and a PCX always reports 256 entries whatever the drawing
// uses (ReindexPaletteRange, tool_dmg.cpp:1685-1691 — "Image palette does not
// fit in requested remap range"). Measured with ADP's own dmg over the
// pictures of the example, in every remap mode it has: all six come out
// C:000-255, with the drawing sitting on top of the entries DAAD draws text
// with. Which matters here and not on the Atari, because these drawings use
// the bottom of the palette — picture 003 of La Aventura Original uses colours
// 0 to 3 and leaves entry 7 black, so text in INK 7 would be black on black.
//
// So the shift is ours and the palette goes in whole, from entry 0, with
// DAAD's sixteen where the interpreter expects them. It is the same arithmetic
// the .MSD gets, measured against SCRMAKER — see pcPalette and pcShift.

// desktopPlanes is how many bitplanes a 256-colour picture is cut into.
const desktopPlanes = 8

// desktopDAT5Image turns one of the PC's PCX files into the picture a desktop
// archive holds.
func desktopDAT5Image(file []byte, lines int) (dat5Image, error) {
	canvas, err := pcScreen(file, lines)
	if err != nil {
		return dat5Image{}, err
	}

	if lines == 0 {
		canvas = desktopTrim(canvas)
	}

	return dat5Image{
		palette: canvas.palette,
		pixels:  desktopPlanar(canvas.pixels, canvas.width, canvas.height),
		depth:   desktopPlanes,
		at:      canvas.at,
		width:   canvas.width,
		height:  canvas.height,
	}, nil
}

// desktopTrim cuts a drawing down to its own last row with something in it.
//
// It is pictureLines by another name — the Spectrum does this to every screen
// it carries — and here it is what lets a build get away without IMGLINES. The
// trees that borrow the 68000 machines' drawings hold them as whole 320x200
// screens, placed where the edition's index said they were, so a picture's own
// height is the canvas and not the drawing: without this, carrying each one "as
// tall as it is" means carrying a hundred rows of black apiece.
//
// Which is not a size problem — black is one long match to ZX0 — but a time
// one. Measured over the drawings of La Aventura Original: 2928 rows against
// 6000, and the coder is the whole of what a desktop release costs to build.
//
// Only when no height was asked for. A build that says --lines means it, and
// cropping further would be answering a different question.
//
// The background is the colour the drawing was written on, which is entry zero
// of the file and pcReservedColours after pcScreen has moved everything up to
// make room for DAAD's own sixteen. A picture with nothing in it keeps one row,
// because that is the least an entry can declare.
func desktopTrim(canvas pcCanvas) pcCanvas {
	last := 1

	for y := range canvas.height {
		row := canvas.pixels[y*canvas.width:][:canvas.width]

		for _, p := range row {
			if p != pcReservedColours {
				last = y + 1

				break
			}
		}
	}

	canvas.height = last
	canvas.pixels = canvas.pixels[:last*canvas.width]

	return canvas
}

// desktopPlanar cuts a screen of palette entries into eight bitplanes, one
// complete bitmap after another and the lowest bit first.
//
// It is the Amiga's order with four more planes, and it is measured: the same
// pictures through ADP's own dmg with -mode planar8 and -nocompress come back
// byte for byte what this writes, and not what the other candidate — the
// planes interleaved row by row — writes.
//
// A row is padded to a whole number of words rather than bytes, which is what
// DMG_DAT5StoredImageSize asks for: (width + 15) >> 4 words a row, times the
// height, times the planes (dmg.h:332-339). It costs nothing at 256 or 320
// pixels and is not nothing at 300.
func desktopPlanar(screen []byte, width, height int) []byte {
	stride := (width + 15) / 16 * 2

	out := make([]byte, 0, stride*height*desktopPlanes)

	for plane := range desktopPlanes {
		for y := range height {
			row := screen[y*width:][:width]

			for at := 0; at < stride*8; at += 8 {
				var packed byte

				for i := range 8 {
					if x := at + i; x < width {
						packed = packed<<1 | row[x]>>plane&1

						continue
					}

					packed <<= 1
				}

				out = append(out, packed)
			}
		}
	}

	return out
}

// desktopDAT5Archive is the archive a desktop release carries.
func desktopDAT5Archive(
	pictures, sounds map[int][]byte, lines int, report Progress,
) ([]byte, error) {
	return dat5Archive(dat5Planar8, pictures, sounds, lines, report)
}
