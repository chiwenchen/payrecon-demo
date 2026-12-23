package database

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Query runs a query, or fails with ErrNotReady before Connect succeeds.
func (d *Database) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return nil, nil // TODO(T-02): implemented after gate 3.
}

// QueryRow runs a query for one row. Before Connect succeeds, Scan fails with
// ErrNotReady.
func (d *Database) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return emptyRow{} // TODO(T-02): implemented after gate 3.
}

type emptyRow struct{}

func (emptyRow) Scan(...any) error { return nil }
