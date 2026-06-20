package cache

import (
	"errors"
	"os"
	"path"
	"path/filepath"
)

type osFile = os.File
type osRoot = os.Root

type File struct {
	*osFile
	r    *Root
	name string
}

func wrapOSFile(f *osFile, r *Root, name string) *File {
	return &File{
		osFile: f,
		r:      r,
		name:   name,
	}
}

func (f *File) Name() string {
	return f.name
}

// Rename closes the file and renames the file to newName within the same os.Root.
func (f *File) Rename(newName string) error {
	err := f.osFile.Sync()
	if !errors.Is(err, os.ErrClosed) {
		return err
	}
	err = f.osFile.Close()
	if !errors.Is(err, os.ErrClosed) {
		return err
	}
	return f.r.Rename(f.name, newName)
}

func (f *File) Remove() error {
	f.osFile.Close()
	return f.r.Remove(f.name)
}

type Root struct {
	path string
	*osRoot
}

func wrapOSRoot(path string, r *osRoot) *Root {
	return &Root{
		path:   path,
		osRoot: r,
	}
}

func OpenRoot(name string) (*Root, error) {
	osRoot, err := os.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	return wrapOSRoot(name, osRoot), nil
}

func (r *Root) OpenRoot(name string) (*Root, error) {
	subName := path.Join(r.path, name)
	subRoot, err := r.osRoot.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	return wrapOSRoot(subName, subRoot), nil
}

func (r *Root) MkParents(name string, perm os.FileMode) error {
	dir := path.Dir(name)
	return r.MkdirAll(dir, perm)
}

func (r *Root) OpenFile(name string, flag int, perm os.FileMode) (*File, error) {
	f, err := r.osRoot.OpenFile(name, flag, perm)
	if err != nil {
		return nil, err
	}
	return wrapOSFile(f, r, name), nil
}

func (r *Root) CreateTemp(pattern string) (*File, error) {
	err := r.MkParents(pattern, 0o755)
	if err != nil {
		return nil, err
	}
	fullPattern := path.Join(r.path, pattern)
	f, err := os.CreateTemp(path.Dir(fullPattern), path.Base(fullPattern))
	if err != nil {
		return nil, err
	}
	name, err := filepath.Rel(r.path, f.Name())
	if err != nil {
		panic("failed to compute relative path: " + err.Error())
	}
	return wrapOSFile(f, r, name), nil
}

func (r *Root) MkdirTemp(pattern string) (*Dir, error) {
	err := r.MkParents(pattern, 0o755)
	if err != nil {
		return nil, err
	}
	fullPattern := path.Join(r.path, pattern)
	dir, err := os.MkdirTemp(path.Dir(fullPattern), path.Base(fullPattern))
	if err != nil {
		return nil, err
	}
	dirName, err := filepath.Rel(r.path, dir)
	if err != nil {
		panic("failed to compute relative path: " + err.Error())
	}
	return &Dir{name: dirName, r: r}, nil
}

type Dir struct {
	name string
	r    *Root
}

func (d *Dir) RemoveAll() error {
	return d.r.RemoveAll(d.name)
}

func (d *Dir) Rename(newName string) error {
	return d.r.Rename(d.name, newName)
}

func (d *Dir) AbsPath() string {
	return filepath.Join(d.r.path, d.name)
}
