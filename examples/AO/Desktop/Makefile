# La Aventura Original for a computer of today, which is ADP with a PC build
# around it.
#
# Run from this directory. The tools are run out of the repository rather than
# taken from the PATH, so a fresh checkout needs nothing installed:
#
#   make dist    one release per system per part, in dist/
#   make clean   none of them left behind
#
# QDAAD and QPACK are overridable, so an installed build is one assignment
# away:  make dist QDAAD=qdaad QPACK=qpack

.PHONY: dist build clean

ROOT  := ../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack

# This tree holds two .sce and no assets at all. The tables and the text are
# the PC's, because a desktop release is a PC build — DAAD READY's three
# desktop BATs compile "pc vga256", the same as its PC one — and the drawings
# are the Atari's, which are the Amiga's.
#
# Those drawings are the whole reason this tree has sources of its own. The PC
# edition's are four colours of CGA and the 68000 editions' are sixteen, and
# this is the one release of the three that has 256 to spend. See README.md.
SOURCES := .

# No --lines, which is the PC tree's answer and not the Atari's.
#
# IMGLINES crops every drawing in a build to one height, and one height is the
# wrong number for an adventure of 1989: the rooms of La Aventura Original are
# 96 lines and its title frame is 176, so a single number either cuts the frame
# off or pads every room out to it. Without it each drawing is as tall as it is,
# which is what script/pcpcx says in its own comment and what the PC release has
# always done — and the packager cuts the whole screens this tree borrows down
# to their own last drawn row, so it costs no more than cropping would. See
# desktopTrim in internal/pack.
#
# The three systems. Windows and Linux are a folder with the player in it;
# macOS is an application bundle, because that is what the player wants — it
# starts in Contents/Resources and looks for the game there.
SYSTEMS := win macos linux

dist: build
	@mkdir -p dist
	@for system in $(SYSTEMS); do \
		for part in 1 2; do \
			$(QPACK) -f $$system -o dist/$$system/AO$$part --name AO$$part \
				tmp/build-part$$part || exit 1; \
		done; \
	done

build:
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i $(SOURCES)/part$$part/game.sce -o tmp/build-part$$part \
			-f build -m pc -s vga256 -v 3 --part $$part || exit 1; \
	done

clean:
	@rm -rf tmp dist
