; El bucle del juego, que una base de datos de formato 1 no trae.
;
; En DAAD 1 el bucle estaba en el código del intérprete: describir, pedir la
; orden, parsearla, ejecutar la tabla de respuestas, mover al jugador. El
; intérprete v3 no tiene bucle propio —apila el proceso 0 y ejecuta lo que
; encuentre—, así que hay que escribirlo, y esto es el de la plantilla oficial
; con los gráficos quitados.
;
; ATENCIÓN: esto no es una traducción de nada. Lo demás que emite la conversión
; dice en términos de v3 lo que el binario ya decía; esto dice algo que el
; binario nunca dijo. Las líneas marcadas con CONJETURA son valores que la
; plantilla sabe de su propio juego y que de esta aventura no se saben.
;
; Dónde ha ido cada tabla de la aventura:
;
;   tabla 0  ->  5   la tabla de respuestas
;   tabla 1  ->  3   tras describir la localidad
;   tabla 2  ->  4   cada turno
;   tabla 3 en adelante  ->  7 en adelante
;
; Y qué mensajes de sistema se han movido, porque el intérprete v3 los
; imprime por su cuenta como separadores:
;
;   mensaje 3  ->  34
;   mensaje 4  ->  14
;

/PRO 0

> _       _     AT      0
                PROCESS 6               ; inicialización

; La pantalla se limpia al principio del turno, y con ella el dibujo del turno
; anterior. Sin esto la imagen de la localidad que acabas de dejar se queda
; puesta y el texto de la nueva se escribe encima.
;
; Al principio, y no más abajo, que es donde estaba. Debajo se imprimen la
; oscuridad y la descripción, así que un CLS después de ellas las borra: al
; quedarte a oscuras en la parte 2 no salía nada de nada —ni imagen, que es
; correcto, ni el "No se vé nada."—, sólo el cursor del input. La plantilla
; oficial tampoco limpia después de escribir.
;
; Y de paso el flag 40, que es como el intérprete del Spectrum de 1989 le decía
; a la aventura si esta localidad tenía dibujo. Lo ponía él y por eso ninguna
; de las dos aventuras lo escribe nunca: sólo lo leen. La Aventura Original
; pinta con "ZERO 40" su imagen genérica —el dibujo 27, el logotipo de AD entre
; los árboles— y El Jabato limpia con él la ventana gráfica. Sin reponerlo, el
; "ZERO 40" se cumple siempre y la genérica tapa la imagen de cada localidad.
> _       _     WINDOW  1
                WINAT   4 8
                WINSIZE 24 64
                CLS
                DISPLAY 1
                CLEAR   40

; Y la imagen de donde estés, si la hay. PICTURE no dibuja: busca la imagen y
; la deja preparada, y además es una condición —así que una localidad sin
; dibujo se lleva por delante el resto de la entrada, que es justo lo que se
; quiere—. Quien la pinta es DISPLAY 0. Ver _internal_picture y
; _internal_display, daad_condacts.c:2609 y 2631.
;
; La indirección es lo que hace que valga para las cuarenta y una: @38 es la
; bandera de la localidad, así que cada sitio pide la suya.
;
; El texto baja a la fila 18, que es la que sigue al dibujo: un .NXI cae
; siempre en las filas 4 a 27 y las columnas 8 a 71, y los dibujos del Amiga
; miden 96 píxeles, que son doce filas de las de ocho. Así que 4 más 12 son 18,
; y de ahí a la 27 quedan las diez de la ventana. Tres de la aventura miden 144
; y se solapan; apenas se nota, porque son pantallas de presentación que
; escriben en su propia ventana 5.
;
; Aquí la fila no la elige el fuente ni la declara el dibujo, al contrario que
; en 1989 (09-graficos.md §9.6): el intérprete pone un .NXI en ese rectángulo y
; en ningún otro, pegado arriba, y lo que el dibujo no llene se queda en el
; color del borde.
; La oscuridad va aquí arriba porque el ZERO 28 de abajo la necesita: a oscuras
; no se ve la habitación. Sin él se dibujaba y la tabla 3 la borraba acto
; seguido con su "WINDOW 0 / CLS", que es un parpadeo de balde —DISPLAY
; descomprime y pinta, y eso se ve—.
;
; Flag 0 encendido y el objeto 0 —la lámpara— ausente. La plantilla oficial lo
; da por supuesto; aquí está medido, porque lo dice la propia aventura en su
; tabla 3, en las tres entradas con ATGT 2 de processes.sce:
;
;   ZERO 0                 hay luz: LISTOBJ y la imagen
;   NOTZERO 0 + PRESENT 0  oscuro con lámpara: lo mismo
;   NOTZERO 0 + ABSENT 0   oscuro de verdad: WINDOW 0, CLS y nada más
;
; Esa tercera es la que deja la ventana gráfica en negro, y es también la que
; prueba que el flag y el objeto son los que la plantilla supone.
> _       _     CLEAR   28
                NOTZERO 0
                ABSENT  0
                SET     28

