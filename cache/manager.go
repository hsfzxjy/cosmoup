package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/charmbracelet/log"
	"github.com/hashicorp/go-extract"
)

type CacheError struct {
	Op  string
	Err error
	Url string
}

func (e *CacheError) Error() string {
	if e.Url != "" {
		return fmt.Sprintf("failed to %s for URL %q", e.Op, e.Url)
	} else {
		return fmt.Sprintf("failed to %s", e.Op)
	}
}
func (e *CacheError) Unwrap() error {
	return e.Err
}

type Manager struct {
	root  *Root
	blobs *Tree

	logger *log.Logger
}

func NewManager(rootPath string, logger *log.Logger) (*Manager, error) {
	var root *Root
	var blobs *Tree
	var err error
	defer func() {
		if err == nil {
			return
		}
		for _, r := range []*Root{root} {
			if r != nil {
				r.Close()
			}
		}
		for _, t := range []*Tree{blobs} {
			if t != nil {
				t.Close()
			}
		}
	}()
	err = os.MkdirAll(rootPath, 0o755)
	if err != nil {
		return nil, &CacheError{
			Op:  "create cache root directory",
			Err: err,
		}
	}
	root, err = OpenRoot(rootPath)
	if err != nil {
		return nil, err
	}
	blobs, err = NewTree(root, "blobs")
	if err != nil {
		return nil, err
	}

	return &Manager{
		root:   root,
		blobs:  blobs,
		logger: logger.WithPrefix("cache"),
	}, nil
}

func (m *Manager) Close() error {
	m.blobs.Close()
	m.root.Close()
	return nil
}

type DownloadResult struct {
	Hash       SHA256Hash
	BytesCount int64
}

func (m *Manager) download(ctx context.Context, url string) (df *DownloadResult, err error) {
	file, err := m.root.CreateTemp("tmp/d-*")
	if err != nil {
		return nil, err
	}
	var cleanup = true
	defer func() {
		if cleanup {
			file.Remove()
		}
	}()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, &CacheError{
			Op:  "create HTTP request",
			Err: err,
			Url: url,
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, &CacheError{
			Op:  "send HTTP request",
			Err: err,
			Url: url,
		}
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &CacheError{
			Op:  "GET",
			Err: fmt.Errorf("status code %d", resp.StatusCode),
			Url: url,
		}
	}

	hasher := NewSHA256Hasher("dl")
	bytesCounter := BytesCounter{}
	progress := NewProgress(url, resp.ContentLength, m.logger)

	_, err = io.Copy(io.MultiWriter(file, hasher, progress, &bytesCounter), resp.Body)
	progress.Finish()
	if err != nil {
		return nil, &CacheError{
			Op:  "read response body",
			Err: err,
			Url: url,
		}
	}
	hash := hasher.SumAndReset()
	err = file.Sync()
	if err != nil {
		return nil, &CacheError{
			Op:  "sync temporary file",
			Err: err,
			Url: url,
		}
	}
	err = file.Close()
	if err != nil {
		return nil, &CacheError{
			Op:  "close temporary file",
			Err: err,
			Url: url,
		}
	}
	err = m.blobs.Slot(hash, "").RenameFromFile(file)
	if err != nil {
		return nil, &CacheError{
			Op:  "move downloaded file to blob storage",
			Err: err,
			Url: url,
		}
	}
	cleanup = false
	return &DownloadResult{
		Hash:       hash,
		BytesCount: bytesCounter.Bytes,
	}, nil
}

type ExtractResult struct {
	Hash SHA256Hash
}

func (m *Manager) extract(ctx context.Context, meta *Meta) (*ExtractResult, error) {
	dstDir, err := m.root.MkdirTemp("tmp/ex-*")
	if err != nil {
		return nil, &CacheError{
			Op:  "create temporary directory for extraction",
			Err: err,
		}
	}
	var cleanup = true
	defer func() {
		if cleanup {
			dstDir.RemoveAll()
		}
	}()
	srcFile, err := m.blobs.Slot(meta.FileHash, "").OpenFileReadOnly()
	if err != nil {
		return nil, &CacheError{
			Op:  "open file for extraction",
			Err: err,
		}
	}
	defer srcFile.Close()
	err = extract.Unpack(ctx, dstDir.AbsPath(), srcFile, extract.NewConfig(
		extract.WithMaxExtractionSize(-1),
		extract.WithMaxFiles(-1),
		extract.WithMaxInputSize(-1),
	))
	if err != nil {
		return nil, &CacheError{
			Op:  "extract file",
			Err: err,
		}
	}
	exHash := FastHash("ex", meta.FileHash.b[:])
	err = m.blobs.Slot(exHash, "").RenameFromDir(dstDir)
	if err != nil {
		return nil, &CacheError{
			Op:  "move extracted files to blob storage",
			Err: err,
		}
	}
	cleanup = false
	return &ExtractResult{
		Hash: exHash,
	}, nil
}

