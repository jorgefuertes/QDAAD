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
Sinclair/ZXSpectrum48K/   README.md, part1/, part2/   two tapes, with the texts
                                                      of 1989 and the four
                                                      drawings a tape holds
Sinclair/ZXSpectrum128K/  README.md, part1/, part2/   two tapes, every drawing
                                                      in the banks above 0xC000
Sinclair/+3/              README.md, part1/, part2/   two disks, with the
                                                      16-bit editions' texts
Sinclair/esxDOS/          README.md, part1/, part2/   two card folders, a 48K
                                                      tape and the drawings
                                                      beside it
Sinclair/ZXUno/           README.md, part1/, part2/   two card folders, in
                                                      Timex hicolour
Sinclair/Next/            README.md, part1/, part2/   two card folders, with
                                                      the Amiga edition's
                                                      drawings in 256 colours
Amstrad/CPC6128/          README.md, part1/, part2/   two disks and two tapes,
                                                      with the Amstrad's own
                                                      drawings and font
Amstrad/CPC464/           README.md, part1/, part2/   a 64K tape, nine drawings
Amstrad/PCW/              README.md, part1/, part2/   two disks, with the PC
                                                      edition's drawings as
                                                      monochrome bitmaps
Commodore/C64/            README.md, part1/, part2/   two 1541 disks with a
                                                      cover, the Amstrad's own
                                                      drawings in two inks a cell
Commodore/Plus4/          README.md, part1/, part2/   two 1541 disks, the
                                                      Commodore's own drawings
                                                      in the TED's hues and
                                                      luminances
Commodore/Amiga/          README.md, part1/, part2/   two directories and two
                                                      880K floppies that boot by
                                                      themselves, with its own
                                                      cover
Atari/ST/                 README.md, part1/, part2/   two directories and two
                                                      720K floppies, with the
                                                      Atari edition's own
                                                      drawings
MSX/MSX1/                 README.md, part1/, part2/   two 720K disks and two
                                                      that boot, the Spectrum's
                                                      drawings in a colour a
                                                      scanline
MSX/MSX2/                 README.md, part1/, part2/   two 720K disks, with the
                                                      Atari edition's drawings
                                                      in 256 colours
PC/MSDOS/                 README.md, part1/, part2/   two directories, with the
                                                      PC edition's own drawings
Desktop/Windows/          README.md, part1/, part2/   played by ADP, with the
Desktop/MacOS/                                        PC tree's text and the
Desktop/Linux/                                        68000 editions' drawings
```

The PC tree is the one whose pictures are not borrowed from another machine:
La Aventura Original had a PC release and those are its drawings, in the four
colours of CGA mode 4. Everything else about it is the +3 Extended tree
measured for 53 columns, which is what a proportional six-pixel font makes of
320 pixels.

**One machine, one tree, and the parent is the make.** The 128K tape and the
esxDOS card used to be targets inside the `+3` tree, on the grounds that the
sources would be a copy; they have trees of their own now, which is the rule
the ZX-Uno was given and there is no reason for it to have exceptions. What it
costs is about three megabytes of duplicated art, and what it buys is that
every release is built, measured and checked by the same lists as every other.

The Spectrum's own sources split in two. `ZXSpectrum48K` keeps **the texts of
1989** — that tape is what the edition actually was, four drawings and all —
and the other five Sinclair trees take **the 16-bit editions' long texts**,
because each of them has somewhere to put the drawings that a 48K tape has not.
There used to be a second `+3` tree holding the short texts as well; it
differed from the long one in two tables and nothing else, so it has gone.

The Atari ST tree is the PC's measurement: an ST declares 53 columns by 25
rows, which is the PC's own screen. The drawings are the other thing it has in
common with the PC tree, because they are the Atari edition's own.
`script/scrpcx` reads the decompiler's output for the 1989 Atari archive and
puts every drawing back where its index says it was.

It is also the one machine here with **two** archives of illustrations, which
are not interchangeable. `qpack` writes DAT5, the one ADP reads, because ADP is
the interpreter a release carries; `--classic-archive` writes the one the
Atari's own `DSTEI3.PRG` reads. Hand either interpreter the other's file and it
does not miss a picture, it stops. Both are held against their own reference:
`make compare-img2daad` and `make compare-dmg`.

It plays, drawings and all, and it is the first version 3 database an Atari has
had — with one thing worth knowing first: the adventure opens on an `ANYKEY`, so
a release starts with a cursor in the middle of an empty screen and waits. See
`Atari/ST/README.md` for how to press the key from a script.

The Amiga tree carries **the same drawings as the Atari's, to the byte** — the
decompiler reads both archives and the pictures that come out are identical
files. What it does not share is the cover, which is the same picture quantised
for four bits a component instead of three, one colour in common out of sixteen.
The release is an `.adf` that boots by itself, because an AmigaDOS disk runs a
script and the release carries it.

The three Desktop trees are PC builds — all three of DAAD READY's desktop BATs
compile `pc vga256`, the same as its PC one — so their text and tables are the
PC's. The drawings are not: the PC edition was drawn in the four colours of CGA
mode 4, the 68000 editions in sixteen, and these are the releases with 256 to
spend, so they take the Atari's and the Amiga's cover. They are three trees and
not one because the parent here is the family and the child is the system, the
same as everywhere else; what differs between them is one line of each Makefile,
the format qpack is asked for.

**Every tree holds all of it.** Three of them used to `#include` the PC's
tables and point at another tree's `gfx/scr`, which saved a copy and cost three
machines their death screen the first time somebody edited the PC's for the
PC's own reasons. A tree answers for its own files now, and what that costs is
about three megabytes.

