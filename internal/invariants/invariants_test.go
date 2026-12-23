package invariants_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/chiwenchen/payrecon-demo/internal/invariants"
)

func TestRunChecksEveryInvariantAndReportsAllFailures(t *testing.T) {
	var ran []string
	check := func(id string, err error) invariants.Invariant {
		return invariants.Invariant{
			ID:          id,
			Description: "description of " + id,
			Check: func(context.Context, invariants.Querier) error {
				ran = append(ran, id)
				return err
			},
		}
	}
	errFirst := errors.New("first broke")
	errThird := errors.New("third broke")

	err := invariants.Run(t.Context(), nil, []invariants.Invariant{
		check("INV-A", errFirst),
		check("INV-B", nil),
		check("INV-C", errThird),
	})

	if want := []string{"INV-A", "INV-B", "INV-C"}; !slices.Equal(ran, want) {
		t.Errorf("checks run = %v, want %v", ran, want)
	}
	if !errors.Is(err, errFirst) || !errors.Is(err, errThird) {
		t.Fatalf("Run() error = %v, want it to contain both failures", err)
	}
	for _, id := range []string{"INV-A", "INV-C"} {
		if !strings.Contains(err.Error(), id) {
			t.Errorf("Run() error = %q, want it to name %s", err, id)
		}
	}
	if strings.Contains(err.Error(), "INV-B") {
		t.Errorf("Run() error = %q, must not name INV-B, which holds", err)
	}
}

func TestRunReturnsNilWhenEveryInvariantHolds(t *testing.T) {
	ran := 0
	holds := invariants.Invariant{
		ID: "INV-A",
		Check: func(context.Context, invariants.Querier) error {
			ran++
			return nil
		},
	}

	if err := invariants.Run(t.Context(), nil, []invariants.Invariant{holds, holds}); err != nil {
		t.Errorf("Run() error = %v, want nil", err)
	}
	if ran != 2 {
		t.Errorf("checks run = %d, want 2", ran)
	}
}
