//go:build integration

package integration_test

import (
	"net/http"
	"strings"
	"sync"
	"testing"
)

// The numbers in the test names are the scenarios in docs/tickets/T-02.md.

func TestPayment01FirstRequestCreatesAPendingPayment(t *testing.T) {
	api := newPaymentAPI(t)

	got := api.create(t, order("M1", "O1"), http.StatusCreated)

	want := paymentJSON{
		TransactionID: got.TransactionID, MerchantID: "M1", MerchantOrderID: "O1",
		Amount: "12.34", Currency: "USD", Status: "pending",
	}
	if got != want || got.TransactionID == "" {
		t.Errorf("payment = %+v, want %+v with a transaction_id", got, want)
	}
	if amount := api.amountMinor(t, got.TransactionID); amount != 1234 {
		t.Errorf("amount_minor = %d, want 1234", amount)
	}
}

func TestPayment02ResendReturnsTheSamePayment(t *testing.T) {
	api := newPaymentAPI(t)
	first := api.create(t, order("M1", "O1"), http.StatusCreated)

	again := api.create(t, order("M1", "O1"), http.StatusOK)

	if again != first {
		t.Errorf("resend = %+v, want %+v", again, first)
	}
	api.requirePayments(t, 1)
}

func TestPayment03And04ResendReturnsTheCurrentStatus(t *testing.T) {
	for _, status := range []string{"succeeded", "failed"} {
		t.Run(status, func(t *testing.T) {
			api := newPaymentAPI(t)
			first := api.create(t, order("M1", "O1"), http.StatusCreated)
			api.setStatus(t, first.TransactionID, status)

			again := api.create(t, order("M1", "O1"), http.StatusOK)

			if again.Status != status || again.TransactionID != first.TransactionID {
				t.Errorf("resend = %+v, want payment %s with status %s", again, first.TransactionID, status)
			}
			api.requirePayments(t, 1)
		})
	}
}

func TestPayment05NewOrderNumberAfterAFailure(t *testing.T) {
	api := newPaymentAPI(t)
	first := api.create(t, order("M1", "O1"), http.StatusCreated)
	api.setStatus(t, first.TransactionID, "failed")

	second := api.create(t, order("M1", "O1-2"), http.StatusCreated)

	if second.TransactionID == first.TransactionID || second.Status != "pending" {
		t.Errorf("second payment = %+v, want a new pending payment", second)
	}
	api.requirePayments(t, 2)
}

func TestPayment06SimultaneousRequestsCreateOnePayment(t *testing.T) {
	const requests = 50
	api := newPaymentAPI(t)
	start := make(chan struct{})
	statuses := make([]int, requests)
	bodies := make([]string, requests)
	var wg sync.WaitGroup
	for i := range requests {
		wg.Go(func() {
			<-start
			rec := api.send(t, http.MethodPost, "/payments", order("M1", "O1"))
			statuses[i], bodies[i] = rec.Code, rec.Body.String()
		})
	}
	close(start)
	wg.Wait()

	counts := map[int]int{}
	distinct := map[string]bool{}
	for i := range requests {
		counts[statuses[i]]++
		distinct[bodies[i]] = true
	}
	if counts[http.StatusCreated] != 1 || counts[http.StatusOK] != requests-1 {
		t.Errorf("statuses = %v, want one 201 and %d times 200", counts, requests-1)
	}
	if len(distinct) != 1 {
		t.Errorf("got %d different bodies, want every response to show the same payment", len(distinct))
	}
	api.requirePayments(t, 1)
}

func TestPayment07FieldOrderDoesNotMatter(t *testing.T) {
	api := newPaymentAPI(t)
	first := api.create(t, `{"merchant_id":"M1","merchant_order_id":"O1","amount":"12.34","currency":"USD"}`, http.StatusCreated)

	again := api.create(t, `{"currency":"USD","amount":"12.34","merchant_order_id":"O1","merchant_id":"M1"}`, http.StatusOK)

	if again != first {
		t.Errorf("resend = %+v, want %+v", again, first)
	}
}

func TestPayment08DifferentContentIsRejected(t *testing.T) {
	tests := []struct {
		name, first, second string
		amount              int64
	}{
		{"another amount", "12.34", "99.00", 1234},
		{"same amount written differently", "12.3", "12.30", 1230},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newPaymentAPI(t)
			first := api.create(t, orderOf("M1", "O1", tt.first, "USD"), http.StatusCreated)

			got := api.createFails(t, orderOf("M1", "O1", tt.second, "USD"), http.StatusUnprocessableEntity)

			if got.Error.Code != "order_content_mismatch" {
				t.Errorf("code = %q, want order_content_mismatch", got.Error.Code)
			}
			if amount := api.amountMinor(t, first.TransactionID); amount != tt.amount {
				t.Errorf("amount_minor = %d, want the original %d", amount, tt.amount)
			}
			api.requirePayments(t, 1)
		})
	}
}

func TestPayment09OrderNumbersHaveNoFixedFormat(t *testing.T) {
	api := newPaymentAPI(t)
	for _, id := range []string{"2026/12-001", "訂單甲", strings.Repeat("字", 255)} {
		if got := api.create(t, order("M1", id), http.StatusCreated); got.MerchantOrderID != id {
			t.Errorf("merchant_order_id = %q, want %q", got.MerchantOrderID, id)
		}
	}
}

func TestPayment10And11InvalidRequestsWriteNothing(t *testing.T) {
	tests := []struct{ name, body, field string }{
		{"missing order", `{"merchant_id":"M1","amount":"12.34","currency":"USD"}`, "merchant_order_id"},
		{"empty order", order("M1", ""), "merchant_order_id"},
		{"blank order", order("M1", "   "), "merchant_order_id"},
		{"order of 256 characters", order("M1", strings.Repeat("x", 256)), "merchant_order_id"},
		{"zero", orderOf("M1", "O1", "0", "USD"), "amount"},
		{"negative", orderOf("M1", "O1", "-1", "USD"), "amount"},
		{"too many decimals", orderOf("M1", "O1", "12.345", "USD"), "amount"},
		{"decimals in JPY", orderOf("M1", "O1", "1.5", "JPY"), "amount"},
		{"unsupported currency", orderOf("M1", "O1", "12.34", "EUR"), "currency"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newPaymentAPI(t)

			got := api.createFails(t, tt.body, http.StatusBadRequest)

			if got.Error.Code != "invalid_request" || got.Error.Field != tt.field {
				t.Errorf("error = %+v, want invalid_request for field %s", got.Error, tt.field)
			}
			api.requirePayments(t, 0)
		})
	}
}

func TestPayment12CorrectedRequestSucceeds(t *testing.T) {
	api := newPaymentAPI(t)
	api.createFails(t, orderOf("M1", "O1", "0", "USD"), http.StatusBadRequest)

	api.create(t, order("M1", "O1"), http.StatusCreated)

	api.requirePayments(t, 1)
}

func TestPayment13MerchantsDoNotAffectEachOther(t *testing.T) {
	api := newPaymentAPI(t)
	first := api.create(t, order("M1", "O1"), http.StatusCreated)

	second := api.create(t, order("M2", "O1"), http.StatusCreated)

	if second.TransactionID == first.TransactionID || second.MerchantID != "M2" {
		t.Errorf("payment of M2 = %+v, want its own payment", second)
	}
	api.requirePayments(t, 2)
}
