; --------------------------------------------------------------------------
; La Aventura Original for Windows, macOS and Linux, part 1.
;
; The tables and the text are the PC tree's and are included from it rather
; than copied: a desktop release is a PC build — DAAD READY's three desktop
; BATs compile "pc vga256", the same as its PC one — so every window number in
; that tree is already measured for this screen.

;
; The drawings are the Atari's, which are the Amiga's: the two editions of 1989
; carry the same artwork to the byte, so they are kept once, in the tree that
; got them first. Sixteen colours against the four of the PC's own CGA
; drawings, which is the one thing this release does not take from the PC tree
; and the reason it looks the way it does. There is room for them and more: the
; archive here holds 256 colours.
;
; And the cover is the Amiga's rather than the Atari's, for the same reason:
; the same picture quantised for four bits a component instead of three.
;
; And the charset is the PC tree's, which is not a font but the adventure's
; own. udg.chr redefines 145 glyphs: 118 of the upper bank carry ink, and they
; are the drawings DAAD stamps into the text — "Una botella#f#g&'#t" switches
; to the upper bank with #g and prints glyphs 166 and 167, which are the body
; and the neck of a bottle.
;
; So it is not interchangeable with the built-in proportional PC.FNT, however
; much better that would lay the title screen out. ADP reads a .FNT before a
; .CHR, so handing it the proportional one prints 118 letters where the
; drawings go. Measured: the bottle came out "ßÉi".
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
