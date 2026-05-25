package db

import (
	"context"
	"database/sql"
)

// Querier is implemented by both *sql.DB and *sql.Tx, allowing repositories
// to be used inside or outside of a transaction without interface changes.
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
}