What it gives back for that is the one release here you can play without an
emulator: ADP, built for Windows, macOS and Linux, with the adventure beside it.
The player is a separate project and is not ours — see `Desktop/README.md`,
which also has the one thing about these worth knowing in advance, that the
bottom sixteen entries of every palette are reserved by `qpack` and not by the
reference's own tool, because its way of doing it cannot work on this art.

## What to look at on a new machine

Nine things came out wrong, and none of them failed a test: every one is the
adventure looking wrong rather than the build breaking. The first five are
fixed in the trees that are 53 columns wide — the PC's, and the three that
include it — and the last two are not defects of any tree here at all but of
how a new one is put together, which is why they were found the day an MSX2
was tried. The list stays because the next machine has to be looked at for all
of them.

**1. The prompt was not centred.** The `ANYKEY` of the start screen puts its
cursor with a `PRINTAT`, and the column was 20, which is the middle of forty.
The PC and Atari editions of 1989 say 26, which is the middle of fifty-three,
and that is what the tree says now.

**2. The opening text was not centred, and it wrapped badly.** Its lines are
centred with spaces written into the message, and they were already measured for
fifty-three — "¡LA GRAN CAVERNA!" is seventeen characters behind eighteen
spaces, and (53−17)/2 is eighteen. What was forty was the window it printed in.

**3. The location text did not use the width of the screen.** Same cause, a
third of the screen left as margin. The windows the main loop sets are
fifty-three columns now.

So the three were one measurement in two places: `WINSIZE 25 40` and
`WINSIZE 11 40` in `v3-loop.sce`, and a third `WINSIZE 25 40` in
`processes.sce`, which is the one the opening text prints in and the one that
hid behind the other two.

**4. There was no death screen; the generic drawing came up instead.** What the
player got when the game was over was picture 27, the AD logo between the trees,
which is the stand-in for a location with no drawing of its own. The skull was
in the archive all along — the decompiler files it under location 200 — and what
was missing was the entry that asks for it. The edition of 1989 has one:

```
> _  _  AT 29
        WINDOW 0
        CLS
        PICTURE 200
        WINDOW 1
```

which under version 3 needs a `DISPLAY 0` after the `PICTURE`, and an entry of
its own: a `PICTURE` that finds nothing is a condition that fails, and it would
take the turn report with it.

**And the number is not the same in both editions.** The Amiga, the Atari and
the Next file the skull under 200; the PC files it under the number of the
location it comes up at — 029 in the first part and 092 in the second — and has
no 200 at all. One set of sources serves all four, so the entry names 200 and
on the PC it simply fails, which costs nothing: the entry is its own, and the
loop's `PICTURE @38` has already put 029 up a moment before, because on that
machine the location's number *is* the drawing's. Changing it to 029 was tried
and it took the skull off the three trees that have 200 and not 029.

And the generic drawing flashed before the skull, because the entry that puts
it up fires wherever a location has no picture of its own — which a death
location has not. The second part already guarded its own with a `NOTAT 91`;
the first guarded nothing. Both guard now.

