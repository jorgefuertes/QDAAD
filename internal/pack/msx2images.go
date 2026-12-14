package pack

import (
	"encoding/binary"
	"fmt"

	"github.com/jorgefuertes/QDAAD/internal/zx0"
)

// The pictures of an MSX2 build, which are neither a screen dump nor a
// compressed one: they are a recording of the video chip being told to draw.
//
// Every other machine here hands its interpreter pixels. This one hands it a
// V9938 command — HMMC, which copies a rectangle into video memory — followed
// by the pixels that command is to be fed, in pieces small enough for the
// engine's buffer. The chip does the drawing and the interpreter only shovels.
//
// The format is msx2daad's, not DAAD's, and it is documented twice over: in the
// header comment of work/msx2daad/bin/imgwizard.php, which is the converter
// DAAD READY's MSX2 target runs and so the oracle here, and in
// work/msx2daad/src/daad_platform_msx2.c, which is the engine that reads it.
// script/compare-imgwizard.sh holds what this writes against what that writes.
//
// A file is a four-byte magic and then a run of chunks, each one a type, the
// length of its extra header and the length of its data:
//
//	"IMG8"         the magic, and the 8 is the screen mode
//	INFO      128  how many chunks follow, how big the drawing is, what kind
//	FIXEDIMG  129  where on the screen it goes
//	V9938CMD   20  the fifteen bytes of the HMMC command
//	V9938DATA  21  the pixels, compressed, one chunk per bufferful — many of these
//
// There is no palette chunk and that is not an omission: screen 8 is 256 fixed
// colours, three bits of green, three of red and two of blue in every byte, so
// there is nothing to say about them. The modes below 8 are paletted and would
// carry one.
const (
	// msx2Magic is the four bytes a file starts with. The last is the screen
	// mode and the engine reads it back to know what it is looking at.
	msx2Magic = "IMG8"
	// msx2PictureSuffix is the extension, and it is the screen mode again:
	// the engine builds "000.IM8" from a mould with the mode written into it
	// at build time, so a release's pictures and its interpreter have to agree
	// on the mode. See SCREEN_CHAR in daad_platform_msx2.h.
	msx2PictureSuffix = ".IM8"
)

// The chunk types this writes. The format has a dozen more — palettes,
// pauses, redirections, the two deprecated bitmap kinds — and a picture
// converted the way DAAD READY converts one uses these four and no others.
const (
	msx2ChunkCommand     = 20
	msx2ChunkCommandData = 21
	msx2ChunkInfo        = 128
	msx2ChunkFixedImage  = 129
)

const (
	// msx2ChunkSize is the most pixels one data chunk may be asked to carry,
	// and msx2ChunkDataMax the most it may come out as once compressed. The
	// second is the engine's buffer and the real limit; the first is where the
	// search for a chunk that fits starts from.
	msx2ChunkSize    = 2043
	msx2ChunkDataMax = 2040
	// msx2CompressionZX0 is the compressor's number in the chunk header. The
	// engine reads raw, run coding and this one — Pletter is in its source and
	// switched off in the build it ships, which names the define
	// "_COMPRESSOR_PLETTER" to disable it.
	//
	// ZX0 is what this writes and run coding is what DAAD READY's target
	// passes, and
	// the difference is a second and a half a drawing. These pictures are the
	// 16-bit editions' artwork, which is dithered, and run coding is the wrong
	// tool for it: over the twenty-nine drawings of part one RLE gets 564992
	// bytes of pixels down to 257159 and ZX0 to 160883. A 720K floppy on an
	// MSX reads a handful of kilobytes a second and the engine caches nothing
	// — the build it ships has no RAM mapper — so every one of those bytes is
	// read again each time a location is entered.
	msx2CompressionZX0 = 3
	// msx2ScratchSize is how much a chunk may hold uncompressed when it is
	// ZX0, and it is the decompressor's own limit rather than a choice: it
	// decodes into a hidden strip of video memory at Y=468..511 and then
	// streams that to the chip. "Caller GUARANTEES uncompSize <= 11264",
	// utils_dzx0data.c:9 — and nothing enforces it on the writing side, so
	// this does.
	msx2ScratchSize = 11264
	// msx2HMMC is the V9938 command that takes a rectangle from the CPU and
	// puts it in video memory. 0xF0 is the opcode with no logical operation,
	// which is the one to use when nothing underneath has to show through.
	msx2HMMC = 0xF0
)

