# La Aventura Original for an MSX2, on MS-DOS floppies an MSX reads.
#
# Run from this directory. The tools are run out of the repository rather than
# taken from the PATH, so a fresh checkout needs nothing installed:
#
#   make dist    every disk: one per part, and the two that boot by themselves
#   make boot    the self-booting two only
#   make test    both walkthroughs played, built in tmp/
#   make clean   neither directory left behind
#
# QDAAD, QPACK and QRUN are overridable, so an installed build is one
# assignment away:  make dist QDAAD=qdaad QPACK=qpack

.PHONY: dist boot build test clean

ROOT  := ../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack
QRUN  ?= go run $(ROOT)/cmd/qrun

TESTS := ../test

# Screen 8 and six pixels to the character, which is the one of the twelve
# msx2daad builds a binary for and the one DAAD READY hardcodes. qpack refuses
# the other eleven rather than write files named for a screen the header does
# not ask for.
SUBTARGET := 8_6

# Nothing is packaged for a machine until the adventure has been played
# through here first. A release is slow to check by hand and a database is
# not: qrun plays the same source this is about to build, so a tree that
# cannot be played is a tree that does not get written.
# dist writes both kinds, which is not a convenience: a disk that is built by
# a target of its own is a disk that goes stale while nobody notices, and the
# -boot pair is the one an emulator is pointed at.
dist: test build boot
	@mkdir -p dist
	@for part in 1 2; do \
		$(QPACK) -f dsk -o dist/AO$$part --name AO$$part \
			tmp/build-part$$part || exit 1; \
	done

# The same two disks with MSX-DOS on them, which start the adventure without a
# system disk in front of them. It is not what dist writes for the reason the
# PCW's tree gives: both parts should be the same kind of disk, and a player
# who has to swap part two in has already booted something.
boot: build
	@mkdir -p dist
	@for part in 1 2; do \
		$(QPACK) -f dsk --boot -o dist/AO$$part-boot --name AO$$part \
			tmp/build-part$$part || exit 1; \
	done

build:
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i part$$part/game.sce -o tmp/build-part$$part \
			-f build -m msx2 -s $(SUBTARGET) -v 3 --part $$part || exit 1; \
	done

# --images is what makes a missing drawing fail a walkthrough instead of
# showing up a machine later. PICTURE is a condition in version 3: one naming a
# drawing the release has not got abandons the rest of its entry, and those
# entries go on to print the location's text and to put the text window back.
# Told where the drawings are, qrun fails it exactly as the interpreter does.
# See ../README.md, defect 9.
IMAGES ?= part$$part/gfx/scr
# And the first part on its own, for the call outside the loop: $$part
# is the shell loop variable and there is no loop there.
IMAGES1 ?= part1/gfx/scr

# Built for the PC rather than the MSX2 because qrun plays a database and not a
# disk: the adventure is the same one either way, and this is the target with no
# packaging in front of it. The walkthroughs are the extended ones, which is
# what this tree's texts are.
test:
	@mkdir -p tmp
	@for part in 1 2; do \
		$(QDAAD) compile -i part$$part/game.sce -o tmp/qtest-part$$part \
			-f ddb -m pc -v 3 --part $$part || exit 1; \
		$(QRUN) -i tmp/qtest-part$$part.ddb --images $(IMAGES) \
			-T $(TESTS)/part$$part-extended.qtest \
			-T $(TESTS)/part$$part-death-extended.qtest || exit 1; \
	done
	@$(QRUN) -i tmp/qtest-part1.ddb --images $(IMAGES1) \
		-T $(TESTS)/inventory.qtest

clean:
	@rm -rf tmp dist
