# La Aventura Original — Atari ST

The PC tree's text and tables with the **Atari edition's own drawings**, which
makes this the one tree here whose pictures are not borrowed from another
machine.

```sh
make dist    # one directory per part, in dist/
make clean
```

or, from the root of the repository:

```sh
make example-ao-st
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

## What is in this tree, and what is not

Only the drawings and this file. The `.sce` are included from `../../PC`, and
that is deliberate rather than lazy: an ST declares **53 columns by 25 rows**,
which is the PC's own screen, so every window number in that tree is already
measured for this machine. A copy of the text would only be somewhere for it to
drift. It is the same reasoning that gives the 128K tape no tree of its own.

## The drawings

`script/stpcx` reads the decompiler's output for the Atari edition —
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

## The cover, and the loader that shows it

`gfx/loading.pcx` is the Amiga edition's presentation screen — J. A. Darder's,
320×200 in sixteen colours — and it goes into the release twice.

Once as `PART1.SCR`, a DEGAS Elite screen, which is what the Atari's own
interpreter opens before anything else and what the disk of 1989 carried. And
once inside `AO1.PRG`, because **ADP never opens a `.SCR`**: its Atari build
asks for `.dat`, `.FNT` and `.ch0` beside the database and nothing more
(`src-atarist/video.cpp:767-870`).

So with a cover, `AO1.PRG` is not the interpreter: it is a loader of 142 bytes
of 68000 and the picture behind them, which sets the 320×200 screen, puts the
palette and the pixels where Physbase says the screen is, waits for a key and
`Pexec`s `ADP.PRG` in its place. The source is `script/stloader/loader.s` and
`make compare-stloader` reassembles it and holds the result against the bytes
embedded in the packager.

Part two has no cover, and neither did the disk: the second disk of 1989 carried
none and the decompiler finds none. Its `AO2.PRG` is the interpreter itself.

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
