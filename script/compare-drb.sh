#!/usr/bin/env bash
#
# Holds our back end against DAAD READY's, over the same database.
#
# Where compare-drf.sh checks that the two front ends understood a source the
# same way, this one checks that the two back ends lay it out the same way, and
# there is no room for interpretation in the answer: a database is bytes, and
# either they are the same bytes or they are not.
#
# Both sides read the source with our own front end. ours.json is what qdaad
# check writes, drb builds a database out of it, qdaad builds another, and the
# two are compared. So nothing here is testing the front end — compare-drf does
# that — and a difference is the back end's, which is what makes it worth
# chasing.
#
# It is a tool of this repository and not a part of the compiler. Nothing in
# internal/ knows drb exists.
#
# Needs php, and iconv for the sources DAAD READY ships in ISO-8859-1.
#
# Run it from anywhere: make compare-drb, or script/compare-drb.sh [source...].

set -uo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

# Where that just put us, for the one step that has to run somewhere else: drb
# writes the .XMB under a relative name, so it is run from the work directory
# and needs an absolute path back to itself.
readonly ROOT="$(pwd)"

readonly DRC_DIR="work/DRC"
readonly TEMPLATES_DIR="work/daad-ready/ASSETS/TEMPLATES"
readonly BUILD_DIR="tmp/compare-drb"
readonly DRB="${DRC_DIR}/src/drb.php"
readonly QDAAD="${BUILD_DIR}/qdaad"

# The date reaches the source as four symbols, so it has to be pinned or two
# runs that straddle midnight disagree about a database they built the same.
readonly WHEN="${WHEN:-2026-01-01}"

# What to build for. Five targets rather than one, because a Spectrum build
# exercises the least of this: it is little-endian and unaligned, so a ZX-only
# comparison never runs the padding or the big-endian path at all.
#
#   machine subtarget  endianness  alignment  base
#   ZX      48K        little      none       0x8400
#   PC      VGA        little      word       0x0000
#   ST      -          big         word       0x0000
#   MSX2    8_6        little      none       0x0000
#   C64     -          little      none       0x3880
#
# The MSX2 is here for one byte. Everywhere else byte 2 of the header is the
# null character of /CTL, which is an underscore in every database ever made
# and which no interpreter reads; msx2daad took the byte for itself and puts
# the subtarget there — which screen the adventure was built for, and how wide
# its characters are. Getting it wrong is an interpreter that starts, sets up a
# screen and goes back to the command line without a word, so it is worth a
# target of its own. See drb.php:1246 and nullWordOrSubtarget.
#
# The C64 is here for the base address, which is the second non-zero one in the
# table and the only one that is not a Spectrum's: 0x3880, under an interpreter
# that loads low. A database for it is the Spectrum's layout measured from
# somewhere else, so a pointer written as an offset instead of an address comes
# out wrong here and right on three of the other four.
#
# It is run WITHOUT -ch, which DAAD READY passes for this machine and the
# Plus/4. That flag puts the base address in front of the database as two bytes
# and changes nothing inside it (drb.php:1493-1509), and on this side those two
# bytes are the packager's — see pack.c64Header. So what is compared is the
# database, which is what this harness is for.
# And the Plus/4, which is the Commodore's twin and is here for the one thing
# that is not: it is the only machine in the table whose base address is above
# a Spectrum's, 0x7080 against 0x3880, and its whole-note is 80 milliseconds
# where the Commodore's is 120 (drb.php:1287 and :1529). So a PAUSE rescaled
# with the wrong machine's number and a pointer measured from the wrong base
# both come out here and nowhere else.
#
# It takes no -ch either, for the reason the Commodore does not.
readonly TARGETS=("ZX 48K" "PC VGA" "ST -" "MSX2 8_6" "C64 -" "CP4 -")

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
require iconv

if [[ ! -f ${DRB} ]]; then
	yellow "${DRB} is not in the checkout: nothing to compare against, skipping."
	exit 0
fi

mkdir -p "${BUILD_DIR}"

go build -o "${QDAAD}" ./cmd/qdaad || exit 1

