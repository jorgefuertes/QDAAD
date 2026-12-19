# La Aventura Original — ZX Spectrum Next

The +3 Extended tree measured for a screen of eighty columns, with the Amiga
edition's drawings in sixteen colours apiece on a machine that draws 256.

```sh
make dist    # one directory per part, in dist/
make test    # both walkthroughs played
make run     # one of them built and started in ZEsarUX
make qrun    # one part compiled and played in qrun, no emulator
make clean
```

or, without make:

```sh
qdaad compile -i part1/game.sce -o tmp/build-part1 -f build -m next -v 3 --part 1
qpack -f dir --compress -o dist/AO1 --name AO1 tmp/build-part1
```

## Which Next this is

There are two interpreters that run DAAD on a Spectrum Next and they read none
of each other's files. This tree is for **NextDAAD**, written in Z80 assembly
by Dan Gibson and MIT licensed, whose source is a repository of its own. The
other is DAAD READY's, which is a Spectrum interpreter with Layer 2 for the
pictures: a tape, forty-two columns, and sixteen of the 256 colours given up so
that a drawing's palette cannot recolour the text.

They are different targets and not variants. A NextDAAD database writes `0x0C`
in the high nibble of header byte 1 and bases its pointers at zero, because the
pointers in one are offsets into the file rather than addresses — which is what
lets a database here reach 64 KiB where a classic Spectrum one stops at 31744.
The interpreter refuses a Spectrum database outright, with `E4` on a cyan bar.

That nibble is **provisional**. It is what the `nextdaad` branch of the DRC
fork proposes, free after the ZX81 took `0x08`, and the mainline compiler has
no target of this name. If a different value is allocated, one constant moves
on each side — `nextdaad.inc:210` says as much about its own.

## There is no container

A folder is the format. The interpreter opens `GAME.DDB` and every asset by
**relative** name, so there is nothing for a tape or a disk image to be, and
`qpack` says so by name if you ask for one.

What comes out is one folder a part, with one thing in it to launch:

```text
dist/AO1/
    AO1.NEX          the interpreter, under the adventure's name
    DATA/            everything else: the database, the drawings, the font
```

Copy the contents of `dist/` to the root of a card and each part gets its own
folder. **Nothing is told where `DATA` is**: `ddb_load_boot` opens `GAME.DDB`
in the folder it started in, and only when that fails does it walk into `DATA`
and try again — so the chdir sticks and every asset after it is read from in
there. Which is also why the flat layout the kit wrote until v0.12 still runs,
and why nothing in the database says which of the two it is.

Which also means nothing is ever left behind. A Spectrum tape runs out of
memory and a +3 disk runs out of sectors, and both make the packager choose
what to drop; a card has neither limit. The one ceiling is the database's own
64 KiB, and the compiler is what enforces it.

| | Part 1 | Part 2 |
|---|---|---|
| Illustrations | 29 of 29 | 55 of 55 |
| Files under `DATA` | 32 | 57 |
| Size | 348 KiB | 544 KiB |

## Eighty columns, and a picture that chooses its own place

A NEXTDAAD screen is **80 columns by 32 rows**. It is not a bitmap the
interpreter draws into: it is the Next's hardware tilemap, on its own layer,
with its own fixed palette — so there is only ever this one size, and no
artwork can recolour the prose however extreme its palette. That last part is
the whole reason the sixteen reserved inks of the PC and of DAAD READY's Next
are absent here. All 255 colours belong to the drawing.

What does not move is the picture. On the PCW the drawing floats inside
whatever window is current, so that tree has to open a graphics window and set
it to the picture's rectangle before every `PICTURE`. Here the interpreter puts
a 256-wide `.NXI` in **rows 4 to 27 and columns 8 to 71** and nowhere else,
pinned to the top of it, and what the drawing does not fill stays the border
colour. So this tree keeps the +3 Extended structure unchanged and only moves
numbers:

```text
rows 0-3    ░░░░░░░░░░░ border ░░░░░░░░░░░
rows 4-15   ░░ [ 256 x 96 drawing ] ░░
rows 16-27  ░░ text: WINAT 18 8 / WINSIZE 10 64 ░░
rows 28-31  ░░░░░░░░░░░ border ░░░░░░░░░░░
            ^cols 0-7              ^cols 72-79
```

