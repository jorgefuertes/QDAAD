# QDAAD

Reimplementación en Go del sistema DAAD de creación de aventuras conversacionales.

Cinco herramientas, y entre ellas un viaje de ida y vuelta: **leer una aventura de la cinta en que salió en 1989 y escribir una cinta que se pueda jugar**.

| | |
|---|---|
| `qundaad` | lee una base de datos DAAD —o la imagen de disco o cinta que la contiene— y devuelve el fuente que la produjo |
| `qdaad` | compila ese fuente y vuelve a dar una base de datos |
| `qpack` | empaqueta una compilación en la cinta, el disco o los ficheros que carga cada máquina |
| `qrun` | juega una aventura aquí, en el terminal, sin emulador |
| `qserver` | sirve un directorio de ellas por SSH, con una cuenta y una partida guardada para cada jugador |

El viaje de ida y vuelta no es una afirmación, es un objetivo del Makefile. En `examples/AO/` está La Aventura Original descompilada, convertida de la versión 1 a la 3 y corregida a mano donde la conversión todavía no llega; `make example-ao` la construye en todos los medios que tiene el port: diecinueve árboles, cada uno con su Makefile. La parte 1 del disco se ha jugado entera en ZEsarUX, y la 2 hasta donde se ha llegado. Ver [su README](examples/AO/README.md), en inglés.

## Qué se comprueba, y contra qué

