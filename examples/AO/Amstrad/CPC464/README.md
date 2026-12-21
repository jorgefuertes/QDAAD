# La Aventura Original — Amstrad 464

The [6128 tree](../CPC6128) cut to a machine with a cassette and 64K: the same
text, the same font, the same drawings, fourteen of them instead of sixty-three.

```sh
make dist    # both tapes, in dist/
make test    # both walkthroughs played
make run     # one tape built and started in caprice32
make qrun    # one part compiled and played in qrun, no emulator
```

or, without make:

```sh
qdaad compile -i part1/game.sce -o tmp/build-part1 -f build -m cpc -v 3 --part 1
qpack -f cdt --loading part1/gfx/loading.scr \
      -o dist/AO1 --name AO1 tmp/build-part1
```

The tape is a `.cdt` and the game starts with `RUN"AO1"`. It runs on a 464, a
664 and a 6128 alike, which is the whole point of it: the 6128 releases put the
drawings in the four spare banks and a 464 has not got them.

`make run` asks which part to play, or takes it: `make run PART=2`. It is a 464
and its cassette, which is what this tree is for, so the emulator is told
`system.model=0` where its configuration file says 6128, and `--autocmd` types
the `RUN"AO1` and presses PLAY.

**A tape that stops at `Found AO1.GAM block n` wants F9**, which is the speed
limit: loading one by `--autocmd` alone has been seen to stall there, and by
hand it loads.

## Why a tree of its own

A tape cannot be asked in any order, so the pictures travel **in memory with
the game**, compressed. On a 6128 that memory is the four spare banks and
every drawing fits. On a 464 it is what is left between the end of the game and
the interpreter's own graphics block — around fifteen kilobytes — and what fits
there is nine drawings of the first part's twenty-eight and five of the
second's thirty-nine.

That is not a `--ram` away from the 6128 tree, because **the drawings and the
sources are a pair**. `PICTURE` is a condition in version 3: one that names a
drawing which is not there fails, and a failed condition abandons the rest of
the entry it is in. The entries that draw go on to do more than draw — they
print the location's text, they put the text window back where the text goes,
and in one place they kill the player. So a tree that carries fewer drawings is
a tree whose sources know which ones, and that is this one.

`qpack` will not write a release that is short of a drawing it was given. Asked
for the 6128 tree's sixty-five on a plain tape it says which nineteen do not
fit and stops, rather than deciding for the author which of them travel.

## Which drawings these are

**Part one, nine:** 002, 004, 026, 027, 029, 044, 046, 047, 048.

Five of them are named by a literal `PICTURE` and have to be here: 027 is the
generic the adventure puts up for a location with no drawing of its own, 044
is the frame round the title and the credits, and 046, 047 and 048 are the
padlock on the grate in its three states.

029 is the gravestone, and it is here for the same kind of reason 026 is: the
fall that ends the game leaves the player at location 29, and nothing in these
sources names a drawing for it. What puts the skull up is the loop's own
`PICTURE @38`, which asks for the drawing of the location's number. Without a
029 the player dies to the AD logotype — this tree did, for a day.

026 is here for a reason that does not show in the source. The main loop does
`CLEAR 40 / PICTURE @38 / DISPLAY 0 / SET 40`, and table 3 paints the generic
over whatever is there whenever flag 40 is clear. Location 26 is painted under
046, 047 or 048 depending on the padlock, so the only thing that sets flag 40
for it is a drawing filed under its **own** number. Without 026 the padlock is
painted and then the generic cave is painted on top of it. The remaining two
— 002 and 004 — are what still fitted afterwards, and 003 is what came off to
make room for the gravestone.

**Part two, five:** 001, 043, 095, 106, 107.

001 is the second part's cover, 043 an ending, 095 the generic, and 106 and 107
the grate open and the grate shut.

## The drawing that does not fit, and what it cost

082, the dragon's open maw. It is the densest drawing in either part — 3.8K
packed where the others are between 1.2K and 2.3K — and it does not fit
alongside the five above however the rest are chosen. Dropping any one of those
five to make room costs more than the dragon does.

The second part names it by number in two places, and both are **commented
out** here. That is the only change these sources carry over the 6128 tree's,
and commented rather than deleted because the line is the record of what the
6128 draws: a tape that finds the room again puts it back.

Leaving it in costs far more than the drawing. A condact list stops where a
condition fails, and `PICTURE` is a condition: in table 11 the rest of the
entry is `MES 96`, `GOTO 92` and `RESTART`, which is the dragon killing the
player. With a drawing that is not there the dragon ate the player and the
player walked on — and nothing said so. It was split in two for a while, the
picture alone in the first half so that only it was lost; with the line
commented there is no condition left to fail and the entry is one again.

The other is at location 54, where the same picture comes up on the way in, and
there it only ever cost the picture.

## Everything else is the 6128 tree's

The sources are `../CPC`'s file for file apart from the split above, which
means the layout numbers are the Amstrad's — see that tree's README for the
column the intro wrapped at — and the drawings are its drawings, decompiled out
of the 1989 edition with `qundaad`. `gfx/chr/udg.chr` is the Amstrad edition's
own character set, and `gfx/loading.scr` with its `.pal` is its presentation
screen.

The loading screen is worth the three files it turns the tape into: it is what
`RUN"AO1"` starts, it sets mode 0 and drops the picture onto the display, and
it pulls the rest in underneath so the picture is up for as long as the loading
takes. It is also the one thing on the tape that can put the drawings in memory
at all, so a tape with pictures wants `--loading` and is told so without one.
