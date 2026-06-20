package cache

import (
	"net/url"
	"os"
	"path/filepath"

	"github.com/charmbracelet/log"
	"github.com/schollz/progressbar/v3"
)

type Progress struct {
	Url        string
	TotalBytes int64
	ReadBytes  int64
	baseName   string
	logger     *log.Logger
	bar        *progressbar.ProgressBar
}

func NewProgress(url_ string, totalBytes int64, logger *log.Logger) *Progress {
	baseName := url_
	parsedUrl, err := url.Parse(url_)
	if err == nil {
		baseName = filepath.Base(parsedUrl.Path)
	}
	bar := progressbar.DefaultBytes(totalBytes)

	return &Progress{
		Url:        url_,
		TotalBytes: totalBytes,
		ReadBytes:  0,
		baseName:   baseName,
		logger:     logger,
		bar:        bar,
	}
}

func (p *Progress) Write(pBytes []byte) (n int, err error) {
	n = len(pBytes)
	p.ReadBytes += int64(n)
	p.bar.Add(n)
	return n, nil
}

func (p *Progress) Finish() {
	if p.ReadBytes != 0 && p.TotalBytes <= 0 {
		os.Stderr.Write([]byte("\n"))
	}
}
