; --------------------------------------------------------------------------
; Decompiled by QUnDAAD from the contents at 0x3ed7 (from La Aventura Original - Part 1.tzx)
; Queru's DAAD decompiler v0.1.0b
; --------------------------------------------------------------------------
; DAAD version   : 1
; Machine        : ZX Spectrum (1)
; Language       : Spanish (1)
; Null word      : _
; Encoding       : UTF-8   (the original sources were ISO-8859-1)
; Header size    : 32 bytes   (deduced, not declared)
; Endianness     : little-endian   (deduced, not declared)
; Declared length: 12166 bytes
; Found at       : 0x3ed7, laid at address 0x8480   (deduced, not declared)
; --------------------------------------------------------------------------
; Objects        : 9
; Locations      : 49
; User messages  : 140
; System messages: 63
; Processes      : 17
; --------------------------------------------------------------------------

; --------------------------------------------------------------------------
; A copy of the extended sources — the 16-bit editions' long descriptions, as
; the PC tree carries them — with three tables worked over for a screen of
; forty-two columns: messages, processes and the main loop. The other seven
; are that tree's, copied and not included, because this is the machine's own
; source and not a view of somebody else's.
; See ../README.md for what differs and why.
; --------------------------------------------------------------------------

; qdaad: charset=../../PC/part1/gfx/chr/udg.chr
; qdaad: images=gfx/scr
; qdaad: loading=gfx/loading.scr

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
