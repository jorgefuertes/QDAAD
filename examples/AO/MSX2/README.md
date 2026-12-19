# La Aventura Original — MSX2

A copy of the extended sources — the long descriptions of the Amiga, PC and
Atari ST editions — worked over for a screen of forty-two columns, with those
editions' drawings converted to MSX screen 8.

```sh
make dist    # every disk: one per part, and the two that boot by themselves
make boot    # the self-booting two only
make test    # both walkthroughs played
make run     # one booting disk built and started in openMSX
make qrun    # one part compiled and played in qrun, no emulator
make clean
```

or, without make:

```sh
qdaad compile -i part1/game.sce -o tmp/build-part1 -f build -m msx2 -s 8_6 -v 3 --part 1
qpack -f dsk -o dist/AO1 --name AO1 tmp/build-part1
```

The interpreter is not DAAD's. It is [msx2daad](https://github.com/nataliapc/msx2daad)
by Natalia Pujol, which is DAAD written again in C, and the files on these disks
are the ones it opens by name: `MSX2DAAD.COM`, `DAAD.DDB`, `FONT.IM8`,
`LOADING.IM8` and `NNN.IM8`.

Each part comes two ways. `AO1.dsk` is a disk of files and nothing else: the
player boots MSX-DOS from their own disk, puts this one in and types
`MSX2DAAD`. `AO1-boot.dsk` carries MSX-DOS and an `AUTOEXEC.BAT` as well, so it
starts the adventure on its own at the cost of the room the system takes. Both
fit on both parts.

`make dist` writes all four. It used to write only the plain pair, with the
booting one behind a target of its own, and that is how a disk goes stale while
nobody notices — the `-boot` pair is the one an emulator gets pointed at.

```sh
openmsx -machine Philips_NMS_8250 -diska dist/AO1-boot.dsk
```

`make run` does that, asking which part to play or taking it:
`make run PART=2`. It points at the booting disk, which is the whole reason
`dist` writes both: the plain one wants an MSX-DOS of the player's own in the
drive first.

## Screen 8, and the eleven that are not

msx2daad builds a binary per screen mode and the kit ships one of them: screen
8, six pixels to the character, which `-s 8_6` is. DAAD READY hardcodes the same
(`MSX2.BAT` passes `8_6` to DRF and DRB whatever else was asked for) and `qpack`
refuses the other eleven rather than write files named for one screen with a
header asking for another — which is a disk that starts, sets a screen up and
goes back to the command line without a word.

A screen 8 is **256 by 212 pixels in 256 colours**, three bits of green, three
of red and two of blue to the byte.

## Forty-two columns

Forty-two by twenty-five is what the engine gets out of that screen with a
six-pixel font, where the PC's editions are fifty-three by twenty-five. Every
window number in this tree is measured for it, which is the whole of what
`v3-loop.sce` changes — `WINSIZE 25 53` becomes `WINSIZE 25 42`, four times —
and most of what `processes.sce` does:

| | PC | here |
|---|---|---|
| the main window | `WINSIZE 25 53` | `WINSIZE 25 42` |
| the location window | `WINSIZE 11 53` | `WINSIZE 11 42` |
| the credits | `WINAT 0 8` + `WINSIZE 25 36` | `WINAT 0 0` + `WINSIZE 25 42` |
| the prompt | `PRINTAT 11 26` | `PRINTAT 11 21` |

and seven `PRINTAT` of the credits screen, each re-centred on what its own line
prints rather than by one offset for all of them.

The messages centred with spaces are re-centred the same way: the titles in
message 99 and the `¡¡¡FELICIDADES!!!` of 47 carry their own padding, measured
for fifty-three, so each line of them was counted and padded again for
forty-two. The interpreter prints one space before a message, so the count is
`(42 − printed) / 2 − 1`.

## The drawings

There was never an MSX2 edition of this adventure, so there is nothing of the
machine's to decompile. These are the **16-bit editions' artwork converted**:
the Atari ST and Amiga trees carry it as 320 by 200 PCX in sixteen colours,
which is the best source there is for a screen that holds 256 — nothing has to
be thrown away except the width. `script/msx2pic` is what made them and how:

```sh
go run ../../../script/msx2pic ../Atari/ST/part1/gfx/scr part1/gfx/scr
go run ../../../script/msx2pic ../Atari/ST/part1/gfx/loading.pcx part1/gfx/loading.scr
```

**Two of them come from the PC's tree instead**, and they are the two no 16-bit
edition has: drawing 44 in part one, the frame the title credits are printed
inside, and drawing 1 in part two, which is the same frame with that part's
title in it. The Atari archive has neither — its drawings are indexed by the
location that uses them, and those two belong to no location — so a tree built
from it alone asks for both and has neither. A `PICTURE` that finds nothing is
a condition that fails, and here the entry it abandons is the one that draws
the frame, so the credits printed on a black screen and the second part had no
cover at all. They are the PC's, 256 by 176 in CGA's four colours, through the
same converter:

```sh
go run ../../../script/msx2pic ../PC/part1/gfx/scr/044.pcx part1/gfx/scr/044.scr
go run ../../../script/msx2pic ../PC/part2/gfx/scr/001.pcx part2/gfx/scr/001.scr
```

320 into 256 is four fifths, so the height goes with it and 200 becomes 160,
which keeps the proportions and leaves the rest of the screen for the text —
and 256 is as wide as the screen gets, so the ratio is not a choice. Each pixel
out is the average of the square and a quarter it covers, each colour lands on
the nearest of the 256 a screen 8 has, and the file is a BSAVE image, which is
what an `.SC8` is on this machine.

It is a conversion and not a port: an MSX2 edition would have been drawn for the
V9938, and this is what lets the machine be looked at with pictures in it. The
loading screen is the ST's, converted the same way — the PC's is four CGA
colours and looks it.

A drawing takes **about a second** to go up, two thirds of it the V9938 copying
and a third MS-DOS reading the chunks. The pictures are run-length coded, which
is what the engine streams straight into video memory; ZX0 makes the files a
third smaller and takes seven times longer to draw, because it has to unpack
into a scratch strip of video memory and copy back. There is no cache: going
south and north again reads the disk again.

## Two things the engine does not do

**`MOUSE` is taken out.** msx2daad answers it with Game Error 5. It is in both
parts' process tables, commented where it was.

**The inventory is written `> I _`.** DAAD's own interpreters, asked for a noun
under twenty with no verb in front of it, set the verb and keep the noun;
msx2daad moves it, so an entry written `> _ I` — which is how part one of this
adventure writes it, and which answers on a real +3 — is never reached. Writing
it the other way round matches under both readings, because an entry's null word
matches anything, and it is what part two already does. Reported upstream.

## What is shared and what is not

The eleven tables are this tree's own, copied from the extended sources rather
than included from them, because a machine's source is the machine's. Seven of
them are that copy unchanged — `tokens`, `vocabulary`, `sysmess`,
`object-text`, `location-text`, `connections` and `objects` — and three are
worked over: `messages`, `processes` and `v3-loop`.

The character set is the PC tree's `udg.chr`, declared and not copied: it is a
file the packager converts into `FONT.IM8` and there is one of it in the
repository.
