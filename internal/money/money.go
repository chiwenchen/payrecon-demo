// Package money represents amounts as int64 minor units plus a currency.
// It never uses floating point.
package money

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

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

// decimals returns the number of decimals of a supported currency.
func decimals(currency string) (n int, supported bool) {
	switch currency {
	case "TWD", "USD":
		return 2, true
	case "JPY":
		return 0, true
	default:
		return 0, false
	}
}

// Parse reads a plain decimal such as "12.34". It rejects signs, exponents and
// more decimals than the currency has.
func Parse(s, currency string) (Money, error) {
	places, supported := decimals(currency)
	if !supported {
		return Money{}, fmt.Errorf("%w: %q", ErrUnsupportedCurrency, currency)
	}
	whole, fraction, hasPoint := strings.Cut(s, ".")
	if !isDigits(whole) || (hasPoint && !isDigits(fraction)) {
		return Money{}, fmt.Errorf("%w: %q is not a plain decimal", ErrInvalidAmount, s)
	}
	if len(fraction) > places {
		return Money{}, fmt.Errorf("%w: %s allows %d decimals", ErrInvalidAmount, currency, places)
	}
	minor := whole + fraction + strings.Repeat("0", places-len(fraction))
	amount, err := strconv.ParseInt(minor, 10, 64)
	if err != nil { // only digits, so the value is too large
		return Money{}, fmt.Errorf("%w: %q", ErrOverflow, s)
	}
	return Money{Amount: amount, Currency: currency}, nil
}

func isDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}

// Add returns the sum. Both amounts must have the same currency.
func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, fmt.Errorf("%w: %s and %s", ErrCurrencyMismatch, m.Currency, other.Currency)
	}
	if (other.Amount > 0 && m.Amount > math.MaxInt64-other.Amount) ||
		(other.Amount < 0 && m.Amount < math.MinInt64-other.Amount) {
		return Money{}, ErrOverflow
	}
	return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}, nil
}

// Decimal formats the amount with the currency's decimals, for example "12.34".
func (m Money) Decimal() string {
	digits, negative := strings.CutPrefix(strconv.FormatInt(m.Amount, 10), "-")
	places, _ := decimals(m.Currency)
	if places > 0 {
		if missing := places + 1 - len(digits); missing > 0 {
			digits = strings.Repeat("0", missing) + digits
		}
		point := len(digits) - places
		digits = digits[:point] + "." + digits[point:]
	}
	if negative {
		return "-" + digits
	}
	return digits
}

// String formats the amount with its currency, for example "12.34 USD".
func (m Money) String() string {
	return m.Decimal() + " " + m.Currency
}
