package pkgs

import "io/fs"

type FS interface {
	fs.StatFS
	LocalAbsPath(virtualPath VirtualPath) (string, error)
}
