# La Aventura Original for a ZX Spectrum Next, running under NEXTDAAD.
#
# Run from this directory. The tools are run out of the repository rather than
# taken from the PATH, so a fresh checkout needs nothing installed:
#
#   make dist    one directory per part, in dist/
#   make test    both walkthroughs played, built in tmp/
#   make clean   neither directory left behind
#
# QDAAD, QPACK and QRUN are overridable, so an installed build is one
# assignment away:  make dist QDAAD=qdaad QPACK=qpack

.PHONY: dist build test clean

ROOT  := ../../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack
QRUN  ?= go run $(ROOT)/cmd/qrun

# This tree is its own, taken from +3_Extended and measured for the machine: a
# NEXTDAAD screen is 80 columns by 32 rows of hardware tilemap where the
# Spectrum is 42 by 24, and a 256-wide picture sits inset in rows 4 to 27 and
# columns 8 to 71. Every window number was moved for that; nothing else
# differs.
SOURCES := .

TESTS := ../../test

# A directory per part and no container around it, which is not a second-best
# here: the interpreter opens its database and every asset by relative name.
# Each one holds AOn.NEX and a DATA folder with the rest, so the contents of
# dist/ go to the root of a card and each part gets its own folder with one
# thing in it to launch.
# Nothing is packaged for a machine until the adventure has been played
# through here first. A release is slow to check by hand and a database is
# not: qrun plays the same source this is about to build, so a tree that
# cannot be played is a tree that does not get written.
dist: test build
	@mkdir -p dist
	@for part in 1 2; do \
		$(QPACK) -f dir --compress -o dist/AO$$part --name AO$$part \
			tmp/build-part$$part || exit 1; \
	done

build:
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i $(SOURCES)/part$$part/game.sce -o tmp/build-part$$part \
			-f build -m next -v 3 --part $$part || exit 1; \
	done

# The walkthroughs, which check the adventure and not the packaging: qrun plays
# a database, and the database is the same one the release carries.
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

test:
	@mkdir -p tmp
	@for part in 1 2; do \
		$(QDAAD) compile -i $(SOURCES)/part$$part/game.sce -o tmp/qtest-part$$part \
			-f ddb -m next -v 3 --part $$part || exit 1; \
		$(QRUN) -i tmp/qtest-part$$part.ddb --images $(IMAGES) \
			-T $(TESTS)/part$$part-extended.qtest \
			-T $(TESTS)/part$$part-death-extended.qtest || exit 1; \
	done
	@$(QRUN) -i tmp/qtest-part1.ddb --images $(IMAGES1) \
		-T $(TESTS)/inventory.qtest

clean:
	@rm -rf tmp dist