> _       _     NOTAT   0
                ZERO    28
                PICTURE @38
                DISPLAY 0
                SET     40
                WINAT   18 8
                WINSIZE 10 64

; Y si esta localidad no tiene dibujo propio, la ventana baja igual, porque la
; aventura va a pintar arriba su imagen genérica —el "ZERO 40" de la tabla 3— y
; si no, el texto le cae encima. Va en una entrada aparte y no en la de arriba:
; el DISPLAY tiene que correr con la ventana todavía a pantalla completa.
;
; El NOTAT 0 de las dos está por la pantalla de arranque. La localidad 0 no es
; un sitio: es donde la aventura pregunta antes de empezar, y lo hace con un
; "PRINTAT 15 29" sobre la pantalla entera. Con la ventana ya encogida a las
; filas 18-27 esa fila 15 no existe y el "?" acababa donde podía.
> _       _     NOTAT   0
                ZERO    40
                WINAT   18 8
                WINSIZE 10 64

> _       _     NOTZERO 28
                SYSMESS 0

> _       _     ZERO    28
                DESC    @38

> _       _     PROCESS 3

> _       _     PROCESS 1

/PRO 1

> _       _     PROCESS 4

; Una frase sin verbo deja fVerb a un valor que las entradas comodín de una
; tabla de respuestas de DAAD 1 toman por una dirección, porque comprueban
; "LT 33 14". El 255 es lo que el intérprete de 1989 dejaba ahí, y hace falta a
; los dos lados del PARSE: antes porque si el parser no lo toca queda lo del
; turno anterior, y después porque cuando no hay verbo lo pone a cero.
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

; Si lo que acabó la espera fue el reloj y no el jugador, lo que toca decir es
; que el tiempo pasa, no que no se entiende la orden.
;
; El 87 no es un número de bandera: HASAT se direcciona descendiendo desde la
; 59 —"flag = 59 - (valor div 8), bit = valor mod 8"—, así que el 87 es la
; bandera 49 y su bit 7, que es el que el intérprete pone al vencer el plazo.
; Aquí ponía 49, que por esa misma cuenta es la bandera 53 y su bit 1, o sea el
; banco alternativo de atributos: nunca cierto al vencer el reloj. Y entonces
; caía a la entrada de abajo y La Aventura Original contestaba "Lo siento, no
; entiendo" en vez de su "El tiempo pasa... ¡Y no vuelve!", que es el mensaje
; de sistema 35 y lo tiene escrito. Ver 05-flujo-ejecucion.md §5.
> _       _     HASAT   87
                SYSMESS 35
                DONE

> _       _     SYSMESS 6

/PRO 6

> _       _     WINDOW  1
                WINAT   4 8
                WINSIZE 24 64
                CLS
                SET     255

$limpia
> _       _     MINUS   255 1
                NOTEQ   255 29
                CLEAR   @255

> _       _     NOTZERO 255
                SKIP    $limpia

; CONJETURA: la fuerza y cuánto se puede llevar. Son los valores por defecto de
; la plantilla, no los de esta aventura.
;
; Sin el "LET 1 0" que la plantilla pone aquí. El flag 1 es cuántos objetos
; lleva el jugador y lo mantiene el intérprete, así que ponerlo a cero sólo
; acierta si la aventura empieza con las manos vacías. La plantilla sí, pero
; la segunda parte de La Aventura Original te entrega la lámpara, una llave y
; la comida con que acabó la primera, y entonces el primer INVENTARIO de la
; partida contesta "no llevas nada" con cuatro cosas en la mano. El RESET de
; la línea de arriba ya deja la cuenta como toca.
> _       _     RESET
                LET     52 10
                LET     37 4
                SET     46
                SET     47
