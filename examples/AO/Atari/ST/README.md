# La Aventura Original — Atari ST

The PC tree's text and tables with the **Atari edition's own drawings**, which
makes this the one tree here whose pictures are not borrowed from another
machine.

```sh
make dist    # one directory per part, in dist/
make run     # one of them built and started in Hatari
make qrun    # one part compiled and played in qrun, no emulator
make clean
```

or, without make:

```sh
qdaad compile -i part1/game.sce -o tmp/build-part1 -f build -m st -v 3 --part 1
qpack -f dir -o dist/AO1 --name AO1 --lines 96 tmp/build-part1
qpack -f st  -o dist/AO1 --name AO1 --lines 96 tmp/build-part1
```

`make dist` writes both a directory and a floppy. The floppy is a 720K FAT12
image, which is what an Atari read — the machine took MS-DOS disks whole, which
is why there is a BIOS parameter block in it and no Atari anywhere — and `make
compare-dsk` holds it against the one ADP's own `dsk` writes, byte for byte but
for the date on each file.

```sh
hatari --memsize 1 --machine st --fast-boot 1 \
    --disk-a dist/AO1.st --auto 'A:\AO1.PRG'
```

or the directory, which Hatari runs as it stands and which loads in a moment
rather than at floppy speed:

```sh
hatari --memsize 1 --machine st --fast-boot 1 \
    --harddrive dist/AO1 --auto 'C:\AO1.PRG'
```

That second one is what `make run` does, asking which part to play or taking
it: `make run PART=2`. Hatari brings an EmuTOS of its own, so there is no ROM
to find.

## What is in this tree

Everything it is built from. The tables and the text started as the PC's,
because an ST declares **53 columns by 25 rows**, which is the PC's own screen,
so every window number there was already measured for this machine — but they
are a copy here and not an include.

They used to be the include, and the day that stopped being a saving is worth
writing down: a drawing number in the PC's death entry was changed to the one
the PC files its skull under, which this tree has not got, and the Atari, the
Amiga and the Desktop all lost their death screen without a word. One file, one
machine's reasoning, three machines broken. A tree answers for its own tables
now.

## The drawings

`script/scrpcx` reads the decompiler's output for the Atari edition —
`work/decomp/ao/atarist/*/gfx`, a PNG per drawing and an index — and writes each
one onto a whole 320×200 screen as PCX. Where it goes comes from the index
rather than from a centring rule: `fixed 40,0` under a 240×96 drawing is the
middle of the screen, and two of them are not centred at all, the skull at
112,0 among them.

Three drawings of part two were placed sixteen and twenty-four pixels down the
screen, and a window is 96 lines. They are **lifted to the top** rather than cut
off at the bottom: the archive can hold a picture's own height and Y, and
nothing here writes them — a window is 320 by IMGLINES at the top left, which is
what DAAD READY's own chain produces for every target it has.

## Two archives, and why

An Atari release has an archive of illustrations, `PART1.DAT`, and the machine
has two interpreters that read **different** ones.

What `qpack` writes is **DAT5**, which is what ADP reads, because ADP is the
interpreter a release carries. The other is the classic archive the Atari's own
`DSTEI3.PRG` reads, and `--classic-archive` asks for it. They are not
interchangeable and the failure is not a missing picture: ADP walks off into low
memory on a classic archive — on one built here and on the one inside The Secret
of Barron Wood's own Atari disk alike — and stops with *Panic: Illegal
Instruction*.

Both are held against their own reference, byte for byte where that means
anything: `make compare-img2daad` for the classic one against `img2daad.php`,
and `make compare-dmg` for DAT5 against ADP's own `dmg`.

## The cover

`gfx/loading.pcx` is the Amiga edition's presentation screen — J. A. Darder's,
320×200 in sixteen colours — and it goes in as `PART1.SCR`, a DEGAS Elite
screen, which is what the disk of 1989 carried and what both interpreters open
before anything else.

That last part cost a loader. Reading ADP's Atari video driver says it opens
only `.dat`, `.FNT` and `.ch0` beside the database
(`src-atarist/video.cpp:767-870`), so a program was written to put the picture
up and chain to the interpreter — 142 bytes of 68000, with its own source and
its own comparison. It was unnecessary: ADP finds the cover by counting the
`.scr` files in the directory rather than by building a name from the
database's (`ddb_play.cpp:2344`), and running it without the loader shows the
same screen. The loader is gone.

**Both parts carry it**, which the edition did not: one disk held the two, and
the loader asked which you wanted after putting the cover up. Here they are two
disks, so there are two boots and the cover goes on both. There was never a
`PART2.SCR` — `ORIGINAL.ST` holds one cover and it is `PART1.SCR`.

## The title screen waits for a key

It is worth knowing before you decide something is broken, because it cost a
whole afternoon here.

The adventure opens with `PRINTAT 11 20` and then `ANYKEY`, so the first thing a
release puts on screen is a cursor in the middle of it and nothing else, and it
stays there until somebody presses something. Under an emulator driven from a
script — no window, no keyboard — that looks exactly like a release that does
not work, and every other explanation gets tried first: the archive, the
database, the font, the window arithmetic, the interpreter, the memory.

Hatari will press a key for you. It creates a command fifo and reads lines from
it, and a key is a scancode or an ASCII character:

```sh
hatari --memsize 1 --machine st --fast-boot 1 --screenshot-dir . \
    --cmd-fifo /tmp/hatari.fifo \
    --harddrive dist/AO1 --auto 'C:\AO1.PRG' &

sleep 18
echo 'hatari-event keydown 57' > /tmp/hatari.fifo   # space
echo 'hatari-event keyup 57'   > /tmp/hatari.fifo
echo 'hatari-shortcut screenshot' > /tmp/hatari.fifo
```

What comes up is the cabin by the river in sixteen colours, the description
under it, and a prompt that answers what you type.

A version 3 database on this machine is new ground, and worth saying: the Atari
edition of 1989 is version 1, and the one DAAD READY built in 2026 is version 2,
even though its own `ATARIST.BAT` passes `-v3` to the front end. This is the
first one.
