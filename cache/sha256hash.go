package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
)

type SHA256Hash struct{ b [32]byte }

func ComputeSHA256Hash(hasher hash.Hash) SHA256Hash {
	var h SHA256Hash
	hasher.Sum(h.b[:0])
	return h
}

func (h *SHA256Hash) String() string {
	return hex.EncodeToString(h.b[:])
}

func (h *SHA256Hash) Head() string {
	return hex.EncodeToString(h.b[:1])
}

func (h SHA256Hash) MarshalJSON() ([]byte, error) {
	return json.Marshal(h.String())
}

func (h *SHA256Hash) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return err
	}
	if len(b) != 32 {
		return fmt.Errorf("invalid hash length: expected 32 bytes, got %d bytes", len(b))
	}
	copy(h.b[:], b)
	return nil
}

func (h SHA256Hash) ToBlobPath(ext string) string {
	if ext != "" && ext[0] != '.' {
		ext = "." + ext
	}
	return h.Head() + "/" + h.String() + ext
}

type SHA256Hasher struct {
	Disambiguation string
	hasher         hash.Hash
}

func NewSHA256Hasher(disambiguation string) *SHA256Hasher {
	return &SHA256Hasher{
		Disambiguation: disambiguation,
		hasher:         sha256.New(),
	}
}

func (sh *SHA256Hasher) Write(p []byte) (int, error) {
	return sh.hasher.Write(p)
}

func (sh *SHA256Hasher) Sum() SHA256Hash {
	return ComputeSHA256Hash(sh.hasher)
}

func (sh *SHA256Hasher) SumAndReset() SHA256Hash {
	sh.hasher.Write([]byte(sh.Disambiguation))
	h := ComputeSHA256Hash(sh.hasher)
	sh.hasher = nil
	return h
}

func FastHash(disambiguation string, data []byte) SHA256Hash {
	hasher := NewSHA256Hasher(disambiguation)
	hasher.Write(data)
	return hasher.SumAndReset()
}
