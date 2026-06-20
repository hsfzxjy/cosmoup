package pkgs

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/log"
	"github.com/hsfzxjy/cosmoup/cache"
	"github.com/hsfzxjy/cosmoup/speclang"
)

type Resolver interface {
	ResolvePkg(ctx context.Context, pkgName string, d *speclang.Directive) (Pkg, error)
}

type ResolveError struct {
	PkgName string
	Err     error
}

func (e *ResolveError) Error() string {
	return fmt.Sprintf("failed to resolve package %q", e.PkgName)
}

func (e *ResolveError) Unwrap() error {
	return e.Err
}

type resolver struct {
	cacheManager *cache.Manager
	logger       *log.Logger
}

func NewResolver(cacheManager *cache.Manager, logger *log.Logger) Resolver {
	r := &resolver{
		cacheManager: cacheManager,
		logger:       logger.WithPrefix("pkgs.resolver"),
	}
	return r
}

func (r *resolver) ResolvePkg(ctx context.Context, pkgName string, d *speclang.Directive) (Pkg, error) {
	r.logger.Info("Resolving:", "pkg", pkgName)
	switch {
	case strings.HasPrefix(pkgName, "http://"):
		fallthrough
	case strings.HasPrefix(pkgName, "https://"):
		meta, err := r.cacheManager.FetchUrl(ctx, pkgName, true)
		if err != nil {
			return nil, &ResolveError{
				PkgName: pkgName,
				Err:     err,
			}
		}
		return newRemotePackage(pkgName, meta, d)
	}
	// pkgName is local
	pkgLocalPath := r.pkgNameAsLocalPath(pkgName)
	stat, err := os.Stat(pkgLocalPath)
	if err != nil {
		return nil, &ResolveError{
			PkgName: pkgName,
			Err:     err,
		}
	}
	if !stat.IsDir() && filepath.Ext(pkgLocalPath) == ".cosmoup" {
		return &singleScriptPackage{name: pkgName, filePath: pkgLocalPath, directive: d}, nil
	}
	if !stat.IsDir() {
		return nil, &ResolveError{
			PkgName: pkgName,
			Err:     fmt.Errorf("path %q is neither a cosmoup script nor a directory", pkgLocalPath),
		}
	}
	return newLocalDirPackage(pkgName, pkgLocalPath, d)
}

func (r *resolver) pkgNameAsLocalPath(pkgName string) string {
	if pkgName != "" && pkgName[0] == '~' {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			r.logger.Warnf("pkgName %q starts with '~' but failed to get user home directory: %v", pkgName, err)
		} else {
			pkgName = filepath.Join(homeDir, pkgName[1:])
		}
	}
	return pkgName
}
