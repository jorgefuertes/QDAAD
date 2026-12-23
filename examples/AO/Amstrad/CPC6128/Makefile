# La Aventura Original for an Amstrad 6128, with the Amstrad's own pictures.
#
# The 6128 and no other machine: both releases here want the four spare banks
# for the drawings. A 464 loads ../CPC464, which is this tree with the drawings
# cut to what 64K holds.
#
# Run from this directory. The tools are run out of the repository rather than
# taken from the PATH, so a fresh checkout needs nothing installed:
#
#   make dist    the disks and the tapes, in dist/
#   make dsk     the disks only, every picture in the spare banks
#   make cdt128  the tapes only, every picture in the banks
#   make test    both walkthroughs played, built in tmp/
#   make run     one disk built and started in caprice32
#   make qrun    one part drawn and played here, no emulator
#   make clean   neither directory left behind
#
# QDAAD, QPACK, QRUN and QTEST are overridable, so an installed build is one
# assignment away:  make dist QDAAD=qdaad QPACK=qpack

.PHONY: dist build dsk cdt128 test run qrun clean

ROOT  := ../../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack
QRUN  ?= go run $(ROOT)/cmd/qrun
QTEST ?= go run $(ROOT)/cmd/qtest

# caprice32 is the one built in the repository, and it is launched from its own
# directory because -c cap32.cfg is not optional — without it the emulator
# takes another configuration — and that path is relative to it.
CAP32 ?= $(abspath $(ROOT))/work/tools/caprice32
DIST  := $(abspath dist)

# The tests are shared with the other trees and are not copies: these are the
# -extended ones, which are the same walkthroughs quoting the long texts.
TESTS := ../../test

# Nothing is packaged for a machine until the adventure has been played
# through here first. A release is slow to check by hand and a database is
# not: qrun plays the same source this is about to build, so a tree that
# cannot be played is a tree that does not get written.
dist: test dsk cdt128

# The disk is a 6128 disk and no other. Every picture goes into the four spare
# banks, compressed, so the drive is not touched again once the adventure is
# running and nothing waits for it.
#
# There used to be a 64K one beside it, which carried the pictures as files and
# fitted nine of the twenty-eight. It is gone: the nineteen that did not fit
# took the text of their locations with them, which is not a release. A machine
# without the memory loads from tape.
dsk: build
	@for part in 1 2; do \
		$(QPACK) -f dsk --ram 128 \
			--loading part$$part/gfx/loading.scr \
			-o dist/AO$$part --name AO$$part tmp/build-part$$part || exit 1; \
	done

build:
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i part$$part/game.sce -o tmp/build-part$$part \
			-f build -m cpc -v 3 --part $$part || exit 1; \
	done

# The tape, for a 6128 with a cassette on the port or a 464 with a memory
# expansion. The pictures go in the four spare banks, as they do on the disk —
# a tape is read forwards and a PICTURE asks for whatever number the player
# walked into, so they cannot travel on the tape itself.
#
# Every picture travels, and that is a thing to keep true rather than to assume:
# the banks hold the second part's drawings with nothing to spare, and 106 and
# 107 — the grate open and the grate shut — were the two that came off when
# there were two more. See README.md.
cdt128: build
	@for part in 1 2; do \
		$(QPACK) -f cdt --ram 128 \
			--loading part$$part/gfx/loading.scr \
			-o dist/AO$$part-128 --name AO$$part tmp/build-part$$part || exit 1; \
	done

# --images is what makes a missing drawing fail a walkthrough instead of
# showing up a machine later. PICTURE is a condition in version 3: one naming a
# drawing the release has not got abandons the rest of its entry, and those
# entries go on to print the location's text and to put the text window back.
# Told where the drawings are, qrun fails it exactly as the interpreter does.
# See ../README.md, defect 9.
IMAGES ?= part$$part/gfx/scr

IMAGES2 ?= part2/gfx/scr
IMAGES1 ?= part1/gfx/scr

# Built for the PC rather than the Amstrad because qrun plays a database and
# not a disk: the adventure is the same one either way, and this is the target
# with no packaging in front of it.
test:
	@mkdir -p tmp
	@for part in 1 2; do \
		$(QDAAD) compile -i part$$part/game.sce -o tmp/qtest-part$$part \
			-f ddb -m pc -s vga -v 3 --part $$part || exit 1; \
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
# The disk and not the tape, which is the same release read in seconds instead
# of minutes. --autocmd types for the player: one CAP32_DELAY while the
# firmware comes up, because a key pressed before that is lost, and then the
# RUN" the label asks for.
#
# The _ and the ${keys%_} are not decoration: a command substitution eats the
# trailing newline, and that newline is the RETURN after RUN".
run:
	@part="$(PART)"; \
	while [ "$$part" != 1 ] && [ "$$part" != 2 ]; do \
		printf 'Part to play [1/2]: '; read part || exit 1; \
	done; \
	$(MAKE) --no-print-directory dist || exit 1; \
	keys="$$(printf 'CAP32_DELAY\nRUN"AO%s\n_' $$part)"; \
	cd $(CAP32) && exec ./cap32 -c cap32.cfg -O system.model=2 \
		-O sound.enabled=0 --autocmd="$${keys%_}" $(DIST)/AO$$part.dsk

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
		-f build -m cpc -v 3 --part $$part || exit 1; \
	$(QPACK) -f qrun -o tmp/qrun-play$$part --name AO$$part tmp/qrun-part$$part || exit 1; \
	exec $(QRUN) -i tmp/qrun-play$$part.qdb

clean:
	@rm -rf tmp dist
