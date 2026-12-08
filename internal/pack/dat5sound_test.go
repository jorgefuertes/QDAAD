package pack

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

// The samples a DAT5 archive carries, which script/compare-dmg.sh holds against
// ADP's own dmg over a real WAV. What these say is the shape of an entry, and
// what is refused.

// wavFixtureFrames is how long every fixture here is. One length does for all
// of them: what these tests are about is the header, the rate and the depth,
// and none of them is about the duration.
const wavFixtureFrames = 400

// wavFixture writes a mono PCM WAV by hand, so that a test says what is in the
// sound it is about.
func wavFixture(t *testing.T, hz, bits, channels int) []byte {
	t.Helper()

	pcm := make([]byte, 0, wavFixtureFrames*channels*bits/8)

	for i := range wavFixtureFrames {
		v := math.Sin(2 * math.Pi * float64(i) / 32)

		for range channels {
			if bits == 8 {
				pcm = append(pcm, byte(int(128+120*v)))

				continue
			}

			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(int16(30000*v)))
		}
	}

	block := channels * bits / 8

	out := append([]byte("RIFF"), make([]byte, 4)...)
	binary.LittleEndian.PutUint32(out[4:], uint32(36+len(pcm)))
	out = append(out, "WAVEfmt "...)
	out = binary.LittleEndian.AppendUint32(out, 16)
	out = binary.LittleEndian.AppendUint16(out, 1) // PCM
	out = binary.LittleEndian.AppendUint16(out, uint16(channels))
	out = binary.LittleEndian.AppendUint32(out, uint32(hz))
	out = binary.LittleEndian.AppendUint32(out, uint32(hz*block))
	out = binary.LittleEndian.AppendUint16(out, uint16(block))
	out = binary.LittleEndian.AppendUint16(out, uint16(bits))
	out = append(out, "data"...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(pcm)))

	return append(out, pcm...)
}

// An entry is a sound when byte 0x08 is 1, and the rest of it says only the
// rate and the depth: no palette, no geometry, and no compression — the PCM
// goes in as it lay in the file.
func TestASoundEntrySaysTheRateAndNothingElse(t *testing.T) {
	entry, err := dat5SoundEntry(wavFixture(t, 15000, 8, 1))
	require.NoError(t, err)

	require.Equal(t, byte(dat5Sound), entry[0x08])
	require.Equal(t, byte(3), entry[0x09], "15000 Hz is the fourth rate the player has")
	require.Equal(t, uint16(0x0010), binary.BigEndian.Uint16(entry[0x0A:]))

	// Everything an image entry would use is zero here.
	require.Equal(t, make([]byte, 20), entry[0x0C:stDAT5Entry])

	// And the data is the file's, untouched and uncompressed.
	require.Len(t, entry[stDAT5Entry:], wavFixtureFrames)
}

// Sixteen bits is one bit of the flags and changes nothing else.
func TestASixteenBitSampleSaysSo(t *testing.T) {
	entry, err := dat5SoundEntry(wavFixture(t, 15000, 16, 1))
	require.NoError(t, err)

	require.Equal(t, uint16(0x0011), binary.BigEndian.Uint16(entry[0x0A:]))
	require.Len(t, entry[stDAT5Entry:], wavFixtureFrames*2)
}

// Stereo is refused rather than mixed down, which is the reference's answer
// too: a sample quietly halved is a sound nobody asked for.
func TestAStereoSampleIsRefused(t *testing.T) {
	_, err := dat5SoundEntry(wavFixture(t, 15000, 8, 2))
	require.ErrorContains(t, err, "a sample is mono")
}

// A slot holds a drawing or a sound and never both, because the interpreter
// finds a sample by pointing PICTURE at its own slot.
func TestASlotIsAPictureOrASoundAndNotBoth(t *testing.T) {
	_, err := desktopDAT5Archive(
		map[int][]byte{7: pcx(t, 16, 8, 1)},
		map[int][]byte{7: wavFixture(t, 15000, 8, 1)},
		0, nil)
	require.ErrorContains(t, err, "both a picture and a sound")
}

// The two share one table and one numbering, so the table runs from the lowest
// of either to the highest.
func TestSoundsAndPicturesShareTheTable(t *testing.T) {
	archive, err := desktopDAT5Archive(
		map[int][]byte{7: pcx(t, 16, 8, 1)},
		map[int][]byte{100: wavFixture(t, 15000, 8, 1)},
		0, nil)
	require.NoError(t, err)

	require.Equal(t, 7, int(archive[10])<<8|int(archive[11]))
	require.Equal(t, 100, int(archive[12])<<8|int(archive[13]))

	// And slot 100 is the sound, at the far end of the table.
	entry := archive[stDAT5Header+(100-7)*stDAT5Entry:][:stDAT5Entry]
	require.Equal(t, byte(dat5Sound), entry[0x08])
	require.NotZero(t, binary.BigEndian.Uint32(entry[0x00:]), "it has data behind it")
}

// A rate the player does not have is said out loud, because nothing resamples
// the data: the sound plays slow and the release says nothing otherwise.
func TestASampleAtAnOddRateIsReported(t *testing.T) {
	require.Contains(t,
		dat5ResampledNote(100, wavFixture(t, 11025, 8, 1)),
		"recorded at 11025 Hz")

	require.Contains(t,
		dat5ResampledNote(100, wavFixture(t, 11025, 8, 1)),
		"plays slower")

	// And a rate it does have is not worth a line.
	require.Empty(t, dat5ResampledNote(100, wavFixture(t, 15000, 8, 1)))
}