# sources_to_check is what was asked for, or everything we have: the template
# DRC carries, the five DAAD READY ships, and every edition we decompiled.
sources_to_check() {
	if [[ $# -gt 0 ]]; then
		printf '%s\n' "$@"
		return
	fi

	[[ -f ${DRC_DIR}/BLANK_ES.DSF ]] && echo "${DRC_DIR}/BLANK_ES.DSF"
	find "${TEMPLATES_DIR}" -name 'BLANK_*.DSF' 2>/dev/null | sort
	find work/decomp -name game.sce 2>/dev/null | sort

	# And the one source that is ours. Everything above is an adventure of
	# 1989 and the xmessages are a condact of 2020, so they are the one thing
	# here that nothing in the corpus would have exercised. See the file.
	echo "script/sources/xmessages.sce"
}

# targets_for picks what to build a source for.
#
# Three for anything ordinary. A source with xmessages gets the +3 instead, and
# only the +3: it is the Spectrum that reads them, it is the one whose layout
# has a gap and padding and a limit of 16 KiB a slot, and the alternative is
# not a comparison at all — drb refuses xmessages outright on a PC that is not
# VGA256, and a 48K tape has nowhere to read them from.
targets_for() {
	if grep -qiE '^[[:space:]]*XMES(SAGE)?[[:space:]]' "$1" 2>/dev/null; then
		echo "ZX PLUS3"
		return
	fi

	printf '%s\n' "${TARGETS[@]}"
}

# to_utf8 copies a source directory into UTF-8, keeping the layout so that the
# #include paths still resolve.
#
# What the files are in now is worked out rather than assumed: DAAD READY's own
# sources are ISO-8859-1 and the ones our decompiler writes are UTF-8. A file
# that is valid UTF-8 is taken as UTF-8, which is safe in this direction — an
# ISO-8859-1 file with an accent in it is almost never valid UTF-8.
to_utf8() {
	local from="$1" to="$2"

	rm -rf "${to}"
	mkdir -p "${to}"

	local file
	while IFS= read -r file; do
		if iconv -f UTF-8 -t UTF-8 "${file}" >/dev/null 2>&1; then
			cp "${file}" "${to}/$(basename "${file}")"
		else
			iconv -f ISO-8859-1 -t UTF-8 "${file}" >"${to}/$(basename "${file}")"
		fi
	done < <(find "${from}" -maxdepth 1 -type f \( -name '*.sce' -o -name '*.DSF' -o -name '*.dsf' \))

	# And whatever the source points at that is not source. A decompiled
	# game.sce declares its character set with "; qdaad: charset=gfx/chr/..."
	# and the compiler will not invent one that is not there, so copying only
	# the .sce left La Aventura Original's Spectrum part one failing to link
	# for want of a file the harness had not brought along.
	#
	# Linked and not copied: gfx/ holds the original binaries and the PNGs, and
	# 66 editions times three targets of those is gigabytes.
	if [[ -d "${from}/gfx" ]]; then
		ln -s "$(cd "${from}/gfx" && pwd)" "${to}/gfx"
	fi
}

# where_it_falls names the section a byte at an offset belongs to, by reading
# the header of the database it came from.
#
# A difference reported as "byte 8134" says nothing. The same difference
# reported as "in the vocabulary" is most of the way to a cause, because every
# section is written by one function.
where_it_falls() {
	local file="$1" offset="$2"

	python3 - "${file}" "${offset}" <<-'PY'
		import sys

		data = open(sys.argv[1], 'rb').read()
		offset = int(sys.argv[2])

		# The header is the version, the machine, the null word, five counts,
		# and then thirteen addresses. The last of them is the end.
		names = ('compression table', 'processes', 'object texts', 'location texts',
		         'user messages', 'system messages', 'connections', 'vocabulary',
		         'object locations', 'object names', 'object weights',
		         'object attributes')

		base = int.from_bytes(data[8 + 24:8 + 26], 'little') - len(data)
		if base < 0:
		    base = int.from_bytes(data[8 + 24:8 + 26], 'big') - len(data)

		order = ('little' if data[1] >> 4 in (0, 1, 2, 3, 4, 7, 14, 15) else 'big')
		at = {n: int.from_bytes(data[8 + 2 * i:10 + 2 * i], order)
		      for i, n in enumerate(names)}

		address = base + offset
		if address < base + 34:
		    print('the header')
		    sys.exit()
		if address < base + 60:
		    print('the extern vectors')
		    sys.exit()

		# The condact blocks have no pointer of their own: they lie between the
		# connections table and the table of processes that points at them, so
		# naming them takes saying where they are rather than reading it.
		if at['connections'] <= address < at['processes']:
		    print('the condact blocks')
		    sys.exit()

		laid = sorted((v, n) for n, v in at.items() if v)
		name = 'the sections before ' + laid[0][1] if laid else 'somewhere'
		for value, section in laid:
		    if address >= value:
		        name = 'the ' + section
		print(name)
	PY
}

# compare_one builds one source for one target with both back ends.
compare_one() {
	local source="$1" machine="$2" subtarget="$3"
	local name work from json latin1 theirs ours

	name="$(echo "${source}" | sed \
		-e 's|^work/decomp/||' \
		-e 's|/game.sce$||' \
		-e 's|^work/DRC/|DRC/|' \
		-e "s|^${TEMPLATES_DIR}/|template/|")"

	work="${BUILD_DIR}/$(echo "${name}" | tr '/' '_')/${machine}"
	mkdir -p "${work}"

	from="$(dirname "${source}")"
	to_utf8 "${from}" "${work}/utf8"

	local main="${work}/utf8/$(basename "${source}")"
	json="${work}/ours.json"
	latin1="${work}/latin1.json"
	theirs="${work}/theirs.DDB"
	ours="${work}/ours.DDB"

	# Built as one list because an empty array is not something every bash
	# will expand under set -u.
	local -a ours_args=(-m "${machine}")
	local -a their_args=("${machine}")

	if [[ ${subtarget} != "-" ]]; then
		ours_args+=(-s "${subtarget}")
		their_args+=("${subtarget}")
	fi

	if ! "${QDAAD}" check --json --text=encoded "${ours_args[@]}" \
		--date "${WHEN}" -o "${json}" "${main}" >"${work}/check.log" 2>&1; then
		red "FAIL ${name} ${machine}: we would not read it"
		sed -e 's/^/       /' "${work}/check.log"
		return 1
	fi

	# drb decodes its input with utf8_encode, which means it wants the
	# half-Latin-1 that drf writes. Handing it proper UTF-8 double-encodes
	# every accent, so it is converted back on the way in. The databases are
	# identical either way once it is.
	iconv -f UTF-8 -t ISO-8859-1 "${json}" >"${latin1}" 2>/dev/null || cp "${json}" "${latin1}"

	# No .tok file, so drb uses the table it carries for the language. That is
	# the invocation anyone building a game would make, and the one worth
	# agreeing with.
	rm -f "${work}/latin1.tok"

	# In the work directory rather than here, because generateXMessages opens
	# "0.XMB" by that name and nothing else: a relative path, so the file lands
	# wherever php was started. Run from the repository root it would drop it
	# in the root, once per source, and the last one would win.
	if ! (cd "${work}" && php "${ROOT}/${DRB}" "${their_args[@]}" ES \
		"$(basename "${latin1}")" "$(basename "${theirs}")") \
		>"${work}/drb.log" 2>&1; then
		yellow "SKIP ${name} ${machine}: drb would not link it (see ${work}/drb.log)"
		return 2
	fi

	if ! "${QDAAD}" compile "${ours_args[@]}" -l spanish -v 3 -f ddb \
		-i "${main}" -o "${ours}" >"${work}/compile.log" 2>&1; then
		red "FAIL ${name} ${machine}: we would not link it"
		sed -e 's/^/       /' "${work}/compile.log"
		return 1
	fi

	# The .XMB, where there is one. It is a second file and so a second
	# comparison: the database says where each text is and this says what is
	# there, and either of them being wrong on its own gives an adventure that
	# prints the wrong thing rather than nothing.
	if [[ -f "${work}/0.XMB" ]]; then
		local ourXMB="${ours%.*}.xmb"

		if [[ ! -f ${ourXMB} ]]; then
			red "DIFF ${name} ${machine}: drb wrote an .XMB and we wrote none"
			return 1
		fi

		if ! cmp -s "${work}/0.XMB" "${ourXMB}"; then
			local theirXMB ourXMBSize xmbOffset
			theirXMB=$(wc -c <"${work}/0.XMB" | tr -d ' ')
			ourXMBSize=$(wc -c <"${ourXMB}" | tr -d ' ')
			xmbOffset=$(cmp "${work}/0.XMB" "${ourXMB}" 2>/dev/null |
				sed -n 's/.*char \([0-9]*\).*/\1/p')

			red "DIFF ${name} ${machine} .XMB: ${theirXMB} bytes theirs, ${ourXMBSize} ours"

			if [[ -n ${xmbOffset} ]]; then
				echo "       first difference at byte ${xmbOffset}"
			fi

			return 1
		fi
	elif [[ -f "${ours%.*}.xmb" ]]; then
		red "DIFF ${name} ${machine}: we wrote an .XMB and drb wrote none"
		return 1
	fi

	if cmp -s "${theirs}" "${ours}"; then
		green "SAME ${name} ${machine}"
		return 0
	fi

	local theirSize ourSize offset
	theirSize=$(wc -c <"${theirs}" | tr -d ' ')
	ourSize=$(wc -c <"${ours}" | tr -d ' ')
	offset=$(cmp "${theirs}" "${ours}" 2>/dev/null | sed -n 's/.*char \([0-9]*\).*/\1/p')

	red "DIFF ${name} ${machine}: ${theirSize} bytes theirs, ${ourSize} ours"

	if [[ -n ${offset} ]]; then
		echo "       first difference at byte ${offset}, in $(where_it_falls "${theirs}" "$((offset - 1))")"
	fi

	return 1
}

same=0
differ=0
skipped=0

while IFS= read -r source; do
	[[ -z ${source} ]] && continue

	while IFS= read -r target; do
		read -r machine subtarget <<<"${target}"

		compare_one "${source}" "${machine}" "${subtarget}"
		case $? in
		0) same=$((same + 1)) ;;
		1) differ=$((differ + 1)) ;;
		2) skipped=$((skipped + 1)) ;;
		esac
	done < <(targets_for "${source}")
done < <(sources_to_check "$@")

echo
echo "${same} agree, ${differ} differ, ${skipped} skipped"

[[ ${differ} -eq 0 ]]