// The screen an MSX2 picture is cut out of, and what a file of one looks like.
const (
	msx2Width  = 256
	msx2Height = 212
	// msx2BSaveHeader is the seven bytes an MSX puts in front of anything it
	// saves out of memory: a marker, the first address, the last and the entry
	// point. The converter reads past them and so does this.
	msx2BSaveHeader = 7
)

// msx2PictureFile is how long an .SC8 is: the header and a whole screen, one
// byte to the pixel.
const msx2PictureFile = msx2BSaveHeader + msx2Width*msx2Height

// msx2Picture turns a screen 8 dump into the file the MSX2 interpreter opens.
//
// lines is how many pixel rows of the drawing to carry, or zero to take it down
// to its own last row with anything on it. Zero is this packager's answer and
// the reference has no way of giving it: DAAD READY crops every drawing in a
// build to one IMGLINES, which is 96 everywhere in the kit. See pictureLines,
// which makes the same choice on the Spectrum for the same reasons.
func msx2Picture(file []byte, lines int) ([]byte, error) {
	if len(file) != msx2PictureFile {
		return nil, fmt.Errorf(
			"a screen 8 dump is %d bytes — seven of header and a %dx%d screen — and this one is %d",
			msx2PictureFile, msx2Width, msx2Height, len(file))
	}

	screen := file[msx2BSaveHeader:]

	if lines == 0 {
		lines = msx2Lines(screen)
	}

	if lines < 1 || lines > msx2Height {
		return nil, fmt.Errorf("a picture is 1 to %d lines, not %d", msx2Height, lines)
	}

	rectangle := screen[:lines*msx2Width]

	command, data, err := msx2Sequence(rectangle, lines)
	if err != nil {
		return nil, err
	}

	// The count is every chunk in the file, this one included, and it is the
	// one field that cannot be written until the rest is built.
	chunks := 3 + len(data)

	out := make([]byte, 0, len(msx2Magic)+64+len(command)+len(data)*msx2ChunkDataMax)
	out = append(out, msx2Magic...)
	out = append(out, msx2Info(chunks, msx2Width, lines)...)
	out = append(out, msx2FixedImage(msx2TopOfScreen)...)
	out = append(out, command...)

	for _, chunk := range data {
		out = append(out, chunk...)
	}

	return out, nil
}

// msx2TopOfScreen is the Y every picture here is pinned to, for the reason
// plus3TopOfScreen gives on the Spectrum: a drawing left to float lands
// wherever the text window happens to be by the time a PICTURE runs, which is
// under the text.
const msx2TopOfScreen = 0

// msx2Lines is how tall a drawing really is: down to the last row with a pixel
// in it that is not the background.
//
// Colour zero is the background and not a guess about this format: screen 8
// packs the colour into the byte, so a byte of zero is black with nothing on
// it, and an MSX clears its screen to it. A drawing with nothing in it at all
// still gets one row, because that is the least the chip can be asked to copy.
func msx2Lines(screen []byte) int {
	for y := msx2Height - 1; y >= 0; y-- {
		row := screen[y*msx2Width : (y+1)*msx2Width]
		for _, b := range row {
			if b != 0 {
				return y + 1
			}
		}
	}

	return 1
}

// msx2Info is the chunk that says what the file holds.
func msx2Info(chunks, width, height int) []byte {
	const (
		infoVersion = 1
		// What a pixel is and what the colours mean, as the format numbers
		// them: BD8, which is a byte to the pixel, and GRB332, which is how
		// that byte is read. The chip is a V9938.
		pixelBD8      = 4
		paletteGRB332 = 1
		chipsetV9938  = 2
	)

	out := msx2Header(msx2ChunkInfo, 10, 0)
	out = append(out, infoVersion)
	out = binary.LittleEndian.AppendUint16(out, uint16(chunks))
	out = binary.LittleEndian.AppendUint16(out, uint16(width))
	out = binary.LittleEndian.AppendUint16(out, uint16(height))

	return append(out, pixelBD8, paletteGRB332, chipsetV9938)
}

// msx2FixedImage is the chunk that pins what follows to a place on the screen.
// Without it the engine puts the picture wherever its graphics window is.
//
// Only the height is a parameter. Everything this writes is as wide as the
// screen and starts at its left edge — a drawing because that is what a DAAD
// illustration is, and the character set because it is a strip of glyphs cut
// to the same width — so an X would be a nought in every call.
func msx2FixedImage(y int) []byte {
	out := msx2Header(msx2ChunkFixedImage, 4, 0)
	out = binary.LittleEndian.AppendUint16(out, 0)

	return binary.LittleEndian.AppendUint16(out, uint16(y))
}

