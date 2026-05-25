package storage

import "io"

type Store interface {
	// Save persists content and returns the storage key (path or ID).
	Save(chamberID, name, mimeType string, r io.Reader) (key string, sizeBytes int64, err error)
	// Open returns a reader for the stored content.
	Open(key string) (io.ReadCloser, error)
	// Delete removes stored content.
	Delete(key string) error
}
