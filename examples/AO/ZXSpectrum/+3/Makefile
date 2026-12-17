# La Aventura Original for a Spectrum +3.
#
# Run from this directory. The tools are run out of the repository rather than
# taken from the PATH, so a fresh checkout needs nothing installed:
#
#   make dist    both disks, both 128K tapes and both esxDOS cards, in dist/
#   make test    both walkthroughs played, built in tmp/
#   make clean   neither directory left behind
#
# QDAAD, QPACK and QRUN are overridable, so an installed build is one
# assignment away:  make dist QDAAD=qdaad QPACK=qpack

.PHONY: dist tape128 esxdos test clean

ROOT  := ../../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack
QRUN  ?= go run $(ROOT)/cmd/qrun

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
# And the first part on its own, for the call outside the loop: $$part
# is the shell loop variable and there is no loop there.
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

clean:
	@rm -rf tmp dist
