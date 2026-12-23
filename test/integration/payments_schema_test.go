//go:build integration

package integration_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/chiwenchen/payrecon-demo/test/integration/harness"
)

const (
	notNullViolation = "23502"
	uniqueViolation  = "23505"
	checkViolation   = "23514"
)

// Scenario 17: the database itself rejects data that breaks INV-1, INV-2 or
// the status values of INV-3, even without the API.
func TestPayment17DatabaseRejectsInvalidPayments(t *testing.T) {
	const insert = `
		INSERT INTO payments (merchant_id, merchant_order_id, request_hash, amount_minor, currency, status)
		VALUES ($1, $2, $3, $4, $5, $6)`
	hash := make([]byte, 32)
	tests := []struct {
		name string
		args []any
		want string
	}{
		{"second payment for the order", []any{"M1", "O1", hash, 100, "USD", "pending"}, uniqueViolation},
		{"second payment after a failure", []any{"M1", "failed-order", hash, 100, "USD", "pending"}, uniqueViolation},
		{"zero amount", []any{"M1", "O2", hash, 0, "USD", "pending"}, checkViolation},
		{"negative amount", []any{"M1", "O2", hash, -1, "USD", "pending"}, checkViolation},
		{"unsupported currency", []any{"M1", "O2", hash, 100, "EUR", "pending"}, checkViolation},
		{"unknown status", []any{"M1", "O2", hash, 100, "USD", "refunded"}, checkViolation},
		{"empty merchant", []any{"", "O2", hash, 100, "USD", "pending"}, checkViolation},
		{"empty order", []any{"M1", "", hash, 100, "USD", "pending"}, checkViolation},
		{"order of 256 characters", []any{"M1", strings.Repeat("x", 256), hash, 100, "USD", "pending"}, checkViolation},
		{"short hash", []any{"M1", "O2", hash[:31], 100, "USD", "pending"}, checkViolation},
		{"no order", []any{"M1", nil, hash, 100, "USD", "pending"}, notNullViolation},
		{"no amount", []any{"M1", "O2", hash, nil, "USD", "pending"}, notNullViolation},
	}
	env := harness.New(t)
	for order, status := range map[string]string{"O1": "pending", "failed-order": "failed"} {
		if _, err := env.Pool.Exec(t.Context(), insert, "M1", order, hash, 100, "USD", status); err != nil {
			t.Fatalf("insert a valid payment: %v", err)
		}
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := env.Pool.Exec(t.Context(), insert, tt.args...)

			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != tt.want {
				t.Errorf("insert error = %v, want SQLSTATE %s", err, tt.want)
			}
		})
	}
}
