#!/usr/bin/env bash
#
# Holds our pictures against SCRMAKER's, over the same files.
#
# The fourth of the comparisons. compare-drf checks the two front ends against
# each other, compare-drb the two linkers, compare-daadmaker the Spectrum tapes;
# this one checks that the picture files a release carries are the bytes the
# reference converter writes.
#
# Three targets, because one tool converts for all of them. A PC release carries
# .MSD files made from PCX, an esxDOS Spectrum release carries .ZX files made
# from SCR, and a ZX-Uno one carries .ZXU — three platforms of the same binary,
# which is why they are compared in one place rather than three.
#
# It matters more than its size suggests, and differently on each. A .MSD is a
# header, the palette and the pixels, and two of those three are quietly
# rearranged on the way in: every pixel moves up sixteen places and the palette
# moves with it, to leave DAAD its own sixteen colours at the bottom for the
# text. Get the shift wrong and the picture still draws — in the wrong colours,
# with no error anywhere. A .ZX has no palette and no compression, and its one
# difficulty is the other way round: a Spectrum interleaves its pixel rows, the
# file does not, and a stride read wrong gives a picture that is all there with
# its eighths shuffled. A .ZXU is that difficulty twice over — the colours are a
# second plane laid out the same way — with a palette in front of both.
#
# What the ZX-Uno leg does not prove is worth saying plainly, because it is the
# one place here where the reference is not the authority. SCRMAKER is handed a
# hicolour screen and has no idea how one is made out of a screen coloured by
# cells; neither has the interpreter, which paints whatever it is given. So this
# leg is an oracle for the file — the nine header bytes, the block size, where
# the palette sits, and the de-interleaving of both planes — and not for the
# expansion rule or for what is in the palette, which are this packager's own
# decisions. Those are checked in internal/pack/zxuno_test.go, and in the end by
# looking at the thing in ZEsarUX.
#
# The oracle is work/additional_sources/SCRMAKER.PAS, built here with the two
# stub units in script/scrmaker/. See that directory's README.
#
# The fixtures are generated rather than shipped: DAAD READY's IMAGES/PC is
# empty, and a handful of files written to order covers more than a sample would
# — a flat screen is all runs, an alternating one is all literals, and both of
# those are the PCX encoding's edges. The Spectrum's are chosen for the other
# question: a screen whose every byte says where it came from catches a stride
# read wrong, which a photograph would hide.
#
# Needs fpc to build SCRMAKER, python3 to write the fixtures, and iconv for the
# template DAAD READY ships in ISO-8859-1.
#
# Run it from anywhere: make compare-scrmaker, or script/compare-scrmaker.sh.

set -uo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

readonly SOURCE="work/additional_sources/SCRMAKER.PAS"
readonly STUBS="script/scrmaker"
readonly TEMPLATE="work/DRC/BLANK_ES.DSF"
readonly BUILD_DIR="tmp/compare-scrmaker"
readonly SCRMAKER="${BUILD_DIR}/scrmaker"
readonly QDAAD="${BUILD_DIR}/qdaad"
readonly QPACK="${BUILD_DIR}/qpack"

# The screen a VGA256 build draws on, and the height PC.BAT gives a picture:
# IMGLINES, which is 96 everywhere in the kit. The loading screen is the one
# that gets the whole screen.
readonly CANVAS_WIDTH=320
readonly CANVAS_HEIGHT=200
readonly PICTURE_LINES=96

# The Spectrum's screen, which is one size and always has been. Its pictures
# take the same IMGLINES off the top.
readonly ZX_WIDTH=256

red() { printf '\033[31m%s\033[0m\n' "$*"; }
green() { printf '\033[32m%s\033[0m\n' "$*"; }
yellow() { printf '\033[33m%s\033[0m\n' "$*"; }

require() {
	if ! command -v "$1" >/dev/null 2>&1; then
		yellow "$1 is not installed: nothing to compare against, skipping."
		exit 0
	fi
}

require fpc
require python3
require iconv

for needed in "${SOURCE}" "${TEMPLATE}"; do
	if [[ ! -f ${needed} ]]; then
		yellow "${needed} is not in the checkout: nothing to compare against, skipping."
		exit 0
	fi
done

