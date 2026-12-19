# La Aventura Original — Amiga

The PC tree's text, the Atari ST tree's drawings, and **this machine's own
cover**. The thinnest tree here, and every one of those three is a loan with a
reason.

```sh
make dist    # one directory and one .adf per part, in dist/
make run     # one .adf built and started in FS-UAE
make qrun    # one part compiled and played in qrun, no emulator
make clean
```

or, without make:

```sh
qdaad compile -i part1/game.sce -o tmp/build-part1 -f build -m amiga -v 3 --part 1
qpack -f dir -o dist/AO1 --name AO1 --lines 96 tmp/build-part1
qpack -f adf -o dist/AO1 --name AO1 --lines 96 tmp/build-part1
```

`make dist` writes both a directory and a floppy. The floppy is 880K of
AmigaDOS OFS and it **boots by itself**: the release carries the
`s/startup-sequence` that names the interpreter, which is what DAAD READY
writes for this machine and what an Amiga does with a disk left in the drive.

```sh
fs-uae --amiga_model=A500 --chip_memory=1024 \
    --kickstart_file=/path/to/kick13.rom \
    --floppy_drive_0=dist/AO1.adf
```

`make run` does that, asking which part to play or taking it:
`make run PART=2`. The Kickstart is the one thing it cannot supply: it looks
for `work/tools/amiga/kick13.rom`, which is where everything from outside goes,
and `make run KICKSTART=/path/to/kick13.rom` points it elsewhere.

## What is in this tree, and what is not

Only the cover and two `.sce` that are almost entirely `#include`.

**The text is the PC's.** An Amiga declares 53 columns by 25 rows, which is the
PC's own screen, so every window number there was already measured for this
machine. They are a copy here and not an include: see the Atari ST tree's
README for the morning that decided it.

**The drawings are the Atari's, to the byte.** The two editions of 1989 carry
the same artwork: the decompiler reads both archives and the pictures that come
out are identical files. They were kept once for a while, in the tree that got
them first, and they are kept twice now — a tree that reaches into another
tree's directory is a tree that breaks when that one is edited, which is what
happened to the tables. The Amiga archive has one drawing more, a 16×16
square filed under location 255 which its own index calls a buffer, and that is
not a drawing.

**The cover is this machine's**, and it is the one thing the two do not share.
Same picture — J. A. Darder's, 320×200 — quantised twice: the Amiga's palette is
four bits a component and the Atari's three, which leaves the two files with one
colour in common out of sixteen and 81% of their pixels different. It is in
`gfx/loading.pcx`, `script/scrpcx` wrote it out of the decompiler's `scr.png`,
and the release carries it as `PART1.SCR` — 32034 bytes, a resolution word, the
palette and four full bitplanes.

**Both parts carry it**, which the edition did not: one disk held the two, and
the loader asked which you wanted after putting the cover up. Here they are two
disks, so there are two boots and the cover goes on both. There was never a
`part2.scr` — the disk of 1989 holds one, and it is `part1.scr`.

## The release

Five files and a directory, which is what DAAD READY's Amiga target writes:

```text
AO1                  the interpreter, and an Amiga program has no extension
PART1.DDB            the adventure, big-endian
PART1.CHR            the character set, 2048 bytes in a +3DOS header
PART1.DAT            the illustrations, a DAT5 archive
PART1.SCR            the cover
s/startup-sequence   one line: AO1
```

The interpreter is ADP, for the reason it is on the Atari: it is the newer
player and the one DAAD READY's experimental target builds. What differs from
the Atari's release is the arrangement of the bitplanes inside `PART1.DAT` and
`PART1.SCR` — one complete bitmap per plane here, four plane words interleaved
there — and three file names. Nothing else.
