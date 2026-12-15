package pack

import (
	"fmt"
	"strings"
)

// The loader a Commodore release starts with, and the cover it can put up.
//
// DAAD READY has none of this. Its C64 target writes the kit's own 214-byte
// machine code loader onto the disk, the player types LOAD"DAAD",8,1 and
// SYS 384, and the screen stays black for the eighty seconds the three files
// take to come off a 1541. There is no cover on this machine because there is
// nowhere in that loader to put one.
//
// So this is ours: a BASIC program that puts a picture on the screen first and
// then chains to the kit's loader. It is the only part of a release here that
// is written rather than converted, and the whole of it rests on one fact about
// the memory map.
//
// # Why the picture survives the loading
//
//	interpreter   0x0801 - 0x349E
//	database      0x3880 - 0x6880
//	apart1        0xC3CE - 0xCC01
//	the screen    bitmap 0xE000 · text 0xCC00 · colour 0xD800
//
// The bitmap at 0xE000 is under the KERNAL, which is ROM to read and RAM to
// write, and **nothing the adventure loads goes near it**. So a picture put
// there before the loading starts is still there when the loading ends, and
// what takes it away is the interpreter drawing its own first screen. That is
// a loading screen in the only sense the word has.
//
// The three regions are where SCRMAKER's own constants put them
// (SCRMAKER.PAS:38-40), which is to say where this machine's interpreter reads
// them: it is not a place we chose, it is the place the chip is already
// pointed at.
//
// # Why the cover is multicolour and the drawings are not
//
// Because this loader programs the chip itself, where a drawing is painted by
// the interpreter's own routine and that one reads high resolution only. The
// Amstrad's presentation screen is a painted mode 0 — sixteen inks, no limit
// per cell — and held to two inks a cell it loses colour in 71% of the cells
// with any detail. Multicolour takes that to 33% at the same 160 pixels the
// source has. See script/c64pic.
const (
	// c64Loader is the BASIC program, and the name the player types.
	c64CoverBitmapAt = 0xE000
	c64CoverTextAt   = 0xCC00
	c64CoverColourAt = 0xD800
	// The three parts of a cover on the disk. Each is a program file with its
	// address in front, so the drive puts it where it belongs and the loader
	// has nothing to copy.
	c64CoverBitmap = "PICBITMAP"
	c64CoverText   = "PICTEXT"
	c64CoverColour = "PICCOLOUR"
)

// The sizes a cover file carries, in the order script/c64pic writes them.
const (
	c64CoverBitmapSize = 8000
	c64CoverTextSize   = 1000
	c64CoverColourSize = 1000
	c64CoverSize       = c64CoverBitmapSize + c64CoverTextSize + c64CoverColourSize + 1
)

// What the chip is told, worked out for a bitmap at 0xE000 and a text screen
// at 0xCC00 inside the last of the four banks it can see:
//
//	0xDD00  the bank, in the low two bits and inverted: 0xC000 is 00, so the
//	        other six bits are kept and these two cleared. They are the serial
//	        bus as well, which is why this reads before it writes.
//	0xD018  where in the bank: the text screen 0x0C00 in, which is 3 in the
//	        high nibble, and the bitmap 0x2000 in, which is bit 3.
//	0xD011  bitmap mode, which is bit 5 over the value this register already
//	        has when a screen is a screen.
//	0xD016  multicolour, which is bit 4 over the same.
const (
	c64VICBank    = 56576 // 0xDD00
	c64VICMemory  = 53272 // 0xD018
	c64VICControl = 53265 // 0xD011
	c64VICMode    = 53270 // 0xD016
	c64VICBack    = 53281 // 0xD021
	c64VICBorder  = 53280 // 0xD020

	c64BankMask    = 252  // the six bits that are not the bank
	c64MemorySetup = 0x38 // text at 0xCC00, bitmap at 0xE000
	c64BitmapOn    = 0x3B // the usual 0x1B with bit 5
	c64Multicolour = 0xD8 // the usual 0xC8 with bit 4
)

// And the kit's loader, which this one ends by running.
const (
	c64KitLoader = "DAAD"
	c64KitEntry  = 384 // 0x0180, the tape buffer it sits in
)

// c64Cover cuts a converted cover into the three files the drive puts away.
//
// Nothing is copied at run time and that is the point: each part is a program
// file with its own load address, so the drive writes it where the chip is
// already looking.
func c64Cover(cover []byte) ([]File, error) {
	if len(cover) != c64CoverSize {
		return nil, fmt.Errorf(
			"a cover for this machine is %d bytes — %d of bitmap, %d of text, "+
				"%d of colour and the background — and this one is %d:"+
				" convert it with script/c64pic -cover",
			c64CoverSize, c64CoverBitmapSize, c64CoverTextSize,
			c64CoverColourSize, len(cover))
	}

	at := 0
	part := func(name string, address, size int, note string) File {
		body := make([]byte, 0, size+2)
		body = append(body, byte(address), byte(address>>8))
		body = append(body, cover[at:at+size]...)
		at += size

		return File{Name: name, Body: body, Note: note}
	}

	return []File{
		part(c64CoverBitmap, c64CoverBitmapAt, c64CoverBitmapSize,
			"the cover's pixels, under the KERNAL where nothing else loads"),
		part(c64CoverText, c64CoverTextAt, c64CoverTextSize,
			"two of its three inks a cell"),
		part(c64CoverColour, c64CoverColourAt, c64CoverColourSize,
			"and the third"),
	}, nil
}

