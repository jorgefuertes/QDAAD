# La Aventura Original for a PC, which is the one release that is a directory.
#
# Run from this directory. The tools are run out of the repository rather than
# taken from the PATH, so a fresh checkout needs nothing installed:
#
#   make dist    one directory per part, in dist/
#   make test    both walkthroughs played, built in tmp/
#   make run     one of them built and started in DOSBox-X
#   make qrun    one of them compiled and played here, no emulator
#   make clean   neither directory left behind
#
# QDAAD, QPACK and QRUN are overridable, so an installed build is one
# assignment away:  make dist QDAAD=qdaad QPACK=qpack

.PHONY: dist build test run qrun clean

ROOT  := ../../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack
QRUN  ?= go run $(ROOT)/cmd/qrun

# The DOS of today, which is not in the release and not ours: see below.
DOSBOX ?= dosbox-x
DIST   := $(abspath dist)

# This tree is its own, taken from the +3 tree and measured for the machine: a
# PC in VGA256 is 53 columns by 25 rows where the Spectrum is 42 by 24, because
# the PC's font is the only proportional one DAAD has and 320 pixels hold 53 of
# its six-pixel columns. Every window number was moved for that; nothing else
# differs.
SOURCES := .

TESTS := ../../test

# A directory per part and no container around it. A PC has a filesystem, so
# DAAD's release for it is the files with the names the interpreter opens —
# PCDAAD.EXE, DAAD.DDB, DAAD.FNT, the .MSD drawings — and the player mounts the
# directory in whatever DOS they have and types the name.
#
# DOSBox is not in here. DAAD READY's PC release carries dosbox.exe and two SDL
# DLLs, which is a Windows program for running a DOS program.
# Nothing is packaged for a machine until the adventure has been played
# through here first. A release is slow to check by hand and a database is
# not: qrun plays the same source this is about to build, so a tree that
# cannot be played is a tree that does not get written.
dist: test build
	@mkdir -p dist
	@for part in 1 2; do \
		$(QPACK) -f dir -o dist/AO$$part --name AO$$part \
			tmp/build-part$$part || exit 1; \
	done

build:
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i $(SOURCES)/part$$part/game.sce -o tmp/build-part$$part \
			-f build -m pc -s vga256 -v 3 --part $$part || exit 1; \
	done

# The walkthroughs, which check the adventure and not the packaging: qrun plays
# a database, and the database is the same one the release carries.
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
#
# The release is a directory, so there is nothing to mount but the directory
# itself: DOSBox-X takes it as C: and types the name the player would type.
# When the adventure ends it drops to the C:\> prompt rather than closing.
run:
	@part="$(PART)"; \
	while [ "$$part" != 1 ] && [ "$$part" != 2 ]; do \
		printf 'Part to play [1/2]: '; read part || exit 1; \
	done; \
	$(MAKE) --no-print-directory dist || exit 1; \
	exec $(DOSBOX) -fastlaunch \
		-c "MOUNT C $(DIST)/AO$$part" -c "C:" -c "AO$$part"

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
	$(QDAAD) compile -i $(SOURCES)/part$$part/game.sce -o tmp/qrun-part$$part \
		-f ddb -m pc -s vga256 -v 3 --part $$part || exit 1; \
	exec $(QRUN) -i tmp/qrun-part$$part.ddb --images $(IMAGES)

clean:
	@rm -rf tmp dist
