# La Aventura Original for a Commodore Plus/4

Two 1541 disks, one per part, with the Amstrad edition's pictures. The player
types `LOAD"DAAD",8` and then `RUN`.

This machine is the Commodore 64's twin, and not by analogy: the interpreter it
runs is `dc64isf3.prg` assembled at another address. The routine that builds a
picture's filename is the same instructions in the same order on both, and what
differs is one operand — five characters of name there and four here. So the
shape of a release follows, and this tree is the `C64` one next door with the
colour said another way.

What follows assumes `qdaad` and `qpack` are on the PATH. For where the sources
come from and what they carry corrected by hand, see
[the README above](../../README.md).

## The sources and the art

Forty columns by twenty-five, which is the Commodore's own screen, so the
layout is that tree's and nothing had to be measured again. The text is the
Spectrum's with `location-text` and `messages` from the 16-bit editions.

**The drawings are the Commodore's own files**, not a second conversion. A
Plus/4 bitmap is the same 320 by 200 with the same two inks to a cell, so
`script/c64pic` — which turned the Amstrad's drawings into that — serves both
machines, and what `qpack` does here is say the colour differently.

## Building

```sh
# Part 1
qdaad compile -i part1/game.sce -o build/cp4-part1 -f build -m cp4 -v 3 --part 1
qpack -f d64 -o AO1 --name AO1 build/cp4-part1     # AO1.d64
```

Or the `Makefile` here, which does it from this directory and needs nothing
installed — it runs the tools out of the repository:

```sh
make dist     # both disks, in dist/
make d64      # the same, without playing the walkthroughs first
make test     # both walkthroughs played, built in tmp/
make run      # one disk built and started in VICE
make qrun     # one part compiled and played in qrun, no emulator
make clean    # neither directory left behind
```

The release is not written from nothing. `qpack` starts from the
`CP4_<LANG>.D64` the kit ships, which carries the boot loader and nothing else,
and writes the adventure into its free blocks.

```text
AO1.d64
  DAAD       the boot loader, which came with the template
  APART1     the character set and the code that puts it where the TED sees it
  BPART1     the adventure, behind its load address
  SDIPLUS4   the interpreter — EDIPLUS4 in English
  0024 …     the drawings, three digits and a four
```

The names are the loader's own: `APART1` and `BPART1` are literals inside the
`DAAD` program on the template, and `EDIPLUS4`/`SDIPLUS4` is what `CP4.BAT`
calls the interpreter once it is on the disk.

`BPART1` carries two bytes in front of it saying where it loads — DRB's `-ch`,
which DAAD READY passes for this machine and the Commodore and for nothing
else. Here that address is `0x7080` and not the Commodore's `0x3880`.

## The pictures, and the three things the machine had to be asked

A `.MS2`-sized file it is not: two bytes of magic, one of height in character
rows, and then three run-coded blocks and a background byte. The Commodore has
two blocks; this has three, because a TED keeps the **hue** of a cell in one
thousand bytes and its **luminance** in another.

Three things about those two blocks are not deducible and were settled by
building a disk and looking at it in `xplus4`:

1. **The magic is `04`**, where the Commodore's is `64`. A picture marked the
   other way is refused without a word: the interpreter closes the file and
   carries on, so the player gets a location with no drawing and no error.
2. **The hues travel first**, to `0x0C00`, and the luminances second, to
   `0x0800`. The other way round draws the picture whole and purple, every cell
   handed a luminance for a hue.
3. **The two blocks pack their nibbles differently.** In the colour block the
   ink is in the high nibble, as on the Commodore; in the luminance block it is
   in the **low** one. Packed the same way, the hues come out right and every
   foreground sits at luminance zero — which, over art whose paper is black, is
   the picture drawn correctly in the dark. Filling the luminance block with
   `0x77` and watching the screen brighten is what said the block arrives and
   is read; swapping the halves is what fixed it.

The table that turns a Commodore colour into a TED hue and luminance is
arithmetic rather than taste: every C64 colour matched to the nearest of the
TED's 128 by distance in RGB, over VICE's own Colodore palettes for both
machines. Rendering the same drawing under each comes out indistinguishable.

## There is no cover

The Commodore release opens with one and this does not, and the reason is the
chip. On a C64 the bitmap lives at `0xE000` and nothing the adventure loads
reaches there, so a picture put up before the loading survives it. A TED keeps
its bitmap at `0x2000`, which is the first thing a drawing writes over.

## Running it

`make run` asks which part to play, or takes it: `make run PART=2`. By hand it
is

```sh
GSETTINGS_SCHEMA_DIR=/opt/homebrew/share/glib-2.0/schemas \
    xplus4 -autostart /absolute/path/to/dist/AO1.d64:daad
```

Driving it without a screen, VICE will run a fixed number of cycles and save a
picture on the way out, which is what the checks above were done with:

```sh
xplus4 -warp -limitcycles 170000000 -exitscreenshot shot.png \
    -keybuf $'\n\n\n\n' -keybuf-delay 400 -autostart dist/AO1.d64:daad
```

`-keybuf` reaches this adventure where it does not reach the Spectrum's,
because the interpreter takes its input through the KERNAL rather than reading
the matrix itself.

## What is checked

`make test` plays both walkthroughs before anything is packaged — the
`-extended` ones, which quote the long texts. The suite adds the passes every
tree here gets: that every literal `PICTURE` has a drawing, that the death
screen is a drawing and not the generic AD logo, that no window asks for more
columns than the machine has, and that this tree is in every list that is
supposed to hold it.

`make compare-drb` holds the database against DAAD READY's own linker over
every source it will link — the Plus/4 is one of its six targets, and it is
there for the two numbers no other machine exercises: a base address above a
Spectrum's and a whole-note of 80 milliseconds.

The pictures have no such harness, and that is this machine's position rather
than an omission. `sc2daad.exe` is a PE32 binary with no source and `SCRMAKER`
has no CP4 target, so there is nothing to diff against: the test decodes what
`qpack` writes with the interpreter's own arithmetic, and the rest was looked
at on the machine.
