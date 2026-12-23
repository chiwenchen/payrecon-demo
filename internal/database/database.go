// Package database connects to Postgres and applies migrations.
package database

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"time"
)

// ErrNotReady means Connect has not finished connecting and migrating yet.
var ErrNotReady = errors.New("database not ready")

// Database is a Postgres connection that becomes usable once Connect succeeds.
// It is safe for concurrent use.
type Database struct{}

// Connect retries until Postgres answers, applies the migrations, and then
// marks the database ready. It returns early only when ctx ends or a migration
// fails.
func (d *Database) Connect(ctx context.Context, url string, migrations fs.FS, retryEvery time.Duration, logger *slog.Logger) error {
	return nil // TODO(T-01): implemented after gate 3.
}

// Ping reports whether the database is ready and answering. Before Connect
// succeeds the error wraps ErrNotReady and the last connection error.
func (d *Database) Ping(ctx context.Context) error {
	return nil // TODO(T-01): implemented after gate 3.
}

// Close releases the connections.
func (d *Database) Close() {}

// Migrate applies every pending up migration and returns the resulting version.
// Running it again when nothing is pending is not an error.
func Migrate(url string, migrations fs.FS) (uint, error) {
	return 0, nil // TODO(T-01): implemented after gate 3.
}
