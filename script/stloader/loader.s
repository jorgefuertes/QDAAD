| The Atari ST loader: show the cover, wait for a key, run the interpreter.
|
| It exists because ADP does not. The Atari's own interpreter puts a cover up
| before anything else — the edition of 1989 carries a PART1.SCR and that is
| what it is for — and ADP's Atari build opens only .dat, .FNT and .ch0 beside
| the database (src-atarist/video.cpp:767-870), so with ADP the cover is a file
| nobody looks at. This is the program that looks at it.
|
| It is assembled here and its bytes are embedded in internal/pack/stloader.go,
| the way the Spectrum's and the Amstrad's loaders are written out there: a
| release has to build on a checkout with nothing installed, and a cross
| assembler is not nothing. script/stloader/build.sh reassembles it and holds
| the result against what is embedded.
|
| Everything is PC-relative, so the program needs no relocation table and can be
| loaded anywhere. The cover travels inside it, palette and pixels, which is why
| there is no file to open and no path to get wrong.

        .text
        .globl  _start

_start:
        | Give back the memory we are not using, or Pexec has none to load into.
        | The basepage is at 4(sp) on entry; its text, data and bss lengths are
        | at 0x0C, 0x14 and 0x1C, and the basepage itself is the other 256.
        movea.l 4(%sp),%a5
        move.l  0x0C(%a5),%d0
        add.l   0x14(%a5),%d0
        add.l   0x1C(%a5),%d0
        addi.l  #0x100,%d0
        move.l  %d0,-(%sp)
        move.l  %a5,-(%sp)
        clr.w   -(%sp)
        move.w  #0x4A,-(%sp)             | Mshrink
        trap    #1
        lea     12(%sp),%sp

        | The 320x200 screen, keeping the buffers TOS gave us. Changing the
        | resolution clears the screen, which is why the cover goes down after.
        clr.w   -(%sp)                   | rez 0, low resolution
        move.l  #-1,-(%sp)               | physical: leave it
        move.l  #-1,-(%sp)               | logical: leave it
        move.w  #5,-(%sp)                | Setscreen
        trap    #14
        lea     12(%sp),%sp

        pea     palette(%pc)
        move.w  #6,-(%sp)                | Setpalette
        trap    #14
        addq.l  #6,%sp

        move.w  #2,-(%sp)                | Physbase
        trap    #14
        addq.l  #2,%sp

        movea.l %d0,%a1
        lea     pixels(%pc),%a0
        move.w  #(32000/4)-1,%d0
copy:
        move.l  (%a0)+,(%a1)+
        dbra    %d0,copy

        | A key, read raw so that nothing is echoed over the picture.
        move.w  #7,-(%sp)                | Crawcin
        trap    #1
        addq.l  #2,%sp

        | And the interpreter, loaded and run in our place. Mode 0 is load and
        | go; the command line is an empty Pascal string, which is a zero byte
        | of length and nothing after it.
        clr.l   -(%sp)                   | no environment: inherit ours
        pea     tail(%pc)
        pea     program(%pc)
        clr.w   -(%sp)                   | mode 0
        move.w  #0x4B,-(%sp)             | Pexec
        trap    #1
        lea     16(%sp),%sp

        clr.w   -(%sp)                   | Pterm0
        trap    #1

        .even
program:
        .asciz  "ADP.PRG"
tail:
        .byte   0,0
        .even

| The cover: sixteen palette words and the screen as the chip reads it. The
| bytes are patched in by the packager, which is why they are zeros here and why
| the two labels are the only thing build.sh has to find.
palette:
        .space  32,0
pixels:
        .space  32000,0
