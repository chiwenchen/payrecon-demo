// Package httpapi holds the HTTP handlers of cmd/api.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
)

// Pinger reports whether a dependency is usable.
type Pinger interface {
	Ping(ctx context.Context) error
}

// NewHandler returns the routes of the API.
func NewHandler(db Pinger, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotImplemented) // TODO(T-01): implemented after gate 3.
	})
	return mux
}
