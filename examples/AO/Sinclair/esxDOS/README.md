# La Aventura Original on an esxDOS card

Two folders, one per part, each the root of a card: a tape beside the drawings
as files the interpreter opens by name.

**esxDOS is not a Spectrum.** It is the operating system a DivIDE or a DivMMC
carries — interfaces that give a real 48K Spectrum an SD or CF card — which is
why this tree is named after the system and not after a model. The machine
underneath is the 48K, and the tape is the 48K's tape, from an interpreter that
opens a file instead of reading memory.

That split is what makes room for the **16-bit editions' texts** here where
`ZXSpectrum48K` keeps the short ones of 1989: nothing of the drawings travels
in memory, so the database has the space to itself, and a 48K tape carrying
these long texts would have had room for no drawings at all.

What follows assumes `qdaad` and `qpack` are on the PATH. For where the sources
come from and what they carry corrected by hand, see
[the README above](../../README.md).

## Building

```sh
# Part 1
qdaad compile -i part1/game.sce -o build/esx-part1 -f build -m zx -s esxdos -v 3 --part 1
qpack -f dir -o AO1 --name AO1 build/esx-part1
```

Or the `Makefile` here, which does it from this directory and needs nothing
installed — it runs the tools out of the repository:

```sh
make dist     # both card folders, in dist/
make test     # both walkthroughs played, built in tmp/
make run      # one of them built and started in ZEsarUX
make qrun     # one part compiled and played in qrun, no emulator
make clean    # neither directory left behind
```

A folder rather than a container, because there is none: a card is a card and
this is its root. Copy the whole of it there and load the tape. It is what DAAD
READY writes for this target too.

```text
AO1/
  AO1.tap    the 48K tape: loader, interpreter, database, graphics stub
  002.ZX     the drawings, opened by name when a PICTURE names one
  003.ZX
  …
```

The names are the interpreter's own, built into it as strings: `UTO.ZX` at
`0x03AA` of `DSESXDOSE3.BIN` is the mould the three digits are written over,
and `0.XMB` at `0x03A4` is where it looks for texts outside the database.
Unlike a 48K tape, this release **can** carry those: the card is a filesystem,
which is the one thing a tape machine lacks.

## The drawings

A `.ZX` is the plainest format in this packager: seven bytes of geometry and
then the screen with its interleaving undone, uncompressed. A card is fast
enough that DAAD READY's own note on this target is that you will not notice.

Each is as tall as it is rather than cropped to one height for the whole build,
which is the difference from the reference and the same one every other target
here makes.

`make compare-scrmaker` holds these files against `SCRMAKER`'s own byte for
byte — this is one of its three targets.

## Running it

`make run` asks which part to play, or takes it: `make run PART=2`. By hand it
is

```sh
work/tools/zesarux.app/Contents/MacOS/zesarux --noconfigfile --machine 48k \
    --realvideo --enable-esxdos-handler \
    --esxdos-root-dir /absolute/path/to/dist/AO1 \
    --nosplash --quickexit --zoom 2 \
    /absolute/path/to/dist/AO1/AO1.tap
```

There is no card here: `--enable-esxdos-handler` serves the release directory
as if it were one, and the tape is in that same directory, which is why the
path appears twice.

`--noconfigfile` is not optional: a `~/.zesaruxrc` beats `--machine`.

## What is checked

`make test` plays both walkthroughs before anything is packaged — the
`-extended` ones, which are the same walkthroughs quoting the long texts. The
suite adds the passes every tree here gets: that every literal `PICTURE` has a
drawing, that the death screen is a drawing and not the generic AD logo, that
no window asks for more columns than the machine has, and that this tree is in
every list that is supposed to hold it.

`make compare-daadmaker` holds the tape against DAAD READY's own packager over
every source it will link — this is one of its four legs.
