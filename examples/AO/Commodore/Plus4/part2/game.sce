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
; A Plus/4 tree, which is the Commodore's with the colour said another way.
; The text is the Spectrum's, with location-text and messages from the 16-bit
; editions, and everything drawn comes out of the CPC edition — forty columns
; and two inks a cell, which is what both of these machines are.
;
; The drawings are the Commodore's own files and not a second conversion: a
; Plus/4 bitmap is the same 320 by 200 with the same two inks, and what
; differs is only that a TED keeps the hue of a cell in one table and its
; brightness in another. qpack splits them. See README.md.
; --------------------------------------------------------------------------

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
