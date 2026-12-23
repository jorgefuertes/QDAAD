# La Aventura Original for an Amiga, as a directory and as a floppy.
#
# Run from this directory. The tools are run out of the repository rather than
# taken from the PATH, so a fresh checkout needs nothing installed:
#
#   make dist    one directory and one .adf per part, in dist/
#   make run     one .adf built and started in FS-UAE
#   make qrun    one part drawn and played here, no emulator
#   make clean   neither left behind
#
# QDAAD and QPACK are overridable, so an installed build is one assignment
# away:  make dist QDAAD=qdaad QPACK=qpack

.PHONY: dist build clean test run qrun

ROOT  := ../../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack
QRUN  ?= go run $(ROOT)/cmd/qrun
QTEST ?= go run $(ROOT)/cmd/qtest

# FS-UAE, which brew installs, and a Kickstart it does not: a 1.3 ROM is the
# one an .adf of OFS boots under, and it is the user's to supply. Everything
# from outside goes in work/, which is not in the repository.
FSUAE     ?= fs-uae
KICKSTART ?= $(abspath $(ROOT))/work/tools/amiga/kick13.rom
DIST      := $(abspath dist)

# This tree holds the cover and nothing else: the .sce are included from the
# PC's and the drawings are the Atari ST tree's. See README.md.
SOURCES := .

# The walkthroughs, shared with every other tree.
TESTS := ../../test

# IMGLINES, the height DAAD READY crops every drawing to and what the archive
# writer takes without it. Said here because it is what the drawings were
# placed for.
LINES := 96

# A directory and a floppy. The directory is what an emulator mounts as a hard
# disk; the .adf is 880K of AmigaDOS OFS, which is what a 1989 Amiga read, and
# it boots by itself — the release carries the s/startup-sequence that says
# what to run.
# Nothing is packaged for a machine until the adventure has been played
# through here first. A release is slow to check by hand and a database is
# not: qrun plays the same source this is about to build, so a tree that
# cannot be played is a tree that does not get written.
dist: test build
	@mkdir -p dist
	@for part in 1 2; do \
		$(QPACK) -f dir -o dist/AO$$part --name AO$$part --lines $(LINES) \
			tmp/build-part$$part || exit 1; \
		$(QPACK) -f adf -o dist/AO$$part --name AO$$part --lines $(LINES) \
			tmp/build-part$$part || exit 1; \
	done

build:
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i $(SOURCES)/part$$part/game.sce -o tmp/build-part$$part \
			-f build -m amiga -v 3 --part $$part || exit 1; \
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
# See ../../README.md, defect 9.
IMAGES ?= part$$part/gfx/scr

IMAGES2 ?= part2/gfx/scr
IMAGES1 ?= part1/gfx/scr

test:
	@mkdir -p tmp
	@for part in 1 2; do \
		$(QDAAD) compile -i $(SOURCES)/part$$part/game.sce -o tmp/qtest-part$$part \
			-f ddb -m pc -s vga256 -v 3 --part $$part || exit 1; \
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
# The floppy and not the directory, because the floppy is the one that starts
# by itself: it carries the s/startup-sequence that names the interpreter, and
# an Amiga runs it off the disk left in the drive.
run:
	@part="$(PART)"; \
	while [ "$$part" != 1 ] && [ "$$part" != 2 ]; do \
		printf 'Part to play [1/2]: '; read part || exit 1; \
	done; \
	$(MAKE) --no-print-directory dist || exit 1; \
	if [ ! -f "$(KICKSTART)" ]; then \
		echo "No Kickstart at $(KICKSTART)"; \
		echo "Put a 1.3 ROM there, or pass KICKSTART=/path/to/kick13.rom"; \
		exit 1; \
	fi; \
	exec $(FSUAE) --amiga_model=A500 --chip_memory=1024 \
		--kickstart_file=$(KICKSTART) \
		--floppy_drive_0=$(DIST)/AO$$part.adf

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
		-f build -m amiga -v 3 --part $$part || exit 1; \
	$(QPACK) -f qrun -o tmp/qrun-play$$part --name AO$$part tmp/qrun-part$$part || exit 1; \
	exec $(QRUN) -i tmp/qrun-play$$part.qdb

clean:
	@rm -rf tmp dist
