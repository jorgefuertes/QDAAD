# La Aventura Original for a Spectrum +3.
#
# Run from this directory. The tools are run out of the repository rather than
# taken from the PATH, so a fresh checkout needs nothing installed:
#
#   make dist    both disks, both 128K tapes and both esxDOS cards, in dist/
#   make test    both walkthroughs played, built in tmp/
#   make run     one disk built and started in ZEsarUX
#   make qrun    one part compiled and played here, no emulator
#   make clean   neither directory left behind
#
# QDAAD, QPACK and QRUN are overridable, so an installed build is one
# assignment away:  make dist QDAAD=qdaad QPACK=qpack

.PHONY: dist tape128 esxdos test run qrun clean

ROOT  := ../../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack
QRUN  ?= go run $(ROOT)/cmd/qrun

# ZEsarUX is the one built in the repository and not whatever is on the PATH.
# Both paths are absolute because the emulator is launched from inside its .app
# bundle and does not inherit the working directory.
ZESARUX ?= $(abspath $(ROOT))/work/tools/zesarux.app/Contents/MacOS/zesarux
DIST    := $(abspath dist)

# Shared with the 48K tree, which carries the same sources.
TESTS := ../../test

# Nothing is packaged for a machine until the adventure has been played
# through here first. A release is slow to check by hand and a database is
# not: qrun plays the same source this is about to build, so a tree that
# cannot be played is a tree that does not get written.
dist: test tape128 esxdos
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i part$$part/game.sce -o tmp/build-part$$part \
			-f build -m zx -s plus3 -v 3 --part $$part || exit 1; \
		$(QPACK) -f dsk -o dist/AO$$part --name AO$$part tmp/build-part$$part || exit 1; \
	done

# The 128K tape, which is this disk's content without the disk, and which has
# no tree of its own on purpose: the .sce of 48/ and +3/ are byte for byte the
# same and what differs is gfx/scr, four drawings against twenty-eight. So this
# tree is already "every drawing of the Spectrum edition", and pointing a tape
# build at it is the whole demonstration — the same twenty-eight on a tape, in
# the banks above 0xC000, where the 48K tape fits four.
tape128:
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i part$$part/game.sce -o tmp/build-128-part$$part \
			-f build -m zx -s 128k -v 3 --part $$part || exit 1; \
		$(QPACK) -f tap -o dist/AO128-$$part --name AO$$part \
			tmp/build-128-part$$part || exit 1; \
	done

# The same drawings on a card, which is the third thing these sources are, and
# it has no tree of its own for the reason the 128K tape has none.
#
# esxDOS is not a Spectrum: it is the operating system a DivMMC carries, so this
# is a 48K with a card on the expansion port. The tape is the 48K's tape — the
# one that fits four drawings — and the twenty-eight go beside it as files,
# which is what a folder rather than a container is for here. Copy it to the
# root of the card.
esxdos:
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i part$$part/game.sce -o tmp/build-esxdos-part$$part \
			-f build -m zx -s esxdos -v 3 --part $$part || exit 1; \
		$(QPACK) -f dir -o dist/esxdos-AO$$part --name AO$$part \
			tmp/build-esxdos-part$$part || exit 1; \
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

# Built for the PC rather than the Spectrum because qrun plays a database and
# not a disk: the adventure is the same one either way, and this is the target
# with no packaging in front of it.
test:
	@mkdir -p tmp
	@for part in 1 2; do \
		$(QDAAD) compile -i part$$part/game.sce -o tmp/qtest-part$$part \
			-f ddb -m pc -s vga -v 3 --part $$part || exit 1; \
		$(QRUN) -i tmp/qtest-part$$part.ddb --images $(IMAGES) \
			-T $(TESTS)/part$$part.qtest \
			-T $(TESTS)/part$$part-death.qtest || exit 1; \
	done
	@$(QRUN) -i tmp/qtest-part1.ddb --images $(IMAGES1) \
		-T $(TESTS)/inventory.qtest
	@$(QRUN) -i tmp/qtest-part2.ddb --images $(IMAGES2) \
		-T $(TESTS)/part2-dragon.qtest

# Built and started, which is the whole of what it takes to look at a change.
# The part is asked for when it is not given:  make run PART=2
#
# dist is run from inside the recipe and not as a prerequisite, so the question
# comes before the build rather than after it.
#
# A +3 does not boot a disk on its own: it comes up on its menu with Loader
# already selected and waits for the key that chooses it. That key is the spool
# file, which --sendtextkeystrokes-play types into the machine as it starts.
run:
	@part="$(PART)"; \
	while [ "$$part" != 1 ] && [ "$$part" != 2 ]; do \
		printf 'Part to play [1/2]: '; read part || exit 1; \
	done; \
	$(MAKE) --no-print-directory dist || exit 1; \
	printf '\n' > tmp/loader.keys; \
	exec $(ZESARUX) --noconfigfile --machine P3S --realvideo \
		--nosplash --quickexit --zoom 2 \
		--enable-dsk --dsk-write-protection --dsk-file $(DIST)/AO$$part.dsk \
		--sendtextkeystrokes-file $(abspath tmp)/loader.keys \
		--sendtextkeystrokes-play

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
