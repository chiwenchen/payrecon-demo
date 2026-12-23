// Package money represents amounts as int64 minor units plus a currency.
// It never uses floating point.
package money

import "errors"

var (
	ErrUnsupportedCurrency = errors.New("unsupported currency")
	ErrInvalidAmount       = errors.New("invalid amount")
	ErrCurrencyMismatch    = errors.New("currency mismatch")
	ErrOverflow            = errors.New("amount out of range")
)

// Money is an amount in the currency's minor unit, for example 1234 USD cents.
type Money struct {
	Amount   int64
	Currency string
}

// Parse reads a plain decimal such as "12.34". It rejects signs, exponents and
// more decimals than the currency has.
func Parse(s, currency string) (Money, error) {
	return Money{}, nil // TODO(T-02): implemented after gate 3.
}

// Add returns the sum. Both amounts must have the same currency.
func (m Money) Add(other Money) (Money, error) {
	return Money{}, nil // TODO(T-02): implemented after gate 3.
}

// Decimal formats the amount with the currency's decimals, for example "12.34".
func (m Money) Decimal() string {
	return "" // TODO(T-02): implemented after gate 3.
}

// String formats the amount with its currency, for example "12.34 USD".
func (m Money) String() string {
	return "" // TODO(T-02): implemented after gate 3.
}
