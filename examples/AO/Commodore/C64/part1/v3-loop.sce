; The game loop, which a format 1 database does not carry.
;
; Under DAAD 1 the loop was in the interpreter's own code: describe, ask for the
; command, parse it, run the response table, move the player. The v3 interpreter
; has no loop of its own — it pushes process 0 and runs whatever it finds — so
; one has to be written, and this is the official template's with the graphics
; taken out.
;
; CAREFUL: this is a translation of nothing. Everything else the conversion
; emits says in v3 terms what the binary already said; this says something the
; binary never said. The lines marked GUESS are values the template knows about
; its own game and that are not known about this adventure.
;
; Where each of the adventure's tables has gone:
;
;   table 0  ->  5   the response table
;   table 1  ->  3   after the location is described
;   table 2  ->  4   once a turn
;   table 3 onwards  ->  7 en adelante
;
; And which system messages have moved, because the v3 interpreter
; prints them by itself as separators:
;
;   message 3  ->  34
;   message 4  ->  11
;

/PRO 0

> _       _     AT      0
                PROCESS 6               ; initialisation

; The screen is cleared at the start of the turn, and with it last turn's
; drawing. Without this the picture of the location you have just left stays
; put and the new one's text is written over it.
;
; At the start, and no lower down, which is where it was. Below here the
; darkness and the description are printed, so a CLS after them wipes them: on
; being left in the dark in part 2 nothing at all came out — no picture, which
; is right, and no "No se vé nada." either — only the input cursor. The
; official template does not clear after writing either.
;
; And flag 40 along with it, which is how the 1989 Spectrum interpreter told
; the adventure whether this location had a drawing. It set the flag itself,
; which is why neither adventure ever writes it: they only read it. La Aventura
; Original paints its generic picture on "ZERO 40" — drawing 27, the AD logo
; between the trees — and El Jabato clears the graphics window with it. Without
; putting it back, "ZERO 40" is always true and the generic picture covers every
; location's drawing.
> _       _     WINDOW  1
                WINAT   0 0
                WINSIZE 24 40
                CLS
                CLEAR   40

; And the picture of wherever you are, if there is one. PICTURE does not draw:
; it finds the picture and gets it ready, and it is also a condition — so a
; location with no drawing takes the rest of the entry with it, which is exactly
; what is wanted. What paints it is DISPLAY 0. See _internal_picture and
; _internal_display, daad_condacts.c:2609 and 2631.
;
; The indirection is what makes it serve all forty-one: @38 is the location
; flag, so every place asks for its own.
;
; The text drops to row 14 because that is what most of the adventure's pictures
; measure. In 1989 it was not a fixed row: every drawing declares its height in
; byte 3 of its record and the interpreter wrote below it (09-graficos.md §9.6),
; so the shorter ones leave a gap here and the 22-row ones overlap. The second
; hardly shows: they are the title screens, which write in their own window 5.
; The darkness goes up here because the ZERO 28 below needs it: in the dark the
; room is not seen. Without it the picture was drawn and table 3 wiped it right
; afterwards with its "WINDOW 0 / CLS", which is a flicker for nothing — DISPLAY
; decompresses and paints, and that shows.
;
; Flag 0 set and object 0 — the lamp — absent. The official template takes it
; for granted; here it is measured, because the adventure itself says so in its
; table 3, in the three entries with ATGT 2 in processes.sce:
;
;   ZERO 0                 there is light: LISTOBJ and the picture
;   NOTZERO 0 + PRESENT 0  dark with the lamp: the same
;   NOTZERO 0 + ABSENT 0   properly dark: WINDOW 0, CLS and nothing more
;
; That third one is what leaves the graphics window black, and it is also what
; proves the flag and the object are the ones the template assumes.
> _       _     CLEAR   28
                NOTZERO 0
                ABSENT  0
                SET     28

