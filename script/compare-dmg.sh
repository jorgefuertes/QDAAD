#!/usr/bin/env bash
#
# Holds the DAT5 archive of a sixteen-bit release against ADP's own, over the
# same pictures, for both machines that have one.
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

# The three targets, and the mode each one's kit builds.
#
# Four planes in the Atari's own word order, and four complete bitplanes for the
# Amiga: the same pixels arranged the two ways their chips read them, which is
# the whole of the difference between those two archives. planar8st is the
# Falcon's and planar5 the AGA's, and both want a machine nothing here builds
# for.
#
# And eight complete bitplanes for the desktop releases, which are a PC build
# around ADP and carry the PC's 256 colours. That one is held differently, for a
# reason worth reading before changing it: see compare_desktop.
readonly MACHINES="st amiga desktop"

mode_for() {
	case "$1" in
	st) echo planar4st ;;
	amiga) echo planar4 ;;
	desktop) echo planar8 ;;
	esac
}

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
readonly DSK_DMG="${ADP}/out/dmg"

if [[ ! -x ${DSK_DMG} ]]; then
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
#
# Each one is written twice: as it is, and with the drawing moved up sixteen
# places and DAAD's own colours in the seats it vacated. The second is for the
# desktop comparison and is explained in compare_desktop; the sixteen colours
# are pcStandardPalette, read off SCRMAKER.PAS:43-58, and a dim colour is 0xC0
# where a bright one is 0xF0.
write_fixtures() {
	local into="$1" shifted="$2"

	python3 - "${into}" "${CANVAS_WIDTH}" "${CANVAS_HEIGHT}" "${shifted}" <<-'PY'
		import os, struct, sys

		into, width, height = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
		shifted = sys.argv[4]

		RESERVED = 16
		STANDARD = bytes((
		    0x00, 0x00, 0x00,  0x00, 0x00, 0xC0,  0xC0, 0x00, 0x00,  0xC0, 0x00, 0xC0,
		    0x00, 0xC0, 0x00,  0x00, 0xC0, 0xC0,  0xC0, 0xC0, 0x00,  0xC0, 0xC0, 0xC0,
		    0x00, 0x00, 0x00,  0x00, 0x00, 0xF0,  0xF0, 0x00, 0x00,  0xF0, 0x00, 0xF0,
		    0x00, 0xF0, 0x00,  0x00, 0xF0, 0xF0,  0xF0, 0xF0, 0x00,  0xF0, 0xF0, 0xF0,
		))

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

		def pcx(path, rows, palette):
		    header = bytearray(128)
		    header[0:4] = bytes((0x0A, 5, 1, 8))
		    struct.pack_into('<HHHH', header, 4, 0, 0, width - 1, height - 1)
		    header[65] = 1
		    struct.pack_into('<H', header, 66, width)
		    struct.pack_into('<H', header, 68, 1)

		    body = bytearray()
		    for row in rows:
		        body += encode(bytes(row))

		    with open(path, 'wb') as f:
		        f.write(bytes(header) + bytes(body) + bytes((12,)) + bytes(palette))

		def write(name, colours, pixel):
		    palette = [(i * 16, (i * 11 + 3) % 256, (i * 23 + 7) % 256) for i in range(colours)]
		    rows = [[pixel(x, y) % colours for x in range(width)] for y in range(height)]
		    for i in range(colours):
		        rows[0][i] = i

		    full = bytearray(768)
		    for i, c in enumerate(palette):
		        full[i * 3:i * 3 + 3] = bytes(c)

		    pcx(os.path.join(into, name + '.pcx'), rows, full)

		    # And the twin: every pixel sixteen places up, DAAD's colours in the
		    # bottom sixteen seats and the drawing's own behind them. The last
		    # sixteen entries fall off the end, which is the arithmetic and not a
		    # decision — see pcPalette.
		    up = [[v + RESERVED for v in row] for row in rows]
		    moved = bytearray(STANDARD) + full[:768 - RESERVED * 3]

		    pcx(os.path.join(shifted, name + '.pcx'), up, moved)

		write('003', 16, lambda x, y: 0)                   # one long match
		write('004', 16, lambda x, y: (x * 7 + y * 13) % 16)  # as near noise as 16 colours get
		write('005', 4,  lambda x, y: (x // 4) % 4)        # a band that repeats every row
		write('006', 16, lambda x, y: (x + y) // 24)       # matches that grow
		write('007', 2,  lambda x, y: 1 if y > 48 else 0)  # two halves, one match apiece
	PY
}

# A sample, for the desktop archive, which is the one that carries them.
#
# Mono PCM and nothing else: ADP's own dmg refuses stereo outright — "use
# -audio-8bit to import it as 8-bit mono" — and 15000 Hz is one of the eight
# rates the player has, so nothing is filed under a neighbouring rate and the
# two sides describe the same sound.
write_sample() {
	local into="$1"

	python3 - "${into}" <<-'PY'
		import math, os, struct, sys

		into = sys.argv[1]
		hz, bits, channels, frames = 15000, 8, 1, 400

		pcm = bytes((int(128 + 120 * math.sin(2 * math.pi * i / 32)) & 0xFF)
		            for i in range(frames))

		header = (b'RIFF' + struct.pack('<I', 36 + len(pcm)) + b'WAVEfmt ' +
		          struct.pack('<IHHIIHH', 16, 1, channels, hz,
		                      hz * channels * bits // 8, channels * bits // 8, bits) +
		          b'data' + struct.pack('<I', len(pcm)))

		with open(os.path.join(into, '100.wav'), 'wb') as f:
		    f.write(header + pcm)
	PY
}

prepare_source() {
	local work="$1"

	mkdir -p "${work}/gfx" "${work}/shifted" "${work}/wav"

	write_fixtures "${work}/gfx" "${work}/shifted"
	write_sample "${work}/wav"

	{
		echo "; qdaad: images=gfx"
		iconv -f ISO-8859-1 -t UTF-8 "${TEMPLATE}"
	} >"${work}/game.dsf"

	# The desktop source is the same one with a sample added. Only that release
	# carries sound here: the reference for the other two is our own classic
	# archive converted, and that format has no samples to convert, so a shared
	# source would be comparing an archive against one missing an entry.
	{
		echo "; qdaad: images=gfx"
		echo "; qdaad: sounds=wav"
		iconv -f ISO-8859-1 -t UTF-8 "${TEMPLATE}"
	} >"${work}/game-desktop.dsf"
}

work="${BUILD_DIR}/work"
rm -rf "${work}"
mkdir -p "${work}"

prepare_source "${work}"

same=0
differ=0

# compare_one builds the release for one machine, converts our own classic
# archive to that machine's DAT5 with dmg, and holds the two against each other.
compare_one() {
	local machine="$1" mode
	mode="$(mode_for "${machine}")"

	local out="${work}/${machine}"
	mkdir -p "${out}"

	if ! "${QDAAD}" compile -m "${machine}" -l spanish -v 3 \
		-i "${work}/game.dsf" -o "${out}/build" >"${out}/compile.log" 2>&1; then
		red "FAIL: we would not compile the template for a ${machine}"
		sed -e 's/^/       /' "${out}/compile.log"
		exit 1
	fi

	if ! "${QPACK}" -f dir --name TEST --lines "${PICTURE_LINES}" \
		-o "${out}/release" "${out}/build" >"${out}/pack.log" 2>&1; then
		red "FAIL: we would not pack it for a ${machine}"
		sed -e 's/^/       /' "${out}/pack.log"
		exit 1
	fi

	local ours="${out}/release/PART1.DAT"

	if [[ ! -f ${ours} ]]; then
		red "FAIL: the ${machine} release has no PART1.DAT"
		exit 1
	fi

	# Theirs, from our own pixels rather than from the PCX: dmg has a palette
	# reduction of its own and a different one would be a difference this
	# comparison cannot speak about. So the classic archive goes in — the one
	# compare-img2daad already holds byte for byte — and dmg converts it.
	#
	# One classic archive for both machines, and it is the Atari's, because
	# only the Atari has one: the format predates the Amiga's DAT5 target and
	# --classic is its flag alone. What it carries is the same sixteen-colour
	# screen either way, which is all dmg reads out of it before writing the
	# planes the mode asks for.
	local theirs="${out}/reference.DAT"

	cp "${work}/classic/PART1.DAT" "${theirs}"

	if ! "${DSK_DMG}" update "${theirs}" -format dat5 -mode "${mode}" \
		>"${out}/dmg.log" 2>&1; then
		red "FAIL: dmg would not convert the ${machine} archive"
		sed -e 's/^/       /' "${out}/dmg.log"
		exit 1
	fi

	hold_against "${machine}" "${ours}" "${theirs}" "${out}"
}

# hold_against is the comparison itself, which is the same for every target.
hold_against() {
	local machine="$1" ours="$2" theirs="$3" out="$4"

	# First, that ADP's own code will read every entry of ours.
	if ! "${DSK_DMG}" test "${ours}" >"${out}/test.log" 2>&1 ||
		grep -qiE "error|fail|corrupt" "${out}/test.log"; then
		red "DIFF ${machine}: dmg will not decode our archive"
		sed -e 's/^/       /' "${out}/test.log" | tail -10
		differ=$((differ + 1))
	else
		green "SAME ${machine}: every entry decodes ($(grep -c 'ok\.' "${out}/test.log") of them)"
		same=$((same + 1))
	fi

	# And then that what the entries decode to is what theirs decode to.
	mkdir -p "${out}/ours" "${out}/theirs"

	(cd "${out}/ours" && "${OLDPWD}/${DSK_DMG}" extract "${OLDPWD}/${ours}") >/dev/null 2>&1
	(cd "${out}/theirs" && "${OLDPWD}/${DSK_DMG}" extract "${OLDPWD}/${theirs}") >/dev/null 2>&1

	if [[ -z $(ls -A "${out}/ours" 2>/dev/null) ]]; then
		red "DIFF ${machine}: nothing came out of our archive"
		differ=$((differ + 1))
		return
	fi

	for picture in "${out}/theirs"/*; do
		local name
		name="$(basename "${picture}")"

		if cmp -s "${picture}" "${out}/ours/${name}"; then
			green "SAME ${machine}: ${name}"
			same=$((same + 1))
		else
			red "DIFF ${machine}: ${name} decodes to something else"
			differ=$((differ + 1))
		fi
	done

	# The header and the table are not a shortest path and are compared as
	# bytes, all but the offsets and the lengths, which move with the streams.
	if python3 - "${ours}" "${theirs}" <<-'PY'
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
	then
		green "SAME ${machine}: the header and every entry of the table"
		same=$((same + 1))
	else
		red "DIFF ${machine}: the header or the table"
		differ=$((differ + 1))
	fi
}

# compare_desktop holds the archive of a desktop release against ADP's own.
#
# It cannot be done the way the other two are, and the reason is worth knowing.
# compare_one hands dmg our classic archive and lets it convert, which works
# because that archive carries everything a sixteen-colour picture is. A desktop
# picture carries 256 colours and a shift: the drawing sits sixteen places up so
# that DAAD's own inks keep the bottom of the palette, which is what its text is
# drawn in.
#
# dmg cannot produce that shift from a PCX. "-remap=16-255" is what the kit's
# own BATs pass for it, and it is refused whenever the image's palette does not
# fit in the range it names — and a PCX always reports 256 entries however few
# colours the drawing uses (ReindexPaletteRange, tool_dmg.cpp:1685-1691).
# Measured over the pictures of the example in all six remap modes dmg has:
# every one comes out C:000-255, drawing on top of the entries the text needs.
#
# So what goes to dmg is the picture we would have written: the fixtures with
# the shift already in them. Both sides then describe the same drawing, and what
# is left to compare is the only thing left to get wrong — the planes, the
# geometry, the palette and the stream. The shift itself is held against the
# reference by compare-scrmaker, over the same two functions.
compare_desktop() {
	local out="${work}/desktop" mode
	mode="$(mode_for desktop)"

	mkdir -p "${out}"

	if ! "${QDAAD}" compile -m pc -s vga256 -l spanish -v 3 \
		-i "${work}/game-desktop.dsf" -o "${out}/build" >"${out}/compile.log" 2>&1; then
		red "FAIL: we would not compile the template for a PC"
		sed -e 's/^/       /' "${out}/compile.log"
		exit 1
	fi

	if ! "${QPACK}" -f win --name TEST --lines "${PICTURE_LINES}" \
		-o "${out}/release" "${out}/build" >"${out}/pack.log" 2>&1; then
		red "FAIL: we would not pack it for Windows"
		sed -e 's/^/       /' "${out}/pack.log"
		exit 1
	fi

	local ours="${out}/release/TEST.DAT"

	if [[ ! -f ${ours} ]]; then
		red "FAIL: the desktop release has no TEST.DAT"
		exit 1
	fi

	# All of them in one create, and the number each one gets left to dmg, which
	# reads it off the file name the same way the kit's own BATs rely on.
	#
	# Both halves of that are load-bearing. Passing -id alongside the file stops
	# the second picture with "Unable to set image data: I/O Error reading
	# file"; and building the archive up with one add per picture writes a
	# container whose earlier entries come back "Corrupted data stream" — only
	# the last one survives. Neither is our bug and both are quiet: dmg list is
	# perfectly happy with the broken file and only an extract finds it, which
	# is the second reason this comparison extracts everything.
	local theirs="${out}/reference.DAT"
	local arguments=()

	for picture in "${work}/shifted"/*.pcx; do
		arguments+=("${picture}" -height "${PICTURE_LINES}")
	done

	# And the sample, which goes in beside the drawings and under its own
	# number: one table, one numbering.
	arguments+=("${work}/wav/100.wav")

	rm -f "${theirs}"

	if ! "${DSK_DMG}" create "${theirs}" -format dat5 -mode "${mode}" \
		-screen "${CANVAS_WIDTH}x${CANVAS_HEIGHT}" -remap none -json off \
		"${arguments[@]}" >"${out}/dmg.log" 2>&1; then
		red "FAIL: dmg would not build the desktop archive"
		sed -e 's/^/       /' "${out}/dmg.log" | tail -10
		exit 1
	fi

	hold_against desktop "${ours}" "${theirs}" "${out}"
}

# The classic archive, once, from the Atari: it is the source both references
# are converted from.
if ! "${QDAAD}" compile -m st -l spanish -v 3 \
	-i "${work}/game.dsf" -o "${work}/classic-build" >"${work}/classic-compile.log" 2>&1; then
	red "FAIL: we would not compile the template for an Atari ST"
	sed -e 's/^/       /' "${work}/classic-compile.log"
	exit 1
fi

if ! "${QPACK}" -f dir --name REF --lines "${PICTURE_LINES}" --classic \
	-o "${work}/classic" "${work}/classic-build" >"${work}/classic.log" 2>&1; then
	red "FAIL: we would not pack the classic archive"
	sed -e 's/^/       /' "${work}/classic.log"
	exit 1
fi

for machine in ${MACHINES}; do
	echo
	echo "${machine}:"

	if [[ ${machine} == desktop ]]; then
		compare_desktop
		continue
	fi

	compare_one "${machine}"
done

echo
echo "${same} agree, ${differ} differ"

[[ ${differ} -eq 0 ]]
