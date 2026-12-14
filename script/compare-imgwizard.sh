#!/usr/bin/env bash
#
# Holds our MSX2 pictures against imgwizard's, over the same screen dumps.
#
# imgwizard is msx2daad's own converter, by Natalia Pujol, and it is what DAAD
# READY's MSX2 target runs. It is also the only reference there is for this
# format: the engine that reads an .IM8 and the tool that writes one are the
# same project, and there is no second implementation to disagree with.
#
# What is being checked is not the pixels. Those travel whole and would survive
# almost any mistake. It is everything around them — where each chunk was cut,
# which byte was picked as the escape, and the fifteen bytes of the V9938
# command — because a file that gets any of those wrong is still a picture to
# everything except the chip that has to draw it.
#
# The comparison itself is a Go test behind the "compare" tag, for the reason
# compare-zx0 does the same: the converter is unexported and the shell cannot
# call it. This finds PHP and the converter, says so when either is missing,
# and hands the path over as IMGWIZARD.
#
# Needs php with the gd extension and work/msx2daad in the checkout.
#
# Run it from anywhere: make compare-imgwizard, or script/compare-imgwizard.sh.

set -uo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

readonly WIZARD="work/msx2daad/bin/imgwizard.php"
# The font half of it, which is a different tool and DAAD READY's rather than
# msx2daad's: the glyphs are drawn into a bitmap before anything above ever
# sees them, and that drawing is ours to get wrong.
readonly FONT_TOOL="work/daad-ready/TOOLS/imgwizard/chr2png.php"
readonly FONT_CHARSET="work/daad-ready/ASSETS/CHARSET/AD8x6.CHR"
readonly BUILD_DIR="tmp/compare-imgwizard"

# imgwizard does not compress anything itself beyond run coding: for ZX0 it
# shells out to a coder of that name and takes what it leaves beside the file.
# The Linux binary msx2daad ships will not run here, so one is built out of
# Saukas' own source — the same source compare-zx0 builds its bridge from — and
# wrapped in the two lines the tool expects.
readonly DCP_DIR="work/ZXDAAD128/DCP"
readonly BRIDGE="script/zx0ref/zx0ref.c"

red() { printf '\033[31m%s\033[0m\n' "$*"; }
green() { printf '\033[32m%s\033[0m\n' "$*"; }
yellow() { printf '\033[33m%s\033[0m\n' "$*"; }

if ! command -v php >/dev/null 2>&1; then
	yellow "php is not installed: nothing to compare against, skipping."
	exit 0
fi

# gd is not optional for this one. imgwizard refuses to start without it, and
# a skip that says "php is missing" when php is right there is a skip nobody
# would chase.
if ! php -r 'exit(extension_loaded("gd") ? 0 : 1);'; then
	yellow "php has no gd extension: imgwizard will not run, skipping."
	exit 0
fi

if [[ ! -f ${WIZARD} ]]; then
	yellow "${WIZARD} is not in the checkout: nothing to compare against, skipping."
	exit 0
fi

mkdir -p "${BUILD_DIR}"

for part in compress.c optimize.c memory.c zx0.h; do
	if [[ ! -f ${DCP_DIR}/${part} ]]; then
		yellow "${DCP_DIR}/${part} is not in the checkout: skipping."
		exit 0
	fi
	cp "${DCP_DIR}/${part}" "${BUILD_DIR}/"
done

cp "${BRIDGE}" "${BUILD_DIR}/"

if ! command -v cc >/dev/null 2>&1; then
	yellow "cc is not installed: the ZX0 coder cannot be built, skipping."
	exit 0
fi

if ! (cd "${BUILD_DIR}" && cc -O2 -o zx0ref zx0ref.c compress.c optimize.c memory.c) \
	>"${BUILD_DIR}/cc.log" 2>&1; then
	red "the reference coder would not build:"
	sed -e 's/^/       /' "${BUILD_DIR}/cc.log"
	exit 1
fi

# "zx0 <file>" leaving "<file>.zx0", in the mode the engine's decoder reads:
# dzx0 in msx2daad is Saukas' standard decoder, the one that counts a new
# offset up from 0xFE, which is the same format our Spectrum and Amstrad
# interpreters take. zx0ref calls that 1.
cat >"${BUILD_DIR}/zx0" <<'SHIM'
#!/bin/sh
exec "$(dirname "$0")/zx0ref" 1 "$1" "$1.zx0"
SHIM
chmod +x "${BUILD_DIR}/zx0"

# The character set's own tool is optional here: it lives in DAAD READY rather
# than in msx2daad, so a checkout with one and not the other still checks the
# drawings. The test skips when the variable is empty.
chr2png=""
[[ -f ${FONT_TOOL} && -f ${FONT_CHARSET} ]] && chr2png="$(pwd)/${FONT_TOOL}"

if IMGWIZARD="$(pwd)/${WIZARD}" CHR2PNG="${chr2png}" CHARSET="$(pwd)/${FONT_CHARSET}" \
	ZX0DIR="$(pwd)/${BUILD_DIR}" \
	go test -tags compare -count 1 -timeout 600s -v -run 'MSX2|Imgwizard|WholeScreen|Chr2png' \
	./internal/pack/ >"${BUILD_DIR}/test.log" 2>&1; then
	sed -n -e 's/^ *msx2compare_test\.go:[0-9]*: /       /p' "${BUILD_DIR}/test.log"
	echo
	green "every picture agrees, byte for byte"
	exit 0
fi

red "our pictures are not the bytes imgwizard writes:"
sed -e 's/^/       /' "${BUILD_DIR}/test.log"
exit 1
