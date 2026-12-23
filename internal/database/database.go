// Package database connects to Postgres and applies migrations.
package database

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const pingTimeout = 3 * time.Second

// ErrNotReady means Connect has not finished connecting and migrating yet.
var ErrNotReady = errors.New("database not ready")

// Database is a Postgres connection that becomes usable once Connect succeeds.
// It is safe for concurrent use.
type Database struct {
	mu      sync.RWMutex
	pool    *pgxpool.Pool // nil until Connect succeeds
	lastErr error         // most recent connection or migration failure
}

// Connect retries until Postgres answers, applies the migrations, and then
// marks the database ready. It returns early only when ctx ends, url is
// invalid, or a migration fails.
func (d *Database) Connect(ctx context.Context, url string, migrations fs.FS, retryEvery time.Duration, logger *slog.Logger) error {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		d.setLastErr(err)
		return fmt.Errorf("configure postgres: %w", err)
	}
	if err := d.waitForPostgres(ctx, pool, retryEvery, logger); err != nil {
		pool.Close()
		return err
	}
	version, err := Migrate(url, migrations)
	if err != nil {
		d.setLastErr(err)
		pool.Close()
		return err
	}
	logger.Info("database ready", "migration_version", version)

	d.mu.Lock()
	defer d.mu.Unlock()
	d.pool = pool
	return nil
}

func (d *Database) waitForPostgres(ctx context.Context, pool *pgxpool.Pool, retryEvery time.Duration, logger *slog.Logger) error {
	for {
		err := pingWithTimeout(ctx, pool)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return fmt.Errorf("wait for postgres: %w", ctx.Err())
		}
		d.setLastErr(err)
		logger.Warn("postgres is not reachable, retrying", "error", err, "retry_in", retryEvery.String())

		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for postgres: %w", ctx.Err())
		case <-time.After(retryEvery):
		}
	}
}

// Ping reports whether the database is ready and answering. Before Connect
// succeeds the error wraps ErrNotReady and the last connection error.
func (d *Database) Ping(ctx context.Context) error {
	pool, err := d.ready()
	if err != nil {
		return err
	}
	return pingWithTimeout(ctx, pool)
}

// ready returns the pool, or an error that wraps ErrNotReady.
func (d *Database) ready() (*pgxpool.Pool, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	switch {
	case d.pool != nil:
		return d.pool, nil
	case d.lastErr != nil:
		return nil, fmt.Errorf("%w: %w", ErrNotReady, d.lastErr)
	default:
		return nil, ErrNotReady
	}
}

// Close releases the connections. Call it after Connect has returned.
func (d *Database) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.pool != nil {
		d.pool.Close()
		d.pool = nil
	}
}

func (d *Database) setLastErr(err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.lastErr = err
}

func pingWithTimeout(ctx context.Context, pool *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping postgres: %w", err)
	}
	return nil
}
