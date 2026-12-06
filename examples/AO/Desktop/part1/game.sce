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
; What is not declared here is a charset, and that is the other thing this does
; not take from the PC tree. That one passes the Spectrum's six-pixel font, and
; this adventure's title screen was never laid out for a fixed width: it prints
; "Dirección: Andrés Samudio" at column 17 of a window 27 columns wide, which
; proportional letters fit in and square ones wrap onto the next line. So the
; font is the built-in PC.FNT, the one proportional font DAAD has — and the one
; DAAD READY's three desktop BATs copy before they look at anything else.
; --------------------------------------------------------------------------

; qdaad: images=../../Atari/ST/part1/gfx/scr
; qdaad: loading=../../Amiga/part1/gfx/loading.pcx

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
