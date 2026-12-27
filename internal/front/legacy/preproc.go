package legacy

import (
	"fmt"
	"strings"
)

// Symbols is the table #define fills in.
type Symbols map[string]int

// Externals records what the source asked to be linked in. The front end only
// takes note: which file a name resolves to depends on the target machine, and
// that is the back end's business.
type Externals struct {
	Extern []string
	Interp []string
	Sfx    []string
}

// Preprocess consumes the raw token stream and returns the live one.
//
// It resolves #define and the conditionals and drops the branches that are not
// taken, so the parser never learns those directives exist. What it does not
// touch are the five that emit bytes into a condact block — #db, #dw, #hex,
// #incbin and #userptr — which are grammar, not preprocessing, and go through
// untouched.
//
// The pass has to be sequential rather than two runs over the stream: the value
// of a #define can name an earlier one, and a conditional depends on what is
// defined by the time it is reached.
//
// It takes the options because the conditionals are answered out of the symbol
// table, and half of that table is what is being compiled for.
func Preprocess(tokens []Token, opts Options) (*Result, error) {
	p := &preprocessor{
		in:      tokens,
		symbols: predefined(opts),
	}

	if err := p.run(); err != nil {
		return nil, err
	}

	if p.open > 0 {
		return nil, fmt.Errorf("%d #endif missing at the end of the source", p.open)
	}

	return &Result{
		Tokens:   p.out,
		Symbols:  p.symbols,
		Linked:   p.linked,
		Settings: p.settings,
	}, nil
}

// Result is what the three passes before the parser leave behind.
//
// It is a struct rather than a row of return values because it grew one: the
// externals and the flags used to be read and thrown away, and they are part of
// what a database is built from.
type Result struct {
	// Tokens is the live stream, with the dead branches already gone.
	Tokens []Token
	// Symbols is the table as it stands when the last directive has been read.
	// The parser adds to it as it goes.
	Symbols Symbols
	// Linked is what the source asked to be linked in.
	Linked Externals
	// Settings are the flags the source set for the back end.
	Settings Settings
}

// Settings are the switches a source throws that change how it is built rather
// than what is in it.
type Settings struct {
	// Classic asks for the 1991 dialect.
	Classic bool
	// Debug asks for an interpreter that can be stepped.
	Debug bool
	// Images is the directory the pictures live in, named the same way and for
	// the same reason: which drawings an adventure has is the adventure's, not
	// the builder's. One file per picture, named by its number.
	Images string
	// Sounds is the directory the samples live in, one WAV per slot and named
	// by its number, as the pictures are. They share that numbering with the
	// drawings because the interpreter does: a sample is played by pointing
	// PICTURE at its own slot and then asking for it with SFX.
	Sounds string
	// Charset is the font to build with, which the source names in a header
	// comment because it is a property of the adventure rather than a choice
	// the person compiling makes. See settings.go.
	Charset string
	// Loading is the picture the machine shows while the rest of the tape goes
	// in: one screen, in whatever the target takes. It is the adventure's in
	// the same way the font is — a tape of 1989 was known by it — so the
	// source names it rather than the person compiling.
	Loading string

	// What the adventure is called and who wrote it, which nothing in a
	// database says.
	//
	// A DDB holds the tables and the texts and no word about itself: not the
	// title, not the author, not the year. The 1989 releases carried that on
	// the cassette inlay, and the title screen the adventure prints is text
	// like any other — there is no field to read it from.
	//
	// So the source says it, for the same reason it says the font: it is a
	// property of the adventure and not a choice the person compiling makes.
	// What reads it is the .qdb a release is handed over as, whose header is
	// the inlay. See pack.QDB.
	Title     string
	Author    string
	Company   string
	Copyright string

	// Work is which adventure this is, as against which part of it. The two
	// parts of La Aventura Original are titled "La Búsqueda" and "El
	// Encuentro", so their titles say they are two things and nothing says
	// they are one; and the same part built for a Spectrum and for an Amiga
	// has the same title and is the same work twice.
	//
	// A title is for reading and this is for matching, so it is written the
	// way a filename is — la-aventura-original — and is the only field here
	// that is not prose.
	//
	// What needs it is anything holding more than one adventure at a time: a
	// menu of them has to know which belong together before it can offer the
	// parts of one. See internal/catalogue.
	Work string
	// Part is which part of the work this source is, counting from one.
	//
	// It is also a flag of qdaad compile, and was only that until now, which
	// is the odd one out here: the number of a part is a property of the
	// source in exactly the way the title is. The flag still wins, because a
	// build directory is named by part and whoever is building may be putting
	// one source somewhere it did not expect.
	Part int
	// Parts is how many parts the whole work has.
	//
	// A part cannot count them by looking at itself — the database says
	// nothing about the adventure, let alone about its siblings — so the one
	// that knows is the source, and it has to say "of two" or a reader has
	// only the part it is holding.
	Parts int
}

type preprocessor struct {
	in       []Token
	at       int
	out      []Token
	symbols  Symbols
	linked   Externals
	settings Settings
	// open counts the conditionals whose branch is being kept, so that a
	// missing #endif can be reported at the end.
	open int
}

func (p *preprocessor) run() error {
	for p.at < len(p.in) {
		t := p.in[p.at]

		if t.Kind != Directive || t.Directive.forParser() {
			p.out = append(p.out, t)
			p.at++

			continue
		}

		if err := p.directive(t); err != nil {
			return err
		}
	}

	return nil
}

