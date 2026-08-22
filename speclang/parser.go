package speclang

import "strings"

type ParseError struct {
	p   *Parser
	msg string
	pos int
}

func newParseError(p *Parser, msg string, errToks ...Token) *ParseError {
	if len(errToks) >= 2 {
		panic("newParseError: too many error tokens")
	}
	if len(errToks) == 1 {
		tok := errToks[0]
		if tok.Start < 0 || tok.End > len(p.source) || tok.Start > tok.End {
			panic("newParseError: invalid token position")
		}
		p.pos = tok.Start
	}
	return &ParseError{p: p, msg: msg, pos: p.pos}
}

func (e *ParseError) Error() string {
	return e.msg
}

type Pkg interface {
	Name() string
	Scripts() ([]*Script, error)
	SourceDirective() *Directive
}

type Parser struct {
	source   []byte
	filename string
	pos      int
	err      error
	pkg      Pkg
}

func NewParser(source []byte, filename string, pkg Pkg) *Parser {
	return &Parser{
		source:   source,
		filename: filename,
		pos:      0,
		err:      nil,
		pkg:      pkg,
	}
}

func isWhitespace(c byte) bool {
	return c == ' ' || c == '\t'
}

func (p *Parser) isEOF() bool {
	return p.pos >= len(p.source)
}

func (p *Parser) skipWhitespace() {
	for !p.isEOF() && isWhitespace(p.source[p.pos]) {
		p.pos++
	}
}

func (p *Parser) nextToken() (Token, error) {
	if p.err != nil {
		return Token{}, p.err
	}
	p.skipWhitespace()
	if p.isEOF() {
		return Token{Kind: TK_EOF, Start: p.pos, End: p.pos}, nil
	}
	switch p.source[p.pos] {
	case '\n':
		start := p.pos
		p.pos++
		return Token{Kind: TK_NEWLINE, Start: start, End: p.pos}, nil
	case '\r':
		start := p.pos
		p.pos++
		if !p.isEOF() && p.source[p.pos] == '\n' {
			p.pos++
		}
		return Token{Kind: TK_NEWLINE, Start: start, End: p.pos}, nil
	case '#':
		start := p.pos
		for !p.isEOF() && p.source[p.pos] != '\n' {
			p.pos++
		}
		return Token{Kind: TK_COMMENT, Start: start, End: p.pos}, nil
	case '"':
		start := p.pos
		p.pos++
		for !p.isEOF() && p.source[p.pos] != '"' {
			if p.source[p.pos] == '\\' {
				p.pos++
				if !p.isEOF() {
					p.pos++
				}
			} else {
				p.pos++
			}
		}
		if p.isEOF() {
			p.err = newParseError(p, "unterminated quoted name")
			return Token{}, nil
		}
		p.pos++
		return Token{Kind: TK_QUOTED_NAME, Start: start, End: p.pos}, nil
	default:
		start := p.pos
		for !p.isEOF() && !isWhitespace(p.source[p.pos]) && p.source[p.pos] != '\n' && p.source[p.pos] != '\r' {
			p.pos++
		}
		return Token{Kind: TK_NAME, Start: start, End: p.pos}, nil
	}
}

func (p *Parser) Parse() (*Script, error) {
	// line format: verb object [arg1 arg2 ...]
	var directives []*Directive
	var variables = make(map[string]string)
	for {
		tok, err := p.nextToken()
		if err != nil {
			return nil, err
		}
		if tok.Kind == TK_EOF {
			break
		}
		if tok.Kind == TK_NEWLINE {
			continue
		}
		if tok.Kind == TK_COMMENT {
			continue
		}
		verb := tok
		if verb.Kind != TK_NAME {
			return nil, newParseError(p, "expected (unquoted) verb at start of line")
		}

		object, err := p.nextToken()
		if err != nil {
			return nil, err
		}
		if object.Kind != TK_NAME && object.Kind != TK_QUOTED_NAME {
			return nil, newParseError(p, "expected object after verb")
		}

		var args []Token
		for {
			arg, err := p.nextToken()
			if err != nil {
				return nil, err
			}
			if arg.Kind == TK_NEWLINE || arg.Kind == TK_EOF || arg.Kind == TK_COMMENT {
				break
			}
			if arg.Kind != TK_NAME && arg.Kind != TK_QUOTED_NAME {
				return nil, newParseError(p, "expected argument after verb")
			}
			args = append(args, arg)
		}

		// resolve and interpolate variables at parser stage
		if tokenToString(p, verb) == "set" {
			if len(args) != 1 {
				return nil, newParseError(p, "expected syntax: set <var_name> <value>", verb)
			}
			variables[tokenToString(p, object)], err = interpolate(p, args[0], variables)
			if err != nil {
				return nil, err
			}
		} else {
			objectString, err := interpolate(p, object, variables)
			if err != nil {
				return nil, err
			}
			var argsStrings = make([]string, len(args))
			for i, arg := range args {
				argString, err := interpolate(p, arg, variables)
				if err != nil {
					return nil, err
				}
				argsStrings[i] = argString
			}
			directives = append(directives, newDirective(p, verb, objectString, argsStrings))
		}

	}
	return &Script{p, directives}, nil
}

func interpolate(p *Parser, tok Token, variables map[string]string) (string, error) {
	s := tokenToString(p, tok)
	var b strings.Builder
	b.Grow(len(s))
	for {
		start := strings.Index(s, "${")
		if start == -1 {
			b.WriteString(s)
			break
		}
		end := strings.IndexByte(s[start+2:], '}')
		if end == -1 {
			return "", newParseError(p, "unterminated variable reference", tok)
		}
		end += start + 2
		varName := s[start+2 : end]
		varValue, ok := variables[varName]
		if !ok {
			return "", newParseError(p, "undefined variable: "+varName, tok)
		}
		b.WriteString(s[:start])
		b.WriteString(varValue)
		s = s[end+1:]
	}
	return b.String(), nil
}

func (p *Parser) Pos(bytePos int) Pos {
	line := 1
	column := 1
	for i := 0; i < bytePos && i < len(p.source); i++ {
		if p.source[i] == '\n' {
			line++
			column = 1
		} else {
			column++
		}
	}
	return Pos{Line: line, Column: column, Name: p.filename}
}

// Source returns the source line corresponding to the given position.
func (p *Parser) Source(bytePos int) string {
	// find the nearest newline before and after the given position
	start := bytePos
	for start > 0 && p.source[start-1] != '\n' {
		start--
	}
	end := bytePos
	for end < len(p.source) && p.source[end] != '\n' {
		end++
	}
	// end may be a carriage return, so trim it
	if end > start && p.source[end-1] == '\r' {
		end--
	}
	return string(p.source[start:end])
}
