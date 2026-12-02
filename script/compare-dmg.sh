#!/usr/bin/env bash
#
# Holds the DAT5 archive of an Atari ST release against ADP's own, over the same
# pictures.
#
# The sixth of the comparisons, and the second for this machine. compare-img2daad
# checks the classic archive — the one the Atari's own interpreter reads — byte
# for byte against img2daad. This one checks the other archive, the one ADP
# reads, against ADP's own dmg tool.
#
# There are two because ADP cannot read the first. Its reader knows the classic
# signature and its dmg tool decodes ours without complaint, but the Atari build
# only ever converts the machine's native word order (src-atarist/video.cpp:154)
# and the classic path never reaches it: the player stops with "Panic: Illegal
# Instruction" at 0x108, on an archive built here and on the one inside The
# Secret of Barron Wood's own Atari disk alike. Convert either to DAT5 and the
# same binary draws the same picture.
#
# What is compared is not the bytes, and the reason is the same one
# compare-zx0 gives: the pixels go in compressed, both sides run a shortest path
# over the same data, and two shortest paths of equal cost are both right.
# Ours came out three bytes under theirs on the first picture of the example.
#
# So what this holds is everything a stream decodes to. The archive is handed to
# ADP's own tool twice over — once to validate every entry, once to extract
# every picture — and the extracted images are compared against the ones its own
# converter produces from the same pixels. Same palette, same planes, same
# geometry, read by the code that will read it on the machine.
#
# The oracle is work/ADP, which is jlcebrian/ADP under the MIT licence. It is
# built here, which needs a C++ compiler, SDL2 and libpng with their -config
# tools — the same as ADP's own Linux and macOS builds.
#
# Run it from anywhere: make compare-dmg, or script/compare-dmg.sh.

set -uo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

readonly ADP="work/ADP"
readonly TEMPLATE="work/DRC/BLANK_ES.DSF"
readonly BUILD_DIR="tmp/compare-dmg"
readonly QDAAD="${BUILD_DIR}/qdaad"
readonly QPACK="${BUILD_DIR}/qpack"

# The screen an ST draws on and the height ATARIST.BAT gives a picture.
readonly CANVAS_WIDTH=320
readonly CANVAS_HEIGHT=200
readonly PICTURE_LINES=96

# The mode the kit builds for a plain ST: four planes in the machine's own word
# order. planar8st is the Falcon's and needs 256-colour sources.
readonly DAT5_MODE=planar4st

red() { printf '\033[31m%s\033[0m\n' "$*"; }
green() { printf '\033[32m%s\033[0m\n' "$*"; }
yellow() { printf '\033[33m%s\033[0m\n' "$*"; }

require() {
	if ! command -v "$1" >/dev/null 2>&1; then
		yellow "$1 is not installed: nothing to compare against, skipping."
		exit 0
	fi
}

require python3
require iconv
require make

for needed in "${ADP}/Makefile-osx" "${TEMPLATE}"; do
	if [[ ! -f ${needed} ]]; then
		yellow "${needed} is not in the checkout: nothing to compare against, skipping."
		exit 0
	fi
done

case "$(uname -s)" in
Darwin) readonly ADP_MAKEFILE=Makefile-osx ;;
Linux) readonly ADP_MAKEFILE=Makefile-linux ;;
*)
	yellow "ADP's tools build for Linux and macOS here, not $(uname -s): skipping."
	exit 0
	;;
esac

mkdir -p "${BUILD_DIR}"

go build -o "${QDAAD}" ./cmd/qdaad || exit 1
go build -o "${QPACK}" ./cmd/qpack || exit 1

# dmg is built once and left in work/ADP/out, where its own Makefile puts it.
readonly DMG="${ADP}/out/dmg"

if [[ ! -x ${DMG} ]]; then
	echo "building ADP's dmg..."

	if ! (cd "${ADP}" && make -f "${ADP_MAKEFILE}" out/dmg) >"${BUILD_DIR}/adp.log" 2>&1; then
		red "ADP's dmg would not build:"
		sed -e 's/^/       /' "${BUILD_DIR}/adp.log" | tail -20
		exit 1
	fi
fi

