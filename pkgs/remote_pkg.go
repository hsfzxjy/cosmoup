package pkgs

import (
	"github.com/hsfzxjy/cosmoup/cache"
	"github.com/hsfzxjy/cosmoup/speclang"
)

type remotePackage struct {
	name string
	meta *cache.Meta
	*localDirPackage
}

func newRemotePackage(name string, meta *cache.Meta, d *speclang.Directive) (*remotePackage, error) {
	rp, err := newLocalDirPackage(name, meta.LocalPath(), d)
	if err != nil {
		return nil, err
	}
	return &remotePackage{
		name:            name,
		meta:            meta,
		localDirPackage: rp,
	}, nil
}

func (p *remotePackage) Name() string {
	return p.name
}
