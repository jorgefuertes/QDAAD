# La Aventura Original — Amstrad PCW

The +3 Extended tree laid out for a machine twice as wide, with the PC
edition's drawings converted to its monochrome bitmaps.

```sh
make dist    # one disk per part, in dist/
make boot    # the same two with CP/M on them, starting by themselves
make test    # both walkthroughs played
make run     # one disk built and started in ZEsarUX
make qrun    # one part compiled and played in qrun, no emulator
make clean
```

or, without make:

```sh
qdaad compile -i part1/game.sce -o tmp/build-part1 -f build -m pcw -v 3 --part 1
qpack -f dsk -o dist/AO1 --name AO1 tmp/build-part1
```

Neither disk boots. The player starts CP/M from their own system disk, puts one
of these in and types `DAAD`, which is what the PCW editions of 1989 asked for
and what DAAD READY's `PCW.BAT` still does. That is the published release, and
the reason is not room: a disk that boots hands out Amstrad's CP/M with the
adventure.

`make boot` writes the same two with CP/M and a `PROFILE.SUB` on them, which
start without a system disk in front of them. It is for looking at the thing —
finding a system disk first is most of the work of checking a change — and it
is deliberately not part of `dist`.

It fits on **both** parts, which is measured: this tree's illustrations travel
inside `PARTE001.DAT` and not as files of their own, so a release is four names
and CP/M's forty kilobytes go beside them with room to spare. This README used
to say the second part had no room for it. It has.

`make run` asks which part to play, or takes it: `make run PART=2`. It is the
published disk and not the one `make boot` writes, because ZEsarUX does
`PCW.BAT`'s double `-A` by itself: a disk that does not boot gets the
emulator's own CP/M put in, booted, and ours back in A:. So the last step is
the player's, and it is the one the release asks for anyway — type `DAAD` at
the `A>` prompt.

```sh
work/tools/zesarux.app/Contents/MacOS/zesarux --noconfigfile --machine PCW8256 \
    --nosplash --quickexit --zoom 1 \
    --enable-dsk --dsk-write-protection \
    --dsk-file /absolute/path/to/dist/AO1.dsk
```

`--noconfigfile` is not optional: a `~/.zesaruxrc` beats `--machine` and the
emulator comes up as something else.

## Ninety columns

A PCW is 720 by 256 pixels of monochrome, which at eight by eight to the
character is **90 columns by 32 rows** where the Spectrum is 42 by 24. Every
window number in this tree is measured for that and nothing else differs: the
text is the +3 Extended tree's text, the tables are its tables.

The boxes were moved rather than rewritten. A `PRINTAT` is relative to the
window it is in, so centring the credits meant moving window 5 and leaving the
nine `PRINTAT`s inside it alone. What did have to change is the text window,
which sits under the picture at row 14, and the handful of menus the second
part puts at the bottom of the screen.

## The drawings

La Aventura Original never had a PCW release, so these come from the PC's. CGA
mode 4 is four colours on a bitmap, so all that is lost is the colour — where
the Spectrum's drawings carry one ink per eight-by-eight cell and the CPC's are
vectors that version 3 cannot draw at all.

The arithmetic is Aventuras AD's own. Cozumel shipped on both machines and the
two archives can be held side by side: its PC illustrations are 256 by 104 and
its PCW ones 512 by 104, the same locations and the same count. They doubled
the width and left the height alone, which is what a PCW pixel being about half
as wide as it is tall asks for. So a room here is 512 by 112 and the title is
512 by 176, each picture keeping its own height.

`script/pcwpic` does the conversion:

```sh
go run ./script/pcwpic work/aventuras/La_aventura_original/PC/PART1.CGA part1/gfx/scr
go run ./script/pcwpic work/aventuras/La_aventura_original/PC/PART1.SCR part1/gfx
```

The second one is the cover, which on a PCW is a file of its own —
`PARTE000.PIC`, 640 by 200 in the machine's own cell order — and which the
interpreter puts up before anything else without being asked. The 1989 second
disks carry none, and neither does this one.

It needs `work/`, so a fresh checkout does not run it: what the tree carries is
the bitmaps it produced.

## The row reversal that was not there

These drawings were wrong in this tree, and in the PC tree, and for a while the
blame went to the dither.

The reader reversed every odd row, on the belief that the archive writes them
back and forth. It does not. Reversing them produces a picture that is coherent
enough to pass inspection — flat fills where there should be stipple, which
reads as a different drawing style rather than as damage — and that is exactly
how it got through: the engraved XYZZY in part two would not read, and the
stipple was the obvious culprit because the stipple was indeed gone.

What settled it is the one illustration in the two archives that is stored
uncompressed, picture 106 of part two. The decompiler renders that one with its
own code, and it renders it unreversed; read unreversed, our bytes match its
pixels exactly. Every other drawing in both parts is run-encoded, and the
markers chosen for the encoding are the dither bytes themselves — 0xAA and 0x55,
a pixel on and a pixel off — which is the other half of why losing the stipple
looked like a dithering problem.

So the reversal is gone from script/cgapic and both trees were made again. What
has not been checked since is whether XYZZY reads now: the drawings are right,
and whether the ordered tile over them leaves a thin stroke standing is a
separate question and still an open one.

## What the disks hold

| | Part 1 | Part 2 |
|---|---|---|
| Illustrations | 30 of 30 | 56 of 56 |
| Cover | yes | no, as in 1989 |
| Of 173 KiB | 123 | 165 |

Both fit whole, and the packer would say so if they did not. What it will never
drop is a picture the adventure asks for **by number**: `PICTURE` is a
condition in version 3, so one that is missing abandons the rest of its entry —
and in part two the entry that draws picture 106 goes on to `GOTO 3`, which is
how the player leaves the opening room. A disk without it reads the access code
and then sits there for ever. The ones reached through a flag, `PICTURE @38`,
are the drawings proper and those can go: the generic stands in and the
adventure carries on.
