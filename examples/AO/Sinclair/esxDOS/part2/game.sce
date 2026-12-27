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
; An esxDOS card. esxDOS is not a Spectrum: it is the operating system a
; DivIDE or a DivMMC carries, interfaces that give a real 48K an SD or CF
; card, which is why this tree is named after the system and not a model.
;
; So the tape is the 48K's tape and the drawings are files beside it. Nothing
; of them travels in memory, which is what makes room for the long texts here
; — the 16-bit editions' location-text and messages — where the 48K tape of
; the same sources would have had room for no drawings at all.
;
; Everything else is the Spectrum's own, at 42 columns.
; See README.md.
; --------------------------------------------------------------------------

; qdaad: charset=gfx/chr/udg.chr
; qdaad: images=gfx/scr
; qdaad: loading=gfx/loading.scr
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
