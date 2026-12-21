# La Aventura Original — macOS

The PC tree, played by **ADP** instead of by a DOS interpreter. It is the only
release here that runs on the machine you are reading this on.

This is one of three trees under `Desktop/`, one per system: the parent here
is the family and the child is the system, the same as everywhere else in
`examples/AO`. They differ in one line of their Makefiles — the format
`qpack` is asked for, `macos` in this one — and what it writes is ADP.app, a bundle
with the files it opens beside it.


```sh
make dist    # one release per system per part, in dist/
make run     # one of them built and started on this machine
make qrun    # one part compiled and played in qrun, no ADP
make clean
```

or, without make:

```sh
qdaad compile -i part1/game.sce -o tmp/build-part1 -f build -m pc -s vga256 -v 3 --part 1
qpack -f win,macos,linux -o dist/AO1 --name AO1 tmp/build-part1
```

ADP is a separate project, by José Luis Cebrián at
<https://github.com/jlcebrian/ADP>. It is one player for every machine DAAD
targeted, it reads its system messages out of the database rather than carrying
them, and DAAD READY ships built binaries of it: **BETA0.3** is what is built
into `qpack`, and refreshing it is a job somebody has to do by hand.

## Running one

`make run` starts the release for the system it is standing on, asking which
part to play or taking it: `make run PART=2`. It is the one tree here with no
emulator in front of it, so that is the whole of what running means.

On Linux it is an **AppDir**, which is what an AppImage is built from, so there
are two ways:

```sh
sh dist/AO1-linux/RUN_ON_LINUX.sh                # play it as it is
sh dist/AO1-linux/BUILD_APPIMAGE_ON_LINUX.sh     # make it one file
```

The first runs `AppDir/AppRun`, which works out where it is and starts the
player in `usr/share/daad-ready/game`. The second needs `appimagetool` beside
it or on the PATH, and says so when it finds neither.

On Windows, `AO1.EXE` in `dist\AO1-win`.

On macOS, **run the script first**:

```sh
cd dist/AO1-macos && bash OPEN_ON_MAC.command
```

It clears the quarantine flag, puts the executable bit back and opens the
bundle. A bundle that arrives as a download carries that flag and macOS will not
open it until somebody clears it, and a bundle that arrives in a zip has often
lost the bit. The script is DAAD READY's own, line for line.

The macOS bundle is **arm64 only**. The universal build in the kit is the older
0.2d, so an Intel Mac is not served by this one.

## What is in this tree

Everything it is built from, like every other tree here. The tables and the
charset started as the PC's, the drawings as the Atari ST's and the cover as
the Amiga's, and all of them are copies: nothing in this directory reaches into
another machine's.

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

## The font is the adventure's drawings

The charset comes from `../PC`, and it is not a font. `udg.chr` redefines 145
glyphs of the 256, and **118 of the upper bank carry ink**: they are the
drawings DAAD stamps into running text. `#g` switches to glyphs 128–255 and
`#t` switches back, so an object described as `"Una botella#f#g&'#t"` prints
glyphs 166 and 167 — the body and the neck of a bottle.

That makes it not interchangeable with the built-in proportional `PC.FNT`,
however much better that lays the title screen out. ADP reads a `.FNT` before
a `.CHR`, so a release carrying the proportional one prints 118 letters where
the drawings should be: the bottle comes out `ßÉi`. Measured, after trying it.

The cost is the title screen, and it is paid in `part1/processes.sce` rather
than in a font. See below.

## The title screen

It had two things wrong with it and both are fixed in `../PC`, which is where
they belonged: the `PICTURE` of a frame no 68000 edition has was abandoning the
credits, and the window was too narrow for them. See
`docs/plan/plan-title-credits.md`.

This tree carried a copy of `processes.sce` for a while because those three
machines were closed and the shared file was not ours to touch. The copy is
gone.

## Handing one over

```sh
qpack -f win,macos,linux --tar -o dist/AO1 --name AO1 tmp/build-part1
```

One invocation writes all three, and that is not only shorter: **they carry the
same archive**, byte for byte, so asked for together the pictures go through the
ZX0 coder once instead of three times. It is most of what this tree costs — the
two parts took 23 minutes of a CI run the other way and take under two now.
With a list, `--output` takes the format as a suffix.

`--tar` writes `AO1-macos.tar.gz` and its two siblings beside the releases, under a folder of its own
so that unpacking gives a directory rather than a handful of loose files. It is
the one format here that carries a **permission**, which is why it matters on
macOS: a bundle whose `Contents/MacOS/ADP` arrives without its executable bit
does not open, and a zip does not always keep it. DAAD READY writes one for the
same reason.

The timestamp inside is fixed, so two builds of one adventure give the same
archive.

## Sound

The archive can carry **samples** beside the drawings, and a source says where
they are:

```text
; qdaad: sounds=gfx/wav
```

One WAV per slot, named by its number — `100.wav` — and mono PCM at 8 or 16
bits. Stereo is refused rather than mixed down, which is the reference's answer
too.

They share the drawings' numbering because the interpreter does. A sample is
played by pointing `PICTURE` at its own slot, which **succeeds** where it would
have drawn (ddb_run.cpp:3954), and then asking for it:

```text
PICTURE 100
SFX 0 255
```

So a slot holds a drawing or a sound and never both, and a build that tries is
an error rather than a drawing that goes missing.

The player has eight sample rates — 5, 7, 9.5, 15, 20, 30, 44.1 and 48 kHz —
and nothing here resamples: a file recorded at another rate is filed under the
nearest and plays that much slower or faster. The packager says so when it
happens, because the only other sign is that the sound is wrong.

La Aventura Original has no samples — no edition of 1989 had digital sound —
so this tree carries none. What holds the format up is `make compare-dmg`,
which builds one into the archive and compares it with ADP's own `dmg`.

## What a release is made of

ADP finds everything for itself. It enumerates the folder it starts in, takes
the first file that reads as a database, and builds every other name from that
one — so there is one name to choose and the rest follow it:

```text
AO1.EXE   the player (AO1 on Linux, AO1.app/Contents/MacOS/ADP on macOS)
AO1.DDB   the database, little-endian and word-aligned
AO1.DAT   the archive of illustrations
AO1.CHR   the charset, 2176 bytes: an AMSDOS header and the 256 glyphs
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
