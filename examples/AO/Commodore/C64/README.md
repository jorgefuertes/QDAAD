# La Aventura Original — Commodore 64

The Amstrad tree with the Amstrad's drawings converted: the same text, the same
forty columns, the same font, and the Commodore's two inks to a cell.

```sh
make dist    # both disks, in dist/
make d64     # the same, without playing the walkthroughs first
make test    # both walkthroughs played
make run     # one disk built and started in VICE
make qrun    # one part compiled and played in qrun, no emulator
```

or, without make:

```sh
qdaad compile -i part1/game.sce -o tmp/build-part1 -f build -m c64 -v 3 --part 1
qpack -f d64 -o dist/AO1 --name AO1 tmp/build-part1
```

The release is a 170K `.d64`, and the player types

```text
LOAD"DAAD",8,1
SYS 384
```

`DAAD` is 214 bytes of loader that sits at $0180 — the tape buffer, which is
why it loads with `,1` and is started with a `SYS` rather than a `RUN`. It
pulls in `APART1`, which is the character set and the code that puts it where
the VIC can see it, and then `EDI` or `SDI`, which is the interpreter; the
interpreter opens `BPART1`, which is the adventure.

## The disk is not written from nothing

It is DAAD READY's own `C64_<LANG>.D64` with the release written into it, which
is what the kit does — `C64.BAT:49` copies the template and `:113` onwards
writes into it with VICE's `c1541`. The template already carries that loader,
and it is not a blank disk: tracks 1-7 and 28-35 hold another disk's leftovers
in blocks the map says are free. `qpack` keeps them, because a release that
cleaned them up could not be held against a real one byte for byte. See
`docs/plan/plan-c64.md`.

## The drawings

They are the Amstrad edition's, converted by `script/c64pic`, and the reason is
not that they are the prettiest — the 68000 editions have sixteen colours where
these have four. **A tree's drawings and its sources are a pair.** These sources
are the Amstrad's, and they ask for drawing 26 and drawing 44, which no
sixteen-bit set has. A `PICTURE` is a condition in version 3: one that finds
nothing fails and abandons the rest of its entry. Taking the prettier set would
mean the padlock at the cave door buried under the generic, and the title screen
printing none of its ten credits.

Both machines draw 320 by 200, so nothing is scaled and no pixel moves. What
changes is the colour: a mode 1 screen is four inks anywhere on it, and this
machine's high resolution screen is two to a cell of eight by eight. Over the
twenty-eight drawings of part one, 8755 cells have any detail in them at all
and 1392 of those — 16% — hold more than two inks and lose their third.

**Every drawing is the Amstrad's**, including the death screen: that edition
numbers it 029 in part one and 092 in part two, after the locations they belong
to, and the loop puts them up by the location's own number without being asked.
The 16-bit editions keep their skull under 200 instead; importing it here only
covered the Amstrad's own.

The one picture that is not where its own edition had it is the title frame of
part one. The Amstrad's drawing 044 is a plain double rule and its part-two
frame, 001, is an ornate one; this tree uses the ornate one for both, which is
a deliberate departure and not a correction.

## What is different from the Amstrad tree

Four things, all of them one of the defects `../../README.md` lists under "What
to look at on a new machine":

- **The window of the opening text** goes back to the corner before it is
  resized. Without the `WINAT`, `WINSIZE 25 40` makes it forty columns wide
  starting at the column the credits left it in, and the screen clamps that
  back to thirty-six.
- **The text is re-measured for forty columns.** The Amstrad's hand-centred
  lines are centred for 35 to 37.
- **The text window starts at row 15**, one lower than every other tree here.
  This machine's interpreter clears one row past a picture, and with drawings
  fourteen rows tall that stray row was the first row of text — which showed at
  the cave door, where the padlock is repainted after the description is
  already on screen.
- **The generic is guarded at the gate.** Location 3 of part two paints 106 or
  107 depending on the gate, and there is no drawing 003, so flag 40 stayed
  clear and the generic cave landed on top. `NOTAT 3` beside the `NOTAT 91`
  that was already there.

## The cover, and the loader that puts it up

DAAD READY has neither. Its C64 target writes the kit's own 214-byte loader,
the player types `LOAD"DAAD",8,1` and `SYS 384`, and the screen is black for
the eighty seconds the three files take off a 1541 — there is nowhere in that
loader to put a picture.

So this release starts with a BASIC program of its own, named after it:

```text
LOAD"AO1",8
RUN
```

It programs the chip, loads the cover, and then chains to the kit's loader.
What makes it possible is one fact about the memory map: the bitmap the
interpreter uses lives at `$E000`, under the KERNAL, and **nothing the
adventure loads goes near it** — the interpreter sits at `$0801`, the database
at `$3880` and `apart1` at `$C3CE`. So a picture put there before the loading
starts is still there when the loading ends, and what takes it away is the
interpreter drawing its own first screen.

`--loading` is what asks for one, and without it the same program is two lines
doing what the player would have typed.

The cover is the **Amstrad edition's own presentation screen**, J.A.DARDER's,
and it is the one picture here in **multicolour**: 160 by 200 with three inks
to a cell over one shared background. The drawings cannot follow it there —
they are painted by the interpreter's own routine, which reads high resolution
only — but the cover is put up by a loader of ours, so the mode is ours to
choose. It matters: the source is a painted mode 0 with all sixteen inks at
once, and held to two inks a cell it loses colour in 71% of the cells with any
detail against 33% here.

```sh
go run ../../../script/c64pic -cover \
  ../../Amstrad/CPC6128/part1/gfx/loading.scr part1/gfx/loading.scr
```

Two details worth knowing. `apart1` ends at `$CC01` and the text screen starts
at `$CC00`, so it writes over the inks of the first two cells; the converter
leaves those two cells as background, where a cell takes its colour from the
background register instead and nothing can show. And the three parts go on the
disk as three program files — `PICBITMAP`, `PICTEXT` and `PICCOLOUR` — each
with its own load address, so the drive puts every one where the chip is
already looking and the loader copies nothing.

## Playing it

VICE, which is `brew install vice`:

```fish
x64sc -autostart dist/AO1.d64:ao1
```

It takes about **eighty seconds** to the first prompt, with the cover up the
whole time: 103 blocks of interpreter, font and database read with the KERNAL's
own routine, which has no turbo in it. `-warp` while it loads, and the `warp:`
box in the status bar turns it off.

That line is what `make run` does, asking which part to play or taking it:
`make run PART=2`, with the `GSETTINGS_SCHEMA_DIR` below in front of it. What
`-autostart` runs is the release's own BASIC loader, named after the release
and not `DAAD`: that one is the kit's, already on the template, and a 1541
directory finds the first of two files sharing a name.

Without a screen, driven from the keyboard buffer. The `LOAD` and the `SYS` go
in as a BASIC program rather than as two direct commands, which is what keeps
the rest of the buffer out of BASIC's hands and lets it reach the adventure:

```fish
env GSETTINGS_SCHEMA_DIR=/opt/homebrew/share/glib-2.0/schemas \
  x64sc -default -warp -limitcycles 700000000 -8 dist/AO1.d64 \
    -keybuf (printf '10 load"daad",8,1\n20 sys384\nrun\n\n\n\n\ns\ns\ns\ns\n\ncoger botella\n\ni\n ') \
    -exitscreenshot /tmp/shot.png
```

The trailing space is not decoration: a command substitution eats trailing
newlines, and without it the last RETURN never arrives. Each key past the boot
is one keypress to the adventure — two of them go on the `ANYKEY` of the
opening and the `ANYKEY` of the credits — so a sequence is counted rather than
timed.
