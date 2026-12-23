package database_test

import (
	"log/slog"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/chiwenchen/payrecon-demo/internal/database"
	"github.com/chiwenchen/payrecon-demo/migrations"
)

const invalidURL = "postgres://user:s3cret@localhost:not-a-port/payrecon"

func requireErrorWithoutPassword(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("error = nil, want a failure")
	}
	if strings.Contains(err.Error(), "s3cret") {
		t.Errorf("error = %q, must not leak the password", err)
	}
}

func TestConnectRejectsAnInvalidURL(t *testing.T) {
	var db database.Database
	defer db.Close()

	err := db.Connect(t.Context(), invalidURL, migrations.FS, time.Millisecond, slog.New(slog.DiscardHandler))

	requireErrorWithoutPassword(t, err)
}

func TestMigrateFailures(t *testing.T) {
	unreachable := "postgres://user:s3cret@" + unusedAddr(t) + "/payrecon?sslmode=disable"

	t.Run("invalid URL", func(t *testing.T) {
		_, err := database.Migrate(invalidURL, migrations.FS)
		requireErrorWithoutPassword(t, err)
	})
	t.Run("unreachable server", func(t *testing.T) {
		_, err := database.Migrate(unreachable, migrations.FS)
		requireErrorWithoutPassword(t, err)
	})
	t.Run("duplicate migration version", func(t *testing.T) {
		_, err := database.Migrate(unreachable, fstest.MapFS{
			"000001_a.up.sql": {Data: []byte("SELECT 1;")},
			"000001_b.up.sql": {Data: []byte("SELECT 1;")},
		})
		requireErrorWithoutPassword(t, err)
	})
}
