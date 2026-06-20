package cache

import (
	"bytes"
	"io"
	"os"
	"path"
)

// A [Tree] manages blobs in cache. The blobs are named by their SHA256 hash, and are stored in a directory structure based on the first two characters of the hash.
// For example, a blob with hash "abcdef..." would be stored in "ab/abcdef...".
type Tree struct {
	root *Root
	dir  string
}

func NewTree(parent *Root, dir string) (*Tree, error) {
	err := parent.MkdirAll(dir, 0o755)
	if err != nil {
		return nil, err
	}
	return &Tree{
		root: parent,
		dir:  dir,
	}, nil
}

func (t *Tree) Close() error {
	return nil
}

func (t *Tree) Slot(h SHA256Hash, ext string) *Slot {
	return &Slot{
		tree: t,
		hash: h,
		ext:  ext,
	}
}

type Slot struct {
	tree *Tree
	hash SHA256Hash
	ext  string
}

func (s *Slot) ensureHead() error {
	return s.tree.root.MkdirAll(path.Join(s.tree.dir, s.hash.Head()), 0o755)
}

func (s *Slot) path() string {
	return path.Join(s.tree.dir, s.hash.Head(), s.hash.String()+s.ext)
}

func (s *Slot) RenameFromFile(src *File) error {
	if src.r != s.tree.root {
		panic("source file and destination tree must share the same root")
	}
	if err := s.ensureHead(); err != nil {
		return err
	}
	return s.tree.root.Rename(src.name, s.path())
}

func (s *Slot) RenameFromDir(srcDir *Dir) error {
	if srcDir.r != s.tree.root {
		panic("source dir and destination tree must share the same root")
	}
	if err := s.ensureHead(); err != nil {
		return err
	}
	dstPath := s.path()
	if err := s.tree.root.RemoveAll(dstPath); err != nil {
		return err
	}
	return s.tree.root.Rename(srcDir.name, dstPath)
}

func (s *Slot) Read() ([]byte, error) {
	return s.tree.root.ReadFile(s.path())
}

func (s *Slot) AtomicWrite(data []byte) (err error) {
	if err = s.ensureHead(); err != nil {
		return err
	}
	tmpfile, err := s.tree.root.CreateTemp(path.Join(s.tree.dir, s.hash.Head(), "tmp-*"))
	if err != nil {
		return err
	}
	var cleanup = true
	defer func() {
		if cleanup {
			tmpfile.Remove()
		}
	}()
	if _, err = io.Copy(tmpfile, bytes.NewReader(data)); err != nil {
		return err
	}
	if err = tmpfile.Sync(); err != nil {
		return err
	}
	if err = tmpfile.Close(); err != nil {
		return err
	}
	destPath := s.path()
	if err = s.tree.root.Rename(tmpfile.name, destPath); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func (s *Slot) OpenFileReadOnly() (*File, error) {
	return s.tree.root.OpenFile(s.path(), os.O_RDONLY, 0)
}
