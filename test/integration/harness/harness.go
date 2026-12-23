//go:build integration

// Package harness gives each integration test its own schema and checks the
// invariants when the test ends.
package harness

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/chiwenchen/payrecon-demo/internal/database"
	"github.com/chiwenchen/payrecon-demo/internal/invariants"
	"github.com/chiwenchen/payrecon-demo/migrations"
)

const cleanupTimeout = 10 * time.Second

// Env is the isolated database of one test.
type Env struct {
	URL  string // connection string whose search_path is the test's own schema
	Pool *pgxpool.Pool
}

// New creates a migrated schema for t. When t ends it checks every registered
// invariant plus extra, fails t if one does not hold, and drops the schema.
func New(t *testing.T, extra ...invariants.Invariant) Env {
	t.Helper()
	env := NewUnmigrated(t, extra...)
	if _, err := database.Migrate(env.URL, migrations.FS); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return env
}

// NewUnmigrated is New without applying the migrations.
func NewUnmigrated(t *testing.T, extra ...invariants.Invariant) Env {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Fatal("TEST_DATABASE_URL is not set; run the tests with `make integration`")
	}
	schema := "test_" + strings.ToLower(rand.Text())
	execOnce(t, base, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize())
	t.Cleanup(func() {
		execOnce(t, base, "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE")
	})

	env := Env{URL: withSearchPath(t, base, schema)}
	pool, err := pgxpool.New(t.Context(), env.URL)
	if err != nil {
		t.Fatalf("open pool: %v", err)
	}
	env.Pool = pool
	t.Cleanup(pool.Close)

	// Cleanups run last-in first-out, so this runs before the schema is dropped.
	list := append(invariants.All(), extra...)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
		defer cancel()
		if err := invariants.Run(ctx, pool, list); err != nil {
			t.Errorf("invariants after the scenario: %v", err)
		}
	})
	return env
}

func withSearchPath(t *testing.T, base, schema string) string {
	t.Helper()
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal("TEST_DATABASE_URL is not a valid URL")
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	return u.String()
}

// execOnce runs one statement on its own connection. It does not use
// t.Context(), which is already canceled during cleanup.
func execOnce(t *testing.T, url, sql string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
	defer cancel()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect to the test database: %v", err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, sql); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}
