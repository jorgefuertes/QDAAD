# La Aventura Original for an MSX, on MS-DOS floppies an MSX reads.
#
# Run from this directory. The tools are run out of the repository rather than
# taken from the PATH, so a fresh checkout needs nothing installed:
#
#   make dist    every disk: one per part, and the two that boot by themselves
#   make boot    the self-booting two only
#   make test    both walkthroughs played, built in tmp/
#   make run     one booting disk built and started in openMSX
#   make qrun    one part compiled and played here, no emulator
#   make clean   neither directory left behind
#
# QDAAD, QPACK and QRUN are overridable, so an installed build is one
# assignment away:  make dist QDAAD=qdaad QPACK=qpack

.PHONY: dist boot build test run qrun clean

ROOT  := ../../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack
QRUN  ?= go run $(ROOT)/cmd/qrun

# openMSX, which brew installs. Its system ROMs are in work/tools/openmsx and
# ~/.openMSX/share/systemroms is a link to that directory, because the emulator
# looks nowhere else.
#
# The machine is the MSX2 the MSX2 tree uses and not an MSX1, on purpose: an
# MSX2 runs an MSX1 release, it is the machine DAAD READY's own MSX1.BAT points
# openMSX at, and it is the one whose ROMs are already here.
OPENMSX ?= openmsx
MACHINE ?= Philips_NMS_8250
DIST    := $(abspath dist)

# The tests are shared with the other trees and are not copies: these are the
# -extended ones, which are the same walkthroughs quoting the long texts.
TESTS := ../../test

# Nothing is packaged for a machine until the adventure has been played
# through here first. A release is slow to check by hand and a database is
# not: qrun plays the same source this is about to build, so a tree that
# cannot be played is a tree that does not get written.
#
# dist writes both kinds, which is not a convenience: a disk that is built by
# a target of its own is a disk that goes stale while nobody notices, and the
# -boot pair is the one an emulator is pointed at.
dist: test build boot

# The plain disk, which is a disk to read: the player boots their own MSX-DOS
# and types MSXDAAD. The system is not ours to hand out.
build:
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i part$$part/game.sce -o tmp/build-part$$part \
			-f build -m msx -v 3 --part $$part || exit 1; \
		$(QPACK) -f dsk -o dist/AO$$part --name AO$$part tmp/build-part$$part || exit 1; \
	done

# And the one that starts on its own, which is what an emulator is pointed at:
# MSX-DOS, its command interpreter and an AUTOEXEC that runs the loader go on
# in front of the adventure, and the first sector gets the code that reads them.
boot:
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i part$$part/game.sce -o tmp/build-part$$part \
			-f build -m msx -v 3 --part $$part || exit 1; \
		$(QPACK) -f dsk --boot -o dist/AO$$part-boot --name AO$$part \
			tmp/build-part$$part || exit 1; \
	done

# --images is what makes a missing drawing fail a walkthrough instead of
# showing up a machine later. PICTURE is a condition in version 3: one naming a
# drawing the release has not got abandons the rest of its entry, and those
# entries go on to print the location's text and to put the text window back.
# Told where the drawings are, qrun fails it exactly as the interpreter does.
# See ../../README.md, defect 9.
IMAGES ?= part$$part/gfx/scr

IMAGES2 ?= part2/gfx/scr
IMAGES1 ?= part1/gfx/scr

# Built for the PC rather than the MSX because qrun plays a database and not a
# disk: the adventure is the same one either way, and this is the target with
# no packaging in front of it.
test:
	@mkdir -p tmp
	@for part in 1 2; do \
		$(QDAAD) compile -i part$$part/game.sce -o tmp/qtest-part$$part \
			-f ddb -m pc -s vga -v 3 --part $$part || exit 1; \
		$(QRUN) -i tmp/qtest-part$$part.ddb --images $(IMAGES) \
			-T $(TESTS)/part$$part-extended.qtest \
			-T $(TESTS)/part$$part-death-extended.qtest || exit 1; \
	done
	@$(QRUN) -i tmp/qtest-part1.ddb --images $(IMAGES1) \
		-T $(TESTS)/inventory.qtest
	@$(QRUN) -i tmp/qtest-part2.ddb --images $(IMAGES2) \
		-T $(TESTS)/part2-dragon-extended.qtest

# Built and started, which is the whole of what it takes to look at a change.
# The part is asked for when it is not given:  make run PART=2
#
# dist is run from inside the recipe and not as a prerequisite, so the question
# comes before the build rather than after it.
run:
	@part="$(PART)"; \
	while [ "$$part" != 1 ] && [ "$$part" != 2 ]; do \
		printf 'Part to play [1/2]: '; read part || exit 1; \
	done; \
	$(MAKE) --no-print-directory dist || exit 1; \
	exec $(OPENMSX) -machine $(MACHINE) -diska $(DIST)/AO$$part-boot.dsk

# Played here and not on the machine: qrun reads the database this tree
# compiles and takes what you type, which is the parser, the flags and the
# tables with no packager and no emulator in front of them. There are no
# pictures and no character set — that is what run is for.
#
# The part is asked for when it is not given:  make qrun PART=2
#
# --images for the reason test gives it: a PICTURE naming a drawing this tree
# has not got fails here exactly as it does on a machine.
qrun:
	@part="$(PART)"; \
	while [ "$$part" != 1 ] && [ "$$part" != 2 ]; do \
		printf 'Part to play [1/2]: '; read part || exit 1; \
	done; \
	mkdir -p tmp; \
	$(QDAAD) compile -i part$$part/game.sce -o tmp/qrun-part$$part \
		-f ddb -m pc -s vga -v 3 --part $$part || exit 1; \
	exec $(QRUN) -i tmp/qrun-part$$part.ddb --images $(IMAGES)

clean:
	@rm -rf tmp dist
