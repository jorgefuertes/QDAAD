# La Aventura Original, ported to a version 3 interpreter

La Aventura Original is Aventuras AD's, 1989 — directed by Andrés Samudio,
programmed by Manuel González, graphics by Carlos Marqués. What is here is not
the adventure as it shipped: it is its database decompiled and then
**converted** so that a version 3 interpreter will run it, which is a different
thing and worth saying in the first line.

It serves as an example with some size to it — 49 locations and 41 drawings in
part one, 109 and 69 in part two — and as a test bench: nearly everything we
know about converting version 1 to version 3 was learnt fixing this. What each
difference is, and why, is in
[07-daad-v3.md](../../docs/DAAD_v2_v3_Research/07-daad-v3.md) §11, in Spanish.

```text
ZXSpectrum/48/           README.md, part1/, part2/   two tapes
ZXSpectrum/+3/           README.md, part1/, part2/   two disks, and the two
                                                     128K tapes, which carry
                                                     the same drawings
ZXSpectrum/+3_Extended/  README.md, part1/, part2/   the same two disks, with
                                                     the 16-bit editions' texts
ZXSpectrum/Next/         README.md, part1/, part2/   two folders for a card,
                                                     with the Amiga edition's
                                                     drawings in 256 colours
Amstrad/CPC/             README.md, part1/, part2/   two disks and two tapes,
                                                     with the Amstrad's own
                                                     drawings and font
Amstrad/PCW/             README.md, part1/, part2/   two disks, with the PC
                                                     edition's drawings as
                                                     monochrome bitmaps
PC/                      README.md, part1/, part2/   two directories, with the
                                                     PC edition's own drawings
```

The PC tree is the one whose pictures are not borrowed from another machine:
La Aventura Original had a PC release and those are its drawings, in the four
colours of CGA mode 4. Everything else about it is the +3 Extended tree
measured for 53 columns, which is what a proportional six-pixel font makes of
320 pixels.

The 128K tapes have no tree of their own, and that is deliberate: the `.sce`
files of `48/` and `+3/` are byte for byte the same and what differs is
`gfx/scr`, four drawings against twenty-eight. So `make example-ao-128` builds
from the `+3/` sources — the same twenty-eight drawings the disk carries, on a
tape, in the banks above `0xC000`, where the 48K tape fits four.

Each tree has a `Makefile` of its own — `dist`, `test` and `clean`, run from
the tree's own directory, writing into a `dist/` and a `tmp/` beside the
sources — and a README with the commands it stands for. From the root,
`make example-ao` builds every release at once into `tmp/`.

The Amstrad tree is the +3 Extended one with its pictures swapped: same text,
and everything drawn taken out of the Amstrad edition of 1989 instead of the
Spectrum's. It is the one place the two engines can be held against each other
scene by scene.

The Next tree is for **NextDAAD**, which is not DAAD READY's Next: it is a
separate interpreter, MIT licensed and with a source of its own, and the two
read none of each other's files. A release there is a folder you copy to a card
and launch the interpreter from inside, the screen is 80 columns by 32 rows of
hardware tilemap, and the drawings are the Amiga edition's — the one pairing
here where the artwork is not what runs out, since the Amiga drew sixteen
colours a picture and the Next draws 256. See
[its README](ZXSpectrum/Next/README.md).

## Where each file comes from

The `.sce` files and `gfx/` are written by the decompiler, from the original
tape:

```sh
qundaad decompile --v3 \
  --input "La Aventura Original - Part 1.tzx" \
  --output <directory>
```

They do **not** come out like this, though. What is here carries corrections
made by hand, and until the decompiler knows how to make them itself, this copy
is the one that counts. The ones there are today:

- **`game.sce`** declares the font, the pictures and the loading screen:

  ```text
  ; qdaad: charset=gfx/chr/udg.chr
  ; qdaad: images=gfx/scr
  ; qdaad: loading=gfx/loading.scr
  ```

  The font of 1989 is not the one a version 3 interpreter loads, and it shows:
  the little drawings that go beside an object's name come out as italics if it
  is not loaded.

- **`v3-loop.sce`** is the game loop, which a format 1 database does not carry
  because in 1989 it lived inside the interpreter. The one the decompiler
  writes is still the "no illustrations here" version; this one draws. It also
  carries:

  - `CLEAR 40` when clearing and `SET 40` after the `DISPLAY 0`. Flag 40 is how
    the Spectrum interpreter told the adventure whether this location had a
    drawing; neither adventure of 1989 ever writes it, they only read it.
    Without putting it back, the generic picture covers every location.
  - `WINSIZE 24 42` rather than the customary `25 127`. A Spectrum has 24 rows,
    and asking for 25 sends the first line to a row that is not there.
  - The text window at row 14, which is what most of the pictures measure.
  - `NOTAT 0` on the entries that shrink the window, because of the start-up
    screen: location 0 asks its question with `PRINTAT 11 21` over the whole
    screen, and with the window already shrunk that row does not exist.
  - The `CLS` at the **top** of the turn, before anything is printed. It went
    in below the darkness message at first, so being in the dark printed
    "No se vé nada." and then wiped it: no picture, which is right, and no
    text either, which left the input cursor alone on a black screen.
  - `ZERO 28` on the entry that draws the picture, so the room is not drawn in
    the dark. Without it the room was drawn and then blanked by the
    adventure's own table 3, which is a flash of what you are not supposed to
    be able to see.

  And the darkness is flag 0 with object 0 — the lamp — absent, which the
  official template assumes and this adventure confirms: its table 3 branches
  three ways on exactly that pair, and the third, `NOTZERO 0` with `ABSENT 0`,
  is the one that leaves the graphics window black.