mkdir -p "${BUILD_DIR}"

go build -o "${QDAAD}" ./cmd/qdaad || exit 1
go build -o "${QPACK}" ./cmd/qpack || exit 1

# SCRMAKER is built once and left in tmp/. fpc writes its output beside the
# source, so the source and the stubs are copied in first.
build_scrmaker() {
	if [[ -x ${SCRMAKER} ]] && [[ ${SCRMAKER} -nt ${SOURCE} ]]; then
		return 0
	fi

	echo "building scrmaker..."
	cp "${SOURCE}" "${BUILD_DIR}/scrmaker.pas"
	cp "${STUBS}"/*.pas "${BUILD_DIR}/"

	if ! (cd "${BUILD_DIR}" && fpc -O2 scrmaker.pas) >"${BUILD_DIR}/fpc.log" 2>&1; then
		red "scrmaker would not build:"
		sed -e 's/^/       /' "${BUILD_DIR}/fpc.log"
		exit 1
	fi
}

build_scrmaker

# The fixtures, and what each one is for. A PCX row is run-encoded, so what
# breaks a reader is the shape of the data and not the picture: flat is one long
# run, alternating is nothing but literals with the top bits set, and the two
# gradients sit in between.
#
# The last one uses colour 238, one below the highest a shifted palette leaves
# free, because the picture that fails is the one that uses the colour nobody
# tested.
write_fixtures() {
	local into="$1"

	python3 - "${into}" "${CANVAS_WIDTH}" "${CANVAS_HEIGHT}" <<-'PY'
		import os, struct, sys

		into, width, height = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])

		def encode(row):
		    """One PCX scanline: a run is 0xC0 + count and the value, up to 63."""
		    out, at = bytearray(), 0
		    while at < len(row):
		        run = 1
		        while at + run < len(row) and row[at + run] == row[at] and run < 63:
		            run += 1
		        if run > 1 or row[at] >= 0xC0:
		            out += bytes((0xC0 | run, row[at]))
		        else:
		            out.append(row[at])
		        at += run
		    return bytes(out)

		def write(name, pixel):
		    header = bytearray(128)
		    header[0:4] = bytes((0x0A, 5, 1, 8))          # PCX, version 5, encoded, 8 bits
		    struct.pack_into('<HHHH', header, 4, 0, 0, width - 1, height - 1)
		    struct.pack_into('<HH', header, 12, 72, 72)   # dpi, which nothing reads
		    header[65] = 1                                # one plane
		    struct.pack_into('<H', header, 66, width)     # bytes a line
		    struct.pack_into('<H', header, 68, 1)         # a colour palette

		    body = bytearray()
		    for y in range(height):
		        body += encode(bytes(pixel(x, y) % 239 for x in range(width)))

		    palette = bytearray()
		    for i in range(256):
		        palette += bytes(((i * 5) % 256, (i * 11) % 256, (i * 23) % 256))

		    with open(os.path.join(into, name), 'wb') as f:
		        f.write(bytes(header) + bytes(body) + bytes((12,)) + bytes(palette))

		write('000.pcx', lambda x, y: 0)                        # every row one run
		write('001.pcx', lambda x, y: 238 if (x + y) % 2 else 0) # every pixel a literal
		write('002.pcx', lambda x, y: (x * y) // 7)              # busy
		write('003.pcx', lambda x, y: x // 4 + y // 8)           # bands
	PY
}

# The source: the kit's own empty template with our picture declaration added,
# which is the shortest thing that compiles for a PC and carries drawings.
prepare_source() {
	local work="$1"

	mkdir -p "${work}/gfx"

	write_fixtures "${work}/gfx"
	cp "${work}/gfx/003.pcx" "${work}/loading.pcx"

	# In front of the template and not after it. The declarations are comments,
	# so a source carrying them is still an ordinary source — but only the
	# header is read, everything before the first directive line, so a comment
	# at the end of the file is a comment and nothing more.
	{
		echo "; qdaad: images=gfx"
		echo "; qdaad: loading=loading.pcx"
		iconv -f ISO-8859-1 -t UTF-8 "${TEMPLATE}"
	} >"${work}/game.dsf"
}

work="${BUILD_DIR}/work"
rm -rf "${work}"
mkdir -p "${work}"

prepare_source "${work}"

if ! "${QDAAD}" compile -m pc -s vga256 -l spanish -v 3 \
	-i "${work}/game.dsf" -o "${work}/build" >"${work}/compile.log" 2>&1; then
	red "FAIL: we would not compile the template for a PC"
	sed -e 's/^/       /' "${work}/compile.log"
	exit 1
fi

# --lines is what puts our side on the reference's terms. Left out, a picture
# comes out as tall as it is, which is what this packager does by default and
# what SCRMAKER cannot do: it crops every drawing to one height for the whole
# build. See pcPicture.
if ! "${QPACK}" -f dir --name TEST --lines "${PICTURE_LINES}" \
	-o "${work}/release" "${work}/build" \
	>"${work}/pack.log" 2>&1; then
	red "FAIL: we would not pack it"
	sed -e 's/^/       /' "${work}/pack.log"
	exit 1
fi

same=0
differ=0

# compare_one converts a fixture with the reference and holds the result against
# the file in our release.
compare_one() {
	local fixture="$1" ours="$2" lines="$3"
	local name theirs

	name="$(basename "${ours}")"
	theirs="${work}/${name}.reference"

	if ! "${SCRMAKER}" pc "${fixture}" "${theirs}" \
		"${CANVAS_WIDTH}" "${lines}" 0,0 0-255 /s >"${work}/scrmaker.log" 2>&1; then
		yellow "SKIP ${name}: scrmaker would not convert it"
		sed -e 's/^/       /' "${work}/scrmaker.log"
		return 2
	fi

	if [[ ! -f ${ours} ]]; then
		red "DIFF ${name}: our release does not have it"
		return 1
	fi

	if cmp -s "${theirs}" "${ours}"; then
		green "SAME ${name} ($(wc -c <"${ours}" | tr -d ' ') bytes)"
		return 0
	fi

	local theirSize ourSize offset
	theirSize=$(wc -c <"${theirs}" | tr -d ' ')
	ourSize=$(wc -c <"${ours}" | tr -d ' ')

	red "DIFF ${name}: ${theirSize} bytes theirs, ${ourSize} ours"

	offset=$(cmp "${theirs}" "${ours}" 2>/dev/null | sed -n 's/.*char \([0-9]*\).*/\1/p')

	if [[ -n ${offset} ]]; then
		# Which of the three parts it fell in, because that is the whole
		# diagnosis: the header is geometry, the palette is the shift, and the
		# pixels are the reader.
		local at=$((offset - 1)) where
		if ((at < 16)); then
			where="the header, byte ${at}"
		elif ((at < 16 + 768)); then
			where="the palette, entry $(((at - 16) / 3))"
		else
			where="the pixels, $((at - 16 - 768)) in"
		fi

		echo "       first difference at byte ${offset}, in ${where}"
	fi

	return 1
}

