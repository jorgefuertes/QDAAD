# La Aventura Original for an Amiga, as a directory and as a floppy.
#
# Run from this directory. The tools are run out of the repository rather than
# taken from the PATH, so a fresh checkout needs nothing installed:
#
#   make dist    one directory and one .adf per part, in dist/
#   make clean   neither left behind
#
# QDAAD and QPACK are overridable, so an installed build is one assignment
# away:  make dist QDAAD=qdaad QPACK=qpack

.PHONY: dist build clean

ROOT  := ../../..
QDAAD ?= go run $(ROOT)/cmd/qdaad
QPACK ?= go run $(ROOT)/cmd/qpack

# This tree holds the cover and nothing else: the .sce are included from the
# PC's and the drawings are the Atari ST tree's. See README.md.
SOURCES := .

# IMGLINES, the height DAAD READY crops every drawing to and what the archive
# writer takes without it. Said here because it is what the drawings were
# placed for.
LINES := 96

# A directory and a floppy. The directory is what an emulator mounts as a hard
# disk; the .adf is 880K of AmigaDOS OFS, which is what a 1989 Amiga read, and
# it boots by itself — the release carries the s/startup-sequence that says
# what to run.
dist: build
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

clean:
	@rm -rf tmp dist
