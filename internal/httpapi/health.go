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

// Option adds routes to the API.
type Option func(mux *http.ServeMux, logger *slog.Logger)

// NewHandler returns the routes of the API: /healthz plus those of opts.
func NewHandler(db Pinger, logger *slog.Logger, opts ...Option) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health(db, logger))
	for _, opt := range opts {
		opt(mux, logger)
	}
	return mux
}

// health answers 200 when the database is usable and 503 otherwise. The reason
// goes to the log only, so the response does not expose internals.
func health(db Pinger, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
			logger.ErrorContext(r.Context(), "health check failed", "error", err)
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}
