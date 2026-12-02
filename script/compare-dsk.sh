#!/usr/bin/env bash
#
# Holds the 720K floppy of an Atari ST release against ADP's own, over the same
# files.
#
# The seventh of the comparisons, and the third for this machine: compare-drb
# has its database, compare-img2daad and compare-dmg its two archives of
# drawings, and this one the disk they travel on.
#
# A .ST is a plain FAT12 image — the Atari read MS-DOS floppies, which is why
# the reader in internal/media has a BIOS parameter block in it and no Atari
# anywhere — and the geometry of a 720K one is not forced: 224 names against
# 112, three sectors to a table against five, are all disks that mount. So what
# this checks is that ours is the shape the tool everybody uses writes, which is
# ADP's dsk: it is what DAAD READY's Atari target makes its images with.
#
# Everything is compared as bytes except four of them a file: the date and the
# time, which dsk takes off the clock and this takes off a fixed day, because a
# release that is not the same twice cannot be compared with anything.
#
# The oracle is work/ADP, which is jlcebrian/ADP under the MIT licence, built
# here. Needs a C++ compiler, SDL2 and libpng with their -config tools.
#
# Run it from anywhere: make compare-dsk, or script/compare-dsk.sh.

set -uo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

readonly ADP="work/ADP"
readonly TEMPLATE="work/DRC/BLANK_ES.DSF"
readonly BUILD_DIR="tmp/compare-dsk"
readonly QDAAD="${BUILD_DIR}/qdaad"
readonly QPACK="${BUILD_DIR}/qpack"
readonly DSK="${ADP}/out/dsk"

red() { printf '\033[31m%s\033[0m\n' "$*"; }
green() { printf '\033[32m%s\033[0m\n' "$*"; }
yellow() { printf '\033[33m%s\033[0m\n' "$*"; }

for tool in python3 iconv make; do
	if ! command -v "${tool}" >/dev/null 2>&1; then
		yellow "${tool} is not installed: nothing to compare against, skipping."
		exit 0
	fi
done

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

if [[ ! -x ${DSK} ]]; then
	echo "building ADP's dsk..."

	if ! (cd "${ADP}" && make -f "${ADP_MAKEFILE}" out/dsk) >"${BUILD_DIR}/adp.log" 2>&1; then
		red "ADP's dsk would not build:"
		sed -e 's/^/       /' "${BUILD_DIR}/adp.log" | tail -20
		exit 1
	fi
fi

work="${BUILD_DIR}/work"
rm -rf "${work}"
mkdir -p "${work}"

# The kit's own empty template, which is the shortest thing that compiles for an
# Atari and gives a release with every name a release has.
{
	echo "; qdaad: images=gfx"
	iconv -f ISO-8859-1 -t UTF-8 "${TEMPLATE}"
} >"${work}/game.dsf"

mkdir -p "${work}/gfx"

