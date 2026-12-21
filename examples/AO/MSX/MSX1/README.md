# La Aventura Original for an MSX

Two 720K floppies, one per part, with MS-DOS names on them. Each carries the
loader, the interpreter, the adventure, the graphics stub and the drawings as
separate files, and `--boot` writes a second pair that start on their own.

An MSX of 1985 wrote the same FAT12 disks a PC wrote, so there is no format to
work out here. What is this machine's own is everything above it: unlike the
MSX2 tree next door, which runs msx2daad, this is **DAAD's own Z80
interpreter**, so there is a loader, a graphics stub and a database laid at an
address, the way the Spectrum and the Amstrad have.

What follows assumes `qdaad` and `qpack` are on the PATH. For where the sources
come from and what they carry corrected by hand, see
[the README above](../../README.md).

## The sources are the long ones, and the drawings are the Spectrum's

This tree carries the **16-bit editions' texts**: `location-text.sce` and
`messages.sce` come from the Amiga, PC and Atari ST database, which is the same
text in all three. Everything else is the Spectrum's own.

That costs nothing to measure, which is the point. An MSX is **42 columns by
24** — the Spectrum's own screen — so the windows, the hand-centred lines and
the opening `PRINTAT` are right unchanged, and the four layout defects the
other conversions kept repeating cannot arise here. See
[the nine-defect list](../../README.md#what-to-look-at-on-a-new-machine).

The drawings are the Spectrum edition's and they have to be: these sources name
002, 026, 029, 030 and 044, and no 16-bit edition has any of them.

## Building

```sh
# Part 1
qdaad compile -i part1/game.sce -o build/msx-part1 -f build -m msx -v 3 --part 1
qpack -f dsk -o AO1 --name AO1 build/msx-part1            # AO1.dsk
qpack -f dsk --boot -o AO1-boot --name AO1 build/msx-part1 # starts by itself
```

Or the `Makefile` here, which does it from this directory and needs nothing
installed — it runs the tools out of the repository:

```sh
make dist     # every disk: one per part, and the two that boot by themselves
make boot     # the self-booting two only
make test     # both walkthroughs played, built in tmp/
make run      # one booting disk built and started in openMSX
make qrun     # one part compiled and played in qrun, no emulator
make clean    # neither directory left behind
```

The plain disk is a disk to read: boot your own MSX-DOS and type `MSXDAAD`. The
system is not ours to hand out, which is the PCW's position with CP/M. `--boot`
puts MSX-DOS, its command interpreter and an `AUTOEXEC.BAT` on in front of the
adventure and writes the first sector that loads them.

```text
AO1.dsk
  MSXDAAD.COM   the loader MSX-DOS runs
  DAAD.Z80      the interpreter, loaded at 0xB000
  DAAD.DDB      the adventure, loaded at 0x0100
  DAAD.MDG      graphics stub and font, moved up against the interpreter
  002.MS2 …     the drawings, opened by name when a PICTURE names one
```

The names are not ours: `msxdaad.com` carries four of them as CP/M filenames at
`0x00F1` and the interpreter carries its own three at `0xB446` — `000.MS2`,
`0.XMB` and `UTO.SAV`, the last being where a saved game goes.

## The drawings

A `.MS2` is one byte of height in pixels and then two tables of 256 bytes a
character row: the patterns, which go to VRAM `0x0000`, and the colours, which
go to `0x2000`. Nothing is compressed, counted or positioned — a SCREEN 2 is
always thirty-two cells across and a picture is always at the top.

A SCREEN 2 colours **every scanline** where a Spectrum colours every cell of
eight, so these drawings are said here exactly: each cell's ink and paper
repeated down its eight rows. The headroom is real and this art does not reach
it, which is the ZX-Uno's story again.

What is ours and has no reference is **which MSX colour each Spectrum one
becomes**. A TMS9918 has fifteen colours and a Spectrum eight with a BRIGHT
over them, and they are not the same set: the MSX has two greens and two reds
where the Spectrum has one of each, and a grey it has not. So the plain eight
take the MSX's dark colours and the bright eight its light ones, with plain
white becoming **grey** so that bright white has somewhere of its own. Settled
by looking at it in openMSX.

## There is no loading screen, and that is the machine

`msxdaad.com` reads `DAAD.SC2` to `0xA625` and then copies **0x3800 bytes** from
it into VRAM, which wants memory up to `0xDE2C`. This machine's TPA ends at
`0xD606` — measured, through the BDOS entry at `0x0006`, under the MSX-DOS this
writes and with the COMMAND.COM the kit's own `MSX1.DSK` carries.

So the load runs over the operating system and the next BDOS call takes the
machine with it: MSX-DOS prints its prompt, `AUTOEXEC` types `MSXDAAD`, and
nothing happens ever again. It is not a picture that is too big — the length and
the address are both constants in a binary we did not build, so **nothing
fits**. `qpack` refuses one rather than write that disk, and the kit treats it
as optional too: `MSX1.BAT` only copies a `DAAD.SC2` `if exist`.

The adventure wants nothing from it. The title frame is picture 044, which is a
drawing like any other and comes up with its ten credit messages inside it.

## Running it

`make run` asks which part to play, or takes it: `make run PART=2`. By hand it
is

```sh
openmsx -machine Philips_NMS_8250 -diska /absolute/path/to/dist/AO1-boot.dsk
```

openMSX is installed with `brew`, and its system ROMs are in
`work/tools/openmsx` with `~/.openMSX/share/systemroms` linked to that
directory, because the emulator looks nowhere else.

The machine is the MSX2 the MSX2 tree uses and not an MSX1, on purpose: an MSX2
runs an MSX1 release, it is what DAAD READY's own `MSX1.BAT` points openMSX at,
and it is the one whose ROMs are already here.

Driving it without a screen, the adventure **reads the key matrix itself** and
does not go through the BIOS, so `type` does not reach it and a short press is
not seen. RETURN is row 7, mask 128, held for about four tenths of a second:

```tcl
proc ret {} { keymatrixdown 7 128 ; after time 0.4 {keymatrixup 7 128} }
```

## What is checked

`make test` plays both walkthroughs before anything is packaged — the
`-extended` ones, which are the same walkthroughs quoting the long texts. The
suite adds four more passes over this tree: that every literal `PICTURE` has a
drawing, that the death screen is a drawing and not the generic AD logo, that
no window asks for more columns than the machine has, and that the tree is in
every list that is supposed to hold it.

What no test can do is look at the screen, so this one was looked at: the
opening `?`, the presentation, the credits frame whole, and the forest with the
brick cabin in its colours with the location text below it.
