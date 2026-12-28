package hashing

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

// Hasher defines file content hashing.
type Hasher interface {
	SHA256File(path string) (string, error)
}

// SHA256Hasher computes streaming SHA-256 digests without loading whole files into memory.
type SHA256Hasher struct{}

func NewSHA256Hasher() *SHA256Hasher {
	return &SHA256Hasher{}
}

func (h *SHA256Hasher) SHA256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}
