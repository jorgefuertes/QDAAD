; --------------------------------------------------------------------------
; Decompiled by QUnDAAD from the contents at 0x3ed7 (from La Aventura Original - Part 2.tzx)
; Queru's DAAD decompiler v0.1.0b
; --------------------------------------------------------------------------
; DAAD version   : 1
; Machine        : ZX Spectrum (1)
; Language       : Spanish (1)
; Null word      : _
; Encoding       : UTF-8   (the original sources were ISO-8859-1)
; Header size    : 32 bytes   (deduced, not declared)
; Endianness     : little-endian   (deduced, not declared)
; Declared length: 16199 bytes
; Found at       : 0x3ed7, laid at address 0x8480   (deduced, not declared)
; --------------------------------------------------------------------------
; Objects        : 30
; Locations      : 109
; User messages  : 163
; System messages: 63
; Processes      : 21
; --------------------------------------------------------------------------

; --------------------------------------------------------------------------
; An MSX tree. The machine is 42 columns by 24, which is the Spectrum's own
; screen, so the layout of these sources is right for it unchanged — and that
; is why they could be the extended ones: location-text and messages come from
; the Amiga, PC and Atari ST database, which is the same text in all three,
; and everything else is the Spectrum's.
;
; The drawings are the Spectrum edition's too, and they have to be: these
; sources name 002, 026, 029, 030 and 044 and no 16-bit edition has any of
; them. A SCREEN 2 colours every scanline where a Spectrum colours every cell
; of eight, so what qpack writes loses nothing and gains nothing — the art of
; 1989 has one colour to a cell and no more.
; See README.md.
; --------------------------------------------------------------------------

; No loading= here, and it is the machine and not an oversight: the loader
; reads DAAD.SC2 to 0xA625 and copies 0x3800 bytes from it, which wants
; memory up to 0xDE2C, and this machine's TPA ends at 0xD606 — measured,
; through the BDOS entry at 0x0006. The load runs over MSX-DOS and the
; machine hangs. qpack refuses one rather than write that disk; the kit's
; own MSX1.BAT only copies a screen `if exist`. See README.md.
; qdaad: charset=gfx/chr/udg.chr
; qdaad: images=gfx/scr
; qdaad: title=La Aventura Original II: El Encuentro
; qdaad: work=la-aventura-original
; qdaad: part=2
; qdaad: parts=2
; qdaad: author=Andrés Samudio
; qdaad: company=Aventuras AD
; qdaad: copyright=(C) 1989 Aventuras AD, S.L.

/CTL
_

#include tokens.sce
#include vocabulary.sce
#include sysmess.sce
#include messages.sce
#include object-text.sce
#include location-text.sce
#include connections.sce
#include objects.sce
#include processes.sce
#include v3-loop.sce

/END
