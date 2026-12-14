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


# The character set's own tool is optional here: it lives in DAAD READY rather
# than in msx2daad, so a checkout with one and not the other still checks the
# drawings. The test skips when the variable is empty.
chr2png=""
[[ -f ${FONT_TOOL} && -f ${FONT_CHARSET} ]] && chr2png="$(pwd)/${FONT_TOOL}"

if IMGWIZARD="$(pwd)/${WIZARD}" CHR2PNG="${chr2png}" CHARSET="$(pwd)/${FONT_CHARSET}" \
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