The arithmetic is the inset and nothing else. A cell is four picture pixels
across and eight down, so the paper area is 24 rows exactly as the Spectrum's
is, and every row moves by four and every column by eight. The drawings are 96
pixels tall, which is twelve rows, so the text window starts at row 18 and runs
to 27.

The boxes were moved rather than rewritten, because a `PRINTAT` is relative to
the window it sits in: centring the credits meant moving window 5 to column 22
— eight plus half of sixty-four less thirty-six — and leaving the nine
`PRINTAT`s inside it alone. The same for the two menus in the second part.

Three things were measured rather than offset, because they print on a window
nobody ever sized: the question the adventure asks before it starts, the end
screen's three lines, and the object list of table 19. The last of those asked
for `WINSIZE 24 127` — the old idiom of asking for more than the screen holds
and letting the interpreter clamp — and here it says what it means.

## The drawings

La Aventura Original never had a Next release, so these come from the Amiga's,
and that is the one pairing in this project where the artwork is not what runs
out. The Amiga draws sixteen colours from a palette of its own per picture
where the PC's CGA has four for the whole screen; the Next draws 256 from 512.
So the colour comes across whole and there is room to spare.

`script/amigapcx` does the conversion:

```sh
go run ./script/amigapcx work/decomp/ao/amiga/part1/gfx part1/gfx/scr
```

It needs `work/`, so a fresh checkout does not run it: what the tree carries is
the PCX files it produced.

**One drawing per location, not per picture.** `PICTURE @38` uses flag 38, the
player's location, as the picture number, so a drawing serving three locations
is written three times under three names. There is no index here mapping
numbers to places — the interpreter builds a filename out of the number and
opens that — so the deduplication the CPC and the 128K get is not something
this format can express, any more than the +3, the PCW or the PC can.

Twenty-eight of the first part's locations have one and fifty-four of the
second's, and each part carries the skull as well — see below. What the
converter leaves out is a sixteen-by-sixteen grey square per part, which is
reserved space in the Amiga's engine and not a drawing. The generic — the
"Aventuras AD" logo between the trees — needed no special handling: the Amiga
index already puts it on locations 17 and 27 in the first part and on eight in
the second including 95, which are exactly the numbers table 3 paints with
`PICTURE 27` and `PICTURE 95`.

## Two surfaces, not one screen, and what that cost

Everything in this section was found by playing the thing. None of it is
visible in the source, and all of it is the same root: **on this machine text
and pictures are two separate layers**, where on every other machine DAAD
targets they are one screen.

**`CLS` does not wipe the picture.** It clears text and nothing else;
`DISPLAY n` with a non-zero value is what clears Layer 2
([platform-notes.md](../../../../work/NextDAAD/manual/platform-notes.md)). The
game loop's `CLS` meant "wipe the screen" on a Spectrum, so here it leaves the
last location's drawing sitting under the new turn's text — and after a death
or a restart, where nothing redraws, the old picture stays and the opening
question prints on top of it. The loop carries a `DISPLAY 1` beside its `CLS`
now, which is the same sentence the Spectrum's `CLS` was.

**Flag 40 had to be set by hand in nine places.** It is how the 1989 Spectrum
interpreter told the adventure that this location had a drawing; it set the
flag itself, so neither adventure ever writes it and both only read it. La
Aventura Original paints its generic — picture 27, the AD logo between the
trees — on `ZERO 40`. The game loop sets it after `PICTURE @38`, but the nine
places that draw a picture **by number** did not, so the generic came along
behind and painted over them: the grate at location 26 drew and was wiped, and
so did the credits. The nine are the ones whose table reaches a `ZERO 40` entry
after them; the PCW tree picked the same nine for the same reason.

**`PRINTAT` is relative to its window**, and that is worth saying because the
natural guess is wrong twice over. The condact's own source says so —
`h_printat ; 99: line B, col C inside the window`, `src/overlay0.asm:1682`, and
it clamps to the window's height and width. So the boxes moved and the
`PRINTAT`s inside them did not; what did move is the handful that print into a
window nobody ever sized, and those moved because the *window* was given the
paper area, not because their numbers were offset. One mechanism, not two.

