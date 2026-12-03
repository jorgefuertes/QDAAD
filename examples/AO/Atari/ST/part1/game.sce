; --------------------------------------------------------------------------
; La Aventura Original for an Atari ST, part 1.
;
; The tables and the text are the PC tree's and are included from it rather
; than copied: an ST declares 53 columns by 25 rows, which is the PC's own
; screen, so every window number in that tree is already measured for this
; machine. What is here is what differs — the drawings.
;
; And those are the one thing in this project that is not borrowed. The Atari
; ST edition of 1989 is in work/aventuras, the decompiler reads its archive,
; and script/scrpcx puts each drawing back where its index says it was on a
; 320x200 screen. See ../README.md.
; --------------------------------------------------------------------------

; qdaad: charset=../../../PC/part1/gfx/chr/udg.chr
; qdaad: images=gfx/scr
; qdaad: loading=gfx/loading.pcx

/CTL
_

#include ../../../PC/part1/tokens.sce
#include ../../../PC/part1/vocabulary.sce
#include ../../../PC/part1/sysmess.sce
#include ../../../PC/part1/messages.sce
#include ../../../PC/part1/object-text.sce
#include ../../../PC/part1/location-text.sce
#include ../../../PC/part1/connections.sce
#include ../../../PC/part1/objects.sce
#include ../../../PC/part1/processes.sce
#include ../../../PC/part1/v3-loop.sce

/END
