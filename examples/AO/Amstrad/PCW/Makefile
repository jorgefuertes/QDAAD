# La Aventura Original for an Amstrad PCW, which is the text and no pictures.
#
# Run from this directory. The tools are run out of the repository rather than
# taken from the PATH, so a fresh checkout needs nothing installed:
#
#   make dist    one disk per part, in dist/
#   make boot    the same two with CP/M on them, starting by themselves
#   make test    both walkthroughs played, built in tmp/
#   make run     one disk built and started in ZEsarUX
#   make qrun    one part drawn and played here, no emulator
#   make clean   neither directory left behind
#
# QDAAD, QPACK, QRUN and QTEST are overridable, so an installed build is one
# assignment away:  make dist QDAAD=qdaad QPACK=qpack

.PHONY: dist build boot test run qrun clean

ROOT  := ../../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack
QRUN  ?= go run $(ROOT)/cmd/qrun
QTEST ?= go run $(ROOT)/cmd/qtest

# ZEsarUX is the one built in the repository and not whatever is on the PATH.
# Both paths are absolute because the emulator is launched from inside its .app
# bundle and does not inherit the working directory.
ZESARUX ?= $(abspath $(ROOT))/work/tools/zesarux.app/Contents/MacOS/zesarux
DIST    := $(abspath dist)

# This tree is its own, taken from the +3 tree and measured for the machine: a
# PCW is 90 columns by 32 rows where the Spectrum is 42 by 24, so every window
# number had to be moved, the way the CPC's were for its 40.
SOURCES := .

TESTS := ../../test

# One disk per part, and neither of them boots: the player starts CP/M from
# their own system disk, puts one of these in and types DAAD. It is what the
# PCW editions of 1989 asked for and what DAAD READY's PCW.BAT still does.
#
# qpack will put CP/M on a disk and start the adventure by itself — see --boot —
# and it fits on both parts, which is measured and not assumed: this tree's
# illustrations travel inside PARTE001.DAT rather than as files of their own, so
# a release is four names and CP/M's forty kilobytes go beside them with room to
# spare. (The comment here used to say the second part had no room. It has.)
#
# dist still writes the plain pair, and that is the published release: a disk
# that boots hands out Amstrad's CP/M with the adventure, which is not ours to
# give away. The booting pair is make boot, for testing — it is what saves
# finding a system disk before you can look at anything.
# Nothing is packaged for a machine until the adventure has been played
# through here first. A release is slow to check by hand and a database is
# not: qrun plays the same source this is about to build, so a tree that
# cannot be played is a tree that does not get written.
dist: test build
	@mkdir -p dist
	@for part in 1 2; do \
		$(QPACK) -f dsk -o dist/AO$$part --name AO$$part \
			tmp/build-part$$part || exit 1; \
	done

# The same two disks with CP/M and a PROFILE.SUB that runs DAAD, which start
# without a system disk in front of them. Not part of dist, and not published:
# see above.
boot: build
	@mkdir -p dist
	@for part in 1 2; do \
		$(QPACK) -f dsk --boot -o dist/AO$$part-boot --name AO$$part \
			tmp/build-part$$part || exit 1; \
	done

build:
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i $(SOURCES)/part$$part/game.sce -o tmp/build-part$$part \
			-f build -m pcw -v 3 --part $$part || exit 1; \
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

# Built for the PC rather than the PCW because qrun plays a database and not a
# disk: the adventure is the same one either way, and this is the target with no
# packaging in front of it.
test:
	@mkdir -p tmp
	@for part in 1 2; do \
		$(QDAAD) compile -i $(SOURCES)/part$$part/game.sce -o tmp/qtest-part$$part \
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
# The published disk and not the one make boot writes, because ZEsarUX does
# PCW.BAT's double -A by itself: a disk that does not boot gets its own CP/M
# put in, booted, and ours back in A: — and ours is the Spanish 1.4, which
# stops at its banner under this emulator. So the last step is the player's,
# and it is the one the release asks for anyway: type DAAD at the A> prompt.
run:
	@part="$(PART)"; \
	while [ "$$part" != 1 ] && [ "$$part" != 2 ]; do \
		printf 'Part to play [1/2]: '; read part || exit 1; \
	done; \
	$(MAKE) --no-print-directory dist || exit 1; \
	exec $(ZESARUX) --noconfigfile --machine PCW8256 \
		--nosplash --quickexit --zoom 1 \
		--enable-dsk --dsk-write-protection --dsk-file $(DIST)/AO$$part.dsk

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
	$(QDAAD) compile -i $(SOURCES)/part$$part/game.sce -o tmp/qrun-part$$part \
		-f build -m pcw -v 3 --part $$part || exit 1; \
	$(QPACK) -f qrun -o tmp/qrun-play$$part --name AO$$part tmp/qrun-part$$part || exit 1; \
	exec $(QRUN) -i tmp/qrun-play$$part.qdb

clean:
	@rm -rf tmp dist
