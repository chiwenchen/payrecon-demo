package payment

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/chiwenchen/payrecon-demo/internal/money"
)

const maxIDLength = 255

// NewPayment is a validated request to create a payment.
type NewPayment struct {
	MerchantID      string
	MerchantOrderID string
	Amount          money.Money
	RequestHash     [sha256.Size]byte // equal for requests with the same content
}

// ValidationError says which field of a request is wrong. Field is empty when
// the request as a whole is malformed.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return e.Field + ": " + e.Message
}

// createBody is the body of POST /payments. Its fields are in alphabetical
// order because encoding it gives the canonical form behind RequestHash.
type createBody struct {
	Amount          string `json:"amount"`
	Currency        string `json:"currency"`
	MerchantID      string `json:"merchant_id"`
	MerchantOrderID string `json:"merchant_order_id"`
}

// ParseNewPayment validates the JSON body of POST /payments. Every failure is
// a *ValidationError.
func ParseNewPayment(body []byte) (NewPayment, error) {
	parsed, err := decodeCreateBody(body)
	if err != nil {
		return NewPayment{}, err
	}
	if err := validateID("merchant_id", parsed.MerchantID); err != nil {
		return NewPayment{}, err
	}
	if err := validateID("merchant_order_id", parsed.MerchantOrderID); err != nil {
		return NewPayment{}, err
	}
	amount, err := parseAmount(parsed.Amount, parsed.Currency)
	if err != nil {
		return NewPayment{}, err
	}
	canonical, err := json.Marshal(parsed)
	if err != nil {
		return NewPayment{}, &ValidationError{Message: "the body cannot be encoded"}
	}
	return NewPayment{
		MerchantID:      parsed.MerchantID,
		MerchantOrderID: parsed.MerchantOrderID,
		Amount:          amount,
		RequestHash:     sha256.Sum256(canonical),
	}, nil
}

// decodeCreateBody reads the fields by their exact names. Decoding straight
// into the struct would ignore the case of the names.
func decodeCreateBody(body []byte) (createBody, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil || fields == nil {
		return createBody{}, &ValidationError{Message: "the body must be one JSON object"}
	}
	var parsed createBody
	targets := map[string]*string{
		"amount":            &parsed.Amount,
		"currency":          &parsed.Currency,
		"merchant_id":       &parsed.MerchantID,
		"merchant_order_id": &parsed.MerchantOrderID,
	}
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		target, known := targets[name]
		if !known {
			return createBody{}, &ValidationError{Field: name, Message: "unknown field"}
		}
		if err := json.Unmarshal(fields[name], target); err != nil {
			return createBody{}, &ValidationError{Field: name, Message: "must be a string"}
		}
	}
	return parsed, nil
}

func validateID(field, value string) error {
	switch {
	case strings.TrimSpace(value) == "":
		return &ValidationError{Field: field, Message: "is required"}
	case utf8.RuneCountInString(value) > maxIDLength:
		return &ValidationError{Field: field, Message: fmt.Sprintf("must have at most %d characters", maxIDLength)}
	case !storable(value):
		return &ValidationError{Field: field, Message: "contains characters that are not allowed"}
	}
	return nil
}

// storable reports whether Postgres can store s as text.
func storable(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0)
}

func parseAmount(amount, currency string) (money.Money, error) {
	if currency == "" {
		return money.Money{}, &ValidationError{Field: "currency", Message: "is required"}
	}
	if amount == "" {
		return money.Money{}, &ValidationError{Field: "amount", Message: "is required"}
	}
	parsed, err := money.Parse(amount, currency)
	switch {
	case errors.Is(err, money.ErrUnsupportedCurrency):
		return money.Money{}, &ValidationError{Field: "currency", Message: err.Error()}
	case err != nil:
		return money.Money{}, &ValidationError{Field: "amount", Message: err.Error()}
	case parsed.Amount == 0:
		return money.Money{}, &ValidationError{Field: "amount", Message: "must be greater than 0"}
	}
	return parsed, nil
}
