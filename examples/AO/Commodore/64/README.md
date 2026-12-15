# La Aventura Original — Commodore 64

The Amstrad tree with the Amstrad's drawings converted: the same text, the same
forty columns, the same font, and the Commodore's two inks to a cell.

```sh
make dist    # both disks, in dist/
make d64     # the same, without playing the walkthroughs first
make test    # both walkthroughs played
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

**Drawing 200 is the exception** and the one thing here that does not come from
the Amstrad: the skull of the death screen. No eight-bit edition has it. It is
the Atari's, through the same converter's `.pcx` path.

## What is different from the Amstrad tree

Two things, both in `processes.sce`, and both of them one of the defects
`../../README.md` lists under "What to look at on a new machine":

- **The death screen.** The Amstrad's entry is `AT 29 / CLS / PROCESS 21 / END`
  and that is all, so what comes up when the game is over is the AD logotype
  among the trees. Here the skull is drawn first, in an entry of its own so
  that a missing drawing would cost that entry and nothing else.
- **The generic is guarded.** The two entries that put drawing 27 up wherever a
  location has none now ask `NOTAT 29` first, because the death location has
  none either and would otherwise have the logotype land on top of the skull.

## There is no loading screen

This machine shows nothing before the adventure. The boot loader goes straight
from `LOAD` to `APART1`, and DAAD READY converts no cover for this target —
`C64.BAT` has no step for one, where `PC.BAT:127` converts its `DAAD.PCX`.
`qpack` says so rather than dropping one quietly if a build offers it.

## Playing it

VICE, which is `brew install vice`:

```fish
x64sc -autostart dist/AO1.d64:daad
```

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
