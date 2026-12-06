# La Aventura Original — Windows, macOS and Linux

The PC tree, played by **ADP** instead of by a DOS interpreter. It is the only
release here that runs on the machine you are reading this on.

```sh
make dist    # one release per system per part, in dist/
make clean
```

or, without make:

```sh
qdaad compile -i part1/game.sce -o tmp/build-part1 -f build -m pc -s vga256 -v 3 --part 1
qpack -f win   -o dist/win/AO1   --name AO1 tmp/build-part1
qpack -f macos -o dist/macos/AO1 --name AO1 tmp/build-part1
qpack -f linux -o dist/linux/AO1 --name AO1 tmp/build-part1
```

ADP is a separate project, by José Luis Cebrián at
<https://github.com/jlcebrian/ADP>. It is one player for every machine DAAD
targeted, it reads its system messages out of the database rather than carrying
them, and DAAD READY ships built binaries of it: **BETA0.3** is what is built
into `qpack`, and refreshing it is a job somebody has to do by hand.

## Running one

On Linux, the player and the game are in the same folder and either will do:

```sh
cd dist/linux/AO1 && ./AO1
./dist/linux/AO1/AO1 dist/linux/AO1       # or name the folder
```

On Windows, `AO1.EXE` in `dist\win\AO1`.

On macOS, **run the script first**:

```sh
cd dist/macos/AO1 && bash OPEN_ON_MAC.command
```

It clears the quarantine flag, puts the executable bit back and opens the
bundle. A bundle that arrives as a download carries that flag and macOS will not
open it until somebody clears it, and a bundle that arrives in a zip has often
lost the bit. The script is DAAD READY's own, line for line.

The macOS bundle is **arm64 only**. The universal build in the kit is the older
0.2d, so an Intel Mac is not served by this one.

## What is in this tree

Two `.sce` and no assets at all, which makes it the thinnest tree here: the
tables and the text are included from `../PC`, the drawings come from
`../Atari/ST` and the cover from `../Amiga`.

The text is the PC's because a desktop release **is** a PC build: all three of
DAAD READY's desktop BATs compile `pc vga256`, the same as its PC one, so the
screen is 53 columns by 25 rows and every window number in that tree is already
measured for it.

The drawings are not the PC's, and that is the one decision this tree makes.
The PC edition of 1989 was drawn in the **four colours of CGA mode 4** and the
68000 editions in sixteen, and this is the only release of the three that has
256 to spend. So it takes the Atari tree's, which are the Amiga's — the two
editions carry the same artwork to the byte — and the Amiga's cover with them,
which is the same picture as the Atari's quantised for four bits a component
instead of three.

And there is **no `--lines` here**, which is the PC tree's answer and not the
Atari's. IMGLINES crops every drawing in a build to one height, and one height
is the wrong number for an adventure of 1989: these rooms run from 84 lines to
144, so a single number either cuts the tall ones off or pads the short ones out
to it. Without it, each drawing is as tall as it is — and `as tall as
it is` means the drawing and not the canvas, because the packager cuts a picture
down to its own last row with something in it, the way the Spectrum's have
always been cut. Over this adventure that is 2928 rows against 6000, and the
rows are what the ZX0 coder costs: a release takes 36 seconds to pack rather
than four and a half minutes.

## The font, and the title screen

No charset is declared here either, and that is the other thing this tree does
not take from `../PC`. That one passes the Spectrum's `AD8x6.CHR`, six pixels to
every glyph — and this adventure's title screen was never laid out for a fixed
width. Its credits go in with `PRINTAT`: "Dirección: Andrés Samudio" at column
17 of a window 27 columns wide, which leaves ten columns for twenty-five
characters. Proportional letters fit in 162 pixels and square ones do not, so
every line broke in the middle and the last fell out of the frame.

So the font is the built-in **`PC.FNT`**, the one proportional font DAAD has and
the one all three of DAAD READY's desktop BATs copy before they look at anything
else. `qpack` still honours a charset a source declares; this source declares
none.

Those credits took some finding, because on this machine and on the Atari and
the Amiga they were not printing at all. The entry that draws them opened with
`PICTURE 44` — the frame the PC and the eight-bit editions put behind them — and
in version 3 `PICTURE` is a condition, so a drawing that is not there abandoned
the rest of the entry and the ten messages in it. No 68000 edition has that
frame and the PC's is four colours of CGA, which would sit badly here. The
`PICTURE` is in an entry of its own now, the same guard the death screen needed,
and the credits print unframed.

## What a release is made of

ADP finds everything for itself. It enumerates the folder it starts in, takes
the first file that reads as a database, and builds every other name from that
one — so there is one name to choose and the rest follow it:

```text
AO1.EXE   the player (AO1 on Linux, AO1.app/Contents/MacOS/ADP on macOS)
AO1.DDB   the database, little-endian and word-aligned
AO1.DAT   the archive of illustrations
AO1.FNT   the font, proportional: a width for each of 256 glyphs
AO1.PCX   the cover, copied rather than converted
```

On macOS all of those but the script live in `AO1.app/Contents/Resources`,
because that is the folder the player starts in: on that system and no other it
changes into `SDL_GetBasePath()` before it looks for anything.

The cover goes in **as it came**. An 8-bit PCX of 320×200 is what ADP reads and
what every tree here holds, so there is no conversion at all — the one picture
in this project that is copied. Both parts carry it, which the edition did not:
there was one cover and a loader that asked which part you wanted.

## The archive, and the palette

`AO1.DAT` is DAT5 in `PLANAR8`: eight complete bitplanes, 256 colours, which is
the mode all three BATs ask for. Eight planes and not the Amiga's four because
ADP reads the colour mode as the screen it is to open — 320×200 of eight planes
is a VGA and the same of four is a VGA16 — and a VGA16 would throw away 240 of
the palette these drawings carry.

What the kit cannot do, and `qpack` does, is **reserve the bottom of the
palette**. Its BATs pass `-remap=16-255` for exactly that: the drawing moves up
sixteen places so that DAAD's own sixteen inks keep entries 0 to 15, which is
what its text is drawn in. The option is a no-op on art like this. `dmg` refuses
the remap unless the image's palette fits in the range it names, and a PCX
always reports 256 entries however few colours the drawing uses — measured over
these very pictures in all six remap modes it has, and every one comes out
`C:000-255`.

Which matters here and not on the Atari, because these drawings use the *bottom*
of the palette: picture 003 of part one uses colours 0 to 3 and leaves entry 7
black, so text in `INK 7` would be black on black. So the shift is `qpack`'s,
and it is the same arithmetic the PC's `.MSD` files get, held against SCRMAKER
by `make compare-scrmaker`.

The rest of the archive is held against ADP's own `dmg` by `make compare-dmg`:
the header, every entry of the table, and every picture as the reference's own
code decodes it.

## Two parts, two releases

As everywhere else here. The edition of 1989 asked which part you wanted; these
are two folders, and you start the one you want.
