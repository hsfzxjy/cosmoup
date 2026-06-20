package speclang

import "fmt"

type Pos struct {
	Line   int
	Column int
	Name   string
}

func (p Pos) String() string {
	name := p.Name
	if name == "" {
		name = "<unknown>"
	}
	return fmt.Sprintf("%s:%d:%d:", name, p.Line, p.Column)
}
