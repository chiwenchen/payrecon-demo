package httpapi_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chiwenchen/payrecon-demo/internal/httpapi"
)

type pingFunc func(ctx context.Context) error

func (f pingFunc) Ping(ctx context.Context) error { return f(ctx) }

func getHealth(t *testing.T, ping pingFunc) (*httptest.ResponseRecorder, string) {
	t.Helper()
	var logs bytes.Buffer
	handler := httpapi.NewHandler(ping, slog.New(slog.NewTextHandler(&logs, nil)))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil))
	return rec, logs.String()
}

func TestHealthReturns200WhenDatabaseAnswers(t *testing.T) {
	rec, _ := getHealth(t, func(context.Context) error { return nil })

	if rec.Code != http.StatusOK {
		t.Errorf("GET /healthz = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestHealthReturns503AndLogsReasonWhenDatabaseIsUnreachable(t *testing.T) {
	const reason = "connection refused by postgres"

	rec, logs := getHealth(t, func(context.Context) error { return errors.New(reason) })

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("GET /healthz = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	if !strings.Contains(logs, reason) {
		t.Errorf("log = %q, want it to contain %q", logs, reason)
	}
	if strings.Contains(rec.Body.String(), reason) {
		t.Errorf("body = %q, must not expose the internal error", rec.Body.String())
	}
}
