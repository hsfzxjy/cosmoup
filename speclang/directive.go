package speclang

type Directive struct {
	parser *Parser
	pos    int
	Verb   string
	Object string
	Args   []string
}

func newDirective(p *Parser, verb Token, object string, args []string) *Directive {
	d := &Directive{
		parser: p,
		pos:    verb.Start,
		Verb:   tokenToString(p, verb),
		Object: object,
		Args:   args,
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
