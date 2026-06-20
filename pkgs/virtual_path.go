package pkgs

import (
	"errors"
	"iter"
	"path"
	"strings"
)

type VirtualPath string

func (p VirtualPath) Prefixes() iter.Seq[VirtualPath] {
	return func(yield func(VirtualPath) bool) {
		for {
			lastSlash := strings.LastIndex(string(p), "/")
			if lastSlash == -1 {
				break
			}
			p = p[:lastSlash]
			if !yield(p) {
				break
			}
		}
	}
}

func CanonicalizePath(p string) (VirtualPath, error) {
	// resolve and remove "." and ".." components, and remove duplicate "/"s
	p = path.Clean(p)
	if p == "." {
		return ".", nil
	}
	if p[0] == '/' {
		return "", errors.New("path cannot be absolute")
	}
	if len(p) > 1 && p[:2] == ".." {
		return "", errors.New("path cannot start with '..'")
	}
	return VirtualPath(p), nil
}
