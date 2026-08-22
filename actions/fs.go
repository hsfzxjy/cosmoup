package actions

import (
	"io/fs"

	"github.com/hsfzxjy/cosmoup/pkgs"
)

type PkgEntry struct {
	FS   pkgs.FS
	Path pkgs.VirtualPath
}

type OutputFile interface {
	Content() ([]byte, error)
	Mode() (fs.FileMode, error)
}

type SimpleOutputFile struct {
	content []byte
	mode    fs.FileMode
}

func NewSimpleOutputFile(content []byte, mode fs.FileMode) OutputFile {
	return &SimpleOutputFile{
		content: content,
		mode:    mode,
	}
}

func (f *SimpleOutputFile) Content() ([]byte, error) {
	return f.content, nil
}

func (f *SimpleOutputFile) Mode() (fs.FileMode, error) {
	return f.mode, nil
}

type WorkFS interface {
	Alias(src, dst pkgs.VirtualPath) error
	Copy(src PkgEntry, dst pkgs.VirtualPath) error
	Link(src PkgEntry, dst pkgs.VirtualPath) error
	WriteFile(file OutputFile, dst pkgs.VirtualPath) error
}