; The text window starts at row 15 and not 14, which is one row lower than
; every other tree in this port, and it is this machine's interpreter that
; asks for it: the routine that paints a picture clears **one row past** the
; picture's own height. The drawings here are fourteen rows, so that stray row
; is row 14 — and at the cave door, where table 3 repaints the padlock after
; the description is already on screen, it took the first characters of the
; text with it. Measured: at thirteen rows the description comes out whole and
; at fourteen it does not. Moving the window costs one row of text and leaves
; every drawing its full height, where cropping them to thirteen would have
; taken the bottom off the title frame as well.
> _       _     NOTAT   0
                ZERO    28
                PICTURE @38
                DISPLAY 0
                SET     40
                WINAT   15 0
                WINSIZE 9 40

; And if this location has no drawing of its own the window drops all the same,
; because the adventure is going to paint its generic picture up there — table
; 3's "ZERO 40" — and otherwise the text lands on top of it. It goes in an entry
; of its own and not in the one above: the DISPLAY has to run with the window
; still at full screen.
;
; The NOTAT 0 in both is for the opening screen. Location 0 is not a place: it
; is where the adventure asks before starting, and it does so with a PRINTAT on
; row 11 over the whole screen. With the window already shrunk to rows 14-23
; that row 11 does not exist and the "?" ended up wherever it could.
> _       _     NOTAT   0
                ZERO    40
                WINAT   15 0
                WINSIZE 9 40

> _       _     NOTZERO 28
                SYSMESS 0

> _       _     ZERO    28
                DESC    @38

> _       _     PROCESS 3

> _       _     PROCESS 1

/PRO 1

> _       _     PROCESS 4

; A phrase with no verb leaves fVerb at a value that the wildcard entries of a
; DAAD 1 response table take for a direction, because they check "LT 33 14".
; 255 is what the 1989 interpreter left there, and it is needed on both sides of
; the PARSE: before, because if the parser does not touch it what is left is
; last turn's, and after, because when there is no verb it sets it to zero.
> _       _     LET     33 255

> _       _     PARSE   0
                PROCESS 2
                REDO

> _       _     ZERO    33
                LET     33 255

> _       _     EQ      31 255
                PLUS    32 1
                CLEAR   31
                SKIP    1

> _       _     PLUS    31 1

> _       _     PROCESS 5
                ISDONE
                REDO

> _       _     MOVE    38
                CLS
                RESTART

> _       _     NEWTEXT
                LT      33 14
                SYSMESS 7
                REDO

> _       _     SYSMESS 8
                REDO

/PRO 2

; If what ended the wait was the clock and not the player, what has to be said
; is that time passes, not that the command was not understood.
;
; 87 is not a flag number: HASAT is addressed counting down from 59 — "flag =
; 59 - (value div 8), bit = value mod 8" — so 87 is flag 49 and its bit 7, which
; is the one the interpreter sets when the time runs out. This used to say 49,
; which by that same arithmetic is flag 53 and its bit 1, the alternate
; attribute bank: never true when the clock runs out. So it fell through to the
; entry below and La Aventura Original answered "Lo siento, no entiendo" instead
; of its "El tiempo pasa... ¡Y no vuelve!", which is system message 35 and which
; it has written down. See 05-flujo-ejecucion.md §5.
> _       _     HASAT   87
                SYSMESS 35
                DONE

> _       _     SYSMESS 6

/PRO 6

> _       _     WINDOW  1
                WINAT   0 0
                WINSIZE 24 40
                CLS
                SET     255

$clear
> _       _     MINUS   255 1
                NOTEQ   255 29
                CLEAR   @255

> _       _     NOTZERO 255
                SKIP    $clear

; GUESS: the strength and how much can be carried. They are the template's
; default values, not this adventure's.
;
; Without the "LET 1 0" the template puts here. Flag 1 is how many objects the
; player is carrying and the interpreter maintains it, so setting it to zero is
; only right if the adventure starts empty-handed. The template does, but part
; two of La Aventura Original hands you the lamp, a key and the food part one
; ended with, and then the game's first INVENTORY answers "you are carrying
; nothing" with four things in hand. The RESET on the line above already leaves
; the count as it should be.
> _       _     RESET
                LET     52 10
                LET     37 4
                SET     46
                SET     47
