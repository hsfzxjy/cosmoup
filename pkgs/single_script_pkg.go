package pkgs

import (
	"errors"
	"os"
	"testing/fstest"

	"github.com/hsfzxjy/cosmoup/speclang"
)

type singleScriptPackage struct {
	name      string
	filePath  string
	directive *speclang.Directive
}

func newSingleScriptPackage(name, filePath string, d *speclang.Directive) *singleScriptPackage {
	return &singleScriptPackage{
		name:      name,
		filePath:  filePath,
		directive: d,
	}
}

func (p *singleScriptPackage) Name() string { return p.name }

func (p *singleScriptPackage) SourceDirective() *speclang.Directive { return p.directive }

func (p *singleScriptPackage) Scripts() ([]*speclang.Script, error) {
	content, err := os.ReadFile(p.filePath)
	if err != nil {
		return nil, &pkgError{
			Op:      "read script file",
			PkgName: p.name,
			Err:     err,
		}
	}
	parser := speclang.NewParser(content, p.name, p)
	script, err := parser.Parse()
	if err != nil {
		return nil, &pkgError{
			Op:      "parse script file",
			PkgName: p.name,
			Err:     err,
		}
	}
	return []*speclang.Script{script}, nil
}

func (p *singleScriptPackage) PkgFS() FS {
	return emptyFS{make(fstest.MapFS)}
}

type emptyFS struct {
	fstest.MapFS
}

func (fs emptyFS) LocalAbsPath(virtualPath VirtualPath) (string, error) {
	return "", errors.New("Single script package has no local directory")
}