**It is checked by playing**, in `internal/qtest/death_test.go`. The five
commands south are already a script; what it could not ask until now is what
was on the screen, because qrun drew nothing and said nothing about it. It asks
two things of every tree: that a drawing comes up at all, and that it is not
the generic. Both answers are right in two different ways — on a machine whose
edition numbers a drawing by its location the skull is 029 and the loop puts it
up by itself, and on a 16-bit one it is 200 and the entry that names it is the
whole of what draws — so what is asked is the outcome and not the means.

It found two the day it was written. The 464 tree had been given nine drawings
and 029 was not among them, so the AD logotype came up on death; and the PC's
entry had just been changed to name 029 instead of 200, which took the skull
off the three trees built from those sources that have 200 and no 029.

**5. The title screen's credits did not print, and where they did they wrapped.**
Two faults in one entry, and the second hid behind the first.

The entry opens with `PICTURE 44`, which is the frame the credits are printed
inside — and `PICTURE` is a **condition** in version 3. The eight-bit editions
and the PC have that drawing; no 68000 edition does. So on the Atari, the Amiga
and the Next the condact failed and abandoned the rest of the entry: ten
messages and the key that waits for them, gone, and nothing said so. The
`PICTURE` is in an entry of its own now, which is the same guard defect 4
needed, so a missing drawing costs that entry and nothing else.

With them printing, the second fault showed. The window was `WINSIZE 25 27`
where **every other tree in this port says 36** — the Spectrum's three, the
CPC's and the PCW's — and at 27 six of the ten messages did not fit: "(c) 1989
Aventuras AD" is 21 characters starting at column 12, which wants 33. From
column 8, 36 reaches 44 of the 53 this screen has, and all ten fit.

Seen rather than reasoned: the Spectrum's title screen was captured in ZEsarUX
and the CPC's in caprice32, and both come up framed and whole; the Atari, the
Amiga and the PC print all ten messages where they printed none.

**What stops it happening again.** `TestTheExampleTreesAreMeasured`, in
`internal/qtest`, which reads every tree and asks the compiler how wide its
machine is. Two things, and they are the two that are always true: no window
asks for more columns than the machine has, and no line centred by hand is
wider than the widest window or centred for a screen bigger than this one.

It is not a picture of the screen and cannot be. What it does is make the thing
that kept recurring impossible to commit, and it found three more the first time
it ran: the Amstrad's loop asking for the Spectrum's 42 columns on a screen of
40, and a `WINSIZE 24 127` in three second parts — the old idiom of asking for
more than the screen holds and letting the interpreter clamp. All harmless, all
untrue of the machine, and all now the machine's own number.

What it deliberately does not ask is that a line be centred on the *screen*. The
Spectrum's own text of 1989 is centred for about thirty of its forty-two
columns, and that is how the adventure looked.

**6. The three declarations travel together, and two of them fail silently.**
A source names its character set, its drawings and its loading screen:

```text
; qdaad: charset=gfx/chr/udg.chr
; qdaad: images=gfx/scr
; qdaad: loading=gfx/loading.pcx
```

**The first two are checked**, in `internal/qtest/drawings_test.go`: both have
to be declared and both have to lead somewhere. `loading=` is not, because two
trees pass it on the command line and one second part has none on purpose —
but a `loading=` that is written down has to lead somewhere too.

Only the middle one is missed when it is gone. Without `loading=` there is no
title picture and nothing says so. Without `charset=` the build falls back on
the stock AD8x6.CHR and **the objects lose their icons** — the little drawing
after "Una botella" is `#g`, two characters and `#t` in the object's text, and
those two characters live in the upper half of the adventure's own `.chr`. With
the stock set they come out as whatever happens to sit at those codes, which
reads as line noise and looks like a text bug rather than a missing file.

**7. The drawings and the sources are a pair, and so is the loading screen.**
A tree's artwork is numbered the way its own edition numbers it. The Spectrum
has drawings 002, 026, 029, 030 and 044; no 16-bit edition has any of them, and
the 16-bit editions have 200, the death screen, which the Spectrum has not.
Build one tree's sources against another's artwork and the misses are silent:
`PICTURE` is a condition in version 3, so each one that is not there abandons
the rest of its entry. The way it shows is a drawing coming up and then the
generic AD logo painting over it, which is flag 40 never being set — see the
+3 notes for what that flag is and who sets it.