# The fixtures, and what each one is for.
#
# These are chosen for the coder rather than for the palette — compare-img2daad
# covers the palette, over the same reduction — so what they vary is how much a
# ZX0 stream can do with them: a flat screen is one long match, noise is nothing
# but literals, a repeating band is matches at a fixed offset, and a gradient is
# matches that grow.
write_fixtures() {
	local into="$1"

	python3 - "${into}" "${CANVAS_WIDTH}" "${CANVAS_HEIGHT}" <<-'PY'
		import os, struct, sys

		into, width, height = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])

		def encode(row):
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

		def write(name, colours, pixel):
		    palette = [(i * 16, (i * 11 + 3) % 256, (i * 23 + 7) % 256) for i in range(colours)]
		    rows = [[pixel(x, y) % colours for x in range(width)] for y in range(height)]
		    for i in range(colours):
		        rows[0][i] = i

		    header = bytearray(128)
		    header[0:4] = bytes((0x0A, 5, 1, 8))
		    struct.pack_into('<HHHH', header, 4, 0, 0, width - 1, height - 1)
		    header[65] = 1
		    struct.pack_into('<H', header, 66, width)
		    struct.pack_into('<H', header, 68, 1)

		    body = bytearray()
		    for row in rows:
		        body += encode(bytes(row))

		    full = bytearray(768)
		    for i, c in enumerate(palette):
		        full[i * 3:i * 3 + 3] = bytes(c)

		    with open(os.path.join(into, name + '.pcx'), 'wb') as f:
		        f.write(bytes(header) + bytes(body) + bytes((12,)) + bytes(full))

		write('003', 16, lambda x, y: 0)                   # one long match
		write('004', 16, lambda x, y: (x * 7 + y * 13) % 16)  # as near noise as 16 colours get
		write('005', 4,  lambda x, y: (x // 4) % 4)        # a band that repeats every row
		write('006', 16, lambda x, y: (x + y) // 24)       # matches that grow
		write('007', 2,  lambda x, y: 1 if y > 48 else 0)  # two halves, one match apiece
	PY
}

prepare_source() {
	local work="$1"

	mkdir -p "${work}/gfx"

	write_fixtures "${work}/gfx"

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

if ! "${QPACK}" -f dir --name TEST --lines "${PICTURE_LINES}" \
	-o "${work}/release" "${work}/build" >"${work}/pack.log" 2>&1; then
	red "FAIL: we would not pack it"
	sed -e 's/^/       /' "${work}/pack.log"
	exit 1
fi

readonly OURS="${work}/release/PART1.DAT"

if [[ ! -f ${OURS} ]]; then
	red "FAIL: our release has no PART1.DAT"
	exit 1
fi

# Theirs, built from our own pixels rather than from the PCX: dmg has a palette
# reduction of its own and a different one would be a difference this comparison
# cannot speak about. So the classic archive — which compare-img2daad already
# holds byte for byte — goes in, and dmg converts it to DAT5.
theirs="${work}/reference.DAT"

if ! "${QPACK}" -f dir --name REF --lines "${PICTURE_LINES}" --classic \
	-o "${work}/classic" "${work}/build" >"${work}/classic.log" 2>&1; then
	red "FAIL: we would not pack the classic archive"
	sed -e 's/^/       /' "${work}/classic.log"
	exit 1
fi

cp "${work}/classic/PART1.DAT" "${theirs}"

if ! "${DMG}" update "${theirs}" -format dat5 -mode "${DAT5_MODE}" \
	>"${work}/dmg.log" 2>&1; then
	red "FAIL: dmg would not convert the classic archive"
	sed -e 's/^/       /' "${work}/dmg.log"
	exit 1
fi

same=0
differ=0

# First, that ADP's own code will read every entry of ours.
if ! "${DMG}" test "${OURS}" >"${work}/test.log" 2>&1; then
	red "DIFF: dmg will not decode our archive"
	sed -e 's/^/       /' "${work}/test.log" | tail -10
	differ=$((differ + 1))
else
	if grep -qiE "error|fail|corrupt" "${work}/test.log"; then
		red "DIFF: dmg decoded our archive with complaints"
		sed -e 's/^/       /' "${work}/test.log" | tail -10
		differ=$((differ + 1))
	else
		green "SAME every entry decodes ($(grep -c 'ok\.' "${work}/test.log") of them)"
		same=$((same + 1))
	fi
fi

# And then that what the entries decode to is what theirs decode to.
mkdir -p "${work}/ours" "${work}/theirs"

(cd "${work}/ours" && "${OLDPWD}/${DMG}" extract "${OLDPWD}/${OURS}") >/dev/null 2>&1
(cd "${work}/theirs" && "${OLDPWD}/${DMG}" extract "${OLDPWD}/${theirs}") >/dev/null 2>&1

if [[ -z $(ls -A "${work}/ours" 2>/dev/null) ]]; then
	red "DIFF: nothing came out of our archive"
	differ=$((differ + 1))
else
	for picture in "${work}/theirs"/*; do
		name="$(basename "${picture}")"

		if cmp -s "${picture}" "${work}/ours/${name}"; then
			green "SAME ${name}"
			same=$((same + 1))
		else
			red "DIFF ${name}: the picture decodes to something else"
			differ=$((differ + 1))
		fi
	done
fi

# The header and the table are not a shortest path and are compared as bytes,
# all but the offsets and the lengths, which move with the streams.
python3 - "${OURS}" "${theirs}" <<-'PY'
	import sys

	ours = open(sys.argv[1], 'rb').read()
	theirs = open(sys.argv[2], 'rb').read()

	if ours[:16] != theirs[:16]:
	    print(f"       header differs: {ours[:16].hex(' ')} against {theirs[:16].hex(' ')}")
	    sys.exit(1)

	first = int.from_bytes(ours[0x0A:0x0C], 'big')
	last = int.from_bytes(ours[0x0C:0x0E], 'big')

	for n in range(last - first + 1):
	    at = 16 + n * 32
	    a, b = bytearray(ours[at:at + 32]), bytearray(theirs[at:at + 32])
	    a[0:8] = b[0:8] = bytes(8)        # where it is and how long: the stream's own
	    if a != b:
	        print(f"       entry {first + n} differs: {bytes(a).hex(' ')}")
	        print(f"                        against {bytes(b).hex(' ')}")
	        sys.exit(1)
PY

if [[ $? -eq 0 ]]; then
	green "SAME the header and every entry of the table"
	same=$((same + 1))
else
	red "DIFF the header or the table"
	differ=$((differ + 1))
fi

echo
echo "${same} agree, ${differ} differ"

[[ ${differ} -eq 0 ]]