func (p *preprocessor) directive(t Token) error {
	p.at++

	switch t.Directive {
	case DirDefine:
		return p.define(t)

	case DirIfdef, DirIfndef:
		return p.conditional(t)

	case DirElse:
		// Reaching an #else means the branch above it was the live one, so
		// everything from here to the #endif is dead.
		if p.open == 0 {
			return fmt.Errorf("%s: #else without #ifdef", t.Where())
		}

		return p.skipDead(t)

	case DirEndif:
		if p.open == 0 {
			return fmt.Errorf("%s: #endif without #ifdef", t.Where())
		}

		p.open--

		return nil

	case DirEcho:
		text, err := p.expectString(t, "#echo")
		if err != nil {
			return err
		}

		fmt.Println(text)

		return nil

	case DirExtern, DirInt, DirSfx:
		return p.external(t)

	case DirDebug:
		p.settings.Debug = true

		return nil

	case DirClassic:
		p.settings.Classic = true

		return nil

	case DirWork:
		work, err := p.expectString(t, "#work")
		if err != nil {
			return err
		}

		p.settings.Work = work

		return nil

	case DirPart, DirParts:
		return p.partCount(t)
	}

	return fmt.Errorf("%s: %s is not handled by the preprocessor", t.Where(), t.Directive)
}

// partCount reads #part and #parts, which differ only in which field they
// land in and are wrong in exactly the same ways.
func (p *preprocessor) partCount(t Token) error {
	n, err := p.expect(Number, t, t.Directive.String()+" needs a number")
	if err != nil {
		return err
	}

	// Counting from one, like the manual's parts and unlike an index: part
	// nought is not the first part, it is nothing said, and a source that said
	// it meant something else.
	if n.Num < 1 {
		return fmt.Errorf("%s: %s %d, and they count from one",
			n.Where(), t.Directive, n.Num)
	}

	if t.Directive == DirPart {
		p.settings.Part = n.Num
	} else {
		p.settings.Parts = n.Num
	}

	return nil
}

func (p *preprocessor) define(t Token) error {
	name, err := p.expect(Ident, t, "#define needs a name")
	if err != nil {
		return err
	}

	if p.at >= len(p.in) {
		return fmt.Errorf("%s: #define %s needs a value", t.Where(), name.Text)
	}

	value := p.in[p.at]
	p.at++

	n, err := p.valueOf(value)
	if err != nil {
		return err
	}

	if _, already := p.symbols[name.Text]; already {
		return fmt.Errorf("%s: %q is defined twice", name.Where(), name.Text)
	}

	p.symbols[name.Text] = n

	return nil
}

// conditional keeps or drops the branch, depending on whether the symbol is
// known. The operand has to be quoted, which is a rule of the language and not
// of this implementation.
func (p *preprocessor) conditional(t Token) error {
	symbol, err := p.expectString(t, t.Directive.String())
	if err != nil {
		return err
	}

	_, known := p.symbols[symbol]
	if t.Directive == DirIfndef {
		known = !known
	}

	p.open++

	if known {
		return nil
	}

	return p.skipDead(t)
}

// skipDead walks past a branch that is not taken, counting the conditionals
// nested inside it so that only the matching #endif — or the #else of this very
// conditional — ends the skipping.
func (p *preprocessor) skipDead(from Token) error {
	depth := 1

	for p.at < len(p.in) {
		t := p.in[p.at]
		p.at++

		if t.Kind != Directive {
			continue
		}

		switch t.Directive {
		case DirIfdef, DirIfndef:
			depth++
		case DirEndif:
			depth--
			if depth == 0 {
				p.open--

				return nil
			}
		case DirElse:
			// Only the #else of the conditional that started the skip brings
			// us back; one nested deeper is part of the dead branch.
			if depth == 1 {
				return nil
			}
		}
	}

	return fmt.Errorf("%s: %s is never closed by an #endif", from.Where(), from.Directive)
}

func (p *preprocessor) external(t Token) error {
	name, err := p.expectString(t, t.Directive.String())
	if err != nil {
		return err
	}

	switch t.Directive {
	case DirExtern:
		p.linked.Extern = append(p.linked.Extern, name)
	case DirInt:
		p.linked.Interp = append(p.linked.Interp, name)
	case DirSfx:
		p.linked.Sfx = append(p.linked.Sfx, name)
	}

	return nil
}

// valueOf reads the value of a #define: a number, another symbol, or a quoted
// arithmetic expression.
func (p *preprocessor) valueOf(t Token) (int, error) {
	switch t.Kind {
	case Number:
		return t.Num, nil

	case Ident:
		n, known := p.symbols[t.Text]
		if !known {
			return 0, fmt.Errorf("%s: %q is not defined", t.Where(), t.Text)
		}

		return n, nil

	case String:
		return evaluate(t, p.symbols)
	}

	return 0, fmt.Errorf("%s: %s is not a value", t.Where(), t.Describe())
}

func (p *preprocessor) expect(want Kind, after Token, what string) (Token, error) {
	if p.at >= len(p.in) {
		return Token{}, fmt.Errorf("%s: %s, and the source ends", after.Where(), what)
	}

	t := p.in[p.at]
	if t.Kind != want {
		return Token{}, fmt.Errorf("%s: %s, but %s is there", t.Where(), what, t.Describe())
	}

	p.at++

	return t, nil
}

func (p *preprocessor) expectString(after Token, what string) (string, error) {
	t, err := p.expect(String, after,
		strings.TrimSpace(what)+" needs its operand between quotes")
	if err != nil {
		return "", err
	}

	return t.Text, nil
}