// c64LoaderProgram writes the BASIC program that starts a release.
//
// With a cover it puts the picture up before it loads anything, so the screen
// is the cover for the whole eighty seconds; without one it is three lines
// that do what the player would have typed. Either way the release starts the
// same way — LOAD"<name>",8 and RUN — which is the ordinary way a Commodore
// game starts and not the kit's LOAD",8,1 and SYS.
//
// It is a state machine over one variable, and that is not decoration: a LOAD
// inside a BASIC program **restarts the program** when it finishes, keeping
// the variables. Written as a straight list, the first LOAD would be the only
// one that ever ran and it would run for ever. So every load is a stage of its
// own, A says which stage is next, and ON A GOTO goes there — which also works
// if a ROM carries on at the next statement instead, because the stages are in
// the order they have to happen.
//
// Every keyword is its own part below. A tokenised program holds POKE and AND
// as one byte each, and letters spelling them are a variable name: ")AND252"
// written as text is read as the variable AND252, and the line stops with
// ?ILLEGAL QUANTITY.
func c64LoaderProgram(background byte, cover bool) []byte {
	b := &basic{}

	b.line(10, "A", "=", "A", "+", "1")

	if !cover {
		b.line(20, "ON", "A", "GOTO", "100", ",", "200")
		b.line(100, "LOAD", quoted(c64KitLoader), ",8,1")
		b.line(200, "SYS", num(c64KitEntry))

		return b.bytes()
	}

	b.line(20, "ON", "A", "GOTO", "100", ",", "200", ",", "300", ",", "400", ",", "500")

	// The chip first, so that what BASIC prints while it loads goes to a text
	// screen nobody is looking at any more.
	b.line(100, "POKE", num(c64VICBank), ",", "PEEK", "(", num(c64VICBank),
		")", "AND", num(c64BankMask))
	b.line(110, "POKE", num(c64VICMemory), ",", num(c64MemorySetup),
		":", "POKE", num(c64VICControl), ",", num(c64BitmapOn))
	b.line(120, "POKE", num(c64VICMode), ",", num(c64Multicolour))
	b.line(130, "POKE", num(c64VICBack), ",", num(int(background)),
		":", "POKE", num(c64VICBorder), ",", num(int(background)))
	b.line(140, "LOAD", quoted(c64CoverBitmap), ",8,1")
	b.line(200, "LOAD", quoted(c64CoverText), ",8,1")
	b.line(300, "LOAD", quoted(c64CoverColour), ",8,1")
	b.line(400, "LOAD", quoted(c64KitLoader), ",8,1")
	b.line(500, "SYS", num(c64KitEntry))

	return b.bytes()
}

// c64LoaderName is what the program is called on the disk.
//
// The release's own name, so that the player types what the label says. It
// cannot be DAAD: that is the kit's loader, already on the template, and a
// 1541 directory finds the first of two files sharing a name.
func c64LoaderName(name string) string {
	name = strings.ToUpper(name)

	var out strings.Builder

	for _, c := range name {
		if c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
			out.WriteRune(c)
		}
	}

	if out.Len() == 0 {
		return "START"
	}

	return out.String()
}

// basic assembles a tokenised BASIC program at 0x0801, which is where this
// machine keeps one.
//
// The tokens are the handful this needs and are written out rather than looked
// up: a table of all 76 would be a table nobody could check against anything.
type basic struct {
	lines []byte
}

const c64BASICStart = 0x0801

var basicTokens = map[string]byte{
	"POKE": 0x97,
	"PEEK": 0xC2,
	"AND":  0xAF,
	"LOAD": 0x93,
	"SYS":  0x9E,
	"ON":   0x91,
	"GOTO": 0x89,
	// The operators are tokens too, and this is the one that is easy to get
	// wrong because nothing shows it: a program holding the characters "=" and
	// "+" LISTs exactly like one holding their tokens, and only stops when it
	// is run. "A=A+1" written as letters is a syntax error on a line that
	// looks perfect on screen.
	"=": 0xB2,
	"+": 0xAA,
}

// line appends one line. A part that is a keyword becomes its token and
// anything else is its own characters, which is the whole of what tokenising
// is for a program this small.
func (b *basic) line(number int, parts ...string) {
	var body []byte

	for _, part := range parts {
		if token, ok := basicTokens[part]; ok {
			body = append(body, token)

			continue
		}

		body = append(body, part...)
	}

	// Two bytes of link, two of line number, the text, and a zero. The link is
	// filled in by bytes, which is the only place that knows where this lands.
	b.lines = append(b.lines, 0, 0, byte(number), byte(number>>8))
	b.lines = append(b.lines, body...)
	b.lines = append(b.lines, 0)
}

// bytes finishes the program: the load address in front, every line's link to
// the next filled in, and two zeroes for the end.
func (b *basic) bytes() []byte {
	out := make([]byte, len(b.lines))
	copy(out, b.lines)

	for at := 0; at < len(out); {
		end := at + 4
		for out[end] != 0 {
			end++
		}

		next := end + 1

		// A link points at where the next line starts in memory, and the last
		// one points at the two zeroes that end the program.
		//
		// out holds the program without the two bytes of load address, which
		// are put in front when this returns and are not in memory: out[0] is
		// 0x0801 itself. Counting them here puts every link two bytes past its
		// line and BASIC reads the program as one long broken one — a syntax
		// error on the first line, whatever that line says.
		address := c64BASICStart + next
		out[at], out[at+1] = byte(address), byte(address>>8)

		at = next
	}

	out = append(out, 0, 0)

	return append([]byte{byte(c64BASICStart & 0xFF), byte(c64BASICStart >> 8)}, out...)
}

// num and quoted are what a BASIC line is made of besides keywords.
func num(n int) string { return fmt.Sprintf("%d", n) }

func quoted(s string) string { return `"` + strings.ToUpper(s) + `"` }