# One drawing, so that the archive is not the empty one: a disk whose files are
# all small would not exercise a cluster chain at all.
python3 - "${work}/gfx" <<-'PY'
	import os, struct, sys

	into, width, height = sys.argv[1], 320, 200

	rows = [[(x // 7 + y // 11) % 16 for x in range(width)] for y in range(height)]
	for i in range(16):
	    rows[0][i] = i

	header = bytearray(128)
	header[0:4] = bytes((0x0A, 5, 1, 8))
	struct.pack_into('<HHHH', header, 4, 0, 0, width - 1, height - 1)
	header[65] = 1
	struct.pack_into('<H', header, 66, width)
	struct.pack_into('<H', header, 68, 1)

	body = bytearray()
	for row in rows:
	    at = 0
	    while at < len(row):
	        run = 1
	        while at + run < len(row) and row[at + run] == row[at] and run < 63:
	            run += 1
	        if run > 1 or row[at] >= 0xC0:
	            body += bytes((0xC0 | run, row[at]))
	        else:
	            body.append(row[at])
	        at += run

	palette = bytearray(768)
	for i in range(16):
	    palette[i * 3:i * 3 + 3] = bytes((i * 16, (i * 11 + 3) % 256, (i * 23 + 7) % 256))

	with open(os.path.join(into, '003.pcx'), 'wb') as f:
	    f.write(bytes(header) + bytes(body) + bytes((12,)) + bytes(palette))
PY

if ! "${QDAAD}" compile -m st -l spanish -v 3 \
	-i "${work}/game.dsf" -o "${work}/build" >"${work}/compile.log" 2>&1; then
	red "FAIL: we would not compile the template for an Atari ST"
	sed -e 's/^/       /' "${work}/compile.log"
	exit 1
fi

# Ours: the release as a directory, and the release as a floppy.
for format in dir st; do
	if ! "${QPACK}" -f "${format}" --name TEST --lines 96 \
		-o "${work}/${format}" "${work}/build" >"${work}/pack-${format}.log" 2>&1; then
		red "FAIL: we would not pack it as ${format}"
		sed -e 's/^/       /' "${work}/pack-${format}.log"
		exit 1
	fi
done

readonly OURS="${work}/st.st"

if [[ ! -f ${OURS} ]]; then
	red "FAIL: our release has no floppy"
	exit 1
fi

# Theirs: the same files, from our own directory, onto a disk dsk formats. The
# names go in sorted, because that is the order we write them in and a
# directory's order is the order its names were written.
theirs="${work}/reference.st"
rm -f "${theirs}"

files=()
while IFS= read -r name; do
	files+=("${work}/dir/${name}")
done < <(ls "${work}/dir" | sort)

if ! "${DSK}" create "${theirs}" dd "${files[@]}" >"${work}/dsk.log" 2>&1; then
	red "FAIL: dsk would not make a floppy"
	sed -e 's/^/       /' "${work}/dsk.log"
	exit 1
fi

python3 - "${OURS}" "${theirs}" <<-'PY'
	import sys

	ours = open(sys.argv[1], 'rb').read()
	theirs = open(sys.argv[2], 'rb').read()

	problems = []

	if len(ours) != len(theirs):
	    problems.append(f"{len(theirs)} bytes theirs, {len(ours)} ours")
	    print('\n'.join('       ' + p for p in problems))
	    sys.exit(1)

	sector = 512
	reserved = int.from_bytes(ours[14:16], 'little') or 1
	fats = ours[16]
	spf = int.from_bytes(ours[22:24], 'little')
	entries = int.from_bytes(ours[17:19], 'little')

	root = (reserved + fats * spf) * sector
	data = root + entries * 32

	if ours[:sector] != theirs[:sector]:
	    at = next(i for i in range(sector) if ours[i] != theirs[i])
	    problems.append(f"the boot sector differs at byte {at}: "
	                    f"{theirs[at]:#04x} against {ours[at]:#04x}")

	if ours[sector:root] != theirs[sector:root]:
	    at = next(i for i in range(sector, root) if ours[i] != theirs[i])
	    problems.append(f"an allocation table differs at byte {at - sector} of it")

	# The directory, with the four bytes of date and time left out of it.
	for n in range(entries):
	    at = root + n * 32
	    a, b = bytearray(ours[at:at + 32]), bytearray(theirs[at:at + 32])
	    a[22:26] = b[22:26] = bytes(4)
	    if a != b:
	        problems.append(f"directory entry {n} differs:")
	        problems.append(f"  {bytes(b)[:11].decode('latin1')} {bytes(b).hex(' ')}")
	        problems.append(f"  {bytes(a)[:11].decode('latin1')} {bytes(a).hex(' ')}")
	        break

	if ours[data:] != theirs[data:]:
	    at = next(i for i in range(data, len(ours)) if ours[i] != theirs[i])
	    problems.append(f"the data differs at byte {at - data} of it, "
	                    f"sector {(at - data) // sector}")

	if problems:
	    print('\n'.join('       ' + p for p in problems))
	    sys.exit(1)

	print(f"       {len(ours)} bytes, {reserved} reserved, {fats} tables of {spf}, "
	      f"{entries} names")
PY

if [[ $? -ne 0 ]]; then
	red "DIFF the floppy is not the one dsk writes"
	echo
	echo "0 agree, 1 differ"
	exit 1
fi

green "SAME the floppy, all but the date on each file"
echo
echo "1 agree, 0 differ"
