package money_test

import (
	"errors"
	"math"
	"testing"

	"github.com/chiwenchen/payrecon-demo/internal/money"
)

func TestParse(t *testing.T) {
	tests := []struct {
		in, currency string
		want         int64
	}{
		{"12.34", "USD", 1234},
		{"12.3", "USD", 1230},
		{"12", "USD", 1200},
		{"0.01", "TWD", 1},
		{"0", "USD", 0},
		{"100", "JPY", 100},
		{"92233720368547758.07", "USD", math.MaxInt64},
	}
	for _, tt := range tests {
		t.Run(tt.in+" "+tt.currency, func(t *testing.T) {
			got, err := money.Parse(tt.in, tt.currency)

			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if want := (money.Money{Amount: tt.want, Currency: tt.currency}); got != want {
				t.Errorf("Parse() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestParseRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name, in, currency string
		want               error
	}{
		{"too many decimals", "12.345", "USD", money.ErrInvalidAmount},
		{"decimals for a currency without them", "1.5", "JPY", money.ErrInvalidAmount},
		{"empty", "", "USD", money.ErrInvalidAmount},
		{"only a point", ".", "USD", money.ErrInvalidAmount},
		{"no digits after the point", "1.", "USD", money.ErrInvalidAmount},
		{"no digits before the point", ".5", "USD", money.ErrInvalidAmount},
		{"two points", "1.2.3", "USD", money.ErrInvalidAmount},
		{"negative", "-1", "USD", money.ErrInvalidAmount},
		{"plus sign", "+1", "USD", money.ErrInvalidAmount},
		{"exponent", "1e3", "USD", money.ErrInvalidAmount},
		{"thousands separator", "1,000", "USD", money.ErrInvalidAmount},
		{"spaces", " 1", "USD", money.ErrInvalidAmount},
		{"full-width digit", "１", "USD", money.ErrInvalidAmount},
		{"one above the maximum", "92233720368547758.08", "USD", money.ErrOverflow},
		{"far above the maximum", "99999999999999999999999", "JPY", money.ErrOverflow},
		{"unsupported currency", "1", "EUR", money.ErrUnsupportedCurrency},
		{"lower-case currency", "1", "usd", money.ErrUnsupportedCurrency},
		{"empty currency", "1", "", money.ErrUnsupportedCurrency},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := money.Parse(tt.in, tt.currency); !errors.Is(err, tt.want) {
				t.Errorf("Parse(%q, %q) = %+v, %v, want error %v", tt.in, tt.currency, got, err, tt.want)
			}
		})
	}
}

func TestFormat(t *testing.T) {
	tests := []struct {
		in              money.Money
		decimal, string string
	}{
		{money.Money{Amount: 1234, Currency: "USD"}, "12.34", "12.34 USD"},
		{money.Money{Amount: 5, Currency: "TWD"}, "0.05", "0.05 TWD"},
		{money.Money{Amount: 1200, Currency: "USD"}, "12.00", "12.00 USD"},
		{money.Money{Amount: 100, Currency: "JPY"}, "100", "100 JPY"},
		{money.Money{Amount: -5, Currency: "USD"}, "-0.05", "-0.05 USD"},
		{money.Money{Amount: math.MinInt64, Currency: "USD"}, "-92233720368547758.08", "-92233720368547758.08 USD"},
	}
	for _, tt := range tests {
		t.Run(tt.string, func(t *testing.T) {
			if got := tt.in.Decimal(); got != tt.decimal {
				t.Errorf("Decimal() = %q, want %q", got, tt.decimal)
			}
			if got := tt.in.String(); got != tt.string {
				t.Errorf("String() = %q, want %q", got, tt.string)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	usd := func(n int64) money.Money { return money.Money{Amount: n, Currency: "USD"} }
	tests := []struct {
		name    string
		a, b    money.Money
		want    money.Money
		wantErr error
	}{
		{"same currency", usd(1234), usd(66), usd(1300), nil},
		{"negative", usd(100), usd(-30), usd(70), nil},
		{"different currencies", usd(1), money.Money{Amount: 1, Currency: "TWD"}, money.Money{}, money.ErrCurrencyMismatch},
		{"above the maximum", usd(math.MaxInt64), usd(1), money.Money{}, money.ErrOverflow},
		{"below the minimum", usd(math.MinInt64), usd(-1), money.Money{}, money.ErrOverflow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.a.Add(tt.b)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Add() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Add() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
