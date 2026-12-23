package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	const url = "postgres://localhost/payrecon"
	tests := []struct {
		name    string
		env     map[string]string
		want    config
		wantErr string
	}{
		{"defaults", map[string]string{"DATABASE_URL": url}, config{url, ":8080"}, ""},
		{"custom address", map[string]string{"DATABASE_URL": url, "HTTP_ADDR": ":9090"}, config{url, ":9090"}, ""},
		{"missing database URL", nil, config{}, "DATABASE_URL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := loadConfig(func(key string) string { return tt.env[key] })

			if got != tt.want {
				t.Errorf("loadConfig() = %+v, want %+v", got, tt.want)
			}
			if tt.wantErr == "" && err != nil {
				t.Errorf("loadConfig() error = %v, want nil", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Errorf("loadConfig() error = %v, want it to mention %q", err, tt.wantErr)
			}
		})
	}
}

func TestRunStopsCleanlyWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	cfg := config{
		databaseURL: "postgres://user:pass@127.0.0.1:1/payrecon?sslmode=disable",
		httpAddr:    "127.0.0.1:0",
	}

	if err := run(ctx, cfg, slog.New(slog.DiscardHandler)); err != nil {
		t.Errorf("run() error = %v, want nil after cancellation", err)
	}
}

func TestStopError(t *testing.T) {
	timeout := fmt.Errorf("apply migrations: %w", context.DeadlineExceeded)

	t.Run("a failure that wraps a timeout is still a failure", func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(t.Context())
		cancel(timeout)

		if err := stopError(t.Context(), ctx); !errors.Is(err, timeout) {
			t.Errorf("stopError() = %v, want %v", err, timeout)
		}
	})

	t.Run("a requested stop is not a failure", func(t *testing.T) {
		parent, stop := context.WithCancel(t.Context())
		ctx, cancel := context.WithCancelCause(parent)
		defer cancel(nil)
		stop()

		if err := stopError(parent, ctx); err != nil {
			t.Errorf("stopError() = %v, want nil", err)
		}
	})
}

func TestRunFailsWhenTheAddressIsInvalid(t *testing.T) {
	cfg := config{
		databaseURL: "postgres://user:pass@127.0.0.1:1/payrecon?sslmode=disable",
		httpAddr:    "127.0.0.1:not-a-port",
	}

	if err := run(t.Context(), cfg, slog.New(slog.DiscardHandler)); err == nil {
		t.Error("run() error = nil, want the listen failure")
	}
}
