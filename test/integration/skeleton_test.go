//go:build integration

package integration_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"

	"github.com/chiwenchen/payrecon-demo/internal/database"
	"github.com/chiwenchen/payrecon-demo/internal/httpapi"
	"github.com/chiwenchen/payrecon-demo/internal/invariants"
	"github.com/chiwenchen/payrecon-demo/migrations"
	"github.com/chiwenchen/payrecon-demo/test/integration/harness"
)

const (
	retryEvery     = 10 * time.Millisecond
	connectTimeout = 10 * time.Second
)

var discard = slog.New(slog.DiscardHandler)

func TestHealthReturns200AfterConnect(t *testing.T) {
	env := harness.NewUnmigrated(t)
	var db database.Database
	defer db.Close()
	ctx, cancel := context.WithTimeout(t.Context(), connectTimeout)
	defer cancel()

	if err := db.Connect(ctx, env.URL, migrations.FS, retryEvery, discard); err != nil {
		t.Fatalf("Connect() error = %v", err)
	}
	rec := httptest.NewRecorder()
	httpapi.NewHandler(&db, discard).ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/healthz", nil))

	if rec.Code != http.StatusOK {
		t.Errorf("GET /healthz = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestMigrateTwiceKeepsTheVersion(t *testing.T) {
	env := harness.NewUnmigrated(t)

	first, err := database.Migrate(env.URL, migrations.FS)
	if err != nil {
		t.Fatalf("first Migrate() error = %v", err)
	}
	second, err := database.Migrate(env.URL, migrations.FS)
	if err != nil {
		t.Fatalf("second Migrate() error = %v", err)
	}

	if first == 0 {
		t.Error("first Migrate() version = 0, want the latest migration to be applied")
	}
	if second != first {
		t.Errorf("second Migrate() version = %d, want %d", second, first)
	}
}

func TestConnectFailsWhenAMigrationFails(t *testing.T) {
	env := harness.NewUnmigrated(t)
	broken := fstest.MapFS{
		"000001_broken.up.sql":   {Data: []byte("SELECT * FROM table_that_does_not_exist;")},
		"000001_broken.down.sql": {Data: []byte("SELECT 1;")},
	}
	var db database.Database
	defer db.Close()
	ctx, cancel := context.WithTimeout(t.Context(), connectTimeout)
	defer cancel()

	err := db.Connect(ctx, env.URL, broken, retryEvery, discard)

	if err == nil {
		t.Error("Connect() error = nil, want the migration failure")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Connect() error = %v, want it to stop at once instead of retrying", err)
	}
	if err := db.Ping(ctx); !errors.Is(err, database.ErrNotReady) {
		t.Errorf("Ping() error = %v, want ErrNotReady", err)
	}
}

func TestScenariosDoNotShareData(t *testing.T) {
	first := harness.New(t)
	second := harness.New(t)

	for _, env := range []harness.Env{first, second} {
		if _, err := env.Pool.Exec(t.Context(), "CREATE TABLE sample (id int PRIMARY KEY)"); err != nil {
			t.Fatalf("create table: %v", err)
		}
		if _, err := env.Pool.Exec(t.Context(), "INSERT INTO sample (id) VALUES (1)"); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}

	for i, env := range []harness.Env{first, second} {
		var rows int
		if err := env.Pool.QueryRow(t.Context(), "SELECT count(*) FROM sample").Scan(&rows); err != nil {
			t.Fatalf("count: %v", err)
		}
		if rows != 1 {
			t.Errorf("schema %d has %d rows, want 1", i+1, rows)
		}
	}
}

func TestInvariantsAreCheckedWhenAScenarioEnds(t *testing.T) {
	calls := 0
	canQuery := false
	spy := invariants.Invariant{
		ID:          "INV-SPY",
		Description: "records that the checker ran against the scenario's schema",
		Check: func(ctx context.Context, q invariants.Querier) error {
			calls++
			var rows int
			err := q.QueryRow(ctx, "SELECT count(*) FROM sample").Scan(&rows)
			canQuery = err == nil
			return err
		},
	}

	t.Run("scenario", func(t *testing.T) {
		env := harness.New(t, spy)
		if _, err := env.Pool.Exec(t.Context(), "CREATE TABLE sample (id int PRIMARY KEY)"); err != nil {
			t.Fatalf("create table: %v", err)
		}
		if calls != 0 {
			t.Errorf("invariant checks during the scenario = %d, want 0", calls)
		}
	})

	if calls != 1 {
		t.Errorf("invariant checks after the scenario = %d, want 1", calls)
	}
	if !canQuery {
		t.Error("the invariant could not read the scenario's data")
	}
}
