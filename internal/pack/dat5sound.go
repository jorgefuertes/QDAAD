package pack

import (
	"encoding/binary"
	"fmt"

	"github.com/jorgefuertes/QDAAD/internal/media"
)

// The samples a DAT5 archive can carry beside its drawings.
//
// An entry is a sound when byte 0x08 is 1, and after that almost nothing about
// an image entry applies: there is no palette, no geometry, and **no
// compression** — the ZX0 flag is read for pictures only (dmg.cpp:1005-1015),
// so the PCM goes in as it lay in the file. What the entry says is the rate and
// the depth, and that is all:
//
//	0x08  1  type, 1 for a sound
//	0x09  1  the rate, as an index into the eight the player has
//	0x0A  2  flags: 0x01 is sixteen bits a sample, 0x10 is not fixed
//	        the rest of the entry is zero
//
// Measured against ADP's own dmg rather than read off the structure: a mono
// 8-bit WAV goes in as type 1, index 2 for 9.5 kHz, flags 0x0010, and the data
// in the archive is byte for byte the data chunk of the file. A 16-bit one is
// the same with flags 0x0011. See script/compare-dmg.sh.
const (
	dat5Sound = 1
	// dat5Sound16 says the samples are sixteen bits. ADP reads it as the one
	// thing that changes how it plays them back.
	dat5Sound16 = 0x0001
	// dat5SoundFloating is set on every sample the reference writes. It is the
	// bit that means "not fixed", which is a question about where a picture is
	// pinned and means nothing for a sound — but it is what dmg writes, and a
	// flag that differs is a flag somebody will wonder about.
	dat5SoundFloating = stDAT5Floating
)

// dat5Sounds turns the WAV files of a build into entries, and refuses the ones
// the player could not do anything useful with.
//
// It reports the rate it had to settle for, because a sample recorded at 11 kHz
// and filed under 9.5 plays slow, and the only sign of it otherwise is that the
// sound is wrong. ADP's own dmg says the same thing — "Unsupported sample rate
// 11025 Hz, using nearest supported rate 9500 Hz".
func dat5Sounds(sounds, pictures map[int][]byte) (map[int][]byte, error) {
	if len(sounds) == 0 {
		return nil, nil
	}

	out := make(map[int][]byte, len(sounds))

	for _, n := range sortedKeys(sounds) {
		if n < 0 || n >= stArchiveSlots {
			return nil, fmt.Errorf(
				"sound %d: an archive holds %d slots, numbered from zero", n, stArchiveSlots)
		}

		if _, taken := pictures[n]; taken {
			return nil, fmt.Errorf(
				"slot %d has both a picture and a sound, and an entry is one or the other: "+
					"a sample is played by pointing PICTURE at its own slot", n)
		}

		body, err := dat5SoundEntry(sounds[n])
		if err != nil {
			return nil, fmt.Errorf("sound %d: %w", n, err)
		}

		out[n] = body
	}

	return out, nil
}

// dat5SoundEntry is one sample: its entry and the PCM behind it.
//
// The offset and the length are left at zero, as they are for a picture: only
// the archive knows where the data will land.
func dat5SoundEntry(file []byte) ([]byte, error) {
	sound, err := media.ReadWAV(file)
	if err != nil {
		return nil, err
	}

	index, _ := media.DAT5SampleRate(sound.Hz)

	out := make([]byte, stDAT5Entry, stDAT5Entry+len(sound.Samples))

	out[0x08] = dat5Sound
	out[0x09] = byte(index)

	flags := uint16(dat5SoundFloating)
	if sound.Bits == 16 {
		flags |= dat5Sound16
	}

	binary.BigEndian.PutUint16(out[0x0A:], flags)

	// Nothing resamples the data, which is what makes the rate worth telling
	// somebody about: the player reads the samples at the rate the entry names,
	// so a file recorded at another one is that much slower or faster. See
	// dat5ResampledNote.
	return append(out, sound.Samples...), nil
}

// dat5ResampledNote is what to say about a sample whose rate the player does
// not have, and the empty string when it has it.
//
// Said out loud rather than done quietly, which is the rule everywhere here: a
// sound that plays slow is wrong in a way nothing reports, and the only clue in
// the release is that it sounds odd.
func dat5ResampledNote(n int, file []byte) string {
	sound, err := media.ReadWAV(file)
	if err != nil {
		return ""
	}

	if _, rate := media.DAT5SampleRate(sound.Hz); rate != sound.Hz {
		return fmt.Sprintf(
			"sound %d was recorded at %d Hz and the player has no such rate: "+
				"it goes in at %d and plays %s",
			n, sound.Hz, rate, slowerOrFaster(sound.Hz, rate))
	}

	return ""
}

func slowerOrFaster(was, is int) string {
	if is < was {
		return "slower"
	}

	return "faster"
}
