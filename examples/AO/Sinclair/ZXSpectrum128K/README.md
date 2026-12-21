# La Aventura Original for a 128K Spectrum

Two tapes, one per part, each carrying the loader, the interpreter, the
database, the graphics stub and **every drawing** — twenty-eight in part one
and forty-one in part two, where the 48K tape beside it fits four.

The drawings go into the banks above `0xC000` and the interpreter pages one in
when a `PICTURE` names it, so nothing of them competes with the database for
the memory under `0xC000`. That is the whole of what this machine buys the
adventure, and it is why this tree carries the **16-bit editions' texts** where
`ZXSpectrum48K` keeps the short ones of 1989: there is room for both.

Everything else is the Spectrum's own, at 42 columns, so nothing had to be
measured again.

What follows assumes `qdaad` and `qpack` are on the PATH. For where the sources
come from and what they carry corrected by hand, see
[the README above](../../README.md).

## Building

```sh
# Part 1
qdaad compile -i part1/game.sce -o build/128-part1 -f build -m zx -s 128k -v 3 --part 1
qpack -f tap -o AO1 --name AO1 build/128-part1     # AO1.tap

# Part 2
qdaad compile -i part2/game.sce -o build/128-part2 -f build -m zx -s 128k -v 3 --part 2
qpack -f tap -o AO2 --name AO2 build/128-part2     # AO2.tap
```

Or the `Makefile` here, which does it from this directory and needs nothing
installed — it runs the tools out of the repository:

```sh
make dist     # both tapes, in dist/
make test     # both walkthroughs played, built in tmp/
make run      # one of them built and started in ZEsarUX
make qrun     # one part compiled and played in qrun, no emulator
make clean    # neither directory left behind
```

## Which 128K interpreter this is

`DS128KE3.BIN` and `DS128KS3.BIN`, and the version matters because the kit's
own history is confusing about it. What DAAD READY withdrew in version B is the
target built around **ZXDAAD128**, which it called `EXPERIMENTAL_ZX128K`. The
`ZX128K` target itself stayed and got a new interpreter derived from DAAD's own
source — *"ZXDAAD128 has been replaced as main interpreter for the Spectrum
128K and +3 targets"*, `WHATSNEW.TXT:188-189` — and that is what is embedded
here, the trailing 3 being the DAAD version it is for.

Unlike the 48K tape, this one may carry **xmessages**: the texts go into the
upper banks and the interpreter pages one in rather than opening a file, so
there is no filesystem needed and nothing to refuse.

## Running it

`make run` asks which part to play, or takes it: `make run PART=2`. By hand it
is

```sh
work/tools/zesarux.app/Contents/MacOS/zesarux --noconfigfile --machine 128k \
    --realvideo --nosplash --quickexit --zoom 2 \
    --tape /absolute/path/to/dist/AO1.tap --enable-autoload
```

A 128K comes up on its own menu and the tape loads from Tape Loader, which
`--enable-autoload` chooses: unlike the +3's disk, there is no key to type.

`--noconfigfile` is not optional: a `~/.zesaruxrc` beats `--machine`.

## What is checked

`make test` plays both walkthroughs before anything is packaged — the
`-extended` ones, which are the same walkthroughs quoting the long texts. The
suite adds the passes every tree here gets: that every literal `PICTURE` has a
drawing, that the death screen is a drawing and not the generic AD logo, that
no window asks for more columns than the machine has, and that this tree is in
every list that is supposed to hold it.

`make compare-daadmaker` holds the tape against DAAD READY's own packager, byte
for byte, over every source it will link — this is one of its four legs.