The loading screens differ the same way and more plainly: the PC's is four
colours and the Amiga's and the Atari's are sixteen.

**8. The generic covers a location whose picture is painted under another
number.** This is defect 7's mechanism on its own, and it bites even when every
drawing a tree needs is present, so it is worth checking separately.

Flag 40 is what says "this location has a drawing of its own". The loop does
`CLEAR 40 / PICTURE @38 / DISPLAY 0 / SET 40`, and the `SET` is reached only if
that `PICTURE` found something — a drawing numbered after the *location*. Table
3 then paints the generic wherever `ZERO 40`.

So any location whose picture table 3 paints under a **different** number needs
a drawing of its own number anyway. Without it the location's own picture comes
up correctly and the generic lands on top of it a moment later, which is what it
looks like from the chair: the right drawing, then the wrong one.

Found this way, by eye, on the Commodore: location 3 of part two is the gate,
table 3 paints 107 for it open and 106 for it closed, and there is no drawing
003. Location 26 of part one is the same shape and is saved only because 026
happens to exist.

**9. A drawing the tree has not got, named by a literal `PICTURE`.** The same
mechanism as 7 and 8 and the plainest of the three, because the number is
written in the source: `PICTURE 82` with no 082 in `gfx/scr` abandons its entry,
and those entries go on to do more than draw. In table 11 of part two the rest
of the entry is `MES 96`, `GOTO 92`, `RESTART` — the dragon eats the player and
the player walks on.

**It is checked by the walkthroughs**, which is what makes it a defect that
cannot come back. Every tree's `test` target passes `--images` to `qrun`, so a
`PICTURE` naming a drawing the tree has not got fails there exactly as it does
on a machine, and the walkthrough stops at whatever the abandoned entry was
going to say. The transcript shows `[PICTURE 46 MISSING]` where it happened.
The 48K tape's padlock, which took an emulator and half an afternoon to see,
now fails `EXPECT "candado abierto"` in about a second.

**It is also checked whole**, in `internal/qtest/drawings_test.go`, which asks
of every tree that each literal `PICTURE n` has a drawing — the half a
walkthrough cannot reach, because a walkthrough only visits the rooms it walks
into. **There are no exceptions to it**: a source that names a drawing nothing
can supply is a source to fix. Four trees did, and in each the `PICTURE` is
now commented out with the reason beside it — the line kept, because it records
what another edition draws there, and commented because here it was a condition
that failed every turn at one screen.

- `Atari/ST`, `Amiga` and `Desktop` ask, in the sources of 1989, for the frame
  round the credits and the second part's cover. **Their own archives have
  neither**: 27 illustrations in the first part, serving locations 3 to 28 and
  46, 47, 48, 200 and 255. So the editions of 1989 printed no credits at all —
  the ten messages were in the same entry, after the `PICTURE`.
- `ZXSpectrum/Next` takes the Amiga's drawings and is short of the same two,
  and could not show them anyway: its picture area is the 96 rows above the
  text, and the frame is 256 by 176 drawn round a screen of text.
- `Amstrad/CPC464` has the dragon in its own edition and no room for it on a
  64K tape.

The other half of this is `qpack`, which used to carry what fitted and name the
rest in a line of output. It does not: a drawing that does not fit stops the
build. Which drawings travel is the author's decision, and a release carrying
nine of twenty-eight looks exactly like one carrying them all until somebody
walks into the tenth room.

**It is checked by playing**, in
`internal/qtest/generic_test.go`. Reading the sources for it is guesswork — the
guard may be a `NOTAT` in another entry, the location may paint the generic
itself on purpose, an entry may set flag 40 by hand — so the test plays each
tree's own walkthrough instead and reads the transcript, where every `PICTURE`
says itself. Two of those lines in one turn with the generic second is the
defect, and nothing has to be inferred.

It found one the day it was written: the 48K tree had been given the grate
drawings and not the `NOTAT 3` that goes with them, so 106 and 107 came up and
the generic cave covered them. What the adventure covers on purpose — the three
full-screen pictures of part two, each shown with a key-press and then the room
put back — is a table in that file, named one by one.

The fix, where it bites, is either a `NOTAT n` beside the `NOTAT` already in
the entry that paints the generic, or a drawing of the location's own number so
that the loop's `PICTURE @38` sets flag 40.

