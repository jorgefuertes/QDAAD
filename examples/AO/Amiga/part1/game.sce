; --------------------------------------------------------------------------
; La Aventura Original for an Amiga, part 1.
;
; The tables and the text are the PC tree's and are included from it rather
; than copied: an Amiga declares 53 columns by 25 rows, which is the PC's own
; screen, so every window number in that tree is already measured for this
; machine.
;
; The drawings are the Atari's, and that is not a loan either: the two editions
; of 1989 carry the same artwork to the byte. The decompiler reads both archives
; and the pictures that come out are identical — see script/scrpcx — so they are
; kept once, in the tree that got them first. What is here is the cover, which
; is the one thing the two machines do not share: the same drawing quantised for
; four bits a component instead of three, with one colour in common.
; --------------------------------------------------------------------------

; qdaad: charset=../../PC/part1/gfx/chr/udg.chr
; qdaad: images=../../Atari/ST/part1/gfx/scr
; qdaad: loading=gfx/loading.pcx

/CTL
_

#include ../../PC/part1/tokens.sce
#include ../../PC/part1/vocabulary.sce
#include ../../PC/part1/sysmess.sce
#include ../../PC/part1/messages.sce
#include ../../PC/part1/object-text.sce
#include ../../PC/part1/location-text.sce
#include ../../PC/part1/connections.sce
#include ../../PC/part1/objects.sce
#include ../../PC/part1/processes.sce
#include ../../PC/part1/v3-loop.sce

/END
