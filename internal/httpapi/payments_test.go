package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chiwenchen/payrecon-demo/internal/database"
	"github.com/chiwenchen/payrecon-demo/internal/httpapi"
	"github.com/chiwenchen/payrecon-demo/internal/payment"
)

const createBody = `{"merchant_id":"M1","merchant_order_id":"O1","amount":"12.34","currency":"USD"}`

// failingStore fails every call with err.
type failingStore struct{ err error }

func (s failingStore) Create(context.Context, payment.NewPayment) (payment.Payment, bool, error) {
	return payment.Payment{}, false, s.err
}
func (s failingStore) Get(context.Context, string) (payment.Payment, error) {
	return payment.Payment{}, s.err
}
func (s failingStore) GetByOrder(context.Context, string, string) (payment.Payment, error) {
	return payment.Payment{}, s.err
}
func (s failingStore) List(context.Context, payment.ListFilter) ([]payment.Payment, string, error) {
	return nil, "", s.err
}

type errorBody struct {
	Error struct{ Code, Message, Field string }
}

func call(t *testing.T, store httpapi.PaymentStore, method, target, body string) (int, errorBody, string) {
	t.Helper()
	var logs bytes.Buffer
	healthy := pingFunc(func(context.Context) error { return nil })
	handler := httpapi.NewHandler(healthy, slog.New(slog.NewTextHandler(&logs, nil)), httpapi.WithPayments(store))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body)))
	var got errorBody
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("%s %s: body %q is not JSON: %v", method, target, rec.Body, err)
		}
	}
	return rec.Code, got, logs.String()
}

var paymentRequests = []struct{ name, method, target, body string }{
	{"create", http.MethodPost, "/payments", createBody},
	{"get", http.MethodGet, "/payments/0198a000-0000-7000-8000-000000000001", ""},
	{"get by order", http.MethodGet, "/payments?merchant_id=M1&merchant_order_id=O1", ""},
	{"list", http.MethodGet, "/payments", ""},
}

func TestUnexpectedErrorsAreLoggedButNotExposed(t *testing.T) {
	const reason = "disk on fire"
	for _, tt := range paymentRequests {
		t.Run(tt.name, func(t *testing.T) {
			status, got, logs := call(t, failingStore{errors.New(reason)}, tt.method, tt.target, tt.body)

			if status != http.StatusInternalServerError || got.Error.Code != "internal_error" {
				t.Errorf("response = %d %q, want 500 internal_error", status, got.Error.Code)
			}
			if strings.Contains(got.Error.Message, reason) {
				t.Errorf("message = %q, must not expose the internal error", got.Error.Message)
			}
			if !strings.Contains(logs, reason) {
				t.Errorf("log = %q, want it to contain %q", logs, reason)
			}
		})
	}
}

func TestPaymentsAreUnavailableBeforeTheDatabaseIsReady(t *testing.T) {
	notReady := fmt.Errorf("insert payment: %w", database.ErrNotReady)
	for _, tt := range paymentRequests {
		t.Run(tt.name, func(t *testing.T) {
			status, got, _ := call(t, failingStore{notReady}, tt.method, tt.target, tt.body)

			if status != http.StatusServiceUnavailable || got.Error.Code != "service_unavailable" {
				t.Errorf("response = %d %q, want 503 service_unavailable", status, got.Error.Code)
			}
		})
	}
}

func TestCreateRejectsAnOversizedBody(t *testing.T) {
	body := strings.Replace(createBody, "O1", strings.Repeat("x", 64<<10), 1)

	status, got, _ := call(t, failingStore{errors.New("must not be called")}, http.MethodPost, "/payments", body)

	if status != http.StatusRequestEntityTooLarge || got.Error.Code != "request_too_large" {
		t.Errorf("response = %d %q, want 413 request_too_large", status, got.Error.Code)
	}
}

func TestListRejectsInvalidParameters(t *testing.T) {
	tests := []struct{ query, field string }{
		{"limit=0", "limit"},
		{"limit=201", "limit"},
		{"limit=abc", "limit"},
		{"status=unknown", "status"},
		{"merchant_id=M1", "merchant_order_id"},
		{"merchant_order_id=O1", "merchant_id"},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			status, got, _ := call(t, failingStore{errors.New("must not be called")}, http.MethodGet, "/payments?"+tt.query, "")

			if status != http.StatusBadRequest || got.Error.Field != tt.field {
				t.Errorf("response = %d field %q, want 400 field %q", status, got.Error.Field, tt.field)
			}
		})
	}
}
