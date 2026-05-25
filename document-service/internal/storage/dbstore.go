package storage

import (
	"database/sql"
	"fmt"
	"io"
	"strings"

	"github.com/google/uuid"
)

// DBStore stores file content as base64 TEXT in PostgreSQL (useful for small documents / dev).
// For production with large files, prefer LocalStore or an S3-compatible backend.
type DBStore struct {
	db *sql.DB
}

func NewDBStore(db *sql.DB) *DBStore {
	return &DBStore{db: db}
}

func (s *DBStore) Save(chamberID, name, mimeType string, r io.Reader) (string, int64, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", 0, fmt.Errorf("dbstore: read: %w", err)
	}
	key := "db:" + uuid.New().String()
	_, err = s.db.Exec(
		`INSERT INTO document_blobs (id, chamber_id, name, mime_type, data) VALUES ($1,$2,$3,$4,$5)`,
		strings.TrimPrefix(key, "db:"), chamberID, name, mimeType, data,
	)
	if err != nil {
		return "", 0, fmt.Errorf("dbstore: insert: %w", err)
	}
	return key, int64(len(data)), nil
}

func (s *DBStore) Open(key string) (io.ReadCloser, error) {
	id := strings.TrimPrefix(key, "db:")
	row := s.db.QueryRow(`SELECT data FROM document_blobs WHERE id = $1`, id)
	var data []byte
	if err := row.Scan(&data); err != nil {
		return nil, fmt.Errorf("dbstore: fetch: %w", err)
	}
	return io.NopCloser(strings.NewReader(string(data))), nil
}

func (s *DBStore) Delete(key string) error {
	id := strings.TrimPrefix(key, "db:")
	_, err := s.db.Exec(`DELETE FROM document_blobs WHERE id = $1`, id)
	return err
}
