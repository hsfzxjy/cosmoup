package pkgs

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/hsfzxjy/cosmoup/speclang"
)

type pkgError struct {
	Op      string
	PkgName string
	Err     error
}

func (e *pkgError) Error() string {
	return fmt.Sprintf("failed to %s in package %q", e.Op, e.PkgName)
}

func (e *pkgError) Unwrap() error {
	return e.Err
}

type localDirPackage struct {
	name      string
	dirPath   string
	root      *os.Root
	directive *speclang.Directive
}

func newLocalDirPackage(name, dirPath string, d *speclang.Directive) (*localDirPackage, error) {
	absDirPath, err := filepath.Abs(dirPath)
	if err != nil {
		return nil, &pkgError{
			Op:      "get absolute path of package directory",
			PkgName: name,
			Err:     err,
		}
	}
	root, err := os.OpenRoot(absDirPath)
	if err != nil {
		return nil, &pkgError{
			Op:      "open package directory",
			PkgName: name,
			Err:     err,
		}
	}
	return &localDirPackage{
		name:      name,
		dirPath:   absDirPath,
		root:      root,
		directive: d,
	}, nil
}

func (p *localDirPackage) Name() string { return p.name }

func (p *localDirPackage) SourceDirective() *speclang.Directive { return p.directive }

func (p *localDirPackage) Scripts() ([]*speclang.Script, error) {
	files, err := fs.Glob(p.root.FS(), "*.cosmoup")
	if err != nil {
		return nil, &pkgError{
			Op:      "list scripts",
			PkgName: p.name,
			Err:     err,
		}
	}
	scripts := make([]*speclang.Script, 0, len(files))
	for _, file := range files {
		content, err := p.root.ReadFile(file)
		if err != nil {
			return nil, &pkgError{
				Op:      "read script file",
				PkgName: p.name,
				Err:     err,
			}
		}
		parser := speclang.NewParser(content, file, p)
		script, err := parser.Parse()
		if err != nil {
			return nil, &pkgError{
				Op:      "parse script file",
				PkgName: p.name,
				Err:     err,
			}
		}
		scripts = append(scripts, script)
	}
	return scripts, nil
}

func (p *localDirPackage) PkgFS() FS {
	return &localDirPkgFS{
		localDirPackage: p,
		StatFS:          p.root.FS().(fs.StatFS),
	}
}

func (p *localDirPackage) LocalAbsPath(virtualPath VirtualPath) (string, error) {
	return filepath.Join(p.dirPath, string(virtualPath)), nil
}

type localDirPkgFS struct {
	*localDirPackage
	fs.StatFS
}
