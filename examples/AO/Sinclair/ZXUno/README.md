# La Aventura Original for a ZX-Uno

Two folders, one per part, each the root of a card. Each carries a tape — the
loader, the interpreter, the database and the graphics stub in one stream — and
beside it the drawings as files the interpreter opens by name.

A ZX-Uno is a Spectrum by arithmetic rather than by birth: an FPGA that can be
one, with the card reader built in instead of hanging off the expansion port.
So the tape is the 48K's tape, and not merely in shape — it is the same bytes,
which is what the fourth leg of `make compare-daadmaker` says. Only the
interpreter differs.

What follows assumes `qdaad` and `qpack` are on the PATH. For where the sources
come from and what they carry corrected by hand, see
[the README above](../../README.md).

## The sources are the long ones

This tree carries the **16-bit editions' texts**: `location-text.sce` and
`messages.sce` come from the Amiga, PC and Atari ST database, which is the same
text in all three. Everything else is the Spectrum's own, at the same 42
columns, so none of the measuring the narrower machines need applies here.

That is a choice this machine can afford and the tape trees cannot. A 48K tape
shares what is left between the database and the graphics stub, and with the
long texts there is nothing left for drawings; the `48/` tree fits four of them
with the short ones. Here nothing of the drawings travels in memory at all, so
the database has the room to itself:

| | Database | Drawings |
|---|---|---|
| Part 1 | 12.0 KiB | 28 |
| Part 2 | 17.2 KiB | 41 |

Both laid at `0x8400`, which is where every Spectrum database starts.

## Building

```sh
# Part 1
qdaad compile -i part1/game.sce -o build/uno-part1 -f build -m zx -s uno -v 3 --part 1
qpack -f dir -o AO1 --name AO1 build/uno-part1

# Part 2
qdaad compile -i part2/game.sce -o build/uno-part2 -f build -m zx -s uno -v 3 --part 2
qpack -f dir -o AO2 --name AO2 build/uno-part2
```

Or the `Makefile` here, which does it from this directory and needs nothing
installed — it runs the tools out of the repository:

```sh
make dist     # both cards, in dist/
make test     # both walkthroughs played, built in tmp/
make run      # one of them built and started in ZEsarUX
make qrun     # one part compiled and played in qrun, no emulator
make clean    # neither directory left behind
```

A folder rather than a container, because there is none: a card is a card, and
the folder is its root. Copy the whole of it there and load the tape. It is
what DAAD READY writes for this target too.

```text
AO1/
  AO1.tap    the tape: loader, interpreter, database, graphics stub
  002.ZXU    the drawings, opened by name when a PICTURE names one
  003.ZXU
  …
```

The names are the interpreter's own, built into it as strings: `UTO.ZXU` at
`0x05D0` of `DSZXUNOE3.BIN` is the mould the three digits are written over, and
`0.XMB` at `0x05CA` is where it would look for texts outside the database.
These sources have none.

## The drawings, and what the machine does and does not buy them

The interpreter puts the SCLD into Timex hicolour and turns ULAplus on, so a
drawing carries a colour for every scanline instead of one for every cell, and
a palette of its own in front of both. A `.ZXU` is nine bytes of geometry, the
sixty-four of that palette, the screen with its interleaving undone, and then
the colours laid out the same way.

**These drawings use none of it.** Every one was traced from the vectors of
1989 and has a cell's worth of colour, so each scanline is given the colour of
the cell it falls in and the screen comes out what the `+3/` disks show: same
pixels, same colours, same clash where the art always had it. The palette
written is the interpreter's own sixty-four bytes, read out of it rather than
invented, arranged so that an ordinary attribute renders as an ordinary
Spectrum renders it — which is also why the text keeps its colours.

So what this machine buys the adventure is not the mode. It is the card, and
the long texts above are the demonstration: an edition of La Aventura Original
with every drawing of the Spectrum release *and* the prose of the 16-bit ones,
which no Spectrum of 1989 could hold. The mode's headroom is real and waiting
for art drawn to use it.

The drawings are each as tall as they are, which is the difference from the
reference and the same one every other target here makes: DAAD READY crops all
of them to one height, and La Aventura Original's are not all one height.

## Running it

`make run` asks which part to play, or takes it: `make run PART=2`. By hand it
is

```sh
work/tools/zesarux.app/Contents/MacOS/zesarux --noconfigfile --machine zxuno \
    --enabletimexvideo --enableulaplus --no-detect-realvideo \
    --enable-esxdos-handler \
    --esxdos-root-dir /absolute/path/to/dist/AO1 \
    --nosplash --quickexit --fastautoload --zoom 2 \
    /absolute/path/to/dist/AO1/AO1.tap
```

There is no ZX-Uno here and no card: `--enable-esxdos-handler` serves the
release directory as if it were one, and the tape is in that same directory,
which is why the path appears twice.

`--enabletimexvideo` and `--enableulaplus` are the two the drawings need.
Without either, the art comes up in the colours of whatever mode the machine
was left in.

`--no-detect-realvideo` rather than the `--realvideo` the other Spectrum trees
here pass. It is `ZXUNO.BAT`'s own answer, and part one's forest and part two's
credit frame both come up right under it.

`--noconfigfile` is not optional: a `~/.zesaruxrc` beats `--machine`.

## What is checked

`make test` plays both walkthroughs before anything is packaged — the
`-extended` ones, which are the same walkthroughs quoting the long texts, so
they are the right ones for these sources and not the short tree's.

Beyond that, two harnesses in the repository hold this target's output against
the reference tooling's, byte for byte:

- `make compare-daadmaker` packs every source into each of the four Spectrum
  tapes with both packagers, and the ZX-Uno is the fourth.
- `make compare-scrmaker` converts pictures with `SCRMAKER` built from its own
  source, for three targets, and the `.ZXU` is the third.

Neither runs on a clone: both read `work/`, which is not in this repository.
See [the repository README](../../../../README.md).
