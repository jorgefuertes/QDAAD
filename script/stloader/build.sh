#!/usr/bin/env bash
#
# Reassembles the Atari ST loader and holds the result against the bytes
# embedded in internal/pack/stloader.go.
#
# The loader is written in assembly and shipped as bytes, the way the Spectrum's
# and the Amstrad's are: a release has to build on a checkout with nothing
# installed, and a cross assembler is not nothing. What that costs is a copy
# that can drift, so this is the thing that says when it has.
#
# It also reads the two offsets out of the object file rather than trusting
# them. The packager patches the cover into the program at palette and pixels,
# and an assembler that laid the code out one byte differently would put a
# picture over the code with nothing to say so.
#
# Needs m68k-elf-binutils:  brew install m68k-elf-binutils
#
# Run it from anywhere: script/stloader/build.sh

set -uo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/../.."

readonly SOURCE="script/stloader/loader.s"
readonly EMBEDDED="internal/pack/stloader.go"
readonly BUILD_DIR="tmp/stloader"

red() { printf '\033[31m%s\033[0m\n' "$*"; }
green() { printf '\033[32m%s\033[0m\n' "$*"; }
yellow() { printf '\033[33m%s\033[0m\n' "$*"; }

for tool in m68k-elf-as m68k-elf-objcopy m68k-elf-nm python3; do
	if ! command -v "${tool}" >/dev/null 2>&1; then
		yellow "${tool} is not installed: nothing to assemble with, skipping."
		yellow "  brew install m68k-elf-binutils"
		exit 0
	fi
done

mkdir -p "${BUILD_DIR}"

if ! m68k-elf-as -m68000 -o "${BUILD_DIR}/loader.o" "${SOURCE}" 2>"${BUILD_DIR}/as.log"; then
	red "the loader would not assemble:"
	sed -e 's/^/       /' "${BUILD_DIR}/as.log"
	exit 1
fi

m68k-elf-objcopy -O binary --only-section=.text \
	"${BUILD_DIR}/loader.o" "${BUILD_DIR}/loader.bin"

m68k-elf-nm "${BUILD_DIR}/loader.o" >"${BUILD_DIR}/symbols.txt"

python3 - "${BUILD_DIR}/loader.bin" "${BUILD_DIR}/symbols.txt" "${EMBEDDED}" <<-'PY'
	import re, sys

	binary, symbols, embedded = (open(p, 'rb' if i == 0 else 'r').read()
	                             for i, p in enumerate(sys.argv[1:4]))

	where = {name: int(at, 16)
	         for at, _, name in (line.split() for line in symbols.splitlines())}

	go = {name: int(value, 16) for name, value in
	      re.findall(r'stLoader(Palette|Pixels)\s*=\s*(0x[0-9A-Fa-f]+)', embedded)}
	go = {k.lower(): v for k, v in go.items()}

	problems = []

	for name in ('palette', 'pixels'):
	    if where[name] != go.get(name):
	        problems.append(f"{name} is at {where[name]:#x} and Go says {go.get(name):#x}")

	# The code is everything up to the palette: what comes after is the cover,
	# which the packager patches in and the assembler leaves as zeros.
	code = binary[:where['palette']]

	mine = bytes(int(b, 16) for b in
	             re.findall(r'0x([0-9A-Fa-f]{2}),',
	                        embedded.split('stLoaderCode = []byte{')[1].split('}')[0]))

	if code != mine:
	    problems.append(f"the code is {len(code)} bytes and Go has {len(mine)}")
	    for i, (a, b) in enumerate(zip(code, mine)):
	        if a != b:
	            problems.append(f"first difference at byte {i}: {a:#04x} against {b:#04x}")
	            break

	if problems:
	    print('\n'.join('       ' + p for p in problems))
	    sys.exit(1)

	print(f"       {len(code)} bytes of code, palette at {where['palette']:#x}, "
	      f"pixels at {where['pixels']:#x}")
PY

if [[ $? -ne 0 ]]; then
	red "DIFF the embedded loader is not what the assembler makes of ${SOURCE}"
	exit 1
fi

green "SAME the embedded loader is what the assembler makes of ${SOURCE}"
