# La Aventura Original for an Atari ST, which is a directory and not a disk:
# only the reader for a .ST is written here.
#
# Run from this directory. The tools are run out of the repository rather than
# taken from the PATH, so a fresh checkout needs nothing installed:
#
#   make dist    one directory per part, in dist/
#   make clean   neither directory left behind
#
# QDAAD and QPACK are overridable, so an installed build is one assignment
# away:  make dist QDAAD=qdaad QPACK=qpack

.PHONY: dist build clean

ROOT  := ../../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack

# This tree holds the drawings and nothing else: the .sce are included from the
# PC's, because an ST declares 53 columns by 25 rows and that is the PC's own
# screen. See README.md.
SOURCES := .

# IMGLINES, the height DAAD READY crops every drawing to and what the archive
# writer takes without it. Said here because it is what the drawings in gfx/scr
# were placed for.
LINES := 96

# A directory and a floppy: the directory is what Hatari runs with --harddrive
# and the .ST is a 720K FAT12 image, which is what an Atari read — the machine
# took MS-DOS disks whole.
dist: build
	@mkdir -p dist
	@for part in 1 2; do \
		$(QPACK) -f dir -o dist/AO$$part --name AO$$part --lines $(LINES) \
			tmp/build-part$$part || exit 1; \
		$(QPACK) -f st -o dist/AO$$part --name AO$$part --lines $(LINES) \
			tmp/build-part$$part || exit 1; \
	done

build:
	@mkdir -p tmp dist
	@for part in 1 2; do \
		$(QDAAD) compile -i $(SOURCES)/part$$part/game.sce -o tmp/build-part$$part \
			-f build -m st -v 3 --part $$part || exit 1; \
	done

clean:
	@rm -rf tmp dist