tally() {
	case $1 in
	0) same=$((same + 1)) ;;
	1) differ=$((differ + 1)) ;;
	esac
}

for fixture in "${work}"/gfx/*.pcx; do
	number="$(basename "${fixture}" .pcx)"

	compare_one "${fixture}" "${work}/release/${number}.MSD" "${PICTURE_LINES}"
	tally $?
done

# And the loading screen, which is never cropped: it is the one picture with no
# text under it, so it keeps the whole screen on both sides.
compare_one "${work}/loading.pcx" "${work}/release/DAAD.MSD" "${CANVAS_HEIGHT}"
tally $?

# The Spectrum half: the .ZX files an esxDOS release carries, against the same
# converter's spectrum platform.
#
# The fixtures are whole screens — SCRMAKER refuses anything else, and so does
# this packager — and each one asks a different question of the de-interleaving.
# The first is the one that matters: every byte of it says where in video memory
# it came from, so any stride read wrong lands a byte somewhere its value does
# not belong and cmp says exactly where.
write_screens() {
	local into="$1"

	python3 - "${into}" <<-'PY'
		import os, sys

		into = sys.argv[1]

		PIXELS, ATTRIBUTES = 6144, 768

		def at(y):
		    """Where a pixel row starts, which is the whole difficulty of this screen."""
		    return (y >> 6) * 2048 + (y & 7) * 256 + ((y >> 3) & 7) * 32

		def write(name, pixel, attribute):
		    screen = bytearray(PIXELS + ATTRIBUTES)
		    for y in range(192):
		        start = at(y)
		        for x in range(32):
		            screen[start + x] = pixel(x, y) & 0xFF
		    for i in range(ATTRIBUTES):
		        screen[PIXELS + i] = attribute(i) & 0xFF
		    with open(os.path.join(into, name), 'wb') as f:
		        f.write(bytes(screen))

		# Every byte distinct over the carried area: 251 is prime, so the pattern
		# shares no period with 32, 256 or 2048, which are the strides a reader
		# gets wrong.
		write('000.scr', lambda x, y: (at(y) + x) * 7 % 251, lambda i: i * 13 % 127)

		# No pixels at all, which still has to carry its rows: a blank picture is
		# an ordinary one and the attributes are where it says anything.
		write('001.scr', lambda x, y: 0, lambda i: 0x38 - i % 8)

		# Only the last row the crop keeps, which is where an off-by-one lands.
		write('002.scr', lambda x, y: 0xFF if 88 <= y < 96 else 0, lambda i: 0x47)

		# And only what the crop throws away, so a release carrying any of it
		# comes out with pixels where both sides should have none.
		write('003.scr', lambda x, y: 0xFF if y >= 96 else 0, lambda i: 0x47)
	PY
}

# compare_zx_one converts a screen with the reference and holds the result
# against the file in our release.
compare_zx_one() {
	local fixture="$1" ours="$2"
	local name theirs

	name="$(basename "${ours}")"
	theirs="${zxwork}/${name}.reference"

	if ! "${SCRMAKER}" spectrum "${fixture}" "${theirs}" \
		"${ZX_WIDTH}" "${PICTURE_LINES}" 0,0 >"${zxwork}/scrmaker.log" 2>&1; then
		yellow "SKIP ${name}: scrmaker would not convert it"
		sed -e 's/^/       /' "${zxwork}/scrmaker.log"
		return 2
	fi

	if [[ ! -f ${ours} ]]; then
		red "DIFF ${name}: our release does not have it"
		return 1
	fi

	if cmp -s "${theirs}" "${ours}"; then
		green "SAME ${name} ($(wc -c <"${ours}" | tr -d ' ') bytes)"
		return 0
	fi

	local theirSize ourSize offset
	theirSize=$(wc -c <"${theirs}" | tr -d ' ')
	ourSize=$(wc -c <"${ours}" | tr -d ' ')

	red "DIFF ${name}: ${theirSize} bytes theirs, ${ourSize} ours"

	offset=$(cmp "${theirs}" "${ours}" 2>/dev/null | sed -n 's/.*char \([0-9]*\).*/\1/p')

	if [[ -n ${offset} ]]; then
		# Which of the three parts it fell in, because that is the diagnosis:
		# the header is geometry, the attributes are the colours, and the
		# pixels are the de-interleaving.
		local at=$((offset - 1)) attributes where
		attributes=$((ZX_WIDTH / 8 * (PICTURE_LINES / 8)))

		if ((at < 7)); then
			where="the header, byte ${at}"
		elif ((at < 7 + attributes)); then
			where="the attributes, $((at - 7)) in"
		else
			where="the pixels, $((at - 7 - attributes)) in"
		fi

		echo "       first difference at byte ${offset}, in ${where}"
	fi

	return 1
}