**And what still has to be looked at by eye.** A new machine goes in the table
in that test, which is the moment to think about it; then run it and look at the
start screen, the opening text, a location description, an object with an icon,
a death, and a location whose drawing changes with the state of something — the
padlock at the cave door in part one, the gate in part two.

Each tree has a `Makefile` of its own — `dist`, `test`, `run`, `qrun` and
`clean`, run from the tree's own directory, writing into a `dist/` and a `tmp/`
beside the sources — and a README with the commands it stands for. **`run` is
how that looking gets done**: it builds the release and starts it in the
emulator its machine has, asking which part to play or taking it as
`make run PART=2`. Every tree has one. Two want a hand afterwards — the
Desktop's has no emulator in front of it at all, and the PCW's needs `DAAD`
typed at the `A>` once CP/M is up — and each README says so.

`qrun` is the short way round, and it answers for everything on that list but
the screen: it compiles one part and plays it here, in the terminal, with no
packager and no emulator in between. What it has is the parser, the flags, the
process tables and the clock; what it has not is pictures drawn and a character
set, so the five measurement defects above are `run`'s to show and the four
about missing drawings are visible in either — `--images` is passed, so a
`PICTURE` naming a drawing the tree has not got fails here the way it does on a
machine. From the root,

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

## The six trees

Six trees and not one with six destinations, because they do diverge for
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
| On the 48K tape | 11 | 11 |

Most of what a database holds is not scenes. It is the **library**: pieces and
backgrounds that other drawings `CALL`, which on the machine of 1989 saved the
bytes of drawing them twice. We package each drawing already traced with its
calls followed, so the pieces are inside the drawings that use them and nothing
ever asks for one by name — and on a +3, where a drawing is a file and a file
is a name, carrying them was pure cost. The [+3 README](ZXSpectrum/+3/README.md)
has the rule and the test that enforces it.

The one the +3 asks for and does not carry is part two's drawing 4, which is a
piece parked at a location somebody visits. That one is deliberate.

Eleven fit on a tape, so each 48K part carries **every drawing its sources name
by number** and whatever still fitted afterwards. Nothing covers a miss on this
machine: there is no stand-in anywhere any more — the Amstrad had one, and it
went when a drawing that does not fit became an error. The tree carried four and three until defect 9 was
checked, and was short of the padlock, the grate and the dragon.

### The two Amstrads

`Amstrad/CPC` is `+3_Extended` with the Amstrad edition's own drawings and font
decompiled into it — the same text, the Amstrad's pictures. It is a 6128 tree
and nothing else: both the disk and the tape put every drawing in the four
spare banks, which a 464 has not got. See [its README](Amstrad/CPC/README.md).

`Amstrad/CPC464` is that tree for a machine with a cassette and 64K, where the
drawings travel in what is left above the game: nine of the first part's and
five of the second's. It is a tree of its own and not a flag, because the
drawings and the sources are a pair — the one drawing it cannot carry is named
by a literal `PICTURE` in two places, and both are split so that what is lost is
the drawing and not the entry. See [its README](Amstrad/CPC464/README.md).

`Amstrad/PCW` is the same tree laid out for 90 columns by 32 rows, which is
more than twice the Spectrum's width, and it is the one tree whose drawings
come from somewhere else entirely: La Aventura Original never had a PCW
release, so they are converted from the PC edition's. All eighty-six of them
fit, thirty on one disk and fifty-six on the other. See
[its README](Amstrad/PCW/README.md).

### The MSX2

`MSX2` is the extended sources laid out for forty-two columns, and the second
tree whose drawings come from another machine: there was no MSX2 edition
either, so they are converted from the **16-bit editions'** — 320 by 200 in
sixteen colours into a screen 8, which holds 256 at 256 by 212. The converter
is in the tree. All eighty-five fit, with room on both disks for MSX-DOS if a
disk is asked to start on its own.

The interpreter is the one thing here that is not DAAD's: msx2daad, by Natalia
Pujol, which is DAAD written again in C. Two of its differences are in this
tree's source — `MOUSE` taken out, and the inventory written `> I _` — and
[its README](MSX2/README.md) says what they are.

Of the twelve screen modes the compiler accepts for this machine, a release is
screen 8 with a six-pixel font and `qpack` refuses the rest, which is the same
single answer DAAD READY gives.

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
