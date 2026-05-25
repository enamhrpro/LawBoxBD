package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

type LocalStore struct {
	baseDir string
}

func NewLocalStore(baseDir string) (*LocalStore, error) {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("storage: create base dir: %w", err)
	}
	return &LocalStore{baseDir: baseDir}, nil
}

func (s *LocalStore) Save(chamberID, name, _ string, r io.Reader) (string, int64, error) {
	dir := filepath.Join(s.baseDir, chamberID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", 0, fmt.Errorf("storage: mkdir chamber: %w", err)
	}
	ext := filepath.Ext(name)
	key := filepath.Join(chamberID, uuid.New().String()+ext)
	fullPath := filepath.Join(s.baseDir, key)

	f, err := os.Create(fullPath)
	if err != nil {
		return "", 0, fmt.Errorf("storage: create file: %w", err)
	}
	defer f.Close()

	n, err := io.Copy(f, r)
	if err != nil {
		return "", 0, fmt.Errorf("storage: write file: %w", err)
	}
	return key, n, nil
}

func (s *LocalStore) Open(key string) (io.ReadCloser, error) {
	// Prevent directory traversal
	clean := filepath.Clean(key)
	if strings.HasPrefix(clean, "..") {
		return nil, fmt.Errorf("storage: invalid key")
	}
	return os.Open(filepath.Join(s.baseDir, clean))
}

func (s *LocalStore) Delete(key string) error {
	clean := filepath.Clean(key)
	if strings.HasPrefix(clean, "..") {
		return fmt.Errorf("storage: invalid key")
	}
	if err := os.Remove(filepath.Join(s.baseDir, clean)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
