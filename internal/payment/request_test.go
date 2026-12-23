package payment_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/chiwenchen/payrecon-demo/internal/money"
	"github.com/chiwenchen/payrecon-demo/internal/payment"
)

const validBody = `{"merchant_id":"M1","merchant_order_id":"O1","amount":"12.34","currency":"USD"}`

func parse(t *testing.T, body string) payment.NewPayment {
	t.Helper()
	got, err := payment.ParseNewPayment([]byte(body))
	if err != nil {
		t.Fatalf("ParseNewPayment(%s) error = %v", body, err)
	}
	return got
}

func TestParseNewPayment(t *testing.T) {
	got := parse(t, validBody)

	if got.MerchantID != "M1" || got.MerchantOrderID != "O1" {
		t.Errorf("merchant = %q, order = %q, want M1 and O1", got.MerchantID, got.MerchantOrderID)
	}
	if want := (money.Money{Amount: 1234, Currency: "USD"}); got.Amount != want {
		t.Errorf("amount = %+v, want %+v", got.Amount, want)
	}
}

func TestParseNewPaymentRejectsInvalidRequests(t *testing.T) {
	replace := func(old, new string) string { return strings.Replace(validBody, old, new, 1) }
	tests := []struct{ name, body, field string }{
		{"not JSON", `{`, ""},
		{"not an object", `[]`, ""},
		{"null", `null`, ""},
		{"two documents", validBody + validBody, ""},
		{"unknown field", replace(`"currency"`, `"transaction_id":"x","currency"`), "transaction_id"},
		{"field name in another case", replace(`"merchant_id"`, `"Merchant_ID"`), "Merchant_ID"},
		{"missing merchant", replace(`"merchant_id":"M1",`, ``), "merchant_id"},
		{"empty merchant", replace(`"M1"`, `""`), "merchant_id"},
		{"missing order", replace(`"merchant_order_id":"O1",`, ``), "merchant_order_id"},
		{"empty order", replace(`"O1"`, `""`), "merchant_order_id"},
		{"blank order", replace(`"O1"`, `"   "`), "merchant_order_id"},
		{"null order", replace(`"O1"`, `null`), "merchant_order_id"},
		{"order too long", replace(`O1`, strings.Repeat("字", 256)), "merchant_order_id"},
		{"order with a NUL character", replace(`O1`, `O\u0000`), "merchant_order_id"},
		{"missing amount", replace(`"amount":"12.34",`, ``), "amount"},
		{"amount as a number", replace(`"12.34"`, `12.34`), "amount"},
		{"zero amount", replace(`12.34`, `0`), "amount"},
		{"zero with decimals", replace(`12.34`, `0.00`), "amount"},
		{"negative amount", replace(`12.34`, `-1`), "amount"},
		{"too many decimals", replace(`12.34`, `12.345`), "amount"},
		{"amount out of range", replace(`12.34`, `99999999999999999999`), "amount"},
		{"missing currency", replace(`,"currency":"USD"`, ``), "currency"},
		{"unsupported currency", replace(`USD`, `EUR`), "currency"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := payment.ParseNewPayment([]byte(tt.body))

			var invalid *payment.ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("ParseNewPayment() error = %v, want a ValidationError", err)
			}
			if invalid.Field != tt.field {
				t.Errorf("field = %q, want %q", invalid.Field, tt.field)
			}
		})
	}
}

func TestParseNewPaymentAcceptsAnyOrderFormat(t *testing.T) {
	for _, order := range []string{"2026/12-001", "訂單甲", "a b", strings.Repeat("字", 255)} {
		got := parse(t, strings.Replace(validBody, "O1", order, 1))

		if got.MerchantOrderID != order {
			t.Errorf("order = %q, want %q", got.MerchantOrderID, order)
		}
	}
}

func TestRequestHash(t *testing.T) {
	original := parse(t, validBody).RequestHash
	tests := []struct {
		name, body string
		same       bool
	}{
		{"fields in another order", `{"currency":"USD","amount":"12.34","merchant_order_id":"O1","merchant_id":"M1"}`, true},
		{"extra white space", "{ \"merchant_id\": \"M1\",\n\"merchant_order_id\": \"O1\", \"amount\": \"12.34\", \"currency\": \"USD\" }", true},
		{"another merchant", strings.Replace(validBody, "M1", "M2", 1), false},
		{"another order", strings.Replace(validBody, "O1", "O2", 1), false},
		{"another amount", strings.Replace(validBody, "12.34", "99.00", 1), false},
		{"another currency", strings.Replace(validBody, "USD", "TWD", 1), false},
		{"text moved between fields", strings.Replace(strings.Replace(validBody, "M1", "M1O", 1), `"O1"`, `"1"`, 1), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if same := parse(t, tt.body).RequestHash == original; same != tt.same {
				t.Errorf("same hash = %v, want %v", same, tt.same)
			}
		})
	}
	t.Run("same amount written differently", func(t *testing.T) {
		short := parse(t, strings.Replace(validBody, "12.34", "12.3", 1))
		long := parse(t, strings.Replace(validBody, "12.34", "12.30", 1))
		if short.RequestHash == long.RequestHash {
			t.Error("12.3 and 12.30 have the same hash, want different hashes")
		}
	})
}