- **`gfx/loading.scr`** is the loading screen off the original tape, which is
  the same picture in both parts — but it is not the `AO$` block. That block is
  6924 bytes and loads at **30000**, not at video memory: the first twelve are
  a copier, and line 20 of the original BASIC calls it.

  ```text
  21 3C 75  ld hl,30012   ; itself, just past these twelve
  11 00 40  ld de,0x4000  ; video memory
  01 00 1B  ld bc,6912
  ED B0     ldir
  C9        ret
  ```

  Done that way so the picture appears all at once instead of painting as it
  comes off the tape. Our loaders put the file straight at 16384 and let it
  paint, which is the better of the two for a disk and no worse for a tape, so
  what is here is the 6912 bytes the copier moves. Taking them from the front of
  the block instead put the copier over twelve bytes of the first pixel row:
  a row is 32 bytes, so the shift rotated every one of them by twenty
  characters and the picture came out with its halves swapped and a bar of
  machine code across the top.

Everything else — the other `.sce` files, `udg.chr` and the `.scr` — comes out
of the decompiler untouched. Left out are the `.png` and the `.plot`: they are
derived, for looking at rather than building with.

## The five trees

Five trees and not one with five destinations, because they do diverge for
real. `48` and `+3` are the same adventure on two media and differ only in
**how many drawings each one carries**; `+3_Extended` is the one that differs
in what it says, and it is the reason the trees were kept apart in the first
place. It carries the long descriptions of the Amiga, PC and Atari ST editions,
which would not fit on a Spectrum of 1989 and do fit on a disk — the whole of
them, with twelve kilobytes to spare in the worse of the two parts. See
[its README](ZXSpectrum/+3_Extended/README.md).

The drawings, which is where `48` and `+3` part company:

| | Part 1 | Part 2 |
|---|---|---|
| Drawings in the database | 41 | 69 |
| Ones the adventure can ask for | 28 | 42 |
| On the +3 disk | 28 | 41 |
| On the 48K tape | 4 | 3 |

Most of what a database holds is not scenes. It is the **library**: pieces and
backgrounds that other drawings `CALL`, which on the machine of 1989 saved the
bytes of drawing them twice. We package each drawing already traced with its
calls followed, so the pieces are inside the drawings that use them and nothing
ever asks for one by name — and on a +3, where a drawing is a file and a file
is a name, carrying them was pure cost. The [+3 README](ZXSpectrum/+3/README.md)
has the rule and the test that enforces it.

The one the +3 asks for and does not carry is part two's drawing 4, which is a
piece parked at a location somebody visits. That one is deliberate.

About ten fit on a tape, so each 48K part carries the ones the game needs to
make sense and the generic picture covers the rest, which is what the adventure
itself does.

### The two Amstrads

`Amstrad/CPC` is `+3_Extended` with the Amstrad edition's own drawings and font
decompiled into it — the same text, the Amstrad's pictures. A 6128 disk holds
every one of them in the spare banks; a tape holds the handful that fit in
memory. See [its README](Amstrad/CPC/README.md).

`Amstrad/PCW` is the same tree laid out for 90 columns by 32 rows, which is
more than twice the Spectrum's width, and it is the one tree whose drawings
come from somewhere else entirely: La Aventura Original never had a PCW
release, so they are converted from the PC edition's. All eighty-six of them
fit, thirty on one disk and fifty-six on the other. See
[its README](Amstrad/PCW/README.md).

## What is still not right

- **A stray full stop** turns up in the text window in some locations, on a line
  of its own under the input and without anything being typed.

  **Taken as a bug of the interpreter**, not of this adventure, and left here
  rather than chased further. What says so:

  - It is **no message of the database**. All 63 system messages and all 140
    user messages were marked with a tag of their own and the adventure rebuilt;
    the full stop came out unmarked, so nothing printed it through a message.
  - It is **placed inside the text window**, not at a fixed row of the screen —
    it moves with the window, so whatever writes it is writing through the
    normal text path.
  - It shows on **both builds**: first on the 48K tape and again playing part
    one through on the +3 disk. Those are two different interpreters, which is
    what moves the suspicion off either one of them and onto what they share.
  - With the window at 7 rows it is not visible, which is very likely clipped
    rather than cured.
  - **`qrun` does not print it.** Our own interpreter reads this same database
    and nothing appears, which is the other half of the argument: the first
    four points say the Spectrum builds do it, and this one says the database
    does not ask for it.

  And the last thing it could have been was ours, so that was measured rather
  than argued. What the machine reads is a database and an interpreter, and
  both are somebody else's bytes:

  - `make compare-drb` over these four sources — **both parts of both trees,
    against ZX, PC and Atari ST** — links each one with `drb.php` as well and
    compares the two databases byte for byte. Twelve builds, no differences.
    So the database the interpreter reads is, to the byte, the one DAAD READY's
    own back end would have written.
  - The interpreter on the tape is `DS48IS3.BIN` and the one on the disks is
    `DSP3S3.BIN`, **byte for byte as DAAD READY ships them**. Neither is
    patched: the one place we would patch a +3 interpreter is the `DI` in front
    of the buffered-picture path, and this adventure has no buffer to use it —
    46 names of 128, see the +3 notes.

  Identical database and identical interpreter is identical behaviour, so the
  reference toolchain's own tape of this adventure prints the same full stop.
  That is as far as this can be taken from here; what would show it rather than
  deduce it is building this source with DAAD READY end to end and watching.

- **The decompiler does not reproduce this copy**: everything in the list above
  has to be put back by hand after decompiling.
