# La Aventura Original for an MSX2, on MS-DOS floppies an MSX reads.
#
# Run from this directory. The tools are run out of the repository rather than
# taken from the PATH, so a fresh checkout needs nothing installed:
#
#   make dist    every disk: one per part, and the two that boot by themselves
#   make boot    the self-booting two only
#   make test    both walkthroughs played, built in tmp/
#   make run     one booting disk built and started in openMSX
#   make qrun    one part drawn and played here, no emulator
#   make clean   neither directory left behind
#
# QDAAD, QPACK, QRUN and QTEST are overridable, so an installed build is one
# assignment away:  make dist QDAAD=qdaad QPACK=qpack

.PHONY: dist boot build test run qrun clean

ROOT  := ../../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack
QRUN  ?= go run $(ROOT)/cmd/qrun
QTEST ?= go run $(ROOT)/cmd/qtest

# openMSX, which brew installs. Its system ROMs are in work/tools/openmsx and
# ~/.openMSX/share/systemroms is a link to that directory, because the emulator
# looks nowhere else.
OPENMSX ?= openmsx
MACHINE ?= Philips_NMS_8250
DIST    := $(abspath dist)

TESTS := ../../test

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
# See ../../README.md, defect 9.
IMAGES ?= part$$part/gfx/scr

IMAGES2 ?= part2/gfx/scr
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
		$(QTEST) -i tmp/qtest-part$$part.ddb --images $(IMAGES) \
			$(TESTS)/part$$part-extended.qtest \
			$(TESTS)/part$$part-death-extended.qtest || exit 1; \
	done
	@$(QTEST) -i tmp/qtest-part1.ddb --images $(IMAGES1) \
		$(TESTS)/inventory.qtest
	@$(QTEST) -i tmp/qtest-part2.ddb --images $(IMAGES2) \
		$(TESTS)/part2-dragon-extended.qtest

# Built and started, which is the whole of what it takes to look at a change.
# The part is asked for when it is not given:  make run PART=2
#
# dist is run from inside the recipe and not as a prerequisite, so the question
# comes before the build rather than after it.
#
# The booting disk and not the published one, which is the whole reason dist
# writes both: a disk of files alone wants an MSX-DOS of the player's own in
# the drive first.
run:
	@part="$(PART)"; \
	while [ "$$part" != 1 ] && [ "$$part" != 2 ]; do \
		printf 'Part to play [1/2]: '; read part || exit 1; \
	done; \
	$(MAKE) --no-print-directory dist || exit 1; \
	exec $(OPENMSX) -machine $(MACHINE) -diska $(DIST)/AO$$part-boot.dsk

# Played here and not on the machine: qrun draws this tree's adventure on the
# terminal — its windows where the adventure put them, its drawings where the
# drawings were — and takes what you type. No emulator and no machine, so what
# it will not show you is the character set and the colours of this one.
#
# An adventure file of its own, which is the second step below and the only
# thing qrun reads. One .qdb: a header saying what the adventure is, and behind
# it the database in our own container, the texts kept outside it, the cover
# and a PNG a drawing, converted from whatever this tree happens to carry. That
# is how a PICTURE draws rather than being announced, and it is still what
# fails a missing one exactly as a machine does.
#
# Compiled for this tree's own machine and not for the PC, which it used to be
# when qrun played a bare database. The header says which machine, and that is
# how the console knows how wide the screen it is drawing was: an adventure
# writes past the edge on purpose and relies on the interpreter clipping it, so
# a window given more columns than the machine had leaves text where nothing
# ever clears it.
#
# The part is asked for when it is not given:  make qrun PART=2
qrun:
	@part="$(PART)"; \
	while [ "$$part" != 1 ] && [ "$$part" != 2 ]; do \
		printf 'Part to play [1/2]: '; read part || exit 1; \
	done; \
	mkdir -p tmp; \
	$(QDAAD) compile -i part$$part/game.sce -o tmp/qrun-part$$part \
		-f build -m msx2 -s $(SUBTARGET) -v 3 --part $$part || exit 1; \
	$(QPACK) -f qrun -o tmp/qrun-play$$part --name AO$$part tmp/qrun-part$$part || exit 1; \
	exec $(QRUN) -i tmp/qrun-play$$part.qdb

clean:
	@rm -rf tmp dist
