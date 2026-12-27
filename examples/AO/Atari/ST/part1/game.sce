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

; qdaad: charset=gfx/chr/udg.chr
; qdaad: images=gfx/scr
; qdaad: loading=gfx/loading.pcx
; qdaad: title=La Aventura Original I: La Búsqueda
; qdaad: work=la-aventura-original
; qdaad: part=1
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