Seis de estas comparan nuestra salida con la de las herramientas de referencia. La referencia es DAAD Reborn, de Uto, salvo en las imágenes del MSX2, donde es msx2daad, de Natalia Pujol — ver [Agradecimientos](#agradecimientos).

| `make` | | |
|---|---|---|
| `decomp-all` | descompila todas las ediciones y las contrasta entre sí | **38 parejas** |
| `recompile-all` | le pasa cada descompilación al compilador de referencia | **66 aceptadas** |
| `compile-all` | convierte cada edición a la versión 3 y la vuelve a compilar | **66 compiladas, 0 fallos** |
| `compare-drf` | lee cada fuente con los dos analizadores y compara lo que entendió cada uno | **70 iguales, 0 distintos** |
| `compare-drb` | enlaza cada fuente con los dos generadores y compara las bases de datos y el .XMB | **403 iguales, 0 distintos** |
| `compare-daadmaker` | empaqueta cada fuente en las cuatro cintas de Spectrum con los dos empaquetadores | **252 iguales, 0 distintos** |
| `compare-scrmaker` | convierte las mismas imágenes con el conversor de referencia, para tres destinos | **14 iguales, 0 distintos** |
| `compare-imgwizard` | convierte las mismas pantallas y el mismo juego de caracteres con las herramientas de msx2daad | **6 iguales, 0 distintos** |
| `compare-zx0` | comprime cada pantalla con el compresor ZX0 de Einar Saukas y la lee de vuelta | **1450 bloques, 0 distintos** |

`compare-drb` cubre seis destinos por fuente, para que el orden de bytes, el relleno, el byte de cabecera propio del MSX2 y las dos direcciones base de Commodore queden ejercitadas, y `compare-daadmaker` cuatro cintas: la de 48K, la de 128K, la de esxDOS y la del ZX-Uno, que son cuatro intérpretes detrás del mismo cargador. Lo que salta el primero es lo que la referencia no enlaza; lo que salta el segundo son los fuentes en idiomas que su compilador no habla y los que no caben en un Spectrum de 48K. `compare-scrmaker` cubre tres formatos de imagen salidos del mismo conversor: el `.MSD` del PC, el `.ZX` de esxDOS y el `.ZXU` del ZX-Uno.

**Ninguno de los nueve corre en un clon.** Todos leen `work/`, que son los juegos originales y los checkouts de las propias herramientas de referencia: gigabytes que no son nuestros y que no están en este repositorio. Así que son cosa de ejecutar aquí, con `work/` puesto, y lo que corre en cada empujón es el resto:

| | |
|---|---|
| `make lint` | los linters y `govulncheck` |
| `make test` | la batería, que deja dicho en el resumen cuántos tests saltó por falta de `work/` — unos setenta |
| `make qtest` | las dos partes de La Aventura Original jugadas enteras en dos árboles, y los xmensajes |
| `make example-ao` | el `make dist` de cada árbol: cintas, discos, carpetas, un `.ST` y un `.adf`, guardados como artefactos de la ejecución |

El último es el que de verdad merece la pena. Las imágenes están en el repositorio —151 pantallas, las tipografías y las pantallas de carga—, así que un clon construye los mismos seis ficheros que esta máquina, y de cualquier commit se puede bajar la cinta o el disco y cargarlo en un emulador sin compilar nada.

## Publicaciones

`make dist` construye las cinco herramientas para seis máquinas y deja cada juego en un archivo, con un fichero de sumas al lado:

```text
QDAAD_v1.0.1_Linux_amd64.tar.gz    QDAAD_v1.0.1_Windows_amd64.zip
QDAAD_v1.0.1_Linux_arm64.tar.gz    QDAAD_v1.0.1_Windows_arm64.zip
QDAAD_v1.0.1_OSX_amd64.tar.gz      QDAAD_v1.0.1_checksums.txt
QDAAD_v1.0.1_OSX_arm64.tar.gz
```

```sh
sha256sum -c QDAAD_v1.0.1_checksums.txt   # shasum -a 256 -c en un Mac
```

La versión es el tag y nada más. Da nombre al archivo y va enlazada dentro de los cinco binarios, así que `qdaad --version` responde lo mismo que decía la descarga: no hay ningún número escrito en el fuente del que pueda separarse. Una compilación hecha en un árbol sin tags dice `dev`, que es lo que es.

Subir un tag es lo que hace una publicación, y lo único que la hace: el workflow ejecuta `make dist`, se niega a seguir si los binarios no dicen lo mismo que el tag, y publica los archivos con unas notas generadas a partir de lo que cambió desde el tag anterior.

`compare-zx0` es el único que no pide bytes iguales, y el único cuya referencia no es de Uto. Cada imagen que lleva un Spectrum va comprimida con ZX0, y lo que se exige es que **sus** flujos se lean con **nuestro** descompresor. Es la única manera de distinguir una lectura correcta del formato de una que sólo es consistente consigo misma: la ida y vuelta no lo distingue, porque un compresor y un descompresor que entienden mal lo mismo se entienden entre ellos, y un desplazamiento mal codificado no es una imagen que se vea mal, es una imagen que manda al intérprete a paseo por la memoria. También resuelve cuál de los dos modos de ZX0 es el que lee el intérprete. El fuente de su compresor viaja junto al intérprete, así que el oráculo está en el árbol; ver [internal/zx0](internal/zx0/zx0.go).

No se piden bytes iguales porque dos compresores de un mismo formato son dos programas — pero los tamaños ya coinciden. El nuestro elegía de forma ávida al principio, y esta comparación midió lo que costaba: una décima parte por encima del suyo, y un tercio en el peor bloque. Así que la elección se reescribió como el mismo camino más corto que recorre él, y los dos empatan al byte en los 1450 bloques. Eso se informa, no se exige.

## qundaad, el descompilador

```sh
go build -o dist/qundaad cmd/qundaad/qundaad.go

qundaad decompile --input PART1.DDB              --output src/
qundaad decompile --input ORIGINAL.ADF           --output src/
qundaad decompile --input "Aventura Original.dsk" --output src/

# solo lo legible: sin copias de los binarios originales
qundaad decompile --input ORIGINAL.ST --output src/ --no-binaries
```

La entrada puede ser la base de datos suelta o **la imagen del disco o la cinta original**. Una imagen se abre, se recorre y cada base de datos que haya dentro se descompila en su propio directorio.

La salida es UTF-8, legible y modificable hoy, repartida en un fichero por sección y unida con `#include` desde `game.sce` — que es como se organizaban los fuentes de la época: el manual de 1991 avisa de los peligros de «incluir un fichero TOK que contenga otro `/TOK`», advertencia que solo tiene sentido si trocear era lo normal.

**Es fuente que un compilador acepta**, no un listado, y no sólo el nuestro: `recompile-all` le pasa cada descompilación a DAAD Reborn Compiler 0.40 y las 66 se aceptan, devolviendo la codificación a ISO-8859-1 y dejando fuera la sección `/TOK`, que la versión 3 quitó.

Tres de ellas se aceptan y no hay que fiarse: las tablas de proceso de Cozumel en Spectrum siguen sin poder leerse, y su fuente lo dice en la cabecera. Compilarlas daría un juego, pero no ese.

Junto al fuente van dos directorios más: `chr/` con las tipografías y `gfx/` con las imágenes. De cada cosa se guarda **el binario tal como venía y su conversión a PNG**, y de los archivos de ilustraciones también cada dibujo por separado, con un índice que dice qué localidades usan cada uno y con qué paleta. Con `--no-binaries` se dejan solo las conversiones, que ahorra la mitad del espacio.

### Lo que deduce en vez de suponer

Una `.DDB` no declara casi nada de lo que hace falta para leerla. `qundaad` no se fía de tablas indexadas por plataforma —de ahí que las herramientas de referencia den una base de datos de PC por *little-endian* cuando no lo es— y lo saca de los propios datos:

- **Orden de bytes y tamaño de cabecera**, probando las cuatro combinaciones y quedándose con la que hace que la cabecera se describa a sí misma. En estas cinco aventuras aparecen las cuatro.
- **La dirección de carga**, cuando la base de datos no es un fichero sino que está incrustada en un programa o puesta a pelo sobre un disco. Sus punteros son direcciones absolutas, y el vocabulario delata dónde se cargó todo — pero solo va *casi* pegado a la cabecera, porque algunas compilaciones dejaron relleno entre las dos: 6 bytes en el Amstrad PCW y 26 en Los templos sagrados. Así que se prueba cada anchura de relleno que tenga una palabra al final, y decide la lectura que cuadra. De ahí sale el `0x100` del PCW, que es donde CP/M carga un programa.
- **Si hay tabla de compresión**, que es opcional: la versión CGA de El Jabato se compiló sin ninguna.

### Soportes que abre

`internal/media` lee el contenedor de cada máquina, porque una base de datos casi nunca es un tramo contiguo de bytes en el medio original:

| Soporte | |
|---|---|
| Amiga `.ADF` | OFS (con cabecera en cada bloque de datos) y FFS |
| Atari ST y MSX `.ST`, `.DSK` | FAT12 |
| Commodore `.d64` | CBM DOS, sectores encadenados |
| Amstrad y Spectrum `.DSK` | CPCEMU, variante original y extendida |
| Amstrad CPC, PCW y Spectrum +3 | CP/M, cuando el disco lleva directorio |
| Cintas `.TZX` y `.CDT` | los 25 tipos de bloque del formato |
| Commodore `.TAP` | no: guarda los pulsos, no los bytes |

Los discos `.DSK` vienen **de dos maneras, y el contenedor no dice cuál**. Unos son volúmenes CP/M corrientes: los del Amstrad PCW nombran sus ficheros, y resulta que el disco de Spectrum +3 de Cozumel también. Otros se formatearon para el cargador del propio juego y no son más que una tira de sectores. La prueba es leer el directorio — y tiene que ser una prueba severa, porque un disco de programa y de gráficos tiene sectores que pasan por directorio si se les deja.

Donde no lo hay, se buscan las bases de datos por firma entre los sectores y se las obliga a demostrar que lo son —cabecera coherente, un vocabulario cuyas palabras son palabras, tablas de texto y conexiones que leen, y prosa que parece prosa— antes de aceptarlas.

## Las imágenes y las tipografías

Las tipografías son 2176 bytes: **cabecera AMSDOS de 128 y 256 glifos de ocho filas**. Que lleven la cabecera de Amstrad hasta en la versión de PC dice de dónde salió la herramienta — Aventuras AD trabajaba en CPC y PCW. Las letras se dibujan en seis columnas de las ocho; los glifos del 128 en adelante no son letras sino **tramas de sombreado**, y esas sí usan las ocho.

De ahí sale además la confirmación del juego de caracteres de DAAD leída en los propios bitmaps, no en el código de otras herramientas: 16 = ª, 17 = ¡, 18 = ¿, 19 = «, 20 = », 21 a 25 = á é í ó ú, 26 = ñ, 27 = Ñ, 28 = ç, 29 = Ç, 30 = ü, 31 = Ü.

Las **portadas** se dibujan en las cuatro rutas: CGA modo 4 con sus bancos entrelazados, EGA modo 0Dh en cuatro planos, y Degas de 68000 — que en Atari entrelaza los planos por palabra y en Amiga los guarda enteros, cosa que el fichero no dice y hay que tomar del soporte.

Hay **tres compresiones**, una por generación, y ninguna es un formato conocido. La del PC salió del propio compresor: `DMG.EXE`, el gestor de gráficos que construyó estos archivos, sigue viniendo con la entrega de 1991, y su rutina en `0x3b4f` cuenta cuántas veces sale cada valor de byte en la imagen, se queda con los cuatro más frecuentes y escribe la imagen byte a byte — salvo que un byte de esos cuatro va seguido de la cuenta de cuántas veces se repite. Cuántos de los cuatro reciben ese trato se decide probando los cuatro y quedándose con el que menos ocupa. Al leerla, 189 de las 191 comprimidas dan exactamente el tamaño que dice su cabecera habiéndose comido el flujo entero.

Las otras dos son las de 68000, y ninguna cede a ningún esquema estándar: cada píxel son cuatro bits, y la cabecera lleva **una máscara de dieciséis bits que dice qué colores van seguidos de una repetición**. Como el significado de los cuatro bits siguientes depende del color recién leído, no hay esquema estándar que encaje. Salió leyendo los intérpretes con `objdump -m m68k`: la rutina `0x20aa` del Atari de La Aventura Original, y la `0x269a` de Los Templos Sagrados.

Hay dos generaciones de archivo y el fichero no dice cuál es. Las aventuras tardías ensancharon la ranura de 44 a 48 bytes y cambiaron de dónde se sacan los píxeles —un nibble de un longword en vez de un bit de cada uno de cuatro bytes—, y sus ediciones de PC llevan el mismo archivo con los bytes al revés. Se prueban las formas y se queda la que cuadra: un archivo pone su primera imagen justo donde acaba su tabla de ranuras, y solo la lectura correcta la deja ahí.

### Los dibujos de las ediciones de 8 bits

Las aventuras españolas de 1989 no llevaban mapas de bits. Un dibujo allí es un programa: una tira de órdenes que un motor ejecuta para trazarlo, con una tabla plana de punteros en la cola del bloque diciendo dónde empieza cada uno. Nada marca el bloque, así que se encuentra probando cada desplazamiento como su final y dejando que la disposición lo acepte o lo rechace: una tabla ordenada, que se cierra a sí misma y se acota a sí misma; un registro por dibujo que cuadre con ella al byte; y después, cada dibujo teniendo que llegar a su retorno justo donde empieza el siguiente.

Los dos motores están leídos, y son el mismo diseño dos veces. El del Spectrum pone el opcode en los tres bits bajos, traza con el `DRAW` de la ROM y colorea por atributos; **el del Amstrad lo pone en los bits 1 a 3**, llama al firmware y colorea con cuatro plumas y una paleta de 27 tintas que fija el registro de cada dibujo. Su bloque acaba en `0x9E00` y no en el techo de la memoria, porque de `0xC000` para arriba está la pantalla, y su lienzo lo ancla un `GRA SET ORIGIN 0,32` que el intérprete hace antes de que se dibuje nada — que es lo que hace que el marco con el que abre cada escena caiga en las catorce filas de carácter que pide su registro.

Cada dibujo sale como listado, como PNG y como la pantalla tal cual la tenía la máquina: 6912 bytes para un Spectrum, un modo 1 y sus cuatro tintas para un Amstrad. El formato entero está en [09-graficos.md](docs/DAAD_v2_v3_Research/09-graficos.md) §9.

Ahora mismo se convierten **1798 imágenes**: tipografías, portadas e ilustraciones, en todas las máquinas cuyas bases de datos se pueden leer.

## qdaad y qpack, el camino de vuelta

```sh
go build -o dist/qdaad ./cmd/qdaad
go build -o dist/qpack ./cmd/qpack

qdaad compile -i game.sce -o build/ -f build -m zx -s 48k -v 3 --part 1
qpack -f tap -o GAME --name GAME build/      # GAME.tap
```

Las dos eran una sola orden y se separaron porque son dos trabajos. Compilar va de un fuente y da una base de datos; empaquetar va de una **release**, que va de una máquina. `qpack` escribe `tap`, `tzx`, `dsk`, `dir` —todo lo que la máquina necesita como ficheros sueltos—, `cdt` para una cinta de Amstrad, `st` y `adf` para los disquetes de las dos máquinas de 68000, `d64` para el de un Commodore, `win`, `macos` y `linux` para una compilación de PC alrededor de ADP, que se juega en el ordenador desde el que se lee esto, y `qrun`, que es un `.qdb`: un fichero con una cabecera que dice qué aventura es y detrás nuestro propio contenedor y los dibujos como PNG, para el jugador de consola.

Lo que entra en una release además de la base de datos lo declara el fuente, así que el mismo directorio de compilación sirve para cualquiera de ellos:

```text
; qdaad: charset=gfx/chr/udg.chr    la tipografía, que la versión 3 no trae
; qdaad: images=gfx/scr             un directorio de pantallas de Spectrum
; qdaad: loading=gfx/loading.scr    la imagen que se enseña mientras carga el resto
```

Una **cinta de 48K** es un solo flujo: un cargador en BASIC que aparta RAMTOP, y detrás la pantalla de carga, el intérprete, la base de datos, el bloque de gráficos y tantas imágenes como quepan en la memoria que queda. El cargador está escrito y no prestado, y son los mismos bytes que escribe daadmaker, hasta el espacio sobrante de una de sus líneas —que es lo que hace que `compare-daadmaker` signifique algo—. Un `tzx` son los mismos bloques envueltos, 46 bytes más gordo.

Una **cinta de 128K** es esa misma cinta con los bancos de encima de `0xC000` puestos a trabajar, y es la única versión que se queda con lo mejor de los dos lados: una cinta que repartir y el sitio de una máquina de disco. Los cuatro bloques de debajo de la ventana son los del 48K, en las mismas direcciones, y detrás va un bloque **sin cabecera** por cada banco con algo dentro. Sin cabecera porque no los carga el BASIC: el cargador carga lo que vive debajo de `0xC000` y salta, y es el intérprete el que lee el resto por su cuenta y mete cada bloque en el banco que diga el índice.

Primero entran los xmensajes, cada trozo al principio de su banco, porque el desplazamiento que lleva un `XMES` es una posición sobre todos ellos puestos en fila: el intérprete divide por el tamaño del banco para saber cuál es. Después las imágenes, de mayor a menor, a lo que quede de los bancos 3, 4, 6 y 7, luego al banco 1 detrás de los 512 bytes del RAMSAVE y los 6912 del búfer de imagen, y al final a lo que la base de datos haya dejado del banco 0. Que es toda la diferencia que supone: la segunda parte del ejemplo lleva 41 dibujos en una cinta, donde la cinta de 48K de la misma aventura lleva cuatro, y además lleva xmensajes, que una cinta de 48K no puede tener de ninguna manera porque no hay sistema de ficheros de donde leerlos.

Una imagen aquí es el mismo fichero que lleva un +3 —`SCRMAKER` escribe los dos con un solo procedimiento, cinco bytes de geometría y la pantalla recortada como un único flujo ZX0—, así que hay un formato de imagen para las dos máquinas.

Este destino estuvo un tiempo rechazado por una lectura del revés que vale la pena contar. DAAD READY retiró un destino de 128K en la versión B, y era el que se apoyaba en ZXDAAD128, al que llamaba `EXPERIMENTAL_ZX128K`; el destino `ZX128K` se quedó y le pusieron un intérprete nuevo derivado del fuente original de DAAD. Es `DS128KE3.BIN`, que va embebido aquí, y el 3 del final es la versión para la que sirve.

Un **disco de +3** son los ficheros sueltos, y va escrito en el formato propio del +3 y no en el DATA del CPC, que es el que sigue llevando un disco de CPC. La diferencia son dieciséis bytes en el primer sector de la pista 0 —la especificación del disco— y la razón es el byte que hace 7 de ella: cuántos bloques ocupa el directorio. Un disco DATA no lleva especificación, así que la respuesta son 64 nombres y no hay discusión; diciendo cuatro bloques en vez de dos son 128, por dos kilobytes de un disco al que le sobran ochenta. Una imagen es un fichero y un fichero es un nombre, así que en una aventura con un dibujo por localidad lo que se acaba antes son los nombres.

La especificación es la del disco de la propia Aventura Original, leída de él, con ese byte cambiado. Verificado en un +3: el menú carga el disco, un `CAT` saca todos los nombres, y el espacio libre que dice es la aritmética de los campos que se movieron y no la de sus valores por omisión.

Una **tarjeta de esxDOS** es una carpeta, y la máquina vuelve a ser el 48K. esxDOS no es un Spectrum: es el sistema operativo que llevan los interfaces DivIDE y DivMMC, que le dan a un Spectrum de verdad una tarjeta SD o CF, y por eso el destino lleva el nombre del sistema y no el de un modelo. Así que la release es la cinta del 48K con el intérprete que sabe de la tarjeta, y al lado las imágenes como `000.ZX` y los textos como `0.XMB` —los nombres son del propio intérprete, que los lleva dentro como cadenas— y la carpeta es la raíz de la tarjeta.

El reparto es el del +3: de las imágenes no viaja nada en memoria, así que el índice se queda vacío y el intérprete abre un fichero cuando un `PICTURE` nombra uno. Y lo que compra es lo mismo también: todos los dibujos en vez de los cuatro que caben en una cinta de 48K, y xmessages, que una máquina de cinta no puede tener de ninguna manera por no tener sistema de ficheros.

Una imagen es el más sencillo de los formatos de aquí: siete bytes de geometría y después la pantalla con su entrelazado deshecho, sin comprimir. Una tarjeta es lo bastante rápida como para que la nota de la propia DAAD READY sobre este destino sea que no se nota, y `compare-scrmaker` contrasta los ficheros con los de `SCRMAKER` byte a byte, igual que hace con los del PC.

Una **tarjeta de ZX-Uno** es esa tarjeta otra vez, desde una máquina que es un Spectrum por aritmética y no por nacimiento: una FPGA que puede serlo, con el lector dentro en vez de colgando del puerto de expansión. Así que la release tiene la misma forma —la cinta del 48K, las imágenes al lado, los textos como `0.XMB`—, y la cinta no sólo tiene la misma forma sino los mismos bytes, que es lo que dice la cuarta pata de `compare-daadmaker`. Lo único que cambia es el intérprete.

Lo que hace distinto son los dibujos. Pone el SCLD en el hicolor de Timex y enciende ULAplus, con lo que una imagen lleva un color por cada línea de barrido en vez de uno por celda, y además su propia paleta delante de los dos. El fichero son 9 bytes de geometría, los 64 de esa paleta, la pantalla con su entrelazado deshecho y después los colores dispuestos igual: `.ZXU`, y el tercer destino de `compare-scrmaker`.

**Este arte no usa nada de eso, y el destino está aquí igualmente.** Todos los dibujos de los árboles están trazados de los vectores de 1989 y llevan el color de una celda y no más, así que a cada línea de barrido se le da el color de la celda en la que cae y la pantalla sale lo que enseña un +3: los mismos píxeles, los mismos colores y el mismo clash donde el arte siempre lo tuvo. La paleta que se emite son los 64 bytes del propio intérprete, leídos de él en vez de inventados, dispuestos para que un atributo corriente se pinte como lo pintaría un Spectrum corriente —que es también por lo que el texto conserva sus colores—. El margen del modo está ahí, esperando a un arte dibujado para usarlo.

Lo que la máquina le compra a una aventura es la tarjeta, y lo que eso vale se ve en `examples/AO/Sinclair/ZXUno`. Sus fuentes son los **textos de las ediciones de 16 bits**, los largos, y lleva **todos los dibujos de la edición de Spectrum** —28 y 41— donde una cinta de 48K con esos mismos textos largos no habría tenido sitio para ninguno. De los dibujos no viaja nada en memoria, así que la base de datos se queda con el espacio: 12,0 KiB y 17,2 KiB, las dos puestas en `0x8400`. Es una edición que ningún Spectrum de 1989 podía sostener.

Un **disco de MSX** es un disquete de 720K con los ficheros sueltos, y la máquina es la sorpresa de este empaquetador: un MSX de 1985 escribía disquetes FAT12, los mismos que un PC, con las mismas tablas y los mismos nombres de ocho y tres. Así que no hay formato que averiguar ni nada de los contenedores que necesitan las máquinas de 8 bits.

Por encima de ese contenedor hay dos máquinas, y sólo comparten el disco. El **MSX de 1985** corre el intérprete Z80 propio de DAAD, así que tiene cargador, bloque de gráficos y una base de datos puesta en `0x0100`, como la tienen un Spectrum y un Amstrad. Lo que MSX-DOS ejecuta es `MSXDAAD.COM`: se relocaliza a `0xA500`, lee `DAAD.MDG` y `DAAD.DDB` en `0x0100` —y sube el primero contra `0xB000` después, porque hay un solo búfer y lo quiere la base de datos—, luego carga `DAAD.Z80` en `0xB000` y salta allí.

Un dibujo es un `.MS2` y el formato no está escrito en ninguna parte: se leyó de `DMSXIEF3.BIN`, cuya rutina de imagen en `0xB1BB` toma un byte de altura, lo divide por ocho y copia esas tantas tandas de 256 bytes a la VRAM `0x0000` y otras tantas a `0x2000`. Una fila de caracteres de una tabla de SCREEN 2 **son** 256 bytes, así que un bloque es una fila y en el fichero no hay nada codificado ni contado. Es el formato más sencillo de aquí y el único que no necesita deshacer entrelazado: un SCREEN 2 guarda juntos los ocho bytes de una celda donde un Spectrum los guarda a 256 de distancia.

Colorea cada línea de barrido donde un Spectrum colorea cada celda de ocho, así que este arte se expresa exacto: la pareja de cada celda repetida por sus filas. Lo que es nuestro y no tiene con qué contrastarse es **en qué color de MSX se convierte cada uno del Spectrum** —quince colores contra ocho y un BRIGHT, con dos verdes y dos rojos donde el Spectrum tiene uno de cada—, así que los ocho normales toman los colores oscuros y los ocho brillantes los claros, y el blanco normal pasa a gris para que el blanco brillante tenga sitio propio.

De nada de eso hay comparación byte a byte, y ésa es la posición de esta máquina y no un descuido. La única herramienta que escribe un `.MS2` es `TOOLS\MALUVA\sc2daad.exe`, un binario PE32 sin fuente, y `SCRMAKER` —que lo sustituye para las máquinas cuyos intérpretes salieron del fuente propio de DAAD— **no tiene destino MSX**: su lista es SPECTRUM, SPECTRUM128, C64, SPECNEXT, ZXUNO, CPC, PC y SAM, que es justo por lo que `MSX1.BAT` llama a SC2DAAD donde los BAT de Spectrum llaman a SCRMAKER. Es la posición del Commodore otra vez y se resuelve igual: leer el formato del intérprete, que el test descodifique lo que el empaquetador escribe con la aritmética de ese mismo intérprete, y después mirarlo en la máquina.

**No hay pantalla de carga, y lo dicen las constantes del propio cargador.** Lee `DAAD.SC2` en `0xA625` y copia `0x3800` bytes de ahí, lo que pide memoria hasta `0xDE2C`; la TPA acaba en `0xD606`, medido por la entrada de BDOS en `0x0006` bajo el MSX-DOS que esto escribe. La carga pasa por encima del sistema operativo y la siguiente llamada a BDOS se lleva la máquina por delante. Las dos cifras son constantes de un binario que no hicimos nosotros, así que no es que nuestra imagen sea grande: no cabe ninguna, y una release la rechaza en vez de escribir un disco que se cuelga. El kit también la trata como opcional. No se pierde nada: el marco de la portada es el dibujo 044, uno como cualquier otro, y sale con sus diez mensajes de créditos dentro.

El **MSX2** de al lado no comparte nada de eso por encima del disquete: el intérprete es un `.COM`, la aventura es un fichero al lado y MSX-DOS los encuentra por el nombre.

Del disquete del Atari, que escribe el mismo código, lo separan tres números y un sector: 112 nombres en el directorio donde el Atari tiene 224, `0xF9` como descriptor de medio donde un PC pone `0xF0`, y un primer sector que es de la máquina y no de MS-DOS. Ese último muerde: el bloque de parámetros que lee un MSX es el que tenía MS-DOS en 1983 y termina en el byte 29, y los campos que DOS añadió después caen en el byte 30, que es justo donde un sector de arranque de MSX guarda el código que arranca el disco. Escribirlos es pisar lo que lo arranca.

El intérprete tampoco es de DAAD: es **msx2daad**, de Natalia Pujol, que es DAAD escrito otra vez en C —el mismo que sigue `internal/vm` condacto a condacto— y todo lo de la release es suyo. Las imágenes sobre todo: a las demás máquinas se les entregan píxeles, y a ésta se le entrega **la grabación de una orden al chip de vídeo**. Un `.IM8` es un mandato del V9938 y detrás los píxeles que ese mandato tiene que tragar, troceados a lo que cabe en el buffer del motor. Dos cosas de ahí no se adivinan, y `make compare-imgwizard` es lo que las fija: el primer píxel **no viaja con los demás** —va precargado en el registro de color del chip, y mandarlo dos veces corre cada fila un píxel— y dónde se corta cada trozo lo decide una búsqueda que encoge su bocado un veinteavo cada vez, así que un trozo con un píxel de más es un fichero distinto de ahí hasta el final.

Los trozos van en **compresión por repetición**, que es lo que usa el destino del kit, y es una decisión de velocidad y no de tamaño. El motor lee tres formatos, y los tres están cronometrados en un Philips NMS 8250 sobre el mismo dibujo, contando los jiffies de la propia máquina dentro del intérprete:

| | leer | dibujar | total |
|---|---|---|---|
| repetición | 0,36 s | 0,26 s | **0,62 s** |
| sin comprimir | 0,94 s | 0,12 s | 1,06 s |
| ZX0 | 0,24 s | 4,28 s | 4,52 s |

ZX0 da con mucho el fichero más pequeño —160 KiB contra 257 en los veintinueve dibujos de la parte 1— y es **siete veces más lento de pintar**, que es la lección entera de este destino. `unRLE_Data` y `copyCmdData` vuelcan directamente al puerto de datos del chip; `dzx0Data` no puede, porque descomprime en una tira escondida de memoria de vídeo y después la copia de vuelta, y ese viaje cuesta mucho más que los bytes que ahorró leyendo.

El juego de caracteres también es una imagen, porque el motor dibuja el texto copiando los glifos de la memoria de vídeo. Va en dos mitades: las primeras 32 filas al principio de la memoria de vídeo y las otras 40 a y=256, debajo de lo que alcanza una pantalla de 212 filas. Lo que baja la segunda mitad es `GLUE.IM8`, trece bytes de los que nueve son un trozo que fija un desplazamiento y no lleva un solo píxel. Construir uno es reproducir la cadena de tres herramientas del kit: los glifos dibujados en un mapa de 256 por 72 dejando fuera los códigos de control y rotando las dos mitades dieciséis posiciones en sentidos opuestos, cada una desbordando a la fila de arriba o la de abajo. `compare-imgwizard` contrasta ese mapa con el de `chr2png` píxel a píxel, porque dos de las tres herramientas del kit ya no arrancan: `scrconv` es de la época de PHP 5 y muere en una llamada estática a una clase que no lo es.

Pelado, el disco es para leer: el jugador arranca su propio MSX-DOS y escribe `MSX2DAAD`, que es como se juega una release de PCW desde un disco de CP/M y por la misma razón — el sistema no es nuestro para repartirlo. `--boot` es la otra respuesta, y entonces MSX-DOS, su intérprete de órdenes y un fichero de arranque van delante de la aventura y el primer sector recibe el código que los carga.

Dos condactos de los 128 de DAAD paran a este intérprete en vez de pasar de largo, y una aventura escrita para cualquier otra máquina puede llevarlos sin que nadie lo haya notado nunca. Uno es `MOUSE` y el otro `CALL`: msx2daad no tiene ninguno de los dos y saca **Game Error 5, «Illegal CondAct»**, donde todos los intérpretes de 1989 los leen y no hacen nada — que es lo que hace también `internal/vm`, a propósito y por lista. La Aventura Original lleva un `MOUSE 2` en la segunda entrada de su proceso de apertura, así que un port directo se para en esta máquina justo después del texto del título. Quitar el condacto es cosa del port y no del empaquetador: no hace nada en ninguna parte, y un compilador que tirase en silencio lo que pide un fuente sería peor cosa que un error.

Hay un byte de la base de datos que es sólo de esta máquina, y conviene saberlo porque nada avisa cuando está mal. El byte 2 de una cabecera DAAD es el carácter nulo de `/CTL` —un subrayado, 95, en todas las bases de datos que se han hecho, y que no lee ningún intérprete—, así que msx2daad se lo quedó para el subdestino: cuál de sus seis pantallas y qué anchura de carácter. Una base de datos que lleve 95 ahí está pidiendo la pantalla 100, y eso se ve como un intérprete que arranca, monta una pantalla y se vuelve a la línea de órdenes sin decir nada. `compare-drb` compila para MSX2 por ese byte y nada más.

Un **disco de CPC** es el intérprete, la base de datos y el bloque de gráficos pegados en un binario a la manera de MCRF, y detrás las imágenes, una por fichero: el intérprete las abre por nombre cuando un `PICTURE` pide una. Son ellas las que se quedan sin sitio, porque en esta máquina no hay compresión ninguna —el intérprete lee una imagen directamente a la memoria de vídeo—, así que un dibujo de catorce filas de carácter son dieciséis kilobytes de un disco con ciento setenta y ocho. `--lines` es donde se negocia eso, y es el `IMGLINES` de DAAD con otro nombre: doce filas reducen a la mitad cada imagen, porque doce es lo máximo que deja compartir un registro de 2K a dos bandas de una misma imagen. Lo que se queda fuera se nombra, no se tira en silencio.

Pedirle pantalla de carga a una release de CPC la convierte de un fichero en tres —el cargador, la imagen y el juego—, porque enseñar algo antes de que arranque el intérprete exige un programa que corra antes que él. El cargador pone el modo y la paleta, sube la imagen y carga el juego por debajo. Lo único que no se deduce de ningún papel son sus cuatro primeras instrucciones: `RUN` entra en un binario por MC START PROGRAM, que reinicia el firmware y se lleva por delante los parches de AMSDOS, así que un cargador que simplemente abra un fichero recibe un «Press PLAY» con el disco metido. Recorrer las ROM de fondo, preguntar cuál responde a `DISC`, reiniciar con todas activas y después inicializar esa por número es lo que lo arregla — y es la secuencia del propio intérprete, leída en `0x2458`.

El cargador de cinta no lleva nada de eso, y el motivo es la misma secuencia leída al revés: el paseo por las ROM, él solo, devuelve AMSDOS en cualquier máquina que tenga unidad, y a partir de ahí cada fichero que el cargador pide se le pide a un disco que no está. Tal como lo deja MC START PROGRAM, el firmware ya está leyendo la cinta por la que entró el `RUN`, que es todo lo que una cinta necesita.

Una **cinta de CPC** es un `cdt`, y no es la cinta del Spectrum envuelta: el Amstrad tiene formato propio —un fichero troceado en bloques de 2K, cada bloque escrito como un registro de cabecera y otro de datos, y cada registro en segmentos de 256 con un CRC-16/CCITT detrás de cada uno—. Los pulsos y la suma están leídos de la cinta de Amstrad de la propia Aventura Original. Y lo que hace con las imágenes de la aventura es la otra mitad. A una cinta no se le puede preguntar en cualquier orden, así que no van en ella: van **a memoria junto con el juego**, comprimidas con ZX0, y dos parches de tres bytes apuntan al intérprete hacia ellas en vez de hacia un fichero. Así una imagen baja a unos 1300 bytes, y lo que queda libre entre el final del juego y el bloque de gráficos del intérprete da para una docena larga; las demás se nombran. El intérprete ya pregunta si la imagen está antes de pintarla y ya acepta un no por respuesta, así que una que no quepa sale como ninguna imagen y no como un cuelgue — y cuando no cabe ninguna, se le quita la pregunta entera para que la cinta no vuelva a parar a pedir casete.

`--ram 128` es donde la docena se convierte en todas, tanto en cinta como en disco. Los cuatro bancos libres de un 6128 son 64K que el intérprete no toca nunca —no escribe en más puertos que los del PPI y deja en paz la configuración de memoria de la puerta lógica de principio a fin—, así que ahí van las imágenes, llenando un banco tras otro, y el cargador conmuta cada uno a la ventana de `0x4000` según lo lee. Las 28 imágenes de la primera parte de La Aventura Original caben con sitio de sobra. Vale tanto para disco como para cinta, y `--ram 128` lo dice en los dos: un disco de 128K se lee una vez y no se vuelve a tocar, mientras que uno de 64K abre un fichero cada vez que el jugador entra en una localidad. La release no arranca en un 464 ni en un 664, y ese es todo el precio.

Un **disco de Commodore 64** es el único contenedor de aquí que no se construye: **se rellena**. DAAD READY parte de su propio `C64_<IDIOMA>.D64` y escribe dentro con el `c1541` de VICE, y esa plantilla no es un disco vacío: ya lleva el cargador de 214 bytes que el jugador arranca y sus pistas 1-7 y 28-35 están llenas de restos de otro disco en bloques que el mapa da por libres. `qpack` hace lo mismo y los conserva, porque es lo que permite medir una release contra una de verdad: `Barron_C64.d64` y la plantilla de la que salió difieren en exactamente 236 sectores, y todos pertenecen a un fichero escrito o al directorio.

Así que `media.D64Write` tuvo que colocar los bloques como los coloca la unidad, y la asignación está deducida de ese disco y no mirada en ningún sitio: el primer bloque de un fichero va a la pista más cercana al directorio, buscando hacia fuera y alternando por debajo y por encima —17, 19, 16, 20—, y de ahí en adelante el fichero se queda en su pista y salta diez sectores por bloque, moviéndose una pista más afuera cuando se llena. Predice los dieciocho ficheros de Barron bloque a bloque.

Los ficheros son cinco nombres y los dibujos: `APART1`, con el juego de caracteres empalmado dentro del `apart1.prg` del kit; `BPART1`, la aventura detrás de los dos bytes de dirección de carga que son el `-ch` de DRB; `EDI` o `SDI`, el intérprete con el nombre que termina el cargador; los textos como `00`, `01` y así, sin extensión porque un nombre de 1541 no tiene dónde ponerla; y `NNN64` por cada dibujo.

Una release empieza además por un **programa en BASIC nuestro**, que es la única pieza de aquí escrita en vez de convertida. El kit no tiene ninguno: el jugador teclea `LOAD"DAAD",8,1` y `SYS 384` y la pantalla se queda negra los ochenta segundos que tardan los ficheros en salir de un 1541. El nuestro se llama como la release, así que es `LOAD"AO1",8` y `RUN`, y con `--loading` pone una portada antes.

Que una portada sea posible es un detalle del mapa de memoria: el bitmap que usa el intérprete está en `$E000`, bajo la KERNAL, y nada de lo que carga la aventura llega ahí —el intérprete está en `$0801`, la base de datos en `$3880` y `apart1` en `$C3CE`—. Una imagen puesta ahí antes de empezar sobrevive toda la carga, y lo que se la lleva es el intérprete pintando su primera pantalla.

La portada es también la única imagen de esta máquina en **multicolor**, 160 por 200 con tres tintas por celda. Los dibujos no pueden serlo: los pinta la rutina del propio intérprete, que sólo lee alta resolución. La portada la pone un cargador nuestro, así que el modo es nuestro — y la pantalla de presentación del Amstrad lo necesita, siendo un modo 0 pintado que a dos tintas pierde color en el 71% de sus celdas y a cuatro en el 33%.

Con los dibujos pasa lo único en que el intérprete y la herramienta de referencia **se contradicen**. `SCRMAKER.PAS` documenta dos bytes de marca y una codificación por repetición de bloque; `dc64ief3.prg` lee una sola marca y ninguna repetición, y un segundo marcador se lo comería como literal corriendo el flujo entero. No hay bytes contra los que dirimirlo —la herramienta que los escribe es un binario de Windows sin fuente y no hay ni un `NNN64` en `work/`—, así que se resolvió construyendo un dibujo a mano y mirándolo en VICE: una diagonal de celdas macizas, blanca sobre azul, que es lo que salió.

Un **disco de Plus/4** es ese disco otra vez desde la máquina gemela del Commodore, y lo de gemela no es una figura: `dcp4isf3.prg` es `dc64isf3.prg` ensamblado en otra dirección. La rutina que compone el nombre de un dibujo son las mismas instrucciones en el mismo orden en las dos, y se diferencian en un operando —`lda #$05` allí y `lda #$04` aquí, porque el nombre es `00064` en una máquina y `0004` en la otra—. Así que la release va detrás: el `CP4_<IDIOMA>.D64` del kit, con su cargador ya dentro, y `APART1`, `BPART1`, `EDIPLUS4` o `SDIPLUS4` y los dibujos escritos en los bloques libres. La base de datos lleva la misma cabecera Commodore de dos bytes, con el `0x7080` de esta máquina en vez del `0x3880` de la otra.

Los dibujos son los ficheros del propio Commodore y no una segunda conversión —mismos 320 por 200, mismas dos tintas por celda—, y lo que cambia es cómo se dice el color. El TED guarda el **tono** de una celda en mil bytes y su **luminancia** en otros mil, así que una imagen de aquí lleva tres bloques con rachas donde la del Commodore lleva dos. Tres cosas de esos bloques no se deducen de nada y se resolvieron construyendo un disco y mirándolo en `xplus4`: el mágico es `04` y no `64`; los tonos viajan primero, a `0x0C00`, y las luminancias después, a `0x0800`, porque al revés la imagen sale entera y morada; y **los dos bloques empaquetan sus nibbles al revés el uno del otro**, la tinta arriba en el de color y abajo en el de luminancia. Empaquetados igual, los tonos salen bien y todos los primeros planos se quedan en luminancia cero, que sobre un arte cuyo papel es negro es la imagen dibujada correctamente a oscuras.

Qué pareja del TED le toca a cada color del Commodore es aritmética y no gusto: la más cercana de las 128 por distancia en RGB, sobre las paletas Colodore que trae VICE para las dos máquinas. Renderizar un mismo dibujo con cada una da resultados indistinguibles.

No hay portada, y es por el chip y no por un hueco: un C64 tiene el mapa de bits en `0xE000`, donde no llega nada de lo que carga la aventura, así que una imagen puesta antes sobrevive a la carga; el TED lo tiene en `0x2000`, que es lo primero que un dibujo pisa.

Una **release de PC** no es un contenedor, y es la única de aquí que no lo es. Todas las demás acaban en algo con forma —un flujo de bloques en direcciones fijas, un formato de disco con directorio y especificación— porque todas las demás tienen que meter una aventura en una máquina que no tiene sitio. Un PC tiene sistema de ficheros y megabytes de él, así que la respuesta de DAAD son ficheros sueltos con los nombres que abre el intérprete, y todo el empaquetado consiste en poner los bytes correctos en el nombre correcto:

```text
PCDAAD.EXE  el intérprete
DAAD.DDB    la aventura
DAAD.FNT    la tipografía, con una anchura por glifo
DAAD.MSD    la imagen que se ve antes que nada
NNN.MSD     una imagen
0.XMB       los textos que se leen de disco
PRUEBA.BAT  una línea, para que haya algo evidente que teclear
```

Esos nombres no son una convención leída de un script de construcción. **El fuente de PCDAAD está en el repositorio** —veintinueve ficheros de Pascal—, así que lo que abre está leído y no medido: `DAAD.DDB` es la base de datos que toma por omisión, `DAAD.FNT` se prueba antes que `DAAD.CHR`, y una imagen son tres dígitos y `.MSD` antes de recurrir a `.pcx` y a `.VGA`. Leer gana a medir, y este destino es el único sitio de este proyecto donde el otro lado entero estaba para leerlo.

Lo que no va en la release es DOSBox. La de DAAD READY lleva `dosbox.exe`, dos DLL de SDL y un `.BAT` que los arranca, que es un programa de Windows para ejecutar un programa de DOS; se monta el directorio en el DOS que cada uno tenga y se teclea el nombre.

La tipografía es lo único que un PC hace distinto de todas las demás máquinas de aquí: **su texto es proporcional**. Un `.FNT` es el formato de SINTAC y lleva una anchura por cada uno de los 256 glifos en sus últimos 2304 bytes, así que una `i` mide tres píxeles y una `m` seis. Un fuente que declare una tipografía corriente de 8 bits, de 2048 bytes, la recibe como `DAAD.CHR` y el intérprete le da seis de ancho a todos los glifos —que es lo que hacen las máquinas de 8 bits de todos modos—.

Una imagen es un PCX, porque es lo que toman las herramientas de DOS de DAAD y por tanto lo que tiene en disco quien dibuje para él. Es el único destino cuyas imágenes no son un volcado de una memoria de vídeo, y por eso sus fuentes llevan `000.pcx` donde los demás llevan `000.scr`. Lo que va en la release es `.MSD`, el formato propio de SCRMAKER: 16 bytes de geometría, la paleta entera de 768, y un byte por píxel sin compresión ninguna —31504 bytes para un dibujo de 320×96, donde un Spectrum mete cuarenta en 16K—. Iba a un disco duro y a nadie le importó.

La parte que hay que saber es la paleta. DAAD se reserva las dieciséis primeras entradas, porque una release de PC elige sus tintas con los mismos números que una de 8 bits e `INK 6` tiene que ser amarillo. Así que cada píxel del dibujo sube dieciséis puestos y su paleta sube con él, y las dieciséis del Spectrum se sientan abajo. Un dibujo que use las dieciséis últimas entradas no tiene a dónde subir y se rechaza en vez de darle la vuelta, porque darle la vuelta pintaría esos píxeles con los colores del texto y quedaría casi bien.

Ese desplazamiento es para lo que está `make compare-scrmaker`: compila SCRMAKER de su propio fuente, convierte los mismos PCX y compara los bytes. Si el desplazamiento está mal, la imagen se pinta igual, con los colores cambiados y sin un error en ninguna parte.

El mismo arnés cubre los dos formatos de Spectrum, porque los escribe el mismo binario bajo otro nombre de plataforma. En el `.ZX` de esxDOS la pregunta es la contraria: no tiene paleta ni compresión, y su única dificultad es que un Spectrum entrelaza sus filas de píxeles y el fichero no, de modo que un paso mal leído da una imagen entera con los octavos barajados. Por eso las pantallas de prueba son pantallas en las que cada byte dice de dónde vino.

Y el `.ZXU` del ZX-Uno, que es esa dificultad dos veces —los colores son un segundo plano dispuesto igual— con la paleta delante de ambos. Sus pantallas de prueba se escriben por duplicado: la corriente para este empaquetador y una de hicolor de 12352 bytes para `SCRMAKER`, con la paleta dentro y no al lado, porque la rama que lee la paleta de un fichero hermano pasa después a leer la imagen de un descriptor que acaba de cerrar.

Lo que esa pata **no** demuestra conviene decirlo. A `SCRMAKER` se le da una pantalla de hicolor y no tiene ni idea de cómo se hace una a partir de una coloreada por celdas; al intérprete le pasa lo mismo, que pinta lo que le den. Así que es un oráculo del fichero —la cabecera, el tamaño de bloque, dónde cae la paleta, el desentrelazado de los dos planos— y no de la regla de expansión ni de lo que hay en la paleta. Eso son decisiones propias de este empaquetador, fijadas en `internal/pack/zxuno_test.go` contra los 64 bytes leídos en vivo de los dos intérpretes, y resueltas al final mirando la cosa en ZEsarUX.

### Windows, macOS y Linux, que no son máquinas

`--format win`, `--format macos` y `--format linux` escriben una release que se juega en el ordenador desde el que se lee esto. El intérprete es **ADP**, el mismo que llevan las releases de Atari y de Amiga, compilado para un escritorio: es un proyecto aparte de José Luis Cebrián, `jlcebrian/ADP`, con licencia MIT, cuyos binarios distribuye DAAD READY y de los que aquí va embebido el BETA0.3.

Son formatos y no destinos porque la máquina ya está decidida: **una release de escritorio es una compilación de PC**. Los tres `.BAT` de escritorio del kit compilan `pc vga256`, igual que el de PC, así que `qpack` pide eso y nada más, y en lo que se diferencian los tres formatos es en qué binario entra y en qué carpeta va. Windows y Linux son una carpeta; macOS es un paquete de aplicación, porque el reproductor se mete en `SDL_GetBasePath()` antes de buscar nada y en un paquete eso es `Contents/Resources`.

Empaquetarlas es casi sólo nombrar, porque ADP encuentra sus ficheros él solo: recorre la carpeta en la que arranca, toma el primero que se lea como base de datos, y construye todos los demás nombres a partir de ese. El archivo de ilustraciones es DAT5 en `PLANAR8` —8 planos completos, que es el orden del Amiga con cuatro planos más, medido contra `dmg` de la misma manera— y la portada es la única imagen de este proyecto que **se copia en vez de convertirse**, porque un PCX de 320×200 en 256 colores es lo que lee ADP y lo que tienen los árboles de PC.

Una cosa de ahí es nuestra y no de la referencia, y es la razón de que el texto se lea. Las dieciséis tintas de DAAD tienen que quedarse con el principio de la paleta, que es lo que pide el `-remap=16-255` del kit, y esa opción no hace nada con dibujos como estos: `dmg` rechaza el desplazamiento si la paleta de la imagen no cabe en el rango que se le nombra, y un PCX declara siempre 256 entradas por pocos colores que use el dibujo. Medido sobre las imágenes del ejemplo en los seis modos de `remap` que tiene: todos salen `C:000-255`. Y estos dibujos usan precisamente el principio de la paleta —la imagen 003 de la parte 1 usa los colores 0 a 3 y deja la entrada 7 en negro—, así que un `INK 7` saldría negro sobre negro. De modo que el desplazamiento lo hace `qpack`, con la misma aritmética que reciben los `.MSD` del PC, y `compare-dmg` le da a `dmg` la imagen ya desplazada para que los dos lados hablen del mismo dibujo.

Los dibujos no son los del PC, y es la única decisión que toma el árbol de ejemplo: la edición de PC de 1989 se dibujó en los cuatro colores del modo 4 de CGA y las de 68000 en dieciséis, y esta es la única release de las tres que tiene 256 para gastar. Así que los tres árboles de `examples/AO/Desktop` toman el texto del árbol de PC, los dibujos del de Atari —que son los del Amiga— y la portada del de Amiga, Son tres árboles y se diferencian en una línea cada uno, el formato que se le pide a qpack, porque aquí el padre es la familia y el hijo el sistema. La Aventura Original se juega en este Mac con lo que construye.

Y tres cosas más que tienen las releases de escritorio y no las máquinas. **`--tar`** escribe la release como un `.tar.gz` al lado, que es el único formato de aquí que lleva permisos — un paquete de macOS cuyo binario llega sin el bit de ejecución no abre. **Linux es un AppDir**, que es la disposición desde la que se construye un AppImage, con el `AppRun` que arranca el reproductor en la carpeta del juego y un guion que convierte todo en un solo fichero. Y el archivo puede llevar **muestras de sonido**: el fuente nombra una carpeta de WAV con `; qdaad: sounds=`, ocupan huecos en la misma numeración que los dibujos, y la aventura toca una apuntando `PICTURE` a su hueco —que ahí tiene éxito— y luego `SFX`. `compare-dmg` construye una y la contrasta con `dmg`, así que la cuenta son 22.

También es la única release sin IMGLINES. Recortar todo a una altura es el número equivocado para una aventura cuyas habitaciones miden 96 líneas y cuyo marco del título mide 176, así que cada dibujo entra con la altura que tiene — y *la altura que tiene* es la del dibujo y no la del lienzo, porque el empaquetador corta cada imagen por su última fila dibujada, como se ha hecho siempre con las del Spectrum. En esta aventura son 2928 filas en vez de 6000, que es lo que tiene que pensar el compresor ZX0: 36 segundos por release en vez de cuatro minutos y medio, con las mismas imágenes y el marco entero.

## qrun, el intérprete

```sh
go build -o dist/qrun ./cmd/qrun
qpack -f qrun -o GAME tmp/build-part1
qrun -i GAME.qdb
```

Juega una aventura de versión 3 aquí, en el terminal, que es como se prueba un cambio del compilador sin un emulador de por medio.

Lo que dibuja es la pantalla de la aventura y no una transcripción con scroll. Las ocho ventanas son las ocho: `WINAT`, `WINSIZE`, `CLS`, `PRINTAT`, `TAB`, `CENTRE`, `SAVEAT`, `BACKAT`, `INK`, `PAPER` y `BORDER` hacen lo que dicen, así que la apertura de La Aventura Original sale como la maquetó su autor —doce `PRINTAT` repartidos por la pantalla y no una frase corrida—. Va dibujada dentro de un marco de una línea, que está para decir dónde acaba la pantalla de la máquina: un terminal casi nunca es del mismo tamaño, y sin él una aventura de 42 columnas en un terminal de ochenta es texto que se corta en mitad de ninguna parte.

El tamaño que pide es el empaquetado y no un número que haya elegido esta consola. La cabecera de la base de datos dice para qué máquina se compiló, así que una aventura de Spectrum quiere 44 por 26 y una de PCW 92 por 34 —la pantalla de la máquina más las dos columnas y las dos líneas que cuesta el marco—. Por debajo lo dice y espera, y una ventana encogida en mitad de la partida vuelve a poner el aviso hasta que se agranda.

Abre con su portada cuando la aventura la tiene, tres segundos: en toda máquina a la que apunta DAAD esa imagen es lo que miras mientras entra la cinta o el disco, y aquí el fichero ya está abierto antes de dibujar nada, así que la espera se repone a mano o la portada sería un fotograma que nadie ve.

### Grabar la partida

`SAVE` y `LOAD` hacen lo que dice el manual y guardan lo mismo que `RAMSAVE`:
todas las banderas y dónde está cada objeto. El fichero va a una carpeta
`saves` junto al `.qdb`, con el nombre que diera el jugador y `.save` detrás,
así que una aventura y sus partidas viajan juntas.

Los mensajes son los del manual. `SAVE` pregunta con el mensaje de sistema 60 y
rechaza con el 59 un nombre que no sean letras, dígitos, subrayados o
guiones —como mucho 25—. Un disco sin sitio es el 58, y cualquier otra cosa el
57 con el motivo impreso debajo. `LOAD` lista las diez partidas más recientes
antes de preguntar cuál.

Un mensaje no es del manual: **el 21 es una partida que no está**. Está aquí
porque la referencia no tiene nada mejor —un nombre bajo el que nunca se grabó
sale de `do_LOAD` como «error de entrada/salida» y la partida reiniciada, y
equivocarse tecleando un nombre no debería costar la partida que llevas—. Un
fichero que sí está y no se puede leer sigue acabando la partida, que es lo
que hace la referencia.

Encontrar el 21 costó. El 53 era la suposición obvia, porque está vacío en
todas las ediciones de La Aventura Original, y es la equivocada: el manual se
lo da a `LISTAT` —«si hay objetos se listan; si no, se imprime el SM53
("nothing.")»—, así que una aventura con él relleno dice «fichero no
encontrado» en cada turno en que no hay nada en el suelo. El 21 está vacío en
los treinta y ocho ficheros de mensajes de este port, ninguna tabla lo
imprime, el manual no lo nombra y para lo que DAAD lo reservaba —el informe de
puntuación— no hay intérprete aquí que lo escriba.

Una aventura hecha para qrun debería rellenar el 21. La que lo deje vacío no
imprime nada y sigue, que es mejor que lo que sustituye y peor que una frase.

### El fichero de aventura

```text
QDAAD Adventure Authoring System
BUILD TIMESTAMP: 1798039230
COMPILER: 1.0.18
WORK: la-aventura-original
TITLE: La Aventura Original I: La Búsqueda
PART: 1
PARTS: 2
AUTHOR: Andrés Samudio
COMPANY: Aventuras AD
COPYRIGHT: (C) 1989 Aventuras AD, S.L.
LANGUAGE: spanish
MACHINE: zx
SUBTARGET: plus3
---
```

Texto plano, una línea de tres guiones y detrás la release como un tar comprimido. La cabecera está para que un fichero pueda decir lo que lleva antes de que nada lo abra, que es lo que un `.tar.gz` pelado no puede: el título, quién lo escribió, qué parte es y con qué versión de estas herramientas se hizo —esto último es lo que dice qué jugador puede leerlo—. `qrun --info` la lee y para, sin desempaquetar nada.

`WORK` es qué aventura es, frente a qué parte de ella o para qué máquina se compiló. Las dos partes de La Aventura Original se titulan «La Búsqueda» y «El Encuentro», así que sus títulos dicen que son dos cosas y nada dice que sean una; y la misma parte compilada para un Spectrum y para un Amiga lleva el mismo título dos veces. Cualquier cosa que tenga más de una aventura a la vez las agrupa por esto, que es por lo que se escribe como se escribe un nombre de fichero y no como prosa.

`LANGUAGE`, `MACHINE` y `SUBTARGET` son para qué se compiló la parte, y salen de la compilación y no de una opción: una cabecera a la que se pudiera mandar contradecir a su propia base de datos sería una forma de escribir una que miente sobre qué intérprete hay que arrancar. Los dos primeros se pueden recuperar del byte 1 de la base de datos desempaquetando el archivo; el subtarget no se puede recuperar de ninguna forma, y antes de escribirse aquí dos releases que sólo se diferenciaban en él se veían idénticas.

La cabecera no tiene longitud declarada ni relleno: acaba en la primera línea que es sólo `---`, y el gzip empieza en el byte siguiente. Ninguno de los valores puede llevar un salto de línea, así que esa línea no puede ser otra cosa.

Cómo se llama la aventura y quién la escribió es de la aventura, así que lo dice el fuente igual que dice su tipografía:

```text
; qdaad: title=La Aventura Original I: La Búsqueda
; qdaad: author=Andrés Samudio
; qdaad: company=Aventuras AD
; qdaad: copyright=(C) 1989 Aventuras AD, S.L.
; qdaad: work=la-aventura-original
; qdaad: part=1
; qdaad: parts=2
```

`--title`, `--author`, `--company`, `--copyright`, `--work` y `--parts` ganan a eso, como hace `--loading`, porque el fuente sabe qué aventura es y quien empaqueta sabe para qué es esta compilación de ella.

Las tres últimas se pueden poner también como directivas, para un fuente que prefiera decirlas en su propia gramática y no en un comentario que el escáner no llega a ver:

```text
#work "la-aventura-original"
#part 1
#parts 2
```

Cuando un fuente hace las dos cosas, gana la directiva y el comentario rellena alrededor.

Sigue siendo un tar. La cabecera no tiene longitud declarada, así que el archivo empieza después de la línea que la cierra:

```sh
tail -c +$(($(grep -abm1 '^---$' GAME.qdb | cut -d: -f1) + 5)) GAME.qdb | tar xzf -
```

Nada está cifrado ni escondido. `qrun` tampoco lo descomprime: la release más grande de los árboles de ejemplo no llega a medio megabyte, así que se lee donde está.

Que la pantalla sea la de la máquina y no la del terminal tampoco es adorno. DAAD recorta cada ventana a ella —`_internal_windowCheck`— y los autores escriben más allá del borde a propósito: La Aventura Original le pide a su edición de +3 una ventana en la columna cuatro, de cuarenta de ancho, que en 42 columnas se recorta a 38 y en cien no se recorta nada. Esas cuatro columnas que sólo existen aquí son texto que el `CLS` de la propia aventura no alcanza nunca.

Y enseña los dibujos. `qpack -f qrun` escribe un fichero de aventura propio —un `.qdb`, que es lo único que lee este jugador— y dentro van la base de datos en nuestro contenedor, los textos que viven fuera de ella, la pantalla con la que abre y un PNG por dibujo. PNG porque la máquina de esta release es un terminal, y a un terminal se le dibuja una imagen dándosela: Bubble Tea la manda por kitty, sixel o el protocolo de iTerm2, y donde no hay ninguno de los tres cae a medios bloques. Convierten todos los formatos que llevan los diecinueve árboles de ejemplo —la pantalla del Spectrum, un PCX, el modo 1 del Amstrad, el Art Studio de los dos Commodore, el screen 8 del MSX2 y el mapa de bits del PCW— y un dibujo cae en las celdas que ocupaba en la máquina, que es por lo que el `WINAT 14 0` de la propia aventura le deja el texto por debajo.

Lo que no es, es la máquina. Las letras son las del terminal —una consola no cambia la fuente—, así que la tipografía con la que se imprime un título es la que tenga quien juegue, y una tirada `#g` que era un dibujito de un objeto sale nombrada y no dibujada. Esos glifos están en el `.chr` que acompaña a la base de datos y dibujarlos se puede hacer; todavía no está hecho.

`TIME` y su plazo funcionan, porque una pregunta con un reloj encima es algo que las aventuras hacen y que a mano se prueba fatal. Y `PAUSE` también, que es el único condacto cuyo efecto entero es que pase el tiempo: la muerte de La Aventura Original imprime tres mensajes separados por tres segundos y después limpia la pantalla para la calavera, y contestada al instante los tres no existieron nunca. `qtest` contesta todos los `PAUSE` de golpe, y hace bien: un walkthrough no tiene ojos, y uno que los respetara se pasaría la tanda dormido.

## qtest, los walkthroughs

```sh
go build -o dist/qtest ./cmd/qtest
```

`qrun` y `qtest` fueron un solo comando hasta que fueron dos, por lo mismo que se partieron `qdaad` y `qpack`: son dos trabajos. Uno es dueño de un terminal y de un bucle de dibujado y es de una persona; el otro es una herramienta de lote cuya salida entera es un informe y un código de salida, y cuyo jugador es un guion. En `qtest` no dibuja nada, y en `qrun` no se lee ningún guion.

### Un walkthrough es un fichero: `.qtest`

Un walkthrough no es código. Es una lista de qué teclear y qué debería contestar, escrita mientras se juega, así que vive en un fichero y no en un test de Go:

```sh
qtest -i tmp/AO1.ddb examples/AO/test/part1.qtest
```

```qtest
TEST "el bosque, y la botella"
SEED 1989

STEP "la portada, y después el bosque"
  EXPECT  "?"                 ; pide una tecla antes de mostrar nada
  KEY     SPACE
  EXPECT  "AVENTURA ORIGINAL" ; los créditos, y vuelve a pedirla
  KEY     SPACE
  EXPECT  "LA RESPUESTA DEPENDE DE TU VALOR"
  KEY     SPACE
  EXPECT  "Estás en el bosque"
  ASSERT  AT = 3
END

STEP "la botella, cuatro salas valle abajo"
  INPUT   S
  INPUT   COGER BOTELLA
  EXPECT  "Has cogido la botella"
  EXPECT  NOT "Aquí no hay de eso"
  ASSERT  CARRIED 4
END

STEP "el tiempo pasa, y no vuelve"
  WAIT    50              ; cincuenta segundos callado, de verdad
  EXPECT  "El tiempo pasa"
END
```

Un caret anuncia cada paso al abrirlo y el veredicto cae al final de esa línea al llegar su `END`, que es la prueba de que todas las órdenes de dentro se cumplieron:

```text
╭─────────────────────────────────────╮
│ La Aventura Original, parte I       │
╰─────────────────────────────────────╯
▶ la portada y el bosque                    OK
▶ la botella, valle abajo y volver          OK
▶ las botas, al este y al sur              FAIL
  examples/AO/test/part1.qtest:63:3 EXPECT "Has cogido la pareja de botas"
  it did not say that in 5 seconds
  what it said after INPUT COGER BOTAS:
    > ¡Aquí no hay de eso!

▶ 2 steps passed
▶ 1 step failed
```

Un paso que no se cumple para la tanda y `qrun` sale distinto de cero. Una orden es un comando —`INPUT` teclea sus palabras y pulsa return— y `KEY` es la que teclea sin enviar, para el único sitio que la quiere: una pregunta que se contesta con una letra. El lenguaje entero son `EXPECT`, `EXPECT NOT`, `KEY`, `INPUT`, `WAIT`, `DEBUG`, `ASSERT`, `TRACE`, `TIMEOUT`, `SEED`, `INCLUDE` y `GAME` — `qtest --help` trae la referencia, y el documento del lenguaje todo lo demás: **[docs/qtest_ES.md](docs/qtest_ES.md)**, o [in English](docs/qtest.md).

`DEBUG` es lo que hace legible un guion que no se cumple: imprime una bandera, todas, la localidad, el dibujo, cada objeto, o lo que se ha dicho y no se ha emparejado todavía, directamente en el informe y en el punto donde está escrito.

Nada de esto cambia lo que hace la aventura, y donde más se nota es en las pausas: la aventura pidió una tecla, así que el guion pulsa una. Decidir que esa pausa no cuenta sería el arnés cambiando el juego, y cuántas hay es parte de lo que un test de ella comprueba.

Los segundos son segundos, y un paso que espera, espera. Así es como «El tiempo pasa... ¡Y no vuelve!» y el enano que entra en la habitación se pueden probar: el guion se calla el tiempo suficiente para que venza el `TIME` de la aventura, y el runtime corre ese turno por sus propios motivos. Informar de un plazo vencido que no venció no costaría nada y haría que la aventura corriese un turno que no habría corrido — observar la partida alterándola. Un `EXPECT` que falla paga sus segundos; uno que acierta no cuesta nada, porque lo que busca ya se dijo antes de que la aventura pidiera una orden.

En `examples/AO/test` está la primera parte de La Aventura Original ganada —84 órdenes, una conversación, una cadena de cuatro fases y la clave de acceso que imprime al final— y la segunda recorrida. `make qtest` compila las bases de datos y las juega; la suite las juega también, contra el mismo walkthrough que usan los tests de Go, así que si alguna vez no coinciden, uno de los dos miente.

## qserver, el servidor de aventuras

```sh
go build -o dist/qserver ./cmd/qserver
./dist/qserver --adventures examples --listen :2222 --state ./qserver-state
```

`qrun` para más de una persona. Toma un directorio, lee la cabecera de cada `.qdb` que hay debajo, y esas cabeceras son el menú: un idioma, una aventura, la edición de qué máquina, y qué parte. Después juega la que se elija, en el terminal del jugador y con sus propias partidas guardadas.

```text
7 adventures in 1 work, read in 18ms

SPANISH
  La Aventura Original I: La Búsqueda  [la-aventura-original], 2 parts
    AMIGA                        part 1, part 2
    CPC                          part 1
    PC vga256                    part 1
    ST                           part 1
    ZX 48k                       part 1
    ZX plus3                     part 1
```

Eso es `--scan-only`, que lee el directorio, imprime lo que se le ofrecería a un jugador y para. Dice también qué ha tenido que adivinar —un `.qdb` de antes de que la cabecera dijera a qué obra pertenece saca una del título— y qué no se va a servir y por qué. Cada línea de lo primero es una aventura que conviene reempaquetar.

**El servidor SSH es suyo.** Las cuentas de aquí son del juego y no de la máquina: un nombre, una clave y una dirección a la que mandar otra. Jugar no es tener un shell, y registrarse no es llamar a nadie por teléfono. El saludo acepta a cualquiera y lo primero que pregunta la pantalla es quién es usted. La clave de host se crea en el primer arranque y su huella se imprime donde alguien la vaya a leer: es lo que se le pide al jugador que se crea, y una clave cuya huella no vio nunca nadie es una clave cuyo reemplazo parecerá un día exactamente alguien escuchando por medio.

**La partida sigue al jugador.** La posición se guarda al principio de cada turno —todos los flags y dónde está cada objeto, los mismos bytes que escribe SAVE—, así que a quien se le corte la conexión vuelve donde estaba y no donde empezó. Lo que eso no devuelve es la pantalla: continuar significa que la aventura corre su primer turno desde arriba, borra, describe la habitación y vuelve a preguntar, que es lo que hace también un LOAD.

Una partida se identifica por lo que es y no por el fichero del que salió: la obra, la parte, la máquina y el idioma. Una aventura recompilada es la misma aventura. Una reconstruida con otro número de objetos no lo es, y ahí la posición se aparta en vez de destruirse y la partida empieza de nuevo.

**Una conexión por partida.** Abrir la misma aventura dos veces —otra ventana, o una reconexión antes de que la sesión vieja se entere de que su TCP está muerto— serían dos partidas autoguardando sobre la misma clave y colapsando en la que escribiera la última. Se la queda la más nueva, que es en la que está sentado el jugador; a la vieja se le dice y se la devuelve al menú con su posición a salvo.

Conviene una ventana mayor de 80×25. La pantalla del +3 pide 46×26 con su marco y la del PC 57×27, así que en el terminal más común del mundo no cabe ninguna: el menú lo dice una vez, arriba, y marca cada edición con lo que necesita al lado de lo que mide la ventana.

## Con qué se ha probado

Las cinco aventuras de Aventuras AD, en todas las ediciones que se han conseguido: **50 ficheros de soporte, de los que salen 66 bases de datos**.

| Aventura | PC | Amiga | Atari ST | Amstrad CPC | ZX Spectrum | PCW | MSX | C64 |
|----------|----|-------|----------|-------------|-------------|-----|-----|-----|
| La Aventura Original | sí | sí | sí | sí | sí | — | — | no |
| El Jabato | sí | sí | sí | no | sí | — | no | no |
| Cozumel | sí | sí | sí | sí | sí | sí | no | no |
| Chichén Itzá | sí | sí | sí | sí | sí | — | **sí** | no |
| Los templos sagrados | sí | sí | sí | sí | sí | sí | no | no |

Cada casilla dice si la aventura se lee en esa máquina, sus dos partes, no si se lee cada fichero que se distribuyó para ella. La raya significa que no se ha encontrado edición para esa máquina, y por eso la columna del PCW está casi vacía: solo dos de las cinco se vendieron para él.

Conviene detallar tres huecos. Los dos de El Jabato están en su fila: su segundo disco de Atari ST lleva un único fichero, el archivo de ilustraciones de la parte 2, así que ahí no hay base de datos que leer, y sus cintas de Spectrum no se leen, aunque el disco de esa misma máquina da las dos partes. El tercero es la columna entera del **Commodore 64**, y es un solo problema y no cinco: cada `.d64` lleva un único programa autoarrancable con su carga empaquetada, a entre 6,96 y 7,86 bits por byte frente a los 6,71 de una base de datos en claro. Ahí no se encontrará nada hasta identificar y deshacer el empaquetador.

La columna del **MSX** tiene un sí y ha sido el más costoso. Esos discos son de MS-DOS corrientes, pero ningún fichero suyo lleva una base de datos: cada pieza carga en el mismo búfer y se copia a sí misma abajo, a la RAM donde el juego corre de verdad, así que lo que se lee es la memoria que esas copias construyen. Está en `msx.go`. Cozumel y El Jabato todavía no salen —Cozumel reparte su memoria de otra manera y el disco de Jabato no da ni un fichero— y las cintas `.CAS` de las cinco necesitan un lector que no existe.

### Cómo se comprueba que el resultado es correcto

`make decomp-all` descompila las cinco aventuras y contrasta las ediciones entre sí: **38 emparejamientos**. Quince tienen que dar el mismo fuente entero, diecinueve tienen que coincidir en el texto y los datos, dos tienen que trazar los mismos dibujos, y dos tienen que describir el mismo mundo con otras palabras —la edición de MSX de Chichén Itzá contra la de PC, cuya prosa se reescribió para una pantalla de cuarenta columnas pero cuyos objetos, textos de objeto y conexiones no cambiaron—.

Es una comprobación fuerte porque los binarios comparados no se parecen en nada —distinto orden de bytes, distinto tamaño, distintos desplazamientos— y aun así tienen que converger en el mismo texto. Si se rompe la deducción del orden de bytes, la tabla de tokens o la aritmética de punteros, alguno deja de cuadrar.

Los contrastes que más dicen:

- **La cinta contra el disco.** Dos contenedores sin nada en común —una tira de bloques pensada para el oído, contra una tabla de sectores— dando el mismo texto byte a byte.
- **EGA contra CGA en El Jabato.** Una se compiló con tabla de compresión y la otra sin ninguna, y toda la prosa sale idéntica. Dice bastante más sobre la expansión de tokens que comparar dos tablas iguales.
- **El Amstrad PCW contra el PC en Los templos sagrados.** Una compilación de Z80 para CP/M, cargada en `0x100` y con relleno tras la cabecera, contra una de PC con el orden de bytes contrario: las siete secciones comunes salen idénticas, en las dos partes.

De paso han salido cosas sobre las aventuras: **el Amiga distribuyó la base de datos compilada para Atari**, sin recompilar, en La Aventura Original y en El Jabato.

### Lo que no se lee, y por qué

Casi todo lo que falla comparte una causa, y **no es protección anticopia**. El formato de disco a medida sí lo es en parte, pero eso ya se supera. Lo que bloquea es que **el cargador guarda la base de datos troceada** y la arma en RAM,
así que en el medio nunca está seguida.

Los discos de Amstrad lo dicen sin rodeos. Sí llevan directorio CP/M, y lo que nombra es `JABATO.B00`, `.B01` y `.B02`, o `TEMPLOS1.B00` hasta `.B02`: los bancos del cargador, numerados. Los ficheros están ahí para leerlos, y la base de datos va repartida entre ellos.

La prueba está en la versión de MSX de El Jabato: su cabecera, sus 288 palabras de vocabulario —las mismas que la de PC— y sus 128 tokens decodifican perfectamente. Con cifrado o compresión no leería ninguna de las tres; solo el
texto está en otro sitio.

La excepción son las cintas del Spectrum de El Jabato, que cargan en trozos de 128 bytes y sí transforman los datos. Pero incluso ahí el disco de la misma máquina se lee sin problema.

Queda por hacer en las bases de datos: entender el mapa de carga de esos cargadores —desbloquearía MSX, Amstrad CPC y Commodore 64 de una vez— y leer los formatos `.CAS` de MSX y `.T64` de Commodore.

De las imágenes ya no queda nada pendiente en las máquinas cuyas bases de datos se leen: sale toda ilustración de toda edición alcanzable.

## Agradecimientos

**Uto**, por DAAD Reborn y por los años de ingeniería inversa que vinieron antes. Casi todo lo que está escrito sobre este formato está escrito porque él lo averiguó primero, y ha seguido contestando preguntas y compartiendo lo que sabe mientras esto se construía — información y criterio, que es la mitad más difícil de dar.

Los tres arneses de comparación sostienen nuestra salida contra la de DAAD Reborn byte a byte, y esa comparación vale precisamente porque las dos implementaciones son independientes: el código de aquí se escribió desde el formato y desde las bases de datos, no desde el suyo. Entender el formato es otra cosa, y buena parte de ese entendimiento es suyo.

**Natalia Pujol**, por msx2daad, que es DAAD escrito en C y es lo que el intérprete de `internal/vm` sigue condacto a condacto.

**Aventuras AD** —Andrés Samudio, Manuel González, Carlos Marqués y quienes trabajaron con ellos— por las cinco aventuras a las que va dedicado todo esto, y por un formato lo bastante cuidado como para que todavía se pueda leer treinta y siete años después.
