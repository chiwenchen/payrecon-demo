package database

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Query runs a query, or fails with ErrNotReady before Connect succeeds.
func (d *Database) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	pool, err := d.ready()
	if err != nil {
		return nil, err
	}
	return pool.Query(ctx, sql, args...)
}

// QueryRow runs a query for one row. Before Connect succeeds, Scan fails with
// ErrNotReady.
func (d *Database) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	pool, err := d.ready()
	if err != nil {
		return failedRow{err}
	}
	return pool.QueryRow(ctx, sql, args...)
}

type failedRow struct{ err error }

func (r failedRow) Scan(...any) error { return r.err }
