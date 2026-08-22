package pkgs

import (
	"github.com/hsfzxjy/cosmoup/cache"
	"github.com/hsfzxjy/cosmoup/speclang"
)

type remotePackage struct {
	name string
	meta *cache.Meta
	Pkg
}

func newRemotePackage(name string, meta *cache.Meta, d *speclang.Directive) (*remotePackage, error) {
	var pkg Pkg
	if meta.AlreadyExtracted() {
		var err error
		pkg, err = newLocalDirPackage(name, meta.LocalPath(), d)
		if err != nil {
			return nil, err
		}
	} else {
		pkg = newSingleScriptPackage(name, meta.LocalPath(), d)
	}
	return &remotePackage{
		name: name,
		meta: meta,
		Pkg:  pkg,
	}, nil
}

func (p *remotePackage) Name() string {
	return p.name
}
