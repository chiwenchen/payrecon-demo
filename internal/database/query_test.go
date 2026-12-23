package database_test

import (
	"errors"
	"testing"

	"github.com/chiwenchen/payrecon-demo/internal/database"
)

func TestQueriesBeforeConnectAreNotReady(t *testing.T) {
	var db database.Database

	if _, err := db.Query(t.Context(), "SELECT 1"); !errors.Is(err, database.ErrNotReady) {
		t.Errorf("Query() error = %v, want ErrNotReady", err)
	}
	var n int
	if err := db.QueryRow(t.Context(), "SELECT 1").Scan(&n); !errors.Is(err, database.ErrNotReady) {
		t.Errorf("QueryRow().Scan() error = %v, want ErrNotReady", err)
	}
}