## Two drawings this tree does not ask for, and one it does

The eight-bit editions draw a frame round the credits — picture 44 — and a
cover over the access code of the second part — picture 1. Neither number is a
location, so the Amiga archive these drawings come from has neither, and the
`PICTURE` that asked for them was a **condition** that failed every turn at
those two screens.

It cost more than the drawing at first. The nine messages that name Samudio,
González and Marqués sat in the same entry as the `PICTURE 44`, so none of them
printed and nothing said why; splitting the entry got them back. What splitting
could not do is make the drawing appear, and here it never could: a NEXTDAAD
picture is the **96 rows above the text**, and 44 is 256 by 176 — a border
drawn round a screen of text on a machine that prints the credits inside it.
On this layout the credits print below the picture area, so there is nothing
for a frame to go round.

So neither is asked for. The entries say what they do: the credits print, and
the second part's keeps the `SET 255` that was the only thing in it still
doing any work. Nothing is lost that this machine could have shown, and the
tree stops failing a condition it was never going to pass.

**The skull is the other way round.** The Amiga has one, 80 by 88 pixels, and
its index files it under location 200 — a place nobody walks to, which is why
`script/amigapcx` dropped it at first and why `PICTURE @38` would never ask for
it. The death screen asks for it by hand instead, in an entry of its own so
that a missing drawing cannot take the turn report down with it. The Spectrum
edition these sources come from had no such picture, so this is the one place
where an Amiga tree is richer than the text it was built from.

## The title screen

The interpreter puts up `DAAD.NXI` or `DAAD.NX2` at boot, over the theme music,
without a condact asking it to. This tree's is the Amiga edition's own, signed
J. A. Darder, and it is the one picture here that goes in completely untouched:
it is **320 by 200**, which is a NEXTDAAD picture of the full-screen shape —
edge to edge, no inset, no border — and 200 rows is inside the 256 that shape
allows. Nothing is centred, nothing is cropped, and all sixteen of its colours
survive on a machine that draws 256.

It is not in the picture archive, so it is a second run of the converter, the
way the PC tree's cover is:

```sh
go run ./script/amigapcx work/decomp/ao/amiga/part1/gfx/png/scr.png part1/gfx
```

Only the first part has one. The 1989 second disks carried no cover, the
decompiler finds none for part two, and neither the PCW tree nor the PC one
carries one there either.

## What is not done

**Not run on a real Next.** Both parts have been played under ZEsarUX with
`--machine tbblue`, which serves a folder over esxDOS: the interpreter boots,
reads `GAME.DDB`, draws the `.NXI`s in colour where this says it draws them,
wraps its text at sixty-four columns under them, and takes input. The credits
box, the intro, the first location and the second part's access-code screen
were all looked at. Hardware is another matter, and so is CSpect, which
NextDAAD ships to test itself with.

```sh
work/tools/zesarux.app/Contents/MacOS/zesarux \
    --noconfigfile --machine tbblue --realvideo --tbblue-fast-boot-mode \
    --enable-esxdos-handler --esxdos-root-dir /absolute/path/to/dist/AO1 \
    --nosplash --quickexit \
    /absolute/path/to/dist/AO1/AO1.NEX
```

Absolute paths, both of them. `make run` builds and does exactly this, asking
which part to play or taking it: `make run PART=2`.

**What that emulator cannot show you is quitting.** `FIN`, `S`, `N` — or a
death answered with `N` — ends in `h_end`'s exit arm, which silences the audio,
asks for a soft reset with `nextreg 2, 1` and parks on `jr $`. On a real Next
that hands control back to NextZXOS, which reloads the `.nex`; the interpreter
says as much about its own code, `src/errors.asm:106-108`. Under ZEsarUX served
by `--enable-esxdos-handler` there is no NextZXOS to hand back to — the handler
is a trap shim over a host directory, not an operating system — so the reset
lands in a bare ROM behind the Layer 2 picture the game left up, and it reads
as a hang. It is not one: confirmed working on hardware. The same thing happens
with and without `--tbblue-fast-boot-mode`.

