package executor

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/hsfzxjy/cosmoup/actions"
	"github.com/hsfzxjy/cosmoup/pkgs"
)

type workFSError struct {
	Op  string
	Err error
}

func (e *workFSError) Error() string {
	return fmt.Sprintf("failed to %s", e.Op)
}

func (e *workFSError) Unwrap() error {
	return e.Err
}

type workFSImpl struct {
	workDir string
}

func (w *workFSImpl) Copy(src actions.PkgEntry, dst pkgs.VirtualPath) error {
	srcFile, err := src.FS.Open(string(src.Path))
	if err != nil {
		return &workFSError{
			Op:  "open copy source",
			Err: err,
		}
	}
	defer srcFile.Close()
	dstPath := filepath.Join(w.workDir, string(dst))
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return &workFSError{
			Op:  "create directories for copy destination",
			Err: err,
		}
	}
	dstFile, err := os.Create(dstPath)
	if err != nil {
		return &workFSError{
			Op:  "create copy destination file",
			Err: err,
		}
	}
	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		dstFile.Close()
		return &workFSError{
			Op:  "copy file content",
			Err: err,
		}
	}
	dstFile.Close()
	srcStat, err := src.FS.Stat(string(src.Path))
	err = os.Chmod(dstPath, srcStat.Mode())
	if err != nil {
		return &workFSError{
			Op:  "set permissions for copy destination file",
			Err: err,
		}
	}
	return nil
}

func (w *workFSImpl) Alias(src, dst pkgs.VirtualPath) error {
	var err error
	srcPath := filepath.Join(w.workDir, string(src))
	dstPath := filepath.Join(w.workDir, string(dst))
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return &workFSError{
			Op:  "create directories for alias destination",
			Err: err,
		}
	}
	err = os.Symlink(srcPath, dstPath)
	if err != nil {
		return &workFSError{
			Op:  "create symlink for alias action",
			Err: err,
		}
	}
	return nil
}

func (w *workFSImpl) Link(src actions.PkgEntry, dst pkgs.VirtualPath) error {
	srcPath, err := src.FS.LocalAbsPath(src.Path)
	if err != nil {
		return &workFSError{
			Op:  "get local absolute path for link source",
			Err: err,
		}
	}
	dstPath := filepath.Join(w.workDir, string(dst))
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return &workFSError{
			Op:  "create directories for link destination",
			Err: err,
		}
	}
	err = os.Symlink(srcPath, dstPath)
	if err != nil {
		return &workFSError{
			Op:  "create symlink for link action",
			Err: err,
		}
	}
	return nil
}

func (w *workFSImpl) WriteFile(file actions.OutputFile, dst pkgs.VirtualPath) error {
	dstPath := filepath.Join(w.workDir, string(dst))
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return &workFSError{
			Op:  "create directories for write file destination",
			Err: err,
		}
	}
	content, err := file.Content()
	if err != nil {
		return &workFSError{
			Op:  "get content for write file action",
			Err: err,
		}
	}
	mode, err := file.Mode()
	if err != nil {
		return &workFSError{
			Op:  "get mode for write file action",
			Err: err,
		}
	}
	err = os.WriteFile(dstPath, content, mode)
	if err != nil {
		return &workFSError{
			Op:  "write file content for write file action",
			Err: err,
		}
	}
	return nil
}
