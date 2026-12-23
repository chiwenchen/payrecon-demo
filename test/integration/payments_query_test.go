//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"testing"
)

func (a paymentAPI) list(t *testing.T, query url.Values) pageJSON {
	t.Helper()
	return expect[pageJSON](t, a, http.MethodGet, "/payments?"+query.Encode(), "", http.StatusOK)
}

func orderIDs(payments []paymentJSON) []string {
	var ids []string
	for _, p := range payments {
		ids = append(ids, p.MerchantOrderID)
	}
	return ids
}

func TestPayment14GetByTransactionID(t *testing.T) {
	api := newPaymentAPI(t)
	created := api.create(t, order("M1", "O1"), http.StatusCreated)

	got := expect[paymentJSON](t, api, http.MethodGet, "/payments/"+created.TransactionID, "", http.StatusOK)

	if got != created {
		t.Errorf("payment = %+v, want %+v", got, created)
	}
	for _, id := range []string{"0198a000-0000-7000-8000-000000000001", "not-a-uuid"} {
		missing := expect[errorJSON](t, api, http.MethodGet, "/payments/"+id, "", http.StatusNotFound)
		if missing.Error.Code != "payment_not_found" {
			t.Errorf("code for %s = %q, want payment_not_found", id, missing.Error.Code)
		}
	}
}

func TestPayment15GetByMerchantOrder(t *testing.T) {
	api := newPaymentAPI(t)
	const id = "訂單/甲 1"
	first := api.create(t, order("M1", id), http.StatusCreated)
	api.create(t, order("M2", id), http.StatusCreated)

	got := api.list(t, url.Values{"merchant_id": {"M1"}, "merchant_order_id": {id}})

	if !slices.Equal(got.Payments, []paymentJSON{first}) {
		t.Errorf("payments = %+v, want only %+v", got.Payments, first)
	}
	none := api.list(t, url.Values{"merchant_id": {"M3"}, "merchant_order_id": {id}})
	if none.Payments == nil || len(none.Payments) != 0 {
		t.Errorf("payments of an unknown merchant = %#v, want an empty list", none.Payments)
	}
}

func TestPayment16OrderQueryNeedsTheMerchant(t *testing.T) {
	api := newPaymentAPI(t)

	got := expect[errorJSON](t, api, http.MethodGet, "/payments?merchant_order_id=O1", "", http.StatusBadRequest)

	if got.Error.Field != "merchant_id" {
		t.Errorf("field = %q, want merchant_id", got.Error.Field)
	}
}

func TestPaymentListIsNewestFirst(t *testing.T) {
	api := newPaymentAPI(t)
	for _, id := range []string{"O1", "O2", "O3"} {
		api.create(t, order("M1", id), http.StatusCreated)
	}

	got := api.list(t, nil)

	if want := []string{"O3", "O2", "O1"}; !slices.Equal(orderIDs(got.Payments), want) {
		t.Errorf("orders = %v, want %v", orderIDs(got.Payments), want)
	}
	if got.NextCursor != "" {
		t.Errorf("next_cursor = %q, want none on the last page", got.NextCursor)
	}
}

func TestPaymentListPagesHaveNoGapsOrDuplicates(t *testing.T) {
	api := newPaymentAPI(t)
	var want []string
	for i := range 5 {
		id := fmt.Sprintf("O%d", i)
		api.create(t, order("M1", id), http.StatusCreated)
		want = append(want, id)
	}
	// Equal times: the cursor must still separate the payments.
	if _, err := api.env.Pool.Exec(t.Context(), "UPDATE payments SET created_at = now()"); err != nil {
		t.Fatalf("set equal times: %v", err)
	}

	var got []string
	var sizes []int
	query := url.Values{"limit": {"2"}}
	for range 5 { // more than needed, so a broken cursor cannot loop forever
		page := api.list(t, query)
		got = append(got, orderIDs(page.Payments)...)
		sizes = append(sizes, len(page.Payments))
		if page.NextCursor == "" {
			break
		}
		query.Set("cursor", page.NextCursor)
	}

	if !slices.Equal(sizes, []int{2, 2, 1}) {
		t.Errorf("page sizes = %v, want [2 2 1]", sizes)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("orders over all pages = %v, want %v", got, want)
	}
}

func TestPaymentListFiltersByStatus(t *testing.T) {
	api := newPaymentAPI(t)
	first := api.create(t, order("M1", "O1"), http.StatusCreated)
	api.create(t, order("M1", "O2"), http.StatusCreated)
	api.setStatus(t, first.TransactionID, "failed")

	got := api.list(t, url.Values{"status": {"failed"}})

	if !slices.Equal(orderIDs(got.Payments), []string{"O1"}) {
		t.Errorf("failed payments = %v, want [O1]", orderIDs(got.Payments))
	}
}

func TestPaymentListDefaultsToFiftyPayments(t *testing.T) {
	api := newPaymentAPI(t)
	_, err := api.env.Pool.Exec(t.Context(), `
		INSERT INTO payments (merchant_id, merchant_order_id, request_hash, amount_minor, currency)
		SELECT 'M1', 'O' || n, sha256('x'), 100, 'USD' FROM generate_series(1, 51) AS n`)
	if err != nil {
		t.Fatalf("insert payments: %v", err)
	}

	got := api.list(t, nil)

	if len(got.Payments) != 50 || got.NextCursor == "" {
		t.Errorf("first page has %d payments and cursor %q, want 50 and a cursor", len(got.Payments), got.NextCursor)
	}
}

func TestPaymentListRejectsAnInvalidCursor(t *testing.T) {
	api := newPaymentAPI(t)

	got := expect[errorJSON](t, api, http.MethodGet, "/payments?cursor=broken", "", http.StatusBadRequest)

	if got.Error.Field != "cursor" {
		t.Errorf("field = %q, want cursor", got.Error.Field)
	}
}
