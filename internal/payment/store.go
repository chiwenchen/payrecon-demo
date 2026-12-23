package payment

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

var (
	ErrNotFound             = errors.New("payment not found")
	ErrOrderContentMismatch = errors.New("the order already has a payment with different content")
	ErrInvalidCursor        = errors.New("invalid cursor")

	errNotImplemented = errors.New("not implemented") // TODO(T-02): removed after gate 3.
)

// DB is the database access the store needs. *pgxpool.Pool satisfies it.
type DB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Store reads and writes the payments table.
type Store struct {
	db DB
}

func NewStore(db DB) *Store {
	return &Store{db: db}
}

// ListFilter selects a page of payments, newest first.
type ListFilter struct {
	Status Status // empty means every status
	Limit  int
	Cursor string // empty means the first page
}

// Create inserts the payment. When the merchant's order already has one, it
// returns that payment with created = false, or ErrOrderContentMismatch when
// the content differs.
func (s *Store) Create(ctx context.Context, req NewPayment) (p Payment, created bool, err error) {
	return Payment{}, false, errNotImplemented
}

// Get returns the payment, or ErrNotFound.
func (s *Store) Get(ctx context.Context, transactionID string) (Payment, error) {
	return Payment{}, errNotImplemented
}

// GetByOrder returns the payment of the merchant's order, or ErrNotFound.
func (s *Store) GetByOrder(ctx context.Context, merchantID, merchantOrderID string) (Payment, error) {
	return Payment{}, errNotImplemented
}

// List returns a page and the cursor of the next page, which is empty on the
// last page.
func (s *Store) List(ctx context.Context, filter ListFilter) (page []Payment, next string, err error) {
	return nil, "", errNotImplemented
}