**The pictures go in ZX0**, which is `qpack --compress` and is in this tree's
`Makefile`. Each one is packed on its own and named for its shape — `NNN.NXZ`
here, `DAAD.N2Z` for the title, the three-letter synonyms the interpreter
probes before it looks for a raw file:

| | raw | ZX0 |
|---|---|---|
| Part 1, 29 drawings and the title | 772 KiB | **165 KiB** |
| The whole folder | 996 KiB | 348 KiB |

**It is still one file a picture.** Compression makes each one smaller and
nothing here bundles them: `PICTURE n` builds a filename out of the number and
opens it, so there is no archive for them to go into. The folder has the same
count of files either way.

**It is a different ZX0 from every other machine here**, and that is what the
first two attempts got wrong. Saukas' compressor takes an `invert_mode` and the
two modes are two formats, differing in two runs of bits: a new offset's high
half, and the end marker. The Spectrum and Amstrad interpreters here read the
inverted one — their decoder builds the offset's high half by counting up from
`0xFE`, so it wants those bits complemented. NextDAAD reads the plain value and
negates it afterwards (`zx0_elias`, then `xor a / sub c`), so it wants the
other. `zx0.CompressClassic` is what writes it.

Hand either decoder the other's stream and it reads a few hundred bytes and
then walks off the end. On a Next that is a picture that never appears, with
nothing on screen to say why — which is exactly what the first card did, every
drawing missing and the title with them.

What made it take two tries is a name. The comparison harness called the
inverted mode "classic", on the grounds that the reference pipeline passes it;
NextDAAD's depacker asks in capitals for "ZX0 CLASSIC (v1)", which reads like
the same thing and is the other one. The constants are named for **which
decoder reads them** now.

The harness could not have caught it either, and that was the deeper problem:
it checked that our decoder read Saukas' streams and that ours read our own,
which is circular. It now requires our output to be **byte-identical** to his,
in both modes, over all 1450 blocks the examples carry.

**One part per folder, not NextDAAD's own multipart.** This interpreter
switches databases at run time with `EXTERN n 4`, carrying the flags and the
object locations across, and shadows each part's assets under `PART2\` and up.
What this tree does instead is what the +3, the PCW and the PC trees do: two
releases, because the second part of La Aventura Original asks for an access
code and was a second disk in 1989.

**No sound, no mouse, no video.** All three are the interpreter's and none is
the adventure's: La Aventura Original has no `BEEP` in it, and sets no `INK`,
`PAPER` or `BORDER` anywhere either — which is why this tree says nothing about
colour and the surround is whatever the interpreter defaults to.

**The object glyphs do not draw, and that one is the interpreter's.** Every
object text here ends in a pair of drawn glyphs — `Una botella#f#g&'#t` is a
bottle lying on its side, out of glyphs 166 and 167 — and they come out as a
literal `&` and `'`.

The database is right: `#g` compiles to `$0E` and `#t` to `$0F`, which are
exactly the GFX-on and GFX-off bytes `prn_decoded` dispatches
(`src/print.asm:48-51`), and `udg.chr` carries the two glyphs where they
belong. What goes wrong is below that. `prn_char` (`src/print.asm:95`) buffers
printable characters into `wrapBuf` so that whole words wrap together, and
flushes on a space or at the end of the text. The two escapes are handled in
`prn_decoded` and **return without touching the buffer** — so `&` and `'` go
into the buffer, `$0F` clears `chsGfx`, and the flush that finally renders them
reads `chsGfx` as zero and prints glyphs 38 and 39.

`chsGfx` is sampled when the buffer is emptied rather than when a character
enters it. There is no workaround from the source short of writing characters
160 to 255 literally into every object text, which would take this tree's text
away from the other six. It is upstream's to fix and the fix is small.

**And the confirmation question has no cursor.** "¿Hace otra partidita?" after
a death, and the `QUIT` prompt beside it, print the question and then wait on a
blank line: `confirm` (`src/overlay0.asm:2030`) prints the system message, does
a newline and goes straight into `confirm_read`, with neither the `>` the
ordinary input line shows nor a block cursor. The interpreter is reading a
line — that part is deliberate and measured against the 1989 one — but nothing
on screen says so, so a game that is waiting looks like a game that has hung.
Four frames four tenths of a second apart show no cursor at all. Also
upstream's, and also small.
