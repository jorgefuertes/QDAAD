package pack

import (
	"os"
	"testing"

	"github.com/jorgefuertes/QDAAD/internal/media"
	"github.com/jorgefuertes/QDAAD/internal/runtime"
	"github.com/stretchr/testify/require"
)

func c64Companions(t *testing.T) map[string][]byte {
	t.Helper()

	companions, err := runtime.Companions(runtime.C64)
	require.NoError(t, err)

	return companions
}

// c64FileFrom pulls one file off a 1541 image by name.
func c64FileFrom(t *testing.T, image []byte, name string) []byte {
	t.Helper()

	disk, err := media.NewD64(image)
	require.NoError(t, err)

	files, err := disk.Files()
	require.NoError(t, err)

	for _, f := range files {
		if f.Name == name {
			return f.Data
		}
	}

	t.Fatalf("%s is not on the disk", name)

	return nil
}

// The splice, against the real thing.
//
// APART1 on Barron_C64.d64 is apart1.prg with C64bold.CHR in its middle and
// nothing else changed, so the stock path has an oracle for all 2100 bytes.
// That settles the two numbers this file is made of at once: get the offset
// wrong and the font lands in the loader, get the window wrong and the code
// behind it goes.
func TestTheCommodoreFontIsSplicedWhereTheKitSplicesIt(t *testing.T) {
	const barron = "../../work/aventuras/The_Secret_Of_Barron_Wood/Barron_C64.d64"

	raw, err := os.ReadFile(barron)
	if err != nil {
		t.Skipf("%s is not in the checkout: nothing to compare against", barron)
	}

	got, err := c64Charset(nil, c64Companions(t))
	require.NoError(t, err)
	require.Len(t, got, c64PartSize)

	theirs := c64FileFrom(t, raw, "APART1")
	require.Equal(t, theirs, got, "APART1, byte for byte")
}

// An adventure's own font replaces the stock one, which is the whole point of
// the window: without it the objects lose their icons.
func TestTheCommodoreFontTakesTheAdventuresOwn(t *testing.T) {
	companions := c64Companions(t)

	mine := make([]byte, charsetSize)
	for i := range mine {
		mine[i] = byte(i)
	}

	got, err := c64Charset(mine, companions)
	require.NoError(t, err)

	require.Equal(t, mine, got[c64FontAt:c64FontAt+charsetSize])

	// And the sixteen bytes in front and thirty-six behind are apart1.prg's,
	// untouched: they are the load address, the part header and the code that
	// puts the font where the VIC can see it.
	part := companions["apart1.prg"]
	require.Equal(t, part[:c64FontAt], got[:c64FontAt])
	require.Equal(t, part[c64FontAt+charsetSize:], got[c64FontAt+charsetSize:])
}

// A .chr with the 128-byte header the kit's own fonts carry is taken too, which
// is what every other machine's charset path does.
func TestTheCommodoreFontTakesAHeaderedCharset(t *testing.T) {
	withHeader := make([]byte, charsetHeader+charsetSize)
	for i := range charsetSize {
		withHeader[charsetHeader+i] = byte(255 - i)
	}

	got, err := c64Charset(withHeader, c64Companions(t))
	require.NoError(t, err)

	require.Equal(t, withHeader[charsetHeader:], got[c64FontAt:c64FontAt+charsetSize])

	_, err = c64Charset(make([]byte, 100), c64Companions(t))
	require.ErrorContains(t, err, "a charset is")
}
