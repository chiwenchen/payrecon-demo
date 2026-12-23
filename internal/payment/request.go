package payment

import (
	"crypto/sha256"

	"github.com/chiwenchen/payrecon-demo/internal/money"
)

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

// ParseNewPayment validates the JSON body of POST /payments. Every failure is
// a *ValidationError.
func ParseNewPayment(body []byte) (NewPayment, error) {
	return NewPayment{}, nil // TODO(T-02): implemented after gate 3.
}