zxwork="${BUILD_DIR}/zx"
rm -rf "${zxwork}"
mkdir -p "${zxwork}/gfx"

write_screens "${zxwork}/gfx"

{
	echo "; qdaad: images=gfx"
	iconv -f ISO-8859-1 -t UTF-8 "${TEMPLATE}"
} >"${zxwork}/game.dsf"

if ! "${QDAAD}" compile -m zx -s esxdos -l spanish -v 3 \
	-i "${zxwork}/game.dsf" -o "${zxwork}/build" >"${zxwork}/compile.log" 2>&1; then
	red "FAIL: we would not compile the template for an esxDOS Spectrum"
	sed -e 's/^/       /' "${zxwork}/compile.log"
	exit 1
fi

if ! "${QPACK}" -f dir --name TEST --lines "${PICTURE_LINES}" \
	-o "${zxwork}/release" "${zxwork}/build" \
	>"${zxwork}/pack.log" 2>&1; then
	red "FAIL: we would not pack it"
	sed -e 's/^/       /' "${zxwork}/pack.log"
	exit 1
fi

for fixture in "${zxwork}"/gfx/*.scr; do
	number="$(basename "${fixture}" .scr)"

	compare_zx_one "${fixture}" "${zxwork}/release/${number}.ZX"
	tally $?
done

# The ZX-Uno half: the .ZXU files its release carries, against the same
# converter's zxuno platform.
#
# Each fixture is written twice, because the two sides are fed different things
# and have to be fed the same picture. Ours takes the ordinary 6912-byte screen
# that every Spectrum target here takes. SCRMAKER takes a 12352-byte hicolour
# one: the same pixels, then a second plane of 6144 bytes holding a colour for
# every scanline, then the 64-byte ULAplus palette.
#
# Always 12352 and never 12288, and that is not a preference. In the 12288
# branch SCRMAKER goes looking for the palette in a sibling .tap, assigns the
# input handle to it and then closes it — after which it seeks and reads the
# closed handle for the pixels (SCRMAKER.PAS:367-382). Carrying the palette
# inside the file is the branch that works.
#
# The palette is read out of the interpreter rather than written down here, so
# that the fixture cannot drift from what the packager emits: both sides are
# then quoting the same 64 bytes of DSZXUNOE3.BIN. See zxunoPalette.
#
# The second plane is where the expansion this packager performs is spelled out
# for the reference: scanline y is given the colour of the cell row it falls in.
# It is written to the interleaved address of that scanline and not to a linear
# one, because /SCR is what tells SCRMAKER the plane is laid out like a screen —
# without it the attributes are taken as already linear and the two sides
# disagree over all 3072 bytes of them.
write_uno_screens() {
	local into="$1" palette="$2"

	python3 - "${into}" "${palette}" <<-'PY'
		import os, sys

		into, interpreter = sys.argv[1], sys.argv[2]

		PIXELS, ATTRIBUTES = 6144, 768
		PALETTE_AT, PALETTE_SIZE = 0x0577, 64

		with open(interpreter, 'rb') as f:
		    palette = f.read()[PALETTE_AT:PALETTE_AT + PALETTE_SIZE]

		assert len(palette) == PALETTE_SIZE, interpreter

		def at(y):
		    """Where a pixel row starts, which is the whole difficulty of this screen."""
		    return (y >> 6) * 2048 + (y & 7) * 256 + ((y >> 3) & 7) * 32

		def write(name, pixel, attribute):
		    screen = bytearray(PIXELS + ATTRIBUTES)
		    for y in range(192):
		        start = at(y)
		        for x in range(32):
		            screen[start + x] = pixel(x, y) & 0xFF
		    for i in range(ATTRIBUTES):
		        screen[PIXELS + i] = attribute(i) & 0xFF

		    with open(os.path.join(into, 'gfx', name + '.scr'), 'wb') as f:
		        f.write(bytes(screen))

		    # And the same picture as the reference wants it: the pixels, the
		    # colours one scanline at a time at the address that scanline lives
		    # at, and the palette.
		    hicolour = bytearray(PIXELS * 2)
		    hicolour[0:PIXELS] = screen[0:PIXELS]
		    for y in range(192):
		        row = PIXELS + (y // 8) * 32
		        start = PIXELS + at(y)
		        hicolour[start:start + 32] = screen[row:row + 32]

		    with open(os.path.join(into, 'hicolour', name + '.ZXS'), 'wb') as f:
		        f.write(bytes(hicolour) + palette)

		# The four the esxDOS leg uses, which ask the same questions of the pixel
		# plane and now of the colour plane beside it.
		write('000', lambda x, y: (at(y) + x) * 7 % 251, lambda i: i * 13 % 127)
		write('001', lambda x, y: 0, lambda i: 0x38 - i % 8)
		write('002', lambda x, y: 0xFF if 88 <= y < 96 else 0, lambda i: 0x47)
		write('003', lambda x, y: 0xFF if y >= 96 else 0, lambda i: 0x47)

		# And a fifth this target needs and the others do not. Bit 6 is BRIGHT on
		# a Spectrum and the CLUT selector under ULAplus, and a converter that
		# masked it or shifted it into another CLUT would pass all four above and
		# come out of the emulator with the art in the wrong colours.
		write('004', lambda x, y: 0xAA, lambda i: 0x47 if i % 2 else 0x07)
	PY
}

# compare_uno_one converts a hicolour screen with the reference and holds the
# result against the file in our release.
compare_uno_one() {
	local fixture="$1" ours="$2"
	local name theirs

	name="$(basename "${ours}")"
	theirs="${unowork}/${name}.reference"

	# ZXUNO.BAT's own arguments, in its own order: the canvas, the height, the
	# fixed position, the entries the file may write, and the flag that says the
	# colour plane comes in laid out like a screen.
	if ! "${SCRMAKER}" zxuno "${fixture}" "${theirs}" \
		"${ZX_WIDTH}" "${PICTURE_LINES}" 0,0 16-63 /SCR \
		>"${unowork}/scrmaker.log" 2>&1; then
		yellow "SKIP ${name}: scrmaker would not convert it"
		sed -e 's/^/       /' "${unowork}/scrmaker.log"
		return 2
	fi

	if [[ ! -f ${ours} ]]; then
		red "DIFF ${name}: our release does not have it"
		return 1
	fi

	if cmp -s "${theirs}" "${ours}"; then
		green "SAME ${name} ($(wc -c <"${ours}" | tr -d ' ') bytes)"
		return 0
	fi

	local theirSize ourSize offset
	theirSize=$(wc -c <"${theirs}" | tr -d ' ')
	ourSize=$(wc -c <"${ours}" | tr -d ' ')

	red "DIFF ${name}: ${theirSize} bytes theirs, ${ourSize} ours"

	offset=$(cmp "${theirs}" "${ours}" 2>/dev/null | sed -n 's/.*char \([0-9]*\).*/\1/p')

	if [[ -n ${offset} ]]; then
		# Which of the four parts it fell in, because that is the diagnosis: the
		# header is geometry, the palette is the colours themselves, the pixels
		# are the de-interleaving, and the attributes are that again plus the
		# expansion.
		local at=$((offset - 1)) block where
		block=$((ZX_WIDTH / 8 * PICTURE_LINES))

		if ((at < 9)); then
			where="the header, byte ${at}"
		elif ((at < 9 + 64)); then
			where="the palette, entry $((at - 9))"
		elif ((at < 9 + 64 + block)); then
			where="the pixels, $((at - 9 - 64)) in"
		else
			where="the attributes, $((at - 9 - 64 - block)) in"
		fi

		echo "       first difference at byte ${offset}, in ${where}"
	fi

	return 1
}

