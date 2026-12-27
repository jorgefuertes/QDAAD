; --------------------------------------------------------------------------
; La Aventura Original for an Amiga, part 2.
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
;
; The cover is part one's, because the edition had exactly one: both parts were
; on the same disk and the loader asked which you wanted after showing it. Two
; disks are two boots, so it goes on both.
; --------------------------------------------------------------------------

; qdaad: charset=gfx/chr/udg.chr
; qdaad: images=gfx/scr
; qdaad: loading=../part1/gfx/loading.pcx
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
