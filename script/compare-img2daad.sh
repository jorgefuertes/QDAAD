#!/usr/bin/env bash
#
# Holds the PART1.DAT of an Atari ST release against img2daad's, over the same
# pictures.
#
# The fifth of the comparisons. compare-drf checks the two front ends against
# each other, compare-drb the two linkers, compare-daadmaker the two Spectrum
# tapes, compare-scrmaker the PC's .MSD files; this one checks the archive the
# sixteen-bit machines carry their drawings in.
#
# It is the one piece of this project where almost nothing is a choice. The
# archive is big-endian, its palette is four bits a component with every nibble
# rotated one place right, its pixels are planar and regrouped, and its
# compression decides colour by colour whether a run is worth two nibbles. Each
# of those is a place to be wrong in a way that still produces a picture — in
# the wrong colours, or shifted, or striped — so the only check worth having is
# the bytes.
#
# And one of the steps is not even arithmetic: the palette is collected off the
# screen in the order the colours turn up, scanning down the first column and
# then the next, with the black moved to entry 0 and the white to entry 15. Get
# the scan order wrong and two readers of the same picture disagree about which
# colour is which, with no error anywhere.
#
# The oracle is work/daad-ready/TOOLS/img2daad/img2daad.php, run as
# ATARIST.BAT runs it. It reads PNG and we read PCX, so the fixtures are written
# twice from one array of pixels: the two files hold the same picture and both
# converters derive the palette from the pixels rather than from the file.
#
# Needs php with gd, and python3 to write the fixtures.
#
# Run it from anywhere: make compare-img2daad, or script/compare-img2daad.sh.

set -uo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

readonly IMG2DAAD="work/daad-ready/TOOLS/img2daad/img2daad.php"
readonly TEMPLATE="work/DRC/BLANK_ES.DSF"
readonly BUILD_DIR="tmp/compare-img2daad"
readonly QDAAD="${BUILD_DIR}/qdaad"
readonly QPACK="${BUILD_DIR}/qpack"

# The screen an ST draws on, and the height ATARIST.BAT gives a picture:
# IMGLINES, which is 96 everywhere in the kit.
readonly CANVAS_WIDTH=320
readonly CANVAS_HEIGHT=200
readonly PICTURE_LINES=96

red() { printf '\033[31m%s\033[0m\n' "$*"; }
green() { printf '\033[32m%s\033[0m\n' "$*"; }
yellow() { printf '\033[33m%s\033[0m\n' "$*"; }

require() {
	if ! command -v "$1" >/dev/null 2>&1; then
		yellow "$1 is not installed: nothing to compare against, skipping."
		exit 0
	fi
}

require php
require python3
require iconv

# Asked of php rather than of its module list, because what img2daad needs is
# this one function and not the name of the extension that carries it.
if ! php -r 'exit(function_exists("imagecreatefrompng") ? 0 : 1);' 2>/dev/null; then
	yellow "this php has no gd: img2daad cannot read a picture, skipping."
	exit 0
fi

for needed in "${IMG2DAAD}" "${TEMPLATE}"; do
	if [[ ! -f ${needed} ]]; then
		yellow "${needed} is not in the checkout: nothing to compare against, skipping."
		exit 0
	fi
done

mkdir -p "${BUILD_DIR}"

go build -o "${QDAAD}" ./cmd/qdaad || exit 1
go build -o "${QPACK}" ./cmd/qpack || exit 1

