package payment_test

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/chiwenchen/payrecon-demo/internal/payment"
)

var errReachedDatabase = errors.New("the query reached the database")

// unreachableDB fails every query, so a test shows whether input was rejected
// before it.
type unreachableDB struct{}

func (unreachableDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errReachedDatabase
}
func (unreachableDB) QueryRow(context.Context, string, ...any) pgx.Row { return unreachableDB{} }
func (unreachableDB) Scan(...any) error                                { return errReachedDatabase }

// malformedIDs are values that Postgres does not accept as a uuid.
var malformedIDs = []string{
	"",
	"not-a-uuid",
	"a0eebc99x9c0bx4ef8xbb6dx6bb9bd380a11", // right length, wrong separators
	"a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a1g",
	"a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11\n",
}

func TestGetTreatsAMalformedIDAsNotFound(t *testing.T) {
	store := payment.NewStore(unreachableDB{})
	for _, id := range malformedIDs {
		if _, err := store.Get(t.Context(), id); !errors.Is(err, payment.ErrNotFound) {
			t.Errorf("Get(%q) error = %v, want ErrNotFound", id, err)
		}
	}
	if _, err := store.Get(t.Context(), "A0EEBC99-9c0b-4ef8-bb6d-6bb9bd380a11"); !errors.Is(err, errReachedDatabase) {
		t.Errorf("Get() with a valid id error = %v, want it to reach the database", err)
	}
}

func TestListRejectsACursorWithAMalformedID(t *testing.T) {
	store := payment.NewStore(unreachableDB{})
	for _, id := range malformedIDs[:4] {
		cursor := base64.RawURLEncoding.EncodeToString([]byte(`{"t":"2026-01-01T00:00:00Z","id":"` + id + `"}`))
		if _, _, err := store.List(t.Context(), payment.ListFilter{Limit: 1, Cursor: cursor}); !errors.Is(err, payment.ErrInvalidCursor) {
			t.Errorf("List() with cursor id %q error = %v, want ErrInvalidCursor", id, err)
		}
	}
}

func TestGetByOrderTreatsUnstorableTextAsNotFound(t *testing.T) {
	store := payment.NewStore(unreachableDB{})
	for _, id := range []string{"O\x00", "O\xff"} {
		if _, err := store.GetByOrder(t.Context(), "M1", id); !errors.Is(err, payment.ErrNotFound) {
			t.Errorf("GetByOrder(%q) error = %v, want ErrNotFound", id, err)
		}
	}
}