// msx2Header is the five bytes every chunk begins with: what it is, how long
// its extra header is and how long its data is.
func msx2Header(kind byte, extra, data int) []byte {
	out := make([]byte, 0, 5+extra+data)
	out = append(out, kind)
	out = binary.LittleEndian.AppendUint16(out, uint16(extra))

	return binary.LittleEndian.AppendUint16(out, uint16(data))
}

// msx2Sequence builds the command and the data chunks that draw a rectangle.
//
// The first pixel does not travel with the others, and that is the part of
// this worth knowing. HMMC takes its first byte from register 44, which the
// command itself carries, and only then starts reading the port — so the
// command is loaded with pixel zero and the stream begins at pixel one. Hand
// over all of them and the drawing comes out one pixel along, every row of it.
//
// It has to be the real pixel and not the first byte of the compressed stream,
// which for RLE is a control byte and not a colour at all.
func msx2Sequence(rectangle []byte, lines int) (command []byte, data [][]byte, err error) {
	if len(rectangle) == 0 {
		return nil, nil, fmt.Errorf("a picture of no pixels")
	}

	command = msx2Header(msx2ChunkCommand, 1, 15)
	command = append(command, 1) // one command, covering the whole rectangle

	for _, word := range []int{0, 0, 0, msx2TopOfScreen, msx2Width, lines} {
		command = binary.LittleEndian.AppendUint16(command, uint16(word))
	}

	command = append(command,
		rectangle[0], // the colour register, preloaded with pixel zero
		0,            // the argument register, which this command has no use for
		msx2HMMC,
	)

	chunks, err := msx2Chunks(rectangle[1:])
	if err != nil {
		return nil, nil, err
	}

	return command, chunks, nil
}

// msx2Chunks cuts the pixels into the pieces the engine can take.
//
// What decides a cut is the compressed size and not the uncompressed one: the
// engine reads a chunk into a buffer of msx2ChunkDataMax and a chunk that
// comes out longer than that has to be fed fewer pixels and compressed again.
// So this is a search, and it is the reference's search, step for step
// (buildV9938CmdSequence in imgwizard.php): start from a bufferful, and while
// the result is too long, take sizeDelta pixels off and shrink sizeDelta by a
// twentieth.
//
// Shrinking by a twentieth rather than halving is what makes the chunks come
// out the sizes they do, and a chunk that is one pixel longer than the
// reference's is a file that differs from there to the end.
func msx2Chunks(stream []byte) ([][]byte, error) {
	var out [][]byte

	// The most pixels one chunk may hold, which the growth below stops at.
	room := min(len(stream), msx2ScratchSize)

	for at := 0; at < len(stream); {
		size := min(len(stream)-at, msx2ChunkSize)
		delta := msx2ChunkSize / 2

		var payload []byte

		for {
			if size < 1 {
				return nil, fmt.Errorf(
					"no number of pixels from %d compresses into %d bytes", at, msx2ChunkDataMax)
			}

			payload = zx0.Compress(stream[at : at+size])

			// The last chunk, and it fits: there is nothing after it to make
			// room for.
			if at+size >= len(stream) && len(payload) <= msx2ChunkDataMax {
				break
			}

			switch {
			case len(payload) < msx2ChunkDataMax-1:
				// Room to spare. The reference would take more pixels in here
				// if there were any left over that it had not already taken,
				// which with RLE there never are: the first bite is a whole
				// bufferful. The branch is kept because the search is the
				// reference's and not ours to tidy.
				if delta > 0 && at+size < len(stream) && size < room {
					size = min(min(size+delta, len(stream)-at), room)

					continue
				}
			case len(payload) > msx2ChunkDataMax:
				size -= delta
				delta = int(float64(delta) * 0.95)

				continue
			}

			break
		}

		out = append(out, msx2DataChunk(size, payload))
		at += size
	}

	return out, nil
}

// msx2DataChunk wraps a compressed run of pixels: which compressor made it and
// how many pixels it came from, so the engine knows when it has them all.
func msx2DataChunk(pixels int, payload []byte) []byte {
	out := msx2Header(msx2ChunkCommandData, 3, len(payload))
	out = append(out, msx2CompressionZX0)
	out = binary.LittleEndian.AppendUint16(out, uint16(pixels))

	return append(out, payload...)
}

// msx2PictureName is what a picture is called on the disk. The engine builds
// it from a mould — "000     IM8" as an 11-byte CP/M name — and writes the
// number over the three digits.
func msx2PictureName(number int) string {
	return fmt.Sprintf("%03d%s", number, msx2PictureSuffix)
}