unowork="${BUILD_DIR}/uno"
rm -rf "${unowork}"
mkdir -p "${unowork}/gfx" "${unowork}/hicolour"

write_uno_screens "${unowork}" "internal/runtime/assets/zxuno/DSZXUNOE3.BIN"

{
	echo "; qdaad: images=gfx"
	iconv -f ISO-8859-1 -t UTF-8 "${TEMPLATE}"
} >"${unowork}/game.dsf"

if ! "${QDAAD}" compile -m zx -s uno -l spanish -v 3 \
	-i "${unowork}/game.dsf" -o "${unowork}/build" >"${unowork}/compile.log" 2>&1; then
	red "FAIL: we would not compile the template for a ZX-Uno"
	sed -e 's/^/       /' "${unowork}/compile.log"
	exit 1
fi

if ! "${QPACK}" -f dir --name TEST --lines "${PICTURE_LINES}" \
	-o "${unowork}/release" "${unowork}/build" \
	>"${unowork}/pack.log" 2>&1; then
	red "FAIL: we would not pack it"
	sed -e 's/^/       /' "${unowork}/pack.log"
	exit 1
fi

for fixture in "${unowork}"/hicolour/*.ZXS; do
	number="$(basename "${fixture}" .ZXS)"

	compare_uno_one "${fixture}" "${unowork}/release/${number}.ZXU"
	tally $?
done

echo
echo "${same} agree, ${differ} differ"

[[ ${differ} -eq 0 ]]
