package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/chiwenchen/payrecon-demo/internal/database"
	"github.com/chiwenchen/payrecon-demo/internal/payment"
)

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}

func writeJSON(w http.ResponseWriter, r *http.Request, logger *slog.Logger, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		logger.WarnContext(r.Context(), "write response", "error", err)
	}
}

// writeError maps err to a response. Unexpected errors are logged and answered
// with a general message, so the response does not expose internals.
func writeError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	status, detail := describeError(err)
	if status >= http.StatusInternalServerError {
		logger.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	}
	writeJSON(w, r, logger, status, errorResponse{Error: detail})
}

func describeError(err error) (int, errorDetail) {
	var invalid *payment.ValidationError
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &invalid):
		return http.StatusBadRequest, errorDetail{Code: "invalid_request", Message: invalid.Message, Field: invalid.Field}
	case errors.Is(err, payment.ErrInvalidCursor):
		return http.StatusBadRequest, errorDetail{Code: "invalid_request", Message: err.Error(), Field: "cursor"}
	case errors.As(err, &tooLarge):
		return http.StatusRequestEntityTooLarge, errorDetail{Code: "request_too_large", Message: "the body is too large"}
	case errors.Is(err, payment.ErrOrderContentMismatch):
		return http.StatusUnprocessableEntity, errorDetail{Code: "order_content_mismatch", Message: err.Error()}
	case errors.Is(err, payment.ErrNotFound):
		return http.StatusNotFound, errorDetail{Code: "payment_not_found", Message: err.Error()}
	case errors.Is(err, database.ErrNotReady):
		return http.StatusServiceUnavailable, errorDetail{Code: "service_unavailable", Message: "the service is not ready, try again later"}
	default:
		return http.StatusInternalServerError, errorDetail{Code: "internal_error", Message: "unexpected error"}
	}
}
