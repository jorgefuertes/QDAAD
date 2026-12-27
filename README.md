# QDAAD

A Go reimplementation of DAAD, the adventure writing system.

*[Léeme en español](README_ES.md)*

Four tools, and between them a round trip: **read an adventure off the tape it
shipped on in 1989, and write a tape you can play**.

| | |
|---|---|
| `qundaad` | reads a DAAD database — or the disk or tape image holding it — and gives back the source that produced it |
| `qdaad` | compiles that source back into a database |
| `qpack` | packages a build into the tape, disk or files a machine loads |
| `qrun` | plays an adventure here, on the terminal, without an emulator |
| `qserver` | serves a directory of them over SSH, with an account and a saved game apiece |

The round trip is not a claim, it is a target in the Makefile.
`examples/AO/` holds La Aventura Original decompiled, converted from version 1
to version 3, and corrected by hand where the conversion cannot yet manage;
`make example-ao` builds it into every medium the port has — nineteen trees, each
with a Makefile of its own. Part one of
the +3 disk has been played from start to finish in ZEsarUX, and part two as
far as anybody has got. See [its README](examples/AO/README.md).

## What is checked, and against what

Six of these compare our output with the reference tooling's. The reference is
DAAD Reborn by Uto, except for the MSX2's pictures, where it is msx2daad by
Natalia Pujol — see [Thanks](#thanks).

| `make` | | |
|---|---|---|
| `decomp-all` | decompiles every edition and holds them against one another | **38 pairs** |
| `recompile-all` | hands every decompilation to the reference compiler | **66 accepted** |
| `compile-all` | converts every edition to version 3 and compiles it back | **66 compiled, 0 failed** |
| `compare-drf` | reads every source with both front ends and compares what each understood | **70 agree, 0 differ** |
| `compare-drb` | links every source with both back ends and compares the databases and the .XMB | **403 agree, 0 differ** |
| `compare-daadmaker` | packs every source into each of the four Spectrum tapes with both packagers | **252 agree, 0 differ** |
| `compare-scrmaker` | converts the same pictures with the reference converter, for three targets | **14 agree, 0 differ** |
| `compare-imgwizard` | converts the same screens and the same character set with msx2daad's own tools | **6 agree, 0 differ** |
| `compare-zx0` | compresses every screen with Einar Saukas' own ZX0 coder and reads it back | **1450 blocks, 0 differ** |

`compare-drb` covers six targets per source so that the byte order, the
padding, the MSX2's own header byte and the two Commodore base addresses are
all exercised, and
`compare-daadmaker` four tapes — the 48K, the 128K, esxDOS and the ZX-Uno,
which are four interpreters behind the same loader. What the first skips is
what the reference will not link at all; what the second skips is sources in
languages its compiler does not speak, and ones too big for a 48K Spectrum.
`compare-scrmaker` covers three picture formats from the one converter: the
PC's `.MSD`, esxDOS's `.ZX` and the ZX-Uno's `.ZXU`.

**None of the nine runs on a clone.** They all read `work/`, which is the
original games and the reference tooling's own checkouts — gigabytes of
somebody else's, and not in this repository. So they are a thing you run here,
with `work/` in place, and what runs on every push is the rest:

| | |
|---|---|
| `make lint` | the linters and `govulncheck` |
| `make test` | the suite, which says in the run's summary how many tests it skipped for want of `work/` — about seventy |
| `make qtest` | both parts of La Aventura Original played through in two trees, and the xmessages |
| `make example-ao` | every tree's `make dist`: tapes, disks, directories, a `.ST`, an `.adf` and the three desktop releases, kept as artefacts of the run |

The last of those is the one worth having. The pictures are in the repository —
151 screens, the fonts and the loading screens — so a clone builds the same six
files this machine does, and any commit can be fetched and loaded in an
emulator without building it first.

## Releases

`make dist` builds the five tools for six machines and puts each set in one
archive, with a file of checksums beside them:

```text
QDAAD_v1.0.1_Linux_amd64.tar.gz    QDAAD_v1.0.1_Windows_amd64.zip
QDAAD_v1.0.1_Linux_arm64.tar.gz    QDAAD_v1.0.1_Windows_arm64.zip
QDAAD_v1.0.1_OSX_amd64.tar.gz      QDAAD_v1.0.1_checksums.txt
QDAAD_v1.0.1_OSX_arm64.tar.gz
```

```sh
sha256sum -c QDAAD_v1.0.1_checksums.txt   # shasum -a 256 -c on a Mac
```

The version is the tag and nothing else. It names the archive and it is linked
into the four binaries, so `qdaad --version` answers the same thing the
download was called — there is no number written in the source to drift from
it. A build from a tree with no tag says `dev`, which is what it is.

Pushing a tag is what makes a release, and the only thing that does: the
workflow runs `make dist`, refuses to go on if the binaries disagree with the
tag about what they are, and publishes the archives with notes generated from
what changed since the tag before.

`compare-zx0` is the one that does not ask for equal bytes, and the only one
whose reference is not Uto's. Every picture a Spectrum build carries is
compressed with ZX0, and what is required is that **his** streams read back
through **our** decoder. That is the only way to tell a correct reading of the
format from a merely self-consistent one: a round trip cannot, because a coder
and a decoder that misread the same thing agree with each other, and an offset
coded wrongly is not a picture that looks wrong, it is one that walks the
interpreter off into memory. It also settles which of ZX0's two modes the
interpreter reads. His coder's source ships beside the interpreter, so the
oracle is in the checkout; see [internal/zx0](internal/zx0/zx0.go).

Equal bytes are not asked for because two coders for one format are two
programs — but the sizes do now match. The coder chose greedily at first and
this comparison measured what that cost, a tenth over his and a third on the
worst block, so the choosing was rewritten as the same shortest path he uses.
The two tie to the byte over all 1450 blocks, which is reported rather than
required.

## qundaad, the decompiler

```sh
go build -o dist/qundaad cmd/qundaad/qundaad.go

qundaad decompile --input PART1.DDB              --output src/
qundaad decompile --input ORIGINAL.ADF           --output src/
qundaad decompile --input "Aventura Original.dsk" --output src/

# only what can be read, without copies of the original binaries
qundaad decompile --input ORIGINAL.ST --output src/ --no-binaries
```

The input can be the database on its own or **the image of the original disk or
tape**. An image is opened, walked, and every database inside it decompiled into
a directory of its own.

The output is UTF-8, readable and editable today, split one file per section and
joined with `#include` from `game.sce` — which is how the sources of the time
were organised: the 1991 manual warns about the dangers of "including a TOK file
which contains an extra `/TOK`", a warning that only makes sense if splitting
was the normal practice.

**It is source a compiler accepts**, not a listing — and not only ours:
`recompile-all` hands every decompilation to DAAD Reborn Compiler 0.40, and all
66 are accepted once the encoding is put back to ISO-8859-1 and the `/TOK`
section, which version 3 dropped, is left out.

Three of them are accepted and should not be trusted: the process tables of
Cozumel on the Spectrum still cannot be read, and their source says so at the
top. Compiling would give a game, but not that one.

Everything that travelled with the database goes beside the source in `gfx/`,
sorted one directory to the kind of file: `png/` for the pictures, `plot/` for
the drawing listings of the eight-bit editions, `chr/` for the character sets,
and `raw/` for the bytes as they shipped. So each thing is kept **as the binary
it came as and as a PNG**, and the archives of illustrations are cut into their
separate drawings as well, with an index naming which locations use each and in
what palette. `--no-binaries` drops `raw/` and keeps only the conversions, which
halves the space.

### What it works out instead of assuming

A `.DDB` declares almost nothing of what is needed to read it. `qundaad` does not
trust tables indexed by platform — which is how the reference tooling comes to
report a PC database as *little-endian* when it is not — and takes it from the
data itself:

- **Byte order and header size**, by trying all four combinations and keeping the
  one that makes the header describe itself. All four turn up across these five
  adventures.
- **The address it was loaded at**, when the database is not a file but is linked
  into a program or laid straight onto a disk. Its pointers are absolute
  addresses, and the vocabulary gives away where it was all loaded — but only
  *near enough* after the header, since some builds left padding between the
  two, six bytes on the Amstrad PCW and twenty-six in Los Templos Sagrados. So
  every width of padding that has a word at the end of it is tried, and the
  reading that parses decides. That is what turns up 0x100 for the PCW, which
  is where CP/M loads a program.
- **Whether there is a compression table**, which is optional: the CGA build of
  El Jabato was compiled without one.

### The media it opens

`internal/media` reads the container of each machine, because a database is
hardly ever a contiguous run of bytes on the original medium:

| Medium | |
|---|---|
| Amiga `.ADF` | OFS (with a header in every data block) and FFS |
| Atari ST and MSX `.ST`, `.DSK` | FAT12; the MSX files are BLOAD images |
| Commodore `.d64` | CBM DOS, linked sectors — and written as well as read |
| Amstrad and Spectrum `.DSK` | CPCEMU, both the original and extended variants |
| Amstrad CPC, PCW and Spectrum +3 | CP/M, where the disk carries a directory |
| `.TZX` and `.CDT` tapes | all 25 block types of the format |
| Commodore `.TAP` | no: it holds the pulses, not the bytes |

The `.DSK` disks come **two ways, and the container never says which**. Some are
ordinary CP/M volumes: the Amstrad PCW ones name their files outright, and so,
it turns out, does the Spectrum +3 disk of Cozumel. Others were formatted for
the game's own loader and hold nothing but a run of sectors. Reading the
directory is the test — and it has to be a strict one, since a disk of program
and picture data has sectors that pass for a directory if you let them.

Where there is none, the databases are found by signature among the sectors and
made to prove they are one — a header that describes itself, a vocabulary whose
words are words, text tables and connection lists that read, and prose that
reads like prose — before being accepted.

## The pictures and the character sets

A character set is 2176 bytes: a **128-byte AMSDOS header and 256 glyphs of eight
rows**. That the Amstrad header is still on them in the PC edition says where the
tooling came from — Aventuras AD worked on the CPC and the PCW. The letters are
drawn in six of the eight columns; the glyphs from 128 up are not letters but
**shading patterns**, and those do use all eight.

They also confirm the DAAD character set from the bitmaps themselves rather than
from other people's tables: 16 = ª, 17 = ¡, 18 = ¿, 19 = «, 20 = », 21 to 25 =
á é í ó ú, 26 = ñ, 27 = Ñ, 28 = ç, 29 = Ç, 30 = ü, 31 = Ü.

The **loading screens** are drawn four ways: CGA mode 4 with its interleaved
banks, EGA mode 0Dh in four planes, and 68000 Degas — which on the Atari
interleaves the planes a word at a time and on the Amiga keeps each whole,
something the file does not say and has to be taken from the disk it came off.

There are **three compression schemes**, one per generation, and none is a known
format. The PC one came out of the compressor itself: `DMG.EXE`, the graphics
manager that built these archives, still ships with the 1991 release, and the
routine at 0x3b4f of it counts how often each byte value occurs in a picture,
keeps the four commonest, and writes the picture a byte at a time — except that
a byte among those four is followed by a count of how many times it repeats. How
many of the four are treated that way is chosen by trying all four and keeping
whichever came out smallest. Read back, 189 of the 191 compressed pictures
unpack to exactly the size their header implies, having eaten their whole
stream.

The other two are the 68000 ones, and neither yields to any standard scheme: a pixel is four bits, and the header carries **a sixteen-bit
mask saying which colours are followed by a run length**. Because the meaning of
the next four bits depends on the colour just read, no standard scheme fits. It
came from reading the interpreters with `objdump -m m68k` — the routine at
0x20aa of the Atari one for La Aventura Original, and 0x269a for Los Templos
Sagrados.

There are two generations of archive, and nothing in the file says which it is.
The later adventures widened the slot from 44 bytes to 48 and changed where the
pixels are gathered from — a nibble of a longword instead of a bit from each of
four bytes — and their PC editions hold the same archive with the bytes the
other way round. Each shape is tried and the one that adds up is kept: an
archive lays its first picture exactly where its table of slots ends, and only
the right reading puts it there.

### The drawings of the eight-bit editions

The Spanish adventures of 1989 shipped no bitmaps. A drawing there is a program:
a strip of orders an engine runs to trace it, with a flat table of pointers in
the tail of the block saying where each one starts. Nothing marks the block, so
it is found by trying every offset as its end and letting the arrangement accept
or reject it — a table that is ordered, self-terminating and bounded by itself,
a record per drawing that agrees with it to the byte, and then every drawing
having to run to its return exactly where the next one begins.

Both engines are read, and they are the same design twice. The Spectrum's puts
the opcode in the low three bits, traces with the ROM's own `DRAW` and colours
by attribute; **the Amstrad's puts it in bits 1 to 3**, calls the firmware, and
colours with four pens and a palette of 27 inks that each drawing's record sets.
Its block ends at `0x9E00` rather than at the top of memory, because above
`0xC000` is the screen, and its canvas is anchored by a `GRA SET ORIGIN 0,32`
the interpreter does before anything runs — which is what makes the frame every
scene opens with land on the fourteen character rows its record asks for.

Each drawing comes out as a listing, a PNG and the screen as the machine held
it: 6912 bytes for a Spectrum, a mode 1 display and its four inks for an
Amstrad. The whole format is in `docs/DAAD_v2_v3_Research/09-graficos.md` §9.

**1798 pictures** are converted as things stand: character sets, loading screens
and illustrations, on every machine whose databases can be read.

## qdaad and qpack, the other way round

```sh
go build -o dist/qdaad ./cmd/qdaad
go build -o dist/qpack ./cmd/qpack

qdaad compile -i game.sce -o build/ -f build -m zx -s 48k -v 3 --part 1
qpack -f tap -o GAME --name GAME build/      # GAME.tap
```

The two were one command and were split because they are two jobs. Compiling is
about one source and gives a database; packaging is about a **release**, which
is about a machine. `qpack` writes `tap`, `tzx`, `dsk`, `dir` — everything the
machine needs as loose files — `cdt` for an Amstrad tape, `st` and `adf` for the
two 68000 floppies, `d64` for a Commodore one, `win`, `macos` and `linux` for a PC build around ADP that
runs on the machine you are sitting at, and `qrun`, which is a `.qdb`: one file with a
header saying what the adventure is and behind it our own container and the
drawings as PNGs, for the console player.

What goes into a release beyond the database is declared by the source, so the
same build directory packages for any of them:

```text
; qdaad: charset=gfx/chr/udg.chr    the font, which version 3 does not carry
; qdaad: images=gfx/scr             a directory of Spectrum screens
; qdaad: loading=gfx/loading.scr    the picture shown while the rest loads
```

A **48K tape** is one stream: a BASIC loader that moves RAMTOP out of the way,
then the loading screen, the interpreter, the database, the graphics stub and
as many pictures as the memory left will hold. The loader is written rather
than borrowed, and it is the same bytes daadmaker writes, down to a leading
space on one line — which is what makes `compare-daadmaker` mean anything. A
`tzx` is the same blocks wrapped, 46 bytes heavier.

A **128K tape** is that tape with the banks above `0xC000` put to use, and it
is the one release that gets the best of both: a tape to hand out and a disk
machine's room. The four blocks below the window are the 48K's, at the same
addresses, and after them comes one headerless block per bank — headerless
because the BASIC loader does not load them. It loads what lives below
`0xC000` and jumps, and the interpreter reads the rest itself, putting each
block in the bank the index named.

The xmessages go in first, each chunk at the start of its own bank, because the
offset an `XMES` carries is a position in all of them laid end to end: the
interpreter divides by the bank size to find the bank. Then the pictures,
biggest first, into whatever is left of banks 3, 4, 6, 7, then bank 1 after the
512 bytes of RAMSAVE and the 6912-byte picture buffer, then whatever the
database left of bank 0. Which is the whole difference it makes: part two of
the example carries 41 drawings on a tape, where the 48K tape of the same
adventure carries a handful, and it carries xmessages, which a 48K tape cannot
have at all for want of a filesystem.

A picture here is the same file a +3 carries — `SCRMAKER` writes both with one
procedure, five bytes of geometry and the cropped screen as a single ZX0
stream — so there is one picture format for the two machines.

This target was refused for a while on a misreading worth naming. DAAD READY
withdrew a 128K target in version B, and it was the one built around
ZXDAAD128, which it called `EXPERIMENTAL_ZX128K`; the `ZX128K` target itself
stayed and got a new interpreter derived from DAAD's own source. That is
`DS128KE3.BIN`, embedded here, and the trailing 3 is the version it is for.

A **+3 disk** is the files loose, and it is written in the +3's own format
rather than the CPC's DATA one that a CPC disk still gets. The difference is
sixteen bytes in the first sector of track 0 — the disk specification — and the
reason is the byte at +7 of it: how many blocks the directory takes. A DATA
disk has no specification, so the answer is 64 names and there is no arguing
with it; saying four blocks instead of two makes it 128, for two kilobytes of a
disk that has eighty spare. A picture is a file and a file is a name, so for an
adventure with a drawing per location, names are what runs out first.

The specification is La Aventura Original's own, read off its disk, with that
one byte changed. Verified on a +3: the menu loads the disk, a `CAT` lists
every name, and the free space it reports is the arithmetic of the fields that
moved and not of their defaults.

An **esxDOS card** is a folder, and the machine it is for is the 48K again.
esxDOS is not a Spectrum: it is the operating system a DivIDE or a DivMMC
carries, interfaces that give a real Spectrum an SD or CF card, which is why
the target is named after the system rather than after a model. So the release
is the 48K's tape from the interpreter that knows about the card, and beside it
the pictures as `000.ZX` and the rest, and the texts as `0.XMB` — the names are
the interpreter's own, built into it as strings, and the folder is the root of
the card.

The split is the +3's: nothing of the pictures travels in memory, so the index
stays empty and the interpreter opens a file when a `PICTURE` names one. What
it buys is the same thing too — every drawing instead of the four a 48K tape
holds, and xmessages, which a tape machine cannot have at all for want of a
filesystem.

A picture is the plainest of the formats here: seven bytes of geometry and then
the screen with its interleaving undone, uncompressed. A card is fast enough
that DAAD READY's own note on this target is that you will not notice, and
`compare-scrmaker` holds the files against `SCRMAKER`'s own byte for byte, the
same way it does the PC's.

A **ZX-Uno card** is that card again, from a machine that is a Spectrum by
arithmetic rather than by birth: an FPGA that can be one, with the card reader
built in instead of hanging off the expansion port. So the release is the same
shape — the 48K's tape, the pictures beside it, the texts as `0.XMB` — and the
tape is not merely the same shape but the same bytes, which is what
`compare-daadmaker`'s fourth leg says. Only the interpreter differs.

What it does differently is the drawings. It puts the SCLD into Timex hicolour
and turns ULAplus on, so a picture carries a colour for every scanline instead
of one for every cell, and a palette of its own in front of both. The file is
nine bytes of geometry, the sixty-four of that palette, the screen with its
interleaving undone, and then the colours laid out the same way — `.ZXU`, and
`compare-scrmaker`'s third target.

**This art does not use any of it, and the target is here anyway.** Every
drawing in the trees was traced from the vectors of 1989 and has a cell's worth
of colour and no more, so each scanline is given the colour of the cell it
falls in and the screen comes out what a +3 shows: the same pixels, the same
colours, the same clash where the art always had it. The palette emitted is the
interpreter's own sixty-four bytes, read out of it rather than invented,
arranged so that an ordinary attribute renders as an ordinary Spectrum would
render it — which is why the text keeps its colours too. The mode's headroom is
real and waiting for art drawn to use it.

What the machine buys an adventure is the card, and
`examples/AO/Sinclair/ZXUno` is what that is worth. Its sources are the
**16-bit editions' texts**, the long ones, and it carries **every drawing of
the Spectrum release** — 28 and 41 — where the 48K tape of the same long texts
would have had room for none. Nothing of the drawings travels in memory, so the
database has the room to itself: 12.0 KiB and 17.2 KiB, both laid at `0x8400`.
It is an edition no Spectrum of 1989 could hold.

A **CPC disk** is the interpreter, the database and the graphics block glued
into one binary the way MCRF glues them, and it is a 6128 disk: the pictures go
into the four spare banks, compressed, and `--ram 128` says so.

There was a 64K one, which carried them as files the interpreter opened by
name, and it is gone. Nothing compresses a picture on that path — the
interpreter reads one straight into video memory — so a drawing of fourteen
character rows is sixteen kilobytes of a disk with a hundred and seventy-eight,
and nine of La Aventura Original's twenty-eight fit. What the rest cost was not
nineteen drawings: `PICTURE` is a condition in version 3, so each one that was
not there failed it and abandoned the rest of the entry it was in, which is
where the location's own text and the window it is printed in live. A machine
without the memory for the banks loads from tape, which is what a 464 did in
1989.

Asking a CPC release for a loading screen turns it from one file into three —
the loader, the picture and the game — because showing something before the
interpreter starts means a program that runs before it. The loader is a single
page up at the top of memory; it sets the mode and the palette, drops the
picture onto the display and pulls the rest in underneath it, and the one thing
in it that nothing on paper suggests is its first four instructions: `RUN`
enters a binary through MC START PROGRAM, which resets the firmware and takes
AMSDOS's patches with it, so a loader that just opens a file is told to press
PLAY with the disk in the drive. Walking the background ROMs, asking which one
answers to `DISC`, restarting with every ROM on and then initialising that one
by number is what puts it back — and it is the interpreter's own sequence, read
out of it at 0x2458.

A tape loader gets none of that, and the reason is the same sequence read the
other way round. The walk alone brings AMSDOS back on any machine that has a
drive at all, and from then on every file the loader asks for is asked of a
disk that is not there. Left as MC START PROGRAM handed it over, the firmware
is already reading the tape the `RUN` came from, which is the whole of what a
tape needs.

A **CPC tape** is a `cdt`, and it is not the Spectrum's tape wrapped: the
Amstrad has a tape format of its own — a file cut into 2K blocks, each written
as a header record and a data record, each record in segments of 256 with a
CRC-16/CCITT after every one of them. The pulses and the checksum are read off
La Aventura Original's own Amstrad tape.

What it does with the adventure's pictures is the other half. A tape cannot be
asked in any order, so they do not go on it: they go **into memory with the
game**, compressed with ZX0, and two patches of three bytes point the
interpreter at them instead of at a file. A picture comes down to about 1300
bytes that way, and what is free between the end of the game and the
interpreter's graphics block holds a dozen or so of them; the rest are named.
It already asks whether a picture is there before it draws, and already takes
no for an answer, so one that did not fit comes out as no picture rather than
as a crash — and where none fit at all, the asking is taken out of the
interpreter altogether so that the tape never stops for a cassette.

`--ram 128` is where the handful becomes all of them, on a tape as much as on a
disk. A 6128's four spare banks are 64K that the interpreter never touches — it
writes to no port but the PPI's and leaves the gate array's memory
configuration alone from beginning to end — so the pictures go there, one bank
filled after another, and the loader pages each one into the window at 0x4000
as it reads it. The 28 pictures of the first part of La Aventura Original fit
with room over, and the disk is read once and never again. The release will not
run on a 464 or a 664, which is the whole of the price.

A tape with the other 64K carries them the same way. A plain one has only what
is left above the game, which on La Aventura Original is nine drawings of
twenty-eight — and that is an **error** and not a release: `qpack` names the
ones that do not fit and stops. There was a `--generic` for a while that
pointed them at the drawing the adventure already puts up for a location with
no drawing of its own, so that every `PICTURE` succeeded and only the drawing
was lost. It is gone. Which drawings travel is the author's to decide, and a
release carrying nine of twenty-eight looks exactly like one carrying them all
until somebody walks into the tenth room.

A **PCW disk** is the plainest release here, and the reason is that nothing has
to be glued. The other Amstrad runs CP/M, CP/M has files, and the interpreter
opens the ones it wants by name — so there is no loader to write, no block to
lay at an address and no bank to page. Four files go on:

```text
DAAD.COM      the interpreter, which is DPCWISF3.BIN under another name
PARTE001.DDB  the database
PARTE001.CHR  the character set, behind the header SPECFORM leaves on it
PARTE001.DAT  the illustrations, an empty archive where there are none
```

and `0.XMB` beside them when the adventure has texts outside its database,
which is the +3's name for the same thing and the one the interpreter carries
as a file control block at 0x05EA. The disk does not boot: the player starts
CP/M from their own system disk, puts this one in and types `DAAD`.

It is the PCW's own format — sector IDs from 1, one reserved track, and the
disk specification in the first sector of it — and not the CPC's DATA format
the 1989 editions came on. Those are read on a real machine; what will not read
one is the drive JOYCE emulates, which lists the directory and then answers
"error desconocido" for the first file, and does the same to a commercial
release of the period. A disk nobody can load is worth less than the five
kilobytes the reserved track costs.

The sectors are laid round the track 1:2 rather than in order, which every
Amstrad disk in the corpus does. It is not correctness — the controller finds a
sector by its number either way — it is that without it the drive waits a whole
revolution for each one, and a 16 KiB cover is thirty-two of those.

It has been played, on ZEsarUX's PCW 8256 and in JOYCE: both parts, with their
illustrations.

The illustrations are bitmaps rather than the vectors every other eight-bit
edition carries — 512×112 of one bit on a 720×256 screen with no colour. The
format is a run-length scheme with its markers chosen per picture and its rows
written back and forth; it was read off the 1989 disks and checked against the
interpreter, 6656 bytes of bitmap for 6656 matched. See §9.9 of
[09-graficos.md](docs/DAAD_v2_v3_Research/09-graficos.md).

La Aventura Original never had a PCW release to take drawings from, so the
example tree takes the PC edition's: CGA mode 4 is four colours on a bitmap, so
all that is lost is the colour, where the Spectrum's carry one ink per
eight-by-eight cell and the CPC's are vectors. The width doubles and the height
does not, which is what Aventuras AD did — Cozumel shipped on both machines and
its drawings are 256×104 on one and 512×104 on the other.

`script/pcwpic` does the conversion, and it dithers in an ordered two-by-two
tile rather than diffusing the error. It looks like the machine, whose 1989
drawings are regular hatching and not noise — 0xCC and 0x33 one after the other
all down a Cozumel illustration — and it packs, which is the same thing said in
bytes: a run-length scheme lives on bytes that repeat, and the tile's period is
how often they do. The same thirty illustrations come to 150 KiB with the error
diffused, 95 with a four-by-four tile and 78 with this one, which is the
difference between a disk that holds CP/M as well and one that does not.

The cover is a file of its own, `PARTE000.PIC`, 640×200 in the machine's own
cell order, and the interpreter puts it up before anything else without being
asked. It comes from the PC edition's `PART1.SCR`.

One disk per part, and neither boots: the player starts CP/M from their own
system disk, puts one of these in and types `DAAD`. `qpack --boot` will put
CP/M on a disk instead and start the adventure by itself, and it fits on the
first part — but not on the second, whose fifty-six illustrations leave no room
for it, and one rule for both disks is worth more than saving a word of typing.

Between them that is eighty-six illustrations on two 180 KiB disks and none
left behind. Where one would have to be, `qpack` names it rather than dropping
it quietly. The catalogues come out the shape the 1989 ones are: the cover on
the first disk only, which is where Cozumel and Los Templos Sagrados put
theirs.

A **PC release** is not a container at all, and it is the only one here that is
not. Every other target ends in something with a shape — a stream of blocks at
fixed addresses, a disk format with a directory and a specification — because
every other target has to fit an adventure into a machine that has not got room
for it. A PC has a filesystem and megabytes of it, so DAAD's answer is loose
files with the names the interpreter opens, and the whole of the packaging is
putting the right bytes in the right names:

```text
PCDAAD.EXE  the interpreter
DAAD.DDB    the adventure
DAAD.FNT    the character set, with a width for each glyph
DAAD.MSD    the picture shown before anything else
NNN.MSD     a picture
0.XMB       the texts read off disk
PRUEBA.BAT  one line, so there is something obvious to type
```

Those names are not a convention read off a build script. **PCDAAD's own source
is in the checkout** — twenty-nine files of Pascal — so what it opens is read
rather than measured: `DAAD.DDB` is the database it defaults to, `DAAD.FNT` is
tried before `DAAD.CHR`, and a picture is three digits and `.MSD` before it
falls back to `.pcx` and `.VGA`. Reading beats measuring, and this target is
the one place in this project where the whole of the other side was available
to read.

What is not in the release is DOSBox. DAAD READY's PC build carries
`dosbox.exe`, two SDL DLLs and a batch file that runs them, which is a Windows
program for running a DOS program; mount the directory in whatever DOS you have
and type the name.

The character set is the one thing a PC does differently from every other
machine here: **its text is proportional**. A `.FNT` is SINTAC's format and
carries a width for each of the 256 glyphs in its last 2304 bytes, so an `i` is
three pixels and an `m` is six. A source that declares an ordinary eight-bit
2048-byte character set gets it as `DAAD.CHR` instead, and the interpreter gives
every glyph a width of six — which is what the eight-bit machines do anyway.

A picture is a PCX, because that is what DAAD's DOS tooling takes and so what
anybody drawing for it has on disk. It is the one target whose pictures are not
a dump of some video memory, which is why its sources hold `000.pcx` where the
others hold `000.scr`. What goes in the release is `.MSD`, SCRMAKER's own
format: sixteen bytes of geometry, the whole 768-byte palette, and one byte a
pixel with no compression at all — 31504 bytes for a 320×96 drawing, where a
Spectrum fits forty of them in 16 KB. It went on a hard disk and nobody minded.

The part worth knowing about is the palette. DAAD keeps the bottom sixteen
entries for itself, because a PC release picks its inks with the same numbers an
eight-bit one does and `INK 6` has to be yellow. So every pixel of the drawing
moves up sixteen places and its palette moves with it, and the Spectrum's own
sixteen colours take the seats at the bottom. A drawing using the top sixteen
entries has nowhere to move to and is refused rather than wrapped, because a
wrap would paint those pixels in the text colours and look very nearly right.

That shift is what `make compare-scrmaker` is for: it builds SCRMAKER from its
own source, converts the same PCX files, and compares the bytes. Get the shift
wrong and the picture still draws, in the wrong colours, with no error
anywhere.

The same harness covers the esxDOS Spectrum's `.ZX` files, because the same
binary converts them under another platform name. The question there is the
other way round: a `.ZX` has no palette and no compression, and its one
difficulty is that a Spectrum interleaves its pixel rows and the file does not.
A stride read wrong gives a picture that is all there with its eighths
shuffled, so the fixtures are screens whose every byte says where it came from.

And the ZX-Uno's `.ZXU`, which is that difficulty twice — the colours are a
second plane laid out the same way — with the palette in front of both. Its
fixtures are written twice over: the ordinary screen for this packager, and a
12352-byte hicolour one for `SCRMAKER`, carrying its palette inside rather than
beside it, because the branch that reads a palette from a sibling file goes on
to read the image from a handle it has just closed.

What that leg does **not** prove is worth saying. `SCRMAKER` is handed a
hicolour screen and has no idea how one is made from a screen coloured by
cells; neither has the interpreter, which paints what it is given. So it is an
oracle for the file — the header, the block size, where the palette sits, the
de-interleaving of both planes — and not for the expansion rule or for what is
in the palette. Those are this packager's own decisions, pinned in
`internal/pack/zxuno_test.go` against the sixty-four bytes read live out of
both interpreters, and settled in the end by looking at the thing in ZEsarUX.

An **MSX disk** is a 720K floppy of loose files, and the machine is the
surprise of this packager: an MSX of 1985 wrote FAT12 disks, the same ones a PC
wrote, with the same tables and the same eight-and-three names. So there is no
format to work out and nothing of the containers the eight-bit machines need.

Above that container there are two machines, and they share only the disk. The
**MSX of 1985** runs DAAD's own Z80 interpreter, so it has a loader, a graphics
stub and a database laid at `0x0100` the way a Spectrum and an Amstrad do, and
what MSX-DOS runs is `MSXDAAD.COM`: it relocates itself to `0xA500`, reads
`DAAD.MDG` and `DAAD.DDB` to `0x0100` — moving the first up against `0xB000`
afterwards, because there is one buffer and the database wants it — then loads
`DAAD.Z80` to `0xB000` and jumps there.

A drawing is a `.MS2` and the format is written down nowhere: it was read out
of `DMSXIEF3.BIN`, whose picture routine at `0xB1BB` takes one byte of height,
divides it by eight, and then copies that many 256-byte blocks to VRAM `0x0000`
and that many more to `0x2000`. A character row of a SCREEN 2 table *is* 256
bytes, so one block is one row and nothing in the file is coded or counted. It
is the plainest format here and it is the only one that needs no de-interleaving
— a SCREEN 2 keeps a cell's eight bytes together where a Spectrum keeps them
256 apart.

It colours every scanline where a Spectrum colours every cell of eight, so this
art is said exactly: each cell's pair repeated down its rows. What is ours and
has nothing to be held against is **which MSX colour each Spectrum one
becomes** — fifteen colours against eight and a BRIGHT, with two greens and two
reds where the Spectrum has one of each, so the plain eight take the dark
colours and the bright eight the light ones, and plain white becomes grey so
that bright white has somewhere of its own.

There is no byte comparison for any of it, and that is this machine's position
rather than an omission. The one tool that writes a `.MS2` is
`TOOLS\MALUVA\sc2daad.exe`, a PE32 binary with no source, and `SCRMAKER` —
which replaces it for the machines whose interpreters came from DAAD's own
source — has **no MSX target at all**: its list is SPECTRUM, SPECTRUM128, C64,
SPECNEXT, ZXUNO, CPC, PC and SAM, which is exactly why `MSX1.BAT` calls
SC2DAAD where the Spectrum BATs call SCRMAKER. This is the Commodore's position
over again and it is settled the same way: read the format out of the
interpreter, have the test decode what the packager writes with that
interpreter's own arithmetic, and then look at the thing on the machine.

**There is no loading screen, and the loader's own constants say so.** It reads
`DAAD.SC2` to `0xA625` and copies `0x3800` bytes out of it, which wants memory
up to `0xDE2C`; the TPA ends at `0xD606`, measured through the BDOS entry at
`0x0006` under the MSX-DOS this writes. The load runs over the operating system
and the next BDOS call hangs the machine. Both numbers are constants in a binary
we did not build, so nothing fits rather than our picture being too big, and a
release refuses one instead of writing a disk that hangs. The kit treats it as
optional too. Nothing is lost: the title frame is picture 044, a drawing like
any other, and it comes up with its ten credit messages inside it.

The **MSX2** beside it shares none of that above the floppy — the interpreter
is a `.COM`, the adventure is a file beside it, and MSX-DOS finds both by name.

Three numbers and one sector separate it from the Atari's floppy, which the
same writer makes: 112 names in the root where the Atari has 224, `0xF9` as the
media descriptor where a PC writes `0xF0`, and a first sector that belongs to
the machine rather than to MS-DOS. That last one bites. The parameter block an
MSX reads is the one MS-DOS had in 1983 and it ends at byte 29; the fields DOS
added later fall on byte 30, which is where an MSX boot sector keeps the code
that starts the disk. Writing them is writing over what boots it.

The interpreter is not DAAD's either. It is **msx2daad**, by Natalia Pujol,
which is DAAD written again in C — the one `internal/vm` follows condact by
condact — and everything about the release is its own. The pictures especially:
every other machine here is handed pixels, and this one is handed a *recording
of the video chip being told to draw*. An `.IM8` is a V9938 command and then
the pixels that command is to be fed, cut into pieces that fit the engine's
buffer. Two things in it are not guessable and `make compare-imgwizard` is what
pins them: the first pixel does not travel with the others — it is preloaded
into the chip's colour register, and sending it twice moves every row along by
one — and where each piece is cut is decided by a search that shrinks its bite
by a twentieth at a time, so a chunk one pixel out is a file that differs from
there to the end.

The pieces go in **run coding**, which is what the kit's target uses, and that
is a speed decision rather than a size one. The engine reads raw, run coding
and ZX0, and the three were timed on a Philips NMS 8250 over the same drawing,
counting the machine's own jiffies inside the interpreter:

| | read | draw | total |
|---|---|---|---|
| run coding | 0.36 s | 0.26 s | **0.62 s** |
| raw | 0.94 s | 0.12 s | 1.06 s |
| ZX0 | 0.24 s | 4.28 s | 4.52 s |

ZX0 makes much the smallest file — 160 KiB against 257 for the twenty-nine
drawings of part one — and is **seven times slower to draw**, which is the
whole lesson of this target. `unRLE_Data` and `copyCmdData` stream straight
into the chip's data port; `dzx0Data` cannot, because it decompresses into a
hidden strip of video memory and then copies that back out, and the round trip
costs far more than the bytes it saved reading.

The character set is a picture too, because the engine draws text by copying
glyphs out of video memory. It goes in two halves: the first thirty-two rows at
the top of video memory and the other forty at y=256, below anything a screen
212 rows tall can show. What moves the second half down is `GLUE.IM8`, thirteen
bytes of which nine are a chunk that sets an offset and carries no pixels.
Building one means the kit's own three-tool pipeline, reproduced: the glyphs
drawn into a 256 by 72 bitmap with the control codes left out and the two
halves rotated sixteen places in opposite directions, each wrapping into the
row above or below. `compare-imgwizard` holds that bitmap against `chr2png`'s,
pixel for pixel, because two of the kit's three tools no longer run — `scrconv`
is of the PHP 5 era and stops at a static call into a class that is not static.

Plain, the disk is one to read: the player boots their own MSX-DOS and types
`MSX2DAAD`, which is how a PCW release is played off a CP/M disk and for the
same reason — the system is not ours to hand out. `--boot` is the other answer,
and then MSX-DOS, its command interpreter and a startup file go on in front of
the adventure and the first sector gets the code that loads them.

Two condacts of DAAD's 128 stop this interpreter rather than being ignored, and
an adventure written for any other machine can carry them without anybody ever
noticing. `MOUSE` is one and `CALL` the other: msx2daad has neither and puts up
**Game Error 5, "Illegal CondAct"**, where every interpreter of 1989 reads them
and does nothing — which is what `internal/vm` does too, deliberately and on a
list. La Aventura Original has a `MOUSE 2` in the second entry of its opening
process, so a straight port of it stops on this machine after the title text.
Taking the condact out is the port's job and not the packager's: it does
nothing anywhere, and a compiler that silently dropped what a source asked for
would be a worse thing than an error.

One byte of the database is this machine's alone, and it is worth knowing about
because nothing says when it is wrong. Byte 2 of a DAAD header is the null
character of `/CTL` — an underscore, 95, in every database ever made, and read
by no interpreter — so msx2daad took it for the subtarget: which of its six
screens the adventure was built for and how wide its characters are. A database
carrying 95 there is asking for screen 100, and what that looks like is an
interpreter that starts, sets up a screen and goes back to the command line
without a word. `compare-drb` builds for the MSX2 now for that byte alone.

The same byte is why a release here is one screen and not twelve. The compiler
takes all of them, because a database for any of them is a correct database,
but msx2daad builds a binary per screen and the kit ships the one for screen 8
— so a build for screen 5 would come out as screen 8 files with a header asking
for screen 5, which is that same silent return to the command line. `qpack`
refuses it and names the subtarget to compile with. DAAD READY gives the same
single answer and hardcodes it.

[`examples/AO/MSX/MSX2`](examples/AO/MSX/MSX2/README.md) is the tree: the extended
sources laid out for forty-two columns, with the Atari ST edition's drawings
converted by `script/msx2pic` — 320 by 200 in sixteen colours into a screen
that holds 256 — and the `MOUSE` commented where it was. There is no `CALL` in
this adventure to take out.

A **Commodore 64 release** is the one container here that is not built but
**filled**. DAAD READY starts from its own `C64_<LANG>.D64` and writes into it
with VICE's `c1541`, and that template is not a blank disk: it already carries
the 214-byte loader the player types `LOAD"DAAD",8,1` and `SYS 384` for, and
tracks 1-7 and 28-35 are full of another disk's leftovers in blocks the map
says are free. `qpack` does the same and keeps them, because that is what makes
a release comparable to a real one at all — `Barron_C64.d64` and the template it
was made from differ in exactly 236 sectors, and every one of those belongs to a
written file or to the directory.

So `media.D64Write` had to place blocks the way the drive does, and the
allocation is derived from that disk rather than looked up: the first block of a
file goes to the nearest track to the directory, searched outward and
alternating below then above — 17, 19, 16, 20 — and after that the file stays on
its track and skips ten sectors a block, moving one track further out when it
fills. Directory sectors go three apart on track 18, and a scratched slot is
reused: both templates carry a deleted `LS2` where a real release's `APART1`
sits. It predicts all eighteen of Barron's files block for block.

The files are five names and the pictures: `APART1`, the character set spliced
into the kit's own `apart1.prg`; `BPART1`, the adventure behind the two bytes of
load address that are DRB's `-ch`; `EDI` or `SDI`, the interpreter under the
name the loader ends with; the texts as `00`, `01` and so on, with no extension
because a 1541 name has none to give them; and `NNN64` for each drawing.

A release starts with a **BASIC program of its own**, which is the one piece
here that is written rather than converted. The kit has none: the player types
`LOAD"DAAD",8,1` and `SYS 384` and the screen is black for the eighty seconds
the files take off a 1541. This one is named after the release, so it is
`LOAD"AO1",8` and `RUN`, and with `--loading` it puts a cover up first.

That a cover is possible at all is one fact about the memory map: the bitmap
the interpreter uses is at `$E000`, under the KERNAL, and nothing the adventure
loads reaches there — the interpreter is at `$0801`, the database at `$3880`,
`apart1` at `$C3CE`. So a picture put there before the loading starts survives
all of it, and what takes it away is the interpreter drawing its first screen.

The cover is also the one picture on this machine in **multicolour**, 160 by
200 with three inks to a cell. The drawings cannot be: they are painted by the
interpreter's own routine, which reads high resolution only. The cover is put
up by a loader of ours, so the mode is ours — and the Amstrad's presentation
screen needs it, being a painted mode 0 that loses colour in 71% of its cells
at two inks against 33% at four.

Writing that program turned up the two mistakes a generated BASIC makes and
neither of which shows in a listing. `=` and `+` are **tokens**, 0xB2 and 0xAA,
and a line holding the characters instead LISTs exactly right and stops with
?SYNTAX ERROR when it runs. And a LOAD inside a program **restarts the
program**, so a straight list of loads runs its first one for ever; every load
is a stage of its own and `ON A GOTO` picks up where the restart left off.

The drawings are the one place where the interpreter and the reference tooling
**disagree**. `SCRMAKER.PAS` documents two mark bytes and a block-repeat coding;
`dc64ief3.prg` reads one mark and no block repeat, and a second marker would be
eaten as a literal and shift the whole stream. There is no byte comparison to
settle it — the tool that writes these is a Windows binary with no source and
there is not one `NNN64` anywhere in `work/` — so it was settled by building a
picture by hand and looking at it under VICE: a diagonal of solid cells, white
on blue, which is what came out.

[`examples/AO/Commodore/C64`](examples/AO/Commodore/C64/README.md) is the tree:
the Amstrad's sources at forty columns with the Amstrad's own drawings through
`script/c64pic` — mode 1's four inks anywhere on the screen reduced to this
machine's two in every cell of eight by eight, which costs the third ink in 16%
of the cells that have any detail at all. It is the Amstrad's set and not the
prettier sixteen-bit one because **a tree's drawings and its sources are a
pair**: these sources ask for the padlock at the cave door and the frame the
credits are printed inside, and no sixteen-bit set has either. Every drawing in it is the
Amstrad's, the death screen included — that edition numbers it after the
location it belongs to, so the loop puts it up without being asked.

A **Plus/4 disk** is that disk again from a machine that is the Commodore's
twin, and the twinning is not a figure of speech: `dcp4isf3.prg` is
`dc64isf3.prg` assembled at another address. The routine that builds a
picture's filename is the same instructions in the same order on both and
differs in one operand — `lda #$05` there and `lda #$04` here, because the name
is `00064` on one machine and `0004` on the other. So the release follows: the
kit's own `CP4_<LANG>.D64`, a boot loader already on it, and `APART1`,
`BPART1`, `EDIPLUS4` or `SDIPLUS4` and the drawings written into the free
blocks. The database carries the same two-byte Commodore header, from this
machine's `0x7080` rather than the other's `0x3880`.

The drawings are the Commodore's own files and not a second conversion — same
320 by 200, same two inks to a cell — and what differs is how the colour is
said. A TED keeps the **hue** of a cell in one thousand bytes and its
**luminance** in another, so a picture here has three run-coded blocks where
the Commodore's has two. Three things about them are not deducible from
anything and were settled by building a disk and watching it in `xplus4`: the
magic is `04` and not `64`; the hues travel first, to `0x0C00`, and the
luminances second, to `0x0800`, because the other order draws the picture whole
and purple; and **the two blocks pack their nibbles the opposite way round**,
ink high in the colour block and ink low in the luminance one. Packed alike,
the hues come out right and every foreground sits at luminance zero, which over
art whose paper is black is the picture drawn correctly in the dark.

Which TED pair each Commodore colour becomes is arithmetic and not taste: the
nearest of the 128 by distance in RGB, over VICE's own Colodore palettes for
both machines. Rendering one drawing under each comes out indistinguishable.

There is no cover, and that is the chip rather than a gap: a C64 keeps its
bitmap at `0xE000` where nothing the adventure loads reaches it, so a picture
put up first survives the loading; a TED keeps its at `0x2000`, which is the
first thing a drawing writes over.

An **Atari ST release** is loose files again, and the same reasoning gets there
from the other direction: a 68000 machine with a FAT12 floppy and TOS on top of
it has a filesystem, so the release is the names the interpreter opens.

```text
PRUEBA.PRG  the interpreter
PART1.DDB   the adventure, big-endian and aligned to a word
PART1.FNT   the character set, with a width for each glyph
PART1.CH0   or the plain eight-bit one, in a +3DOS header
PART1.DAT   the illustrations, empty where there are none
PART1.XMB   the texts read off disk
```

The interpreter is **ADP**, the newer player, and not the Atari's own
`DSTEI3.PRG`. One binary for both languages — it reads its system messages out
of the database the way NEXTDAAD does — and it is what DAAD READY's
`ATARIST_EXPERIMENTAL.BAT` builds. The classic interpreter is embedded too and
has no release here: it decides its font in the other order and always as a
`.CH0`, so it is a second path rather than a flag on this one.

Two of those files are worth a sentence each. The font goes in under a **+3DOS
header** — the Spectrum's, 128 bytes of it, saying the thing loads at 16384,
which nothing on a 68000 would ever do with it — because SPECFORM is what DAAD
READY passes the font through and the interpreters on this machine are written
to skip what it leaves. And `PART1.DAT` is **not optional**: a release without
one does not start. ADP paints *File not found* on a red bar and the Atari's own
interpreter puts up an empty GEM alert and freezes, which is the CPC's
`BLANK.GRA` and the PCW's `BLANK.DAT` again — except that this one is built
rather than carried, ten bytes of big-endian header and a table of 256 empty
slots.

And there is a floppy: `--format st` writes a **720K FAT12 image**, which is
what an Atari read — the machine took MS-DOS disks whole, which is why there is
a BIOS parameter block in it and no Atari anywhere. The geometry of a 720K disk
is not forced and several shapes all mount; this writes the one ADP's own `dsk`
does, because that is the tool DAAD READY's Atari target makes its images with,
and `make compare-dsk` holds the two against each other byte for byte but for
the date on each file. The date is fixed rather than taken from the clock, so
that two builds of one adventure are the same bytes.

The cover goes in as `PART1.SCR`, a DEGAS Elite screen, and the interpreter puts
it up by itself. It is worth saying how that was got wrong: ADP's Atari video
driver opens `.dat`, `.FNT` and `.ch0` beside the database and nothing else, so
reading it says there is no cover support, and a loader was written — 142 bytes
of 68000 that set the screen, put the picture where `Physbase` said and chained
to the interpreter. ADP finds the cover somewhere else entirely, by counting the
`.scr` files in the directory (`ddb_play.cpp:2344`). Running it without the
loader shows the same screen, and the loader is gone.

```sh
hatari --memsize 1 --machine st --fast-boot 1 \
    --disk-a dist/AO1.st --auto 'A:\AO1.PRG'
```

The drawings go in as PCX, a whole 320×200 screen each, and the archive is
built rather than borrowed. Almost nothing about it is a choice:

- the palette is **collected off the screen** in a fixed order — down the first
  column, then the next, in the order the colours turn up — and then sorted, the
  black to entry 0 and the whitest to entry 15, because the interpreter's
  default ink is 1 and what that paints depends on where the white sits;
- each colour is cut to **four bits a component**, rounding up on bit 3;
- every nibble of the palette is then **rotated one place right**, which is the
  one thing in this format nothing on paper suggests: a Degas palette looks like
  it should hold `xxxxRRRR GGGGBBBB` and holds the low bit of each component
  leading instead, which is how a program written for a three-bit ST goes on
  working on a four-bit STE;
- the pixels are **planar**, four bit planes, regrouped eight pixels at a time;
- and they are **compressed per colour**: a nibble is a colour, a colour whose
  bit is set in a sixteen-bit mask carries a second nibble saying how many more
  pixels of it there are, and whether a colour is worth that is decided one
  colour at a time — two nibbles a run against one nibble a pixel. A picture the
  scheme makes bigger goes in whole, and the top bit of its width says so.

Every one of those is a place to be wrong in a way that still produces a
picture — in the wrong colours, or shifted, or striped — so `make
compare-img2daad` runs the reference converter over the same drawings and
compares the archive byte for byte. It is the fifth of the comparisons and the
one this target rests on: `img2daad.php` is in the checkout with its source, and
its own first line says what it writes is what both of this machine's
interpreters read.

`script/scrpcx` is what puts the drawings there, and this is the one target whose
pictures are not borrowed from another machine: the Atari ST edition of 1989 is
in `work/aventuras`, the decompiler reads its archive, and what comes out goes
back into an archive of the same format for the same machine. Where each one
goes comes from the decompiler's index — `fixed 40,0` under a 240×96 drawing is
the middle of the screen — rather than from a centring rule, because two of them
are not centred.

That archive is not, however, the one a release carries, and finding that out
cost an afternoon with an emulator. **ADP cannot read it on an Atari.** It
panics with *Illegal Instruction* at a program counter of 0x108 — low memory,
nowhere a program is — on an archive built here and on the one inside The Secret
of Barron Wood's own Atari disk alike, and starts only when the archive holds
nothing.

ADP's source says why, and it is in the checkout: `jlcebrian/ADP`, MIT, in
`work/ADP`. Its reader knows the classic signature perfectly well
(`dmg.cpp:1682`) and its own `dmg` tool decodes ours without complaint —
*Version2, big endian*, every picture `ok` — but the Atari build only ever
converts the machine's native word order (`src-atarist/video.cpp:154`) and the
classic path never reaches it. Converting the Barron Wood archive with ADP's own
tool and changing nothing else makes the same binary draw the same title screen.

So a release carries **DAT5**, the other archive, and `--classic-archive` asks
for the first. DAT5 is in some ways the easier of the two: the palette is plain
24-bit RGB with none of the nibble-turning, the pixels are the machine's own
screen layout with no regrouping at all, the table runs from the first picture
to the last instead of always holding 256 slots — and the pixels go in
compressed with **ZX0**, which this project already writes and already checks
against Einar Saukas' own coder.

`make compare-dmg` is what holds it, and it holds a different thing from the
others. The streams are not compared as bytes, for the reason `compare-zx0`
gives: both sides run a shortest path over the same data and two paths of equal
cost are both right — ours came out three bytes under theirs on the first
drawing of the example. So the archive is handed to ADP's own tool twice, once
to decode every entry and once to extract every picture, and the extracted
images are compared against what its own converter produces from the same
pixels. The header and the table *are* compared as bytes.

A release of La Aventura Original plays on an Atari, drawings and all, and it is
the first version 3 database that machine has had: the edition of 1989 is
version 1 and the one DAAD READY built in 2026 is version 2, although its own
`ATARIST.BAT` passes `-v3` to the front end.

One thing about it is worth knowing before you decide something is broken. The
adventure opens with `PRINTAT 11 20` and then `ANYKEY`, so the first thing on
screen is a cursor in the middle of it and nothing else, until somebody presses
a key. Driven from a script, with no window and no keyboard, that looks exactly
like a release that does not work — and it is what sent an afternoon here
through the archive, the database, the font, the window arithmetic, both
interpreters and the memory size before anybody pressed space. Hatari will press
it for you through `--cmd-fifo`; see examples/AO/Atari/ST/README.md.

### The Amiga, which is the Atari with the planes the other way

The second 68000 machine took a day, and most of it went on the disk. Everything
above it was already written: the same big-endian database, the same ADP, the
same DAT5 archive with the same palette and the same ZX0, the same character set
in a +3DOS header. Three names differ — the interpreter has no extension at all,
because what makes a file a program on an Amiga is a bit in its header; the
character set is `PART1.CHR` where the Atari says `.CH0` — and one thing in the
bytes does:

```text
the Atari  four plane words at a time, interleaved: P0 P0 P1 P1 P2 P2 P3 P3
the Amiga  one complete bitmap per plane, the four laid end to end
```

Which is which was measured rather than deduced: a picture whose first sixteen
pixels are the numbers 0 to 15, put through ADP's own `dmg` with
`-mode planar4`, comes back `55 55 / 33 33 / 0f 0f / 00 ff` at forty bytes a row
and ninety-six rows between one plane and the next. `make compare-dmg` runs all
three targets that have one of these archives now, twenty-two comparisons, and
the cover goes in raw — not IFF — which
is what ADP's own comment recommends and what its `scrfile.cpp` can render. Its
palette is **not** nibble-turned, where the Atari's DEGAS file is: the Amiga
reader takes `((c >> 8) & 0x0F) * 0x11` as red, with nothing rotated.

The medium is the day's work. An `.adf` is 880K of AmigaDOS OFS, and OFS is not
a file system that stays out of the way: every data block carries a 24-byte
header before its 488 bytes of payload, a file's blocks are listed in a header
block that chains into extension blocks when there are more than 72 of them, a
directory is a 72-slot hash table whose collisions chain through the entries
themselves, and three different checksums cover the boot block, the ordinary
blocks and nothing else. It is written in `internal/media/adfwrite.go` and read
back by ADP's own `dsk`, which lists the five files and the `s` directory.

The disk **boots by itself**, which the Atari's does not and cannot: an AmigaDOS
volume runs a script when it comes up, so the release carries the one line that
names the interpreter. That is what DAAD READY writes too —
`echo %GAME% > RELEASE\AMIGA\s\startup-sequence` — and it is the whole of the
difference between a disk somebody has to type at and a disk that plays.

A release of La Aventura Original plays on an Amiga with its cover, its
drawings and its parser. The drawings are the Atari tree's, and that is not a
loan: the two editions of 1989 carry the same artwork to the byte, which the
decompiler shows by producing identical files from the two archives. The covers
are not — same picture, quantised for four bits a component instead of three,
one colour in common out of sixteen.

### Windows, macOS and Linux, which are not machines

`--format win`, `--format macos` and `--format linux` write a release that runs
on the computer you are reading this on. The player is **ADP**, the same one the
Atari and the Amiga releases carry, built for a desktop: a separate project by
José Luis Cebrián at `jlcebrian/ADP`, MIT, whose built binaries DAAD READY ships
and whose BETA0.3 is embedded here.

These are formats rather than targets because the machine is already decided. A
desktop release **is a PC build** — all three of the kit's desktop BATs compile
`pc vga256`, the same as its PC one — so `qpack` asks for that and nothing else,
and what the three formats differ in is which binary goes in and what folder it
sits in. Windows and Linux are a folder; macOS is an application bundle, because
the player changes into `SDL_GetBasePath()` before it looks for anything and for
a bundle that is `Contents/Resources`.

Packaging them is mostly naming, because ADP finds its own files: it enumerates
the folder it starts in, takes the first that reads as a database, and builds
every other name from that one. The archive is DAT5 in `PLANAR8` — eight
complete bitplanes, which is the Amiga's order with four more planes, measured
against `dmg` the same way — and the cover is the one picture in this project
that is **copied rather than converted**, because a 320×200 PCX of 256 colours is
what ADP reads and what the PC trees hold.

One thing in there is ours and not the reference's, and it is the reason the text
is legible. DAAD's own sixteen inks have to keep the bottom of the palette, which
is what the kit's `-remap=16-255` asks for — and that option is a no-op on art
like this: `dmg` refuses the remap unless the image's palette fits in the range
it names, and a PCX always reports 256 entries however few colours the drawing
uses. Measured over the pictures of the example in all six remap modes it has:
every one comes out `C:000-255`. These drawings use the bottom of the palette —
picture 003 of part one uses colours 0 to 3 and leaves entry 7 black — so `INK 7`
would be black on black. So `qpack` does the shift itself, with the same
arithmetic the PC's `.MSD` files get, and `compare-dmg` hands `dmg` the shifted
picture so that both sides describe the same drawing.

The drawings are not the PC's, and that is the one choice the example trees
make: the PC edition of 1989 was drawn in the four colours of CGA mode 4 and
the 68000 editions in sixteen, and these are the releases with 256 to spend. So
`examples/AO/Desktop/Windows`, `/MacOS` and `/Linux` take their text from the
PC tree, their drawings from the Atari's — which are the Amiga's — and their
cover from the Amiga's. They are three trees and differ in one line each, the
format `qpack` is asked for, because the parent here is the family and the
child is the system. La Aventura Original plays on this Mac from what it
builds.

Three more things the desktop releases have that the machines do not.
**`--tar`** writes the release as a `.tar.gz` beside itself, which is the one
format here that carries a permission — a macOS bundle whose binary arrives
without its executable bit does not open. **Linux is an AppDir**, the layout an
AppImage is built from, with the `AppRun` that starts the player in the game
folder and a script that turns the lot into one file. And the archive can carry
**samples**: a source names a folder of WAVs with `; qdaad: sounds=`, they take
slots in the same numbering the drawings use, and the adventure plays one by
pointing `PICTURE` at its slot — which succeeds on a sound — and then `SFX`.
`compare-dmg` builds one and holds it against `dmg`, so the count is 22 now.

It is also the one release that carries no IMGLINES. A crop to one height is
wrong for an adventure whose rooms are 96 lines and whose title frame is 176, so
each drawing goes in as tall as it is — and *as tall as it is* means the drawing
and not the canvas, because the packager cuts a picture down to its own last
drawn row the way the Spectrum's have always been cut. Over this adventure that
is 2928 rows against 6000, which is what the ZX0 coder is asked to think about:
36 seconds to pack a release rather than four and a half minutes, for the same
pictures and the whole frame.

## qrun, the interpreter

```sh
go build -o dist/qrun ./cmd/qrun
qpack -f qrun -o GAME tmp/build-part1
qrun -i GAME.qdb
```

It plays a version 3 adventure here, on the terminal, which is how a change to
the compiler gets tried without an emulator in the way.

What it draws is the adventure's own screen and not a scrolling transcript. The
eight windows are the eight: `WINAT`, `WINSIZE`, `CLS`, `PRINTAT`, `TAB`,
`CENTRE`, `SAVEAT`, `BACKAT`, `INK`, `PAPER` and `BORDER` all do what they say,
so the opening of La Aventura Original comes out as its author laid it out —
twelve `PRINTAT`s spread over the screen rather than one run-on sentence. It
is drawn inside a single-line frame, which is there to say where the machine's
screen ends: a terminal is almost never the same size, and without it a
42-column Spectrum adventure on an eighty-column terminal is text that stops in
the middle of nowhere.

The size it asks for is the packaged one and not a number this console picked.
The database header says which machine it was built for, so an adventure built
for a Spectrum wants 44 by 26 and one built for a PCW 92 by 34 — the machine's
own screen and the two columns and two rows the frame costs. Below that it says
so and waits, and a window dragged smaller mid-game puts the warning back until
it is dragged out again.

It opens on its cover where the adventure has one, held for three seconds:
every machine DAAD targets shows that picture while the tape or the disk goes
in, and here the file is open before anything is drawn, so the wait is put back
by hand or the cover would be a frame nobody sees.

### Saving a game

`SAVE` and `LOAD` do what the manual says and keep what `RAMSAVE` keeps: every
flag and where every object is. The file goes in a `saves` folder beside the
`.qdb`, named after the player with `.save` after it, so an adventure and its
games travel together.

The messages are the manual's. `SAVE` asks with system message 60 and refuses a
name that is not letters, digits, underscores or hyphens — at most 25 of
them — with 59. A disk with no room is 58, and anything else is 57 with the
reason printed under it. `LOAD` lists the ten most recent positions before it
asks which.

One message is not the manual's: **21 is a position that is not there**. It is
here because the reference has nothing better — a name that was never saved
under comes out of `do_LOAD` as "I/O error" and a restarted game, and
mistyping a filename should not cost you the game you are in. A file that *is*
there and will not be read still ends the game, which is what the reference
does.

21 took finding. 53 was the obvious guess, being empty in every edition of La
Aventura Original, and it is wrong: the manual gives it to `LISTAT` — "if any
objects are present then they are listed, otherwise SM53 ('nothing.') is
printed" — so an adventure with it filled in says "file not found" on every
turn with nothing on the floor. 21 is empty in all thirty-eight of this port's
message files, no table prints it, the manual never names it, and what DAAD
meant it for is the score report that no interpreter here writes.

An adventure built for qrun should fill 21 in. One that leaves it empty prints
nothing and carries on, which is better than what it replaced and worse than a
sentence.

### The adventure file

```text
QDAAD Adventure Authoring System
BUILD TIMESTAMP: 1798039230
COMPILER: 1.0.18
WORK: la-aventura-original
TITLE: La Aventura Original I: La Búsqueda
PART: 1
PARTS: 2
AUTHOR: Andrés Samudio
COMPANY: Aventuras AD
COPYRIGHT: (C) 1989 Aventuras AD, S.L.
LANGUAGE: spanish
MACHINE: zx
SUBTARGET: plus3
---
```

Plain text, a line of three hyphens, and behind it the release as a gzipped
tar. The header is there so a file can say what it holds before anything opens
it, which a bare `.tar.gz` cannot: a title, who wrote it, which part it is, and
which version of these tools built it — that last one being what says which
player can read it back. `qrun --info` reads it out and stops, without
unpacking a thing.

`WORK` is which adventure this is, as against which part of it or which machine
it was built for. The two parts of La Aventura Original are titled "La Búsqueda"
and "El Encuentro", so their titles say they are two things and nothing says
they are one; and the same part built for a Spectrum and for an Amiga has the
same title twice. Anything holding more than one adventure at a time groups them
by this, which is why it is written the way a filename is rather than as prose.

`LANGUAGE`, `MACHINE` and `SUBTARGET` are what the part was built for, and they
come from the build rather than from a flag — a header that could be told to
disagree with its own database would be a way to write one that lies about which
interpreter to run. The first two can be had back out of byte 1 of the database
by unpacking the archive; the subtarget cannot be had back at all, and before it
was written here two releases that differed only by it looked identical.

The header has no declared length and no padding: it ends at the first line
that is nothing but `---`, and the gzip begins on the byte after it. None of
the values can hold a newline, so that line cannot be anything else.

What the adventure is called and who wrote it is the adventure's own, so the
source says it the way it says its font:

```text
; qdaad: title=La Aventura Original I: La Búsqueda
; qdaad: author=Andrés Samudio
; qdaad: company=Aventuras AD
; qdaad: copyright=(C) 1989 Aventuras AD, S.L.
; qdaad: work=la-aventura-original
; qdaad: part=1
; qdaad: parts=2
```

`--title`, `--author`, `--company`, `--copyright`, `--work` and `--parts` win
over those, the way `--loading` does, because the source knows what the
adventure is and the person packaging knows what this build of it is for.

The last three can also be stated as directives, for a source that would rather
say them in its own grammar than in a comment the scanner never sees:

```text
#work "la-aventura-original"
#part 1
#parts 2
```

Where a source does both, the directive wins and the comment fills in around it.

It is still a tar. The header has no declared length, so the archive starts
after the line that ends it:

```sh
tail -c +$(($(grep -abm1 '^---$' GAME.qdb | cut -d: -f1) + 5)) GAME.qdb | tar xzf -
```

Nothing is encrypted and nothing is hidden. `qrun` does not extract it either —
the largest release in the example trees is under half a megabyte, so it is
read where it lies.

That the screen is the machine's and not the terminal's is not decoration
either. DAAD clips every window to it — `_internal_windowCheck` — and the
authors write past the edge on purpose: La Aventura Original asks its +3
edition for a window at column four, forty wide, which on a 42-column Spectrum
is clipped to 38 and on a hundred-column terminal is not clipped at all. The
four columns that only exist here are text the adventure's own `CLS` never
clears.

And it shows the drawings. `qpack -f qrun` writes an adventure file of its
own — a `.qdb`, which is the one thing this player reads — and what is in it is
the database in our own container, the texts kept outside it, the screen it
opens on and a PNG a drawing. PNG because
the machine this release is for is a terminal, and a terminal draws a picture
by being handed one: Bubble Tea sends it over kitty, sixel or iTerm2's protocol
and falls back to half-blocks where there is none of the three. Every format
the nineteen example trees carry converts — the Spectrum's screen, a PCX, the
Amstrad's mode 1, both Commodores' Art Studio, the MSX2's screen 8 and the
PCW's bitmap — and a drawing lands in the cells it had on the machine, eight
pixels to a cell, which is why the adventure's own `WINAT 14 0` puts its text
clear of it.

What it is not is the machine. The letters are the terminal's own — a console
does not get to change the font — so the display face a title is printed in is
whatever the player has, and a `#g` run that was a little drawing of an object
comes out named rather than drawn. Those glyphs are in the `.chr` beside the
database and drawing them is a thing that could be done; it is not done yet. A terminal cannot put text over an image
either, so a drawing whose box has anything written in it is not shown: that
costs the opening frame of La Aventura Original and keeps the credits inside it
readable.

`TIME` and its timeout work, because a question with a clock on it is a thing
adventures do and a thing that is tedious to test by hand. So does `PAUSE`,
which is the one condact whose whole effect is time passing: the death of La
Aventura Original prints three messages three seconds apart and then clears the
screen for the skull, and answered at once the three never existed. `qtest`
answers every `PAUSE` at once and should — a walkthrough has no eyes, and one
that honoured them would spend its run asleep.

## qtest, the walkthroughs

```sh
go build -o dist/qtest ./cmd/qtest
```

`qrun` and `qtest` were one command until they were two, for the reason `qdaad`
and `qpack` were split: these are two jobs. One owns a terminal and a drawing
loop and belongs to a person; the other is a batch tool whose whole output is a
report and an exit code, and whose player is a script. Nothing in `qtest`
draws, and nothing in `qrun` reads a script.

### A walkthrough is a file: `.qtest`

A walkthrough is not code. It is a list of what to type and what should come
back, written while playing, so it lives in a file rather than in a Go test:

```sh
qtest -i tmp/AO1.ddb examples/AO/test/part1.qtest
```

```qtest
TEST "the forest, and the bottle"
SEED 1989

STEP "the title screen, and then the forest"
  EXPECT  "?"                 ; it asks for a key before showing anything
  KEY     SPACE
  EXPECT  "AVENTURA ORIGINAL" ; the credits, and it asks again
  KEY     SPACE
  EXPECT  "LA RESPUESTA DEPENDE DE TU VALOR"
  KEY     SPACE
  EXPECT  "Estás en el bosque"
  ASSERT  AT = 3
END

STEP "the bottle, four rooms down the valley"
  INPUT   S
  INPUT   COGER BOTELLA
  EXPECT  "Has cogido la botella"
  EXPECT  NOT "Aquí no hay de eso"
  ASSERT  CARRIED 4
END

STEP "the time passes, and does not come back"
  WAIT    50              ; fifty seconds of saying nothing, for real
  EXPECT  "El tiempo pasa"
END
```

A caret announces each step as it opens and the verdict lands at the end of
that line when its `END` is reached, which is the proof that every order in it
held:

```text
╭─────────────────────────────────────╮
│ La Aventura Original, part one, won │
╰─────────────────────────────────────╯
▶ the title screen, and then the forest     OK
▶ the bottle, down the valley and back      OK
▶ the boots, east and south                FAIL
  examples/AO/test/part1.qtest:63:3 EXPECT "Has cogido la pareja de botas"
  it did not say that in 5 seconds
  what it said after INPUT COGER BOTAS:
    > ¡Aquí no hay de eso!

▶ 2 steps passed
▶ 1 step failed
```

A step that does not hold stops the run and `qrun` exits non-zero. One order is
one command — `INPUT` types its words and presses return — and `KEY` is the one
that types without sending, for the single place that wants it: a yes-or-no
question answered with one letter. The whole language is `EXPECT`,
`EXPECT NOT`, `KEY`, `INPUT`, `WAIT`, `DEBUG`, `ASSERT`, `TRACE`, `TIMEOUT`,
`SEED`, `INCLUDE` and `GAME` — `qtest --help` has the reference, and the
language's own document the whole of it:
**[docs/qtest.md](docs/qtest.md)**, or [en español](docs/qtest_ES.md).

`DEBUG` is what makes a script that does not hold worth reading: it prints a
flag, all of them, the location, the picture, every object, or what has been
said and not matched yet, straight into the report at the point it is written.

Nothing in it changes what the adventure does, and the pauses are where that
shows: the adventure asked for a key, so the script presses one. Deciding that
a pause does not count would be the harness changing the game, and how many
pauses there are is part of what a test of it is for.

The seconds in it are seconds, and a step that waits waits. That is how "El
tiempo pasa... ¡Y no vuelve!" and the dwarf walking into the room become
testable: the script says nothing for long enough that the adventure's own
`TIME` runs out, and the runtime runs that turn for its own reasons. Reporting
a timeout that had not happened would cost nothing and would make the adventure
run a turn it never would have — observing the run by altering it. A failing
`EXPECT` pays its seconds; a passing one costs nothing, because what it is
looking for was said before the adventure asked for an order.

`examples/AO/test` is the first part of La Aventura Original won — 84 commands,
a conversation, a four-stage puzzle chain and the access code it prints at the
end — and the second part entered. `make qtest` builds the databases and plays
them; the suite plays them too, against the same walkthrough the Go tests use,
so if the two ever disagree one of them is lying.

The `-death` pair plays the other ending, and it is there because a walkthrough
never reaches it: the tables of 1989 left ending a game to the interpreter, so
what the player sees after dying is the port's own and nothing else tests it.
Both scripts walk to a death, check the turn report, answer the question that
has to follow, and play the new game that answer starts.

## qserver, the adventure server

```sh
go build -o dist/qserver ./cmd/qserver
./dist/qserver --adventures examples --listen :2222 --state ./qserver-state
```

`qrun` for more than one person. It takes a directory, reads the header of
every `.qdb` under it, and the headers are the menu: a language, an adventure,
which machine's edition of it, and which part. Then it plays the one that was
picked, on the player's own terminal, with their own saved games.

```text
7 adventures in 1 work, read in 18ms

SPANISH
  La Aventura Original I: La Búsqueda  [la-aventura-original], 2 parts
    AMIGA                        part 1, part 2
    CPC                          part 1
    PC vga256                    part 1
    ST                           part 1
    ZX 48k                       part 1
    ZX plus3                     part 1
```

That is `--scan-only`, which reads the directory, prints what a player would
be offered, and stops. It also names what it had to guess at — a `.qdb` from
before the header said which work it belongs to gets one from its title — and
what is not being served and why. Every line of the first list is an adventure
to repackage.

**The SSH server is its own.** Accounts here belong to the game and not to the
machine: a name, a password, an address to send a new one to. Playing does not
mean having a shell, and signing up does not mean telephoning anybody. The
handshake accepts everyone and the first thing the screen asks is who you are.
The server's host key is made on the first start, and its fingerprint is
printed where somebody will read it — that is what a player is being asked to
trust, and a key whose fingerprint nobody ever saw is one whose replacement
will one day look exactly like somebody listening in.

**A game follows the player.** The position is kept at the top of every turn —
every flag and where every object is, the same bytes SAVE writes — so somebody
cut off comes back where they were rather than where they started. What that
cannot bring back is the screen: carrying on means the adventure runs its
first turn from the top, clears, describes the room and asks again, which is
what LOAD does too.

A game is keyed by what it is of and not by the file it came out of: the work,
the part, the machine and the language. An adventure recompiled is the same
adventure. One rebuilt with a different number of objects is not, and there
the position is put aside rather than destroyed and the game starts again.

**One connection to a game.** Opening the same adventure twice — a second
window, or a reconnection before the old session noticed its TCP was dead —
would otherwise be two games autosaving over one key and collapsing into
whichever wrote last. The newest takes it, which is the one the player is
sitting at; the older is told and sent back to the menu with its position
safe.

A window bigger than 80×25 is wanted. A +3 screen is 46×26 with its frame and
a PC's 57×27, so the commonest terminal there is fits nothing at all — the
menu says so once, at the top, and marks every edition with what it needs
beside what the window is.

## What it has been tested with

The five Aventuras AD adventures, in every edition that could be found: **50
media files, yielding 66 databases**.

| Adventure | PC | Amiga | Atari ST | Amstrad CPC | ZX Spectrum | PCW | MSX | C64 |
|-----------|----|-------|----------|-------------|-------------|-----|-----|-----|
| La Aventura Original | yes | yes | yes | yes | yes | — | — | no |
| El Jabato | yes | yes | yes | no | yes | — | no | no |
| Cozumel | yes | yes | yes | yes | yes | yes | no | no |
| Chichén Itzá | yes | yes | yes | yes | yes | — | **yes** | no |
| Los templos sagrados | yes | yes | yes | yes | yes | yes | no | no |

A cell says whether the adventure reads on that machine, both of its parts, not
whether every file shipped for it does. An em dash means no edition for that
machine was found, which is why the PCW column is mostly empty: only two of the
five were ever sold for it.

Three gaps are worth spelling out. Both of El Jabato's are on that row: its
second Atari ST disk holds a single file, the picture archive of part two, so
there is no database on it to read, and its Spectrum tapes do not read at all,
though the disk for the same machine gives both parts. The third is the whole
**Commodore 64** column, and it is one problem rather than five: every `.d64`
holds a single self-starting program with its payload packed, at 6.96 to 7.86
bits to the byte against the 6.71 of a database in the clear. Nothing can be
found in them until the packer is identified and undone.

The **MSX** column has one yes and it was the hardest earned. Those disks are
ordinary MS-DOS ones, but no file on them holds a database: every piece loads
into the same buffer and copies itself down into the RAM the game runs in, so
what is read is the memory those copies build. See `msx.go`. Cozumel and El
Jabato do not come out yet — Cozumel divides its memory another way, and the
Jabato disk gives up no files at all — and the `.CAS` tapes of all five need a
reader that does not exist.

### How the result is checked

`make decomp-all` decompiles the five adventures and holds the editions against
one another: **38 pairs**. Fifteen have to give the same source whole, nineteen
have to agree on the text and the data, two have to trace the same drawings, and
two have to describe the same world in other words — the MSX edition of Chichén
Itzá against the PC one, whose prose was rewritten for a forty-column screen but
whose objects, object text and connections did not change.

It is a strong check because the binaries compared have nothing in common —
different byte order, different size, different offsets throughout — and still
have to converge on the same text. Break the byte order deduction, the token
table or the pointer arithmetic and one of them stops matching.

The two comparisons that say the most:

- **The tape against the disk.** Two containers with nothing whatever in common
  — a stream of blocks written for the ear, against a table of sectors — giving
  the same text, byte for byte.
- **EGA against CGA in El Jabato.** One was compiled with a compression table and
  the other with none at all, and every line of prose comes out identical. That
  says rather more about token expansion than comparing two identical tables.
- **The Amstrad PCW against the PC in Los Templos Sagrados.** A Z80 build for
  CP/M, laid at 0x100 with padding after its header, against a PC one of the
  other byte order: all seven shared sections come out identical, both parts.

Things about the adventures have come out along the way: **the Amiga shipped the
database compiled for the Atari**, without recompiling it, in both La Aventura
Original and El Jabato.

### What does not read, and why

Nearly everything that fails shares one cause, and it is **not copy protection**.
The custom disk format partly is, but that much is already got past. What blocks
it is that **the loader keeps the database in pieces** and assembles it in RAM,
so on the medium it is never contiguous.

The Amstrad disks say as much outright. They do carry a CP/M directory, and what
it names is `JABATO.B00`, `.B01` and `.B02`, or `TEMPLOS1.B00` through `.B02`:
the loader's banks, numbered. The files are there to read and the database is
spread across them.

The proof is the MSX edition of El Jabato: its header, its 288 vocabulary words —
the same as the PC edition — and its 128 tokens all decode perfectly. With
encryption or compression not one of the three would read; only the text is
somewhere else.

The exception is the Spectrum tapes of El Jabato, which load in 128-byte chunks
and do transform the data. Even there, the disk for the same machine reads
without trouble.

Still to do on the databases: work out the load map of those loaders — it would
unblock MSX, Amstrad CPC and Commodore 64 in one go — and read the MSX `.CAS`
and Commodore `.T64` formats.

Nothing is left of the pictures on the machines whose databases read. Every
illustration of every edition that can be reached comes out.

## Thanks

**Uto**, for DAAD Reborn and for the years of reverse engineering that came
before it. Most of what is written down about this format is written down
because he worked it out first, and he has gone on answering questions and
sharing what he knows while this was being built — information and judgement
both, which is the harder half to give.

The three comparison harnesses hold our output against DAAD Reborn's byte for
byte, and that comparison is worth something precisely because the two
implementations are separate: the code here was written from the format and
from the databases rather than from his. The understanding of the format is
another matter, and a good deal of it is his.

**Natalia Pujol**, for msx2daad, which is DAAD written in C and is what the
interpreter in `internal/vm` follows condact by condact.

**Aventuras AD** — Andrés Samudio, Carlos Marqués, Manuel González and the
people who worked with them — for the five adventures this is all in aid of,
and for a format careful enough that it can still be read thirty-seven years
later.
