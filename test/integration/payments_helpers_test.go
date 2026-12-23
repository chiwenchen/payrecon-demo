//go:build integration

package integration_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chiwenchen/payrecon-demo/internal/httpapi"
	"github.com/chiwenchen/payrecon-demo/internal/payment"
	"github.com/chiwenchen/payrecon-demo/test/integration/harness"
)

// paymentAPI is the API on top of one test's own database schema.
type paymentAPI struct {
	env     harness.Env
	handler http.Handler
}

type paymentJSON struct {
	TransactionID   string `json:"transaction_id"`
	MerchantID      string `json:"merchant_id"`
	MerchantOrderID string `json:"merchant_order_id"`
	Amount          string `json:"amount"`
	Currency        string `json:"currency"`
	Status          string `json:"status"`
}

type pageJSON struct {
	Payments   []paymentJSON `json:"payments"`
	NextCursor string        `json:"next_cursor"`
}

type errorJSON struct {
	Error struct {
		Code  string `json:"code"`
		Field string `json:"field"`
	} `json:"error"`
}

func newPaymentAPI(t *testing.T) paymentAPI {
	t.Helper()
	env := harness.New(t)
	store := payment.NewStore(env.Pool)
	return paymentAPI{env: env, handler: httpapi.NewHandler(env.Pool, discard, httpapi.WithPayments(store))}
}

// send is safe to call from several goroutines.
func (a paymentAPI) send(t *testing.T, method, target, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body)))
	return rec
}

// expect sends a request, requires the status and decodes the response into T.
func expect[T any](t *testing.T, a paymentAPI, method, target, body string, status int) T {
	t.Helper()
	rec := a.send(t, method, target, body)
	if rec.Code != status {
		t.Fatalf("%s %s %s = %d %s, want %d", method, target, body, rec.Code, rec.Body, status)
	}
	return decode[T](t, rec)
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var got T
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body %q is not valid JSON: %v", rec.Body, err)
	}
	return got
}

func (a paymentAPI) create(t *testing.T, body string, status int) paymentJSON {
	t.Helper()
	return expect[paymentJSON](t, a, http.MethodPost, "/payments", body, status)
}

func (a paymentAPI) createFails(t *testing.T, body string, status int) errorJSON {
	t.Helper()
	return expect[errorJSON](t, a, http.MethodPost, "/payments", body, status)
}

// order returns a create request for 12.34 USD.
func order(merchantID, orderID string) string {
	return orderOf(merchantID, orderID, "12.34", "USD")
}

func orderOf(merchantID, orderID, amount, currency string) string {
	body, err := json.Marshal(map[string]string{
		"merchant_id": merchantID, "merchant_order_id": orderID, "amount": amount, "currency": currency,
	})
	if err != nil {
		panic(err) // a map of strings always encodes
	}
	return string(body)
}

// setStatus prepares a state that no API can reach before T-03.
func (a paymentAPI) setStatus(t *testing.T, transactionID, status string) {
	t.Helper()
	tag, err := a.env.Pool.Exec(t.Context(), `
		UPDATE payments
		SET status = $2, psp_reference = CASE WHEN $2 = 'succeeded' THEN 'ch_' || transaction_id END
		WHERE transaction_id::text = $1`, transactionID, status)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("set status of %q: %d rows, error %v", transactionID, tag.RowsAffected(), err)
	}
}

func (a paymentAPI) requirePayments(t *testing.T, want int) {
	t.Helper()
	var got int
	if err := a.env.Pool.QueryRow(t.Context(), "SELECT count(*) FROM payments").Scan(&got); err != nil {
		t.Fatalf("count payments: %v", err)
	}
	if got != want {
		t.Errorf("payments = %d, want %d", got, want)
	}
}

func (a paymentAPI) amountMinor(t *testing.T, transactionID string) int64 {
	t.Helper()
	var amount int64
	err := a.env.Pool.QueryRow(t.Context(),
		"SELECT amount_minor FROM payments WHERE transaction_id::text = $1", transactionID).Scan(&amount)
	if err != nil {
		t.Fatalf("read the amount of %q: %v", transactionID, err)
	}
	return amount
}
