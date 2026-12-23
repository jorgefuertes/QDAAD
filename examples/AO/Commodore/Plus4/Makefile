# La Aventura Original for a Commodore Plus/4, with the Amstrad edition's pictures.
#
# Run from this directory. The tools are run out of the repository rather than
# taken from the PATH, so a fresh checkout needs nothing installed:
#
#   make dist    both disks, in dist/
#   make d64     the same, without playing the walkthroughs first
#   make test    both walkthroughs played, built in tmp/
#   make run     one disk built and started in VICE
#   make qrun    one part drawn and played here, no emulator
#   make clean   neither directory left behind
#
# QDAAD, QPACK, QRUN and QTEST are overridable, so an installed build is one
# assignment away:  make dist QDAAD=qdaad QPACK=qpack

.PHONY: dist build d64 test run qrun clean

ROOT  := ../../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack
QRUN  ?= go run $(ROOT)/cmd/qrun
QTEST ?= go run $(ROOT)/cmd/qtest

# VICE, which brew installs, and the schemas its GTK build needs from outside
# its own prefix.
XPLUS4   ?= xplus4
VICE_ENV ?= GSETTINGS_SCHEMA_DIR=/opt/homebrew/share/glib-2.0/schemas
DIST     := $(abspath dist)

# The tests are shared with the other trees and are not copies: these are the
# -extended ones, which are the same walkthroughs quoting the long texts.
TESTS := ../../test

# Nothing is packaged for a machine until the adventure has been played
# through here first. A release is slow to check by hand and a database is
# not: qrun plays the same source this is about to build, so a tree that
# cannot be played is a tree that does not get written.
dist: test d64

# A 1541 disk, and there is no second format: this machine's releases are
# disks. A tape exists on real hardware and DAAD READY does not build one.
#
# The release is not written from nothing. qpack starts from the CP4_<LANG>.D64
# the kit ships, which already carries the boot loader the player types
# LOAD"DAAD",8 for, and writes the adventure into it. See docs/plan/plan-cp4.md.
#
# No --loading here, and that is the machine. On a Commodore the bitmap lives
# at 0xE000 and nothing the adventure loads reaches it, so a cover put up first
# survives the loading; a TED keeps its bitmap at 0x2000, which is the first
# thing a picture writes over.
d64: build
	@for part in 1 2; do \
		$(QPACK) -f d64 \
			-o dist/AO$$part --name AO$$part tmp/build-part$$part || exit 1; \
	done

build:
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i part$$part/game.sce -o tmp/build-part$$part \
			-f build -m cp4 -v 3 --part $$part || exit 1; \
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

# Built for the PC rather than the Commodore because qrun plays a database and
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
# -autostart runs the release's own BASIC loader, which is named after the
# release and not DAAD: that one is the kit's, already on the template, and a
# 1541 directory finds the first of two files sharing a name.
#
# It takes about eighty seconds to the first prompt with the cover up, which is
# the KERNAL reading 103 blocks and has no turbo in it. The warp box in the
# status bar is the way past it.
run:
	@part="$(PART)"; \
	while [ "$$part" != 1 ] && [ "$$part" != 2 ]; do \
		printf 'Part to play [1/2]: '; read part || exit 1; \
	done; \
	$(MAKE) --no-print-directory dist || exit 1; \
	exec env $(VICE_ENV) $(XPLUS4) \
		-autostart $(DIST)/AO$$part.d64:ao$$part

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
		-f build -m cp4 -v 3 --part $$part || exit 1; \
	$(QPACK) -f qrun -o tmp/qrun-play$$part --name AO$$part tmp/qrun-part$$part || exit 1; \
	exec $(QRUN) -i tmp/qrun-play$$part.qdb

clean:
	@rm -rf tmp dist
