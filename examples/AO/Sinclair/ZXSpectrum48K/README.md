# La Aventura Original for a 48K Spectrum

Two tapes, one per part. Each carries its BASIC loader, the loading screen, the
interpreter, the database, the pictures and the stub, all in one stream.

What follows assumes `qdaad` and `qpack` are on the PATH. For where the sources
come from and what they carry corrected by hand, see
[the README above](../../README.md).

## Building

```sh
# Part 1
qdaad compile -i part1/game.sce -o build/48-part1 -f build -m zx -s 48k -v 3 --part 1
qpack -f tap -o AO1 --name AO1 build/48-part1     # AO1.tap
qpack -f tzx -o AO1 --name AO1 build/48-part1     # AO1.tzx

# Part 2
qdaad compile -i part2/game.sce -o build/48-part2 -f build -m zx -s 48k -v 3 --part 2
qpack -f tap -o AO2 --name AO2 build/48-part2     # AO2.tap
qpack -f tzx -o AO2 --name AO2 build/48-part2     # AO2.tzx
```

Or the `Makefile` here, which does it from this directory and needs nothing
installed — it runs the tools out of the repository:

```sh
make dist     # both tapes, as TAP and as TZX, in dist/
make test     # both walkthroughs played, built in tmp/
make run      # one of them built and started in ZEsarUX
make qrun     # one part compiled and played in qrun, no emulator
make clean    # neither directory left behind
```

`make run` asks which part to play, or takes it: `make run PART=2`. By hand it
is

```sh
work/tools/zesarux.app/Contents/MacOS/zesarux --noconfigfile --machine 48k \
    --realvideo --nosplash --quickexit --zoom 2 \
    /absolute/path/to/dist/AO1.tap
```

The tape goes in as a bare argument and **not** behind `--tape`, which is what
makes ZEsarUX SmartLoad it: it types the `LOAD ""` that a 48K otherwise waits
for. Both paths absolute — the emulator is launched from inside its bundle and
does not inherit the working directory.

The `tap` and the `tzx` carry the same blocks: the second is the first with a
signature and a one-second pause after each block. It loads the same and weighs
46 bytes more.

## What the loader does

Decoded out of the tape this writes:

```text
10 CLEAR VAL "24575"
20 BORDER VAL "0":PAPER VAL "0":INK VAL "0":CLS
30 LOAD ""CODE                                      the screen, to 16384
40 POKE PEEK VAL "23633"+VAL "256"*PEEK VAL "23634",VAL "111"
50 LOAD ""CODE:LOAD ""CODE:LOAD ""CODE:LOAD ""CODE  interpreter, database, stub, pictures
60 RANDOMIZE USR VAL "24576"                        and away
```

Black ink on black paper is not a slip: it is what the original's own loader
does, so that what the ROM prints while loading cannot be read even before the
`POKE` is in.

The screen goes to video memory, so it paints itself as it arrives and needs
neither a routine nor a copy. The loader of 1989 took the other road: its `AO$`
block is 6924 bytes that load at 30000, the first twelve of them an `LDIR` to
0x4000, and line 20 calls it with `RANDOMIZE USR 3e4` so the picture appears
all at once instead of painting. The `POKE` is the usual trick to stop the ROM
writing "Bytes:" over the picture, with the address read out of `CURCHL` rather
than written down, which is how the original does it in its line 200.

Loading the last block starts the adventure, with no key in between.

## The pictures

A 48K tape has room for neither part one's 28 nor part two's 41 — those are
what the +3 disk carries — because eleven fit in the memory a Spectrum has
left. So each part carries the ones the game asks for by number, and the
generic picture covers the locations that are left.

| Part 1 | | Part 2 | |
|---|---|---|---|
| `027` | the generic one | `095` | the generic one |
| `044` | the frame around the credits | `001` | the title screen, which is also the first location |
| `046` `047` `048` | the padlock on the grate, in its three states | `043` | an ending |
| `026` | the grate itself | `082` | the dragon's open maw |
| `029` | the gravestone, on dying | `106` `107` | the grate open and the grate shut |
| `002` `003` `004` `005` | the ones that still fitted | `092` | the gravestone |
| | | `000` `002` `005` `008` | the ones that still fitted |

**The six in the middle are not decoration.** `PICTURE` is a condition in
version 3, so one naming a drawing the tape has not got fails and abandons the
rest of its entry — and these entries go on to do more than draw. At the grate
the rest is the sentence about the padlock and the `WINDOW 1` that puts the text
back where text goes; in part two's table 11 it is the `MES`, the `GOTO` and the
`RESTART` that kill the player. This tape carried none of them until it was
checked, so the padlock said nothing and the dragon did not kill.

`026` is there for a reason that is not in the source. The loop does
`CLEAR 40 / PICTURE @38 / DISPLAY 0 / SET 40` and the generic is painted
wherever flag 40 is clear; location 26 is painted under 046, 047 or 048, so the
only thing that sets the flag for it is a drawing under its **own** number.
Without it the padlock comes up and the generic lands on top of it.

The generic picture standing in for the rest is not a shortcut of ours: it is
what the adventure does, and it decides with flag 40 — "this location has a
drawing" — which the loop puts back. To carry more, drop their `.scr` into
`partN/gfx/scr/` and package again: `qpack` will not write a tape that is short
of one, so what comes back is which ones did not fit.

## Part two asks for a password

That is the original's doing: it opens with "¿Clave de acceso?", and the word
was what finishing part one gave you.