# The fixtures, and what each one is for.
#
# Written rather than shipped, for the reason compare-scrmaker writes its own:
# DAAD READY's IMAGES folder is empty, and what breaks either side of this is
# the shape of the picture and not the picture. Every one of these is a whole
# 320x200 screen, which is the only size the reference will read.
#
# They are chosen for the three things that can go wrong on the way in:
#
#   003  sixteen colours with a pure black and a pure white already in place,
#        and busy enough that some colours pay for compression and others do
#        not — the mask is the point
#   004  one colour and nothing else, so the palette is padded with white
#        fifteen times over and there is no black to be found: the nearest
#        colour is moved to entry 0 instead
#   005  two colours alternating every pixel, where every run is one pixel long
#        and compression makes the picture bigger — the archive has to say so in
#        the width rather than write it
#   006  sixteen colours with neither a pure black nor a pure white, which is
#        the picture that goes through the distance search twice
#   007  a pure white at entry 0 and a pure black at entry 15, so that the two
#        swaps cross — the one order the reference is not symmetrical about
write_fixtures() {
	local pcx="$1" png="$2"

	python3 - "${pcx}" "${png}" "${CANVAS_WIDTH}" "${CANVAS_HEIGHT}" <<-'PY'
		import os, struct, sys, zlib

		pcxdir, pngdir, width, height = sys.argv[1], sys.argv[2], int(sys.argv[3]), int(sys.argv[4])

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

		def write_pcx(name, rows, palette):
		    header = bytearray(128)
		    header[0:4] = bytes((0x0A, 5, 1, 8))          # PCX, version 5, encoded, 8 bits
		    struct.pack_into('<HHHH', header, 4, 0, 0, width - 1, height - 1)
		    struct.pack_into('<HH', header, 12, 72, 72)   # dpi, which nothing reads
		    header[65] = 1                                # one plane
		    struct.pack_into('<H', header, 66, width)     # bytes a line
		    struct.pack_into('<H', header, 68, 1)         # a colour palette

		    body = bytearray()
		    for row in rows:
		        body += encode(bytes(row))

		    out = bytearray()
		    for i in range(256):
		        out += bytes(palette[i]) if i < len(palette) else b'\0\0\0'

		    with open(os.path.join(pcxdir, name + '.pcx'), 'wb') as f:
		        f.write(bytes(header) + bytes(body) + bytes((12,)) + bytes(out))

		def chunk(kind, data):
		    out = struct.pack('>I', len(data)) + kind + data
		    return out + struct.pack('>I', zlib.crc32(kind + data))

		def write_png(name, rows, palette):
		    """Truecolour and no alpha, so that GD reads 0xRRGGBB with a zero high byte."""
		    raw = bytearray()
		    for row in rows:
		        raw.append(0)                              # filter: none
		        for p in row:
		            raw += bytes(palette[p])

		    body = (b'\x89PNG\r\n\x1a\n'
		            + chunk(b'IHDR', struct.pack('>IIBBBBB', width, height, 8, 2, 0, 0, 0))
		            + chunk(b'IDAT', zlib.compress(bytes(raw), 9))
		            + chunk(b'IEND', b''))

		    with open(os.path.join(pngdir, name + '.png'), 'wb') as f:
		        f.write(body)

		def write(name, palette, pixel):
		    rows = [[pixel(x, y) % len(palette) for x in range(width)] for y in range(height)]
		    # Every colour of the palette has to be in the picture, or the two
		    # readers would collect a shorter one than this script declares.
		    for i in range(len(palette)):
		        rows[0][i] = i
		    write_pcx(name, rows, palette)
		    write_png(name, rows, palette)

		# Sixteen colours with black first and white last, which is already where
		# the archive wants them.
		sorted16 = [(0, 0, 0)] + [(i * 17, (i * 29) % 256, (i * 43) % 256)
		                          for i in range(1, 15)] + [(255, 255, 255)]

		# The same sixteen with neither a pure black nor a pure white in them.
		muddy = [(0x11 + i * 13, 0x22 + i * 7, 0x33 + i * 11) for i in range(16)]

		write('003', sorted16, lambda x, y: x // 7 + y // 11)
		write('004', [(0x40, 0x80, 0xC0)], lambda x, y: 0)
		write('005', [(0x20, 0x20, 0x20), (0xE0, 0xE0, 0xE0)], lambda x, y: (x + y) % 2)
		write('006', muddy, lambda x, y: (x * y) // 13)
		write('007', [(255, 255, 255)] + sorted16[1:15] + [(0, 0, 0)],
		      lambda x, y: x // 5 + y // 9)
	PY
}

# The source: the kit's own empty template with the picture declaration added.
prepare_source() {
	local work="$1"

	mkdir -p "${work}/gfx" "${work}/png"

	write_fixtures "${work}/gfx" "${work}/png"

	# In front of the template and not after it: only the header is read,
	# everything before the first directive line.
	{
		echo "; qdaad: images=gfx"
		iconv -f ISO-8859-1 -t UTF-8 "${TEMPLATE}"
	} >"${work}/game.dsf"
}

work="${BUILD_DIR}/work"
rm -rf "${work}"
mkdir -p "${work}"

prepare_source "${work}"

if ! "${QDAAD}" compile -m st -l spanish -v 3 \
	-i "${work}/game.dsf" -o "${work}/build" >"${work}/compile.log" 2>&1; then
	red "FAIL: we would not compile the template for an Atari ST"
	sed -e 's/^/       /' "${work}/compile.log"
	exit 1
fi

# --classic because a release carries the other one: ADP cannot read
# this format on an Atari, so DAT5 is what qpack writes unless asked. What holds
# that one is compare-dmg.
if ! "${QPACK}" -f dir --name TEST --lines "${PICTURE_LINES}" --classic \
	-o "${work}/release" "${work}/build" \
	>"${work}/pack.log" 2>&1; then
	red "FAIL: we would not pack it"
	sed -e 's/^/       /' "${work}/pack.log"
	exit 1
fi

# -c is what ATARIST.BAT passes, and the height after it is IMGLINES. The
# reference writes its output beside its input unless told otherwise, so it is
# given an absolute path.
if ! php "${IMG2DAAD}" "${work}/png" "${PWD}/${work}/reference.DAT" \
	-c "-${PICTURE_LINES}" >"${work}/img2daad.log" 2>&1; then
	red "FAIL: img2daad would not convert the fixtures"
	sed -e 's/^/       /' "${work}/img2daad.log"
	exit 1
fi

readonly THEIRS="${work}/reference.DAT"
readonly OURS="${work}/release/PART1.DAT"

if [[ ! -f ${OURS} ]]; then
	red "FAIL: our release has no PART1.DAT"
	exit 1
fi

if cmp -s "${THEIRS}" "${OURS}"; then
	green "SAME PART1.DAT ($(wc -c <"${OURS}" | tr -d ' ') bytes, 5 pictures)"
	echo
	echo "1 agree, 0 differ"
	exit 0
fi

theirSize=$(wc -c <"${THEIRS}" | tr -d ' ')
ourSize=$(wc -c <"${OURS}" | tr -d ' ')

red "DIFF PART1.DAT: ${theirSize} bytes theirs, ${ourSize} ours"

offset=$(cmp "${THEIRS}" "${OURS}" 2>/dev/null | sed -n 's/.*char \([0-9]*\).*/\1/p')

if [[ -n ${offset} ]]; then
	# Which part it fell in, because that is the whole diagnosis: the header is
	# the count and the length, a slot is the palette and where the picture
	# lives, and past the table it is the pixels.
	at=$((offset - 1))

	if ((at < 10)); then
		where="the header, byte ${at}"
	elif ((at < 10 + 256 * 48)); then
		slot=$(((at - 10) / 48))
		field=$(((at - 10) % 48))

		case ${field} in
		0 | 1 | 2 | 3) what="where the picture is" ;;
		4 | 5) what="the flags" ;;
		6 | 7 | 8 | 9) what="where it is drawn" ;;
		10 | 11) what="the palette limits" ;;
		44 | 45 | 46 | 47) what="the Amiga signature" ;;
		*) what="palette entry $(((field - 12) / 2))" ;;
		esac

		where="slot ${slot}, ${what}"
	else
		where="the pictures, $((at - 10 - 256 * 48)) bytes in"
	fi

	echo "       first difference at byte ${offset}, in ${where}"
fi

echo
echo "0 agree, 1 differ"

exit 1
