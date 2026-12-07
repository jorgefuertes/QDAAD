package media

import (
	"encoding/binary"
	"fmt"
)

// The WAV a sample comes in as, which is the one format a person has on disk
// after recording anything.
//
// RIFF is a container of chunks and this reads two of them: "fmt " says what
// the samples are, "data" is the samples. Everything else — the LIST a recorder
// writes its name into, the fact chunk, the cue points — is walked past, which
// is the whole reason a reader has to walk rather than seek: the two chunks it
// wants are not at fixed offsets and in a file out of a real editor they are
// usually not where the minimal writers put them.
//
// Only PCM is read. A WAV can hold A-law, ADPCM and a dozen other things behind
// the same extension, and a release that quietly played static would be worse
// than one that refused to build.
type WAV struct {
	// Hz is the rate the file says it was recorded at. What goes in the archive
	// is the nearest rate the player has, which is not this one — see
	// DAT5SampleRate.
	Hz int
	// Bits is 8 or 16. Eight-bit samples are unsigned and sixteen-bit ones are
	// signed little-endian, which is the format's own rule and not a choice.
	Bits int
	// Samples is the PCM as it lay in the file. Nothing here resamples or
	// requantises: ADP's own dmg does not either, and a converter in the middle
	// would be a second place for a sound to change.
	Samples []byte
}

const (
	riffHeader = 12
	chunkHead  = 8
	// wavPCM is the only format code read. 1 is PCM; 0xFFFE is the extensible
	// header that may also be PCM, and is not read, because telling requires
	// the sub-format GUID and nothing here writes one.
	wavPCM = 1
)

// ReadWAV takes the samples out of a RIFF file.
func ReadWAV(file []byte) (*WAV, error) {
	if len(file) < riffHeader ||
		string(file[0:4]) != "RIFF" || string(file[8:12]) != "WAVE" {
		return nil, fmt.Errorf("this is not a WAV: a RIFF file starts RIFF....WAVE")
	}

	out := &WAV{}

	var channels int

	for at := riffHeader; at+chunkHead <= len(file); {
		name := string(file[at : at+4])
		size := int(binary.LittleEndian.Uint32(file[at+4:]))
		body := at + chunkHead

		if size < 0 || body+size > len(file) {
			return nil, fmt.Errorf("the %q chunk says %d bytes and the file has %d left",
				name, size, len(file)-body)
		}

		switch name {
		case "fmt ":
			const smallest = 16

			if size < smallest {
				return nil, fmt.Errorf("a fmt chunk is at least %d bytes and this is %d",
					smallest, size)
			}

			if format := binary.LittleEndian.Uint16(file[body:]); format != wavPCM {
				return nil, fmt.Errorf(
					"this WAV is format %d and only PCM, which is 1, can be read", format)
			}

			channels = int(binary.LittleEndian.Uint16(file[body+2:]))
			out.Hz = int(binary.LittleEndian.Uint32(file[body+4:]))
			out.Bits = int(binary.LittleEndian.Uint16(file[body+14:]))

		case "data":
			out.Samples = file[body : body+size]
		}

		// Chunks are padded to an even length and the pad is not counted in
		// the size, which is the one rule of RIFF everybody forgets.
		at = body + size + size%2
	}

	return out, out.valid(channels)
}

// valid is what the player can be handed, which is narrower than what the
// format can hold.
func (w *WAV) valid(channels int) error {
	switch {
	case w.Hz == 0:
		return fmt.Errorf("this WAV has no fmt chunk")
	case len(w.Samples) == 0:
		return fmt.Errorf("this WAV has no data chunk, or it is empty")
	case w.Bits != 8 && w.Bits != 16:
		return fmt.Errorf("a sample is 8 or 16 bits and this one is %d", w.Bits)
	case channels != 1:
		// The reference refuses this too rather than mixing it down — "use
		// -audio-8bit to import it as 8-bit mono" — and a sample mixed quietly
		// is a sound nobody asked for.
		return fmt.Errorf(
			"a sample is mono and this one has %d channels: mix it down before building",
			channels)
	}

	return nil
}

// The rates the player has, in hertz, in the order it numbers them. A sample
// goes into the archive under the index of one of these and the data is not
// touched, so a file recorded at anything else plays at the nearest of them
// and is that much slower or faster. ADP's own dmg does the same and says so;
// see DAT5SampleRate.
//
// include/dmg.h, DMG_KHZ.
var dat5Rates = []int{5000, 7000, 9500, 15000, 20000, 30000, 44100, 48000}

// DAT5SampleRate picks the rate a sample is filed under, and says which it is
// in hertz so that a caller can tell somebody what happened to their sound.
func DAT5SampleRate(hz int) (index int, rate int) {
	best, distance := 0, -1

	for i, r := range dat5Rates {
		gap := r - hz
		if gap < 0 {
			gap = -gap
		}

		if distance < 0 || gap < distance {
			best, distance = i, gap
		}
	}

	return best, dat5Rates[best]
}
