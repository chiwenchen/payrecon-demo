// Package invariants checks the rules in docs/invariants.md against a database.
package invariants

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Querier is the read access a check needs. *pgxpool.Pool satisfies it.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Invariant is one numbered rule. Check returns an error when it does not hold.
type Invariant struct {
	ID          string
	Description string
	Check       func(ctx context.Context, q Querier) error
}

// All returns every registered invariant. The list is empty until T-02.
func All() []Invariant {
	return nil
}

// Run checks every invariant, even after one fails, and returns all failures.
func Run(ctx context.Context, q Querier, list []Invariant) error {
	return nil // TODO(T-01): implemented after gate 3.
}