func (m *Manager) FetchUrl(ctx context.Context, url string, tryExtract bool) (*Meta, error) {
	type fetchStage int
	const (
		StageDownload fetchStage = 1 << iota
		StageExtract
	)

	// TODO: avoid concurrent fetches of the same URL

	var stage = StageDownload | StageExtract

	urlHash := FastHash("url", []byte(url))
	var meta Meta = Meta{}
	metaFileSlot := m.blobs.Slot(urlHash, ".meta.json")
	err := meta.UnmarshalFrom(metaFileSlot)
	if err == nil {
		// no need to download
		// TODO: check that the blob file DOES exist and is valid
		corrupted := false
		{
			fileinfo, err := m.root.Stat(meta.filePath())
			switch {
			case err != nil || fileinfo.IsDir():
				corrupted = true
			case fileinfo.Size() != meta.BytesCount:
				corrupted = true
			}
		}
		if !corrupted {
			stage &^= StageDownload
		}
	}

	if (stage & StageDownload) != 0 {
		dfile, err := m.download(ctx, url)
		if err != nil {
			return nil, err
		}
		meta = Meta{
			LocalCacheDir: m.root.path,
			Url:           url,
			FileHash:      dfile.Hash,
			FileType:      FileTypeUnknown,
			BytesCount:    dfile.BytesCount,
		}
		err = meta.MarshalTo(metaFileSlot)
		if err != nil {
			return nil, &CacheError{
				Op:  "write meta data",
				Err: err,
				Url: url,
			}
		}
	}

	if !tryExtract || !meta.FileType.ShouldTryExtract() {
		stage &^= StageExtract
	} else {
		// should try to extract
		if meta.AlreadyExtracted() {
			// no need to extract
			// TODO: check that the extracted blob file DOES exist and is valid
			stage &^= StageExtract
		}
	}

	if (stage & StageExtract) != 0 {
		res, err := m.extract(ctx, &meta)
		if err != nil {
			if errors.Is(err, extract.ErrUnsupportedFile) ||
				errors.Is(err, extract.ErrUnsupportedFileType) ||
				errors.Is(err, extract.ErrNoExtractorFound) {
				meta.FileType = FileTypeOther
			} else {
				return nil, err
			}
		} else {
			meta.ExtractedHash = &res.Hash
		}
		err = meta.MarshalTo(metaFileSlot)
		if err != nil {
			return nil, &CacheError{
				Op:  "write meta data",
				Err: err,
				Url: url,
			}
		}
	}

	return &meta, nil
}

type Meta struct {
	LocalCacheDir string      `json:"local_cache_dir"`
	Url           string      `json:"url"`
	FileHash      SHA256Hash  `json:"file_hash"`
	FileType      FileType    `json:"file_type"`
	ContentType   string      `json:"content_type"`
	BytesCount    int64       `json:"bytes_count"`
	ExtractedHash *SHA256Hash `json:"extracted_hash,omitempty"`
}

func (m *Meta) LocalPath() string {
	if m.AlreadyExtracted() {
		return filepath.Join(m.LocalCacheDir, "blobs", m.ExtractedHash.ToBlobPath(""))
	} else {
		return filepath.Join(m.LocalCacheDir, "blobs", m.FileHash.ToBlobPath(""))
	}
}

func (m *Meta) filePath() string {
	return filepath.Join("blobs", m.FileHash.ToBlobPath(""))
}

func (m *Meta) UnmarshalFrom(slot *Slot) error {
	data, err := slot.Read()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, m)
}

func (m *Meta) MarshalTo(slot *Slot) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return slot.AtomicWrite(data)
}

func (m *Meta) AlreadyExtracted() bool {
	return m.ExtractedHash != nil
}
