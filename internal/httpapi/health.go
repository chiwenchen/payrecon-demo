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
	mux.HandleFunc("GET /healthz", health(db, logger))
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
