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
; A copy of the extended sources — the 16-bit editions' long descriptions, as
; the PC tree carries them — with three tables worked over for a screen of
; forty-two columns: messages, processes and the main loop. The other seven
; are that tree's, copied and not included, because this is the machine's own
; source and not a view of somebody else's.
;
; No loading screen, which is the original's doing: part two never had one.
; See ../README.md for what differs and why.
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
