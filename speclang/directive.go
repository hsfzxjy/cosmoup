package speclang

type Directive struct {
	parser *Parser
	pos    int
	Verb   string
	Object string
	Args   []string
}

func newDirective(p *Parser, verb, object Token, args []Token) *Directive {
	d := &Directive{
		parser: p,
		pos:    verb.Start,
		Verb:   tokenToString(p, verb),
		Object: tokenToString(p, object),
		Args:   make([]string, len(args)),
	}
	for i, arg := range args {
		d.Args[i] = tokenToString(p, arg)
	}
	return d
}

func (d *Directive) Pos() Pos {
	return d.parser.Pos(d.pos)
}

func (d *Directive) Source() string {
	return d.parser.Source(d.pos)
}

func (d *Directive) Pkg() Pkg {
	return d.parser.pkg
}

func (d *Directive) SourceDirective() *Directive {
	return d
}

type SourceDirectiver interface {
	SourceDirective() *Directive
}
