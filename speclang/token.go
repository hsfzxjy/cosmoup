package speclang

import (
	"bytes"
	"unsafe"
)

type TokenKind int32

const (
	TK_UNKNOWN TokenKind = iota
	TK_EOF
	TK_NAME
	TK_QUOTED_NAME
	TK_NEWLINE
	TK_COMMENT
)

type Token struct {
	Kind       TokenKind
	Start, End int
}

func tokenToString(p *Parser, t Token) string {
	switch t.Kind {
	case TK_QUOTED_NAME:
		content := p.source[t.Start+1 : t.End-1]
		if len(content) == 0 {
			return ""
		}
		nSlashes := bytes.Count(content, []byte{'\\'})
		if nSlashes == 0 {
			return unsafe.String(&content[0], len(content))
		}
		unescaped := make([]byte, len(content)-nSlashes)
		j := 0
		for i := 0; i < len(content); i++ {
			if content[i] == '\\' && i+1 < len(content) {
				i++
			}
			unescaped[j] = content[i]
			j++
		}
		return unsafe.String(&unescaped[0], len(unescaped))
	case TK_NAME, TK_COMMENT:
		return unsafe.String(&p.source[t.Start], t.End-t.Start)
	default:
		panic("unreachable")
	}
}
