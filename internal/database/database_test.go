package database_test

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/chiwenchen/payrecon-demo/internal/database"
	"github.com/chiwenchen/payrecon-demo/migrations"
)

// unusedAddr returns a local address that nothing listens on.
func unusedAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve a port: %v", err)
	}
	defer l.Close()
	return l.Addr().String()
}

func TestPingBeforeConnectIsNotReady(t *testing.T) {
	var db database.Database

	if err := db.Ping(t.Context()); !errors.Is(err, database.ErrNotReady) {
		t.Errorf("Ping() error = %v, want ErrNotReady", err)
	}
}

func TestConnectKeepsRetryingWhilePostgresIsUnreachable(t *testing.T) {
	addr := unusedAddr(t)
	url := "postgres://user:s3cret@" + addr + "/payrecon?sslmode=disable"
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	var db database.Database
	defer db.Close()

	err := db.Connect(ctx, url, migrations.FS, 10*time.Millisecond, slog.New(slog.DiscardHandler))

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Connect() error = %v, want it to retry until the context deadline", err)
	}
	pingErr := db.Ping(t.Context())
	if !errors.Is(pingErr, database.ErrNotReady) {
		t.Fatalf("Ping() error = %v, want ErrNotReady", pingErr)
	}
	if !strings.Contains(pingErr.Error(), "connection refused") {
		t.Errorf("Ping() error = %q, want it to include the connection failure", pingErr)
	}
	if strings.Contains(pingErr.Error(), "s3cret") {
		t.Errorf("Ping() error = %q, must not leak the password", pingErr)
	}
}
