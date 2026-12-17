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

.PHONY: dist build clean test

ROOT  := ../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack
QRUN  ?= go run $(ROOT)/cmd/qrun

# This tree holds two .sce and no assets at all. The tables and the text are
# the PC's, because a desktop release is a PC build — DAAD READY's three
# desktop BATs compile "pc vga256", the same as its PC one — and the drawings
# are the Atari's, which are the Amiga's.
#
# Those drawings are the whole reason this tree has sources of its own. The PC
# edition's are four colours of CGA and the 68000 editions' are sixteen, and
# this is the one release of the three that has 256 to spend. See README.md.
SOURCES := .

# The walkthroughs, shared with every other tree.
TESTS := ../test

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
# The three systems, in one invocation per part rather than three.
#
# They carry the same archive of illustrations — a Windows, a macOS and a Linux
# release of one part differ in the player and the folder and in nothing else —
# so qpack builds it once and hands it to all three. Asked for one at a time it
# ran the pictures through ZX0 three times over, which was most of what this
# tree cost: the two parts took 23 minutes of a CI run that way.
#
# With a list, --output takes the format as a suffix, so these come out as
# dist/AO1-win, dist/AO1-macos and dist/AO1-linux.
SYSTEMS := win,macos,linux

# Nothing is packaged for a machine until the adventure has been played
# through here first. A release is slow to check by hand and a database is
# not: qrun plays the same source this is about to build, so a tree that
# cannot be played is a tree that does not get written.
dist: test build
	@mkdir -p dist
	@for part in 1 2; do \
		$(QPACK) -f $(SYSTEMS) -o dist/AO$$part --name AO$$part \
			tmp/build-part$$part || exit 1; \
	done

build:
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i $(SOURCES)/part$$part/game.sce -o tmp/build-part$$part \
			-f build -m pc -s vga256 -v 3 --part $$part || exit 1; \
	done

# Played through before anything is packaged. The database is the same
# adventure the release carries, so qrun answering for it is worth more than
# a release nobody has started — and it costs seconds where looking costs an
# emulator.
#
# Compiled for the PC because qrun plays a database and not a release, and
# this tree's sources are the PC's: see SOURCES above.
# --images is what makes a missing drawing fail a walkthrough instead of
# showing up a machine later. PICTURE is a condition in version 3: one naming a
# drawing the release has not got abandons the rest of its entry, and those
# entries go on to print the location's text and to put the text window back.
# Told where the drawings are, qrun fails it exactly as the interpreter does.
# See ../README.md, defect 9.
IMAGES ?= ../Atari/ST/part$$part/gfx/scr

IMAGES2 ?= ../Atari/ST/part2/gfx/scr
IMAGES1 ?= ../Atari/ST/part1/gfx/scr

test:
	@mkdir -p tmp
	@for part in 1 2; do \
		$(QDAAD) compile -i $(SOURCES)/part$$part/game.sce -o tmp/qtest-part$$part \
			-f ddb -m pc -s vga256 -v 3 --part $$part || exit 1; \
		$(QRUN) -i tmp/qtest-part$$part.ddb --images $(IMAGES) \
			-T $(TESTS)/part$$part-extended.qtest \
			-T $(TESTS)/part$$part-death-extended.qtest || exit 1; \
	done
	@$(QRUN) -i tmp/qtest-part1.ddb --images $(IMAGES1) \
		-T $(TESTS)/inventory.qtest
	@$(QRUN) -i tmp/qtest-part2.ddb --images $(IMAGES2) \
		-T $(TESTS)/part2-dragon-extended.qtest

clean:
	@rm -rf tmp dist
