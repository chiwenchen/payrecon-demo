package payment_test

import (
	"errors"
	"testing"

	"github.com/chiwenchen/payrecon-demo/internal/payment"
)

func TestWithStatusAllowsOnlyPendingToFinal(t *testing.T) {
	allowed := map[[2]payment.Status]bool{
		{payment.Pending, payment.Succeeded}: true,
		{payment.Pending, payment.Failed}:    true,
	}
	statuses := []payment.Status{payment.Pending, payment.Succeeded, payment.Failed, "unknown"}
	for _, from := range statuses {
		for _, to := range statuses {
			t.Run(string(from)+" to "+string(to), func(t *testing.T) {
				original := payment.Payment{TransactionID: "t1", Status: from}

				got, err := original.WithStatus(to)

				if original.Status != from {
					t.Errorf("the original changed to %q", original.Status)
				}
				if allowed[[2]payment.Status{from, to}] {
					if err != nil || got.Status != to || got.TransactionID != "t1" {
						t.Errorf("WithStatus() = %+v, %v, want a copy in status %q", got, err, to)
					}
					return
				}
				if !errors.Is(err, payment.ErrInvalidTransition) {
					t.Errorf("WithStatus() error = %v, want ErrInvalidTransition", err)
				}
			})
		}
	}
}
