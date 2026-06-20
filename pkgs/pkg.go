package pkgs

import "github.com/hsfzxjy/cosmoup/speclang"

type Pkg interface {
	Name() string
	Scripts() ([]*speclang.Script, error)
	PkgFS() FS
	SourceDirective() *speclang.Directive
}
