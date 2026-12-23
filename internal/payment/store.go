package payment

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

var (
	ErrNotFound             = errors.New("payment not found")
	ErrOrderContentMismatch = errors.New("the order already has a payment with different content")
	ErrInvalidCursor        = errors.New("invalid cursor")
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

// columns are the fields that scan reads, in the same order.
const columns = `transaction_id::text, merchant_id, merchant_order_id, amount_minor,
	currency, status, psp_reference, created_at, updated_at`

func scan(row pgx.Row, extra ...any) (Payment, error) {
	var p Payment
	err := row.Scan(append([]any{
		&p.TransactionID, &p.MerchantID, &p.MerchantOrderID, &p.Amount.Amount,
		&p.Amount.Currency, &p.Status, &p.PSPReference, &p.CreatedAt, &p.UpdatedAt,
	}, extra...)...)
	if err != nil {
		return Payment{}, err
	}
	p.CreatedAt, p.UpdatedAt = p.CreatedAt.UTC(), p.UpdatedAt.UTC()
	return p, nil
}

// Create inserts the payment. When the merchant's order already has one, it
// returns that payment with created = false, or ErrOrderContentMismatch when
// the content differs.
func (s *Store) Create(ctx context.Context, req NewPayment) (p Payment, created bool, err error) {
	p, err = scan(s.db.QueryRow(ctx, `
		INSERT INTO payments (merchant_id, merchant_order_id, request_hash, amount_minor, currency)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (merchant_id, merchant_order_id) DO NOTHING
		RETURNING `+columns,
		req.MerchantID, req.MerchantOrderID, req.RequestHash[:], req.Amount.Amount, req.Amount.Currency))
	if err == nil {
		return p, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, false, fmt.Errorf("insert payment: %w", err)
	}

	var sameContent bool
	p, err = scan(s.db.QueryRow(ctx, `
		SELECT `+columns+`, request_hash = $3
		FROM payments WHERE merchant_id = $1 AND merchant_order_id = $2`,
		req.MerchantID, req.MerchantOrderID, req.RequestHash[:]), &sameContent)
	if err != nil {
		return Payment{}, false, fmt.Errorf("read the order's payment: %w", err)
	}
	if !sameContent {
		return Payment{}, false, ErrOrderContentMismatch
	}
	return p, false, nil
}

// Get returns the payment, or ErrNotFound.
func (s *Store) Get(ctx context.Context, transactionID string) (Payment, error) {
	if !isUUID(transactionID) {
		return Payment{}, ErrNotFound
	}
	return s.getOne(ctx, `transaction_id = $1::uuid`, transactionID)
}

// GetByOrder returns the payment of the merchant's order, or ErrNotFound.
func (s *Store) GetByOrder(ctx context.Context, merchantID, merchantOrderID string) (Payment, error) {
	if !storable(merchantID) || !storable(merchantOrderID) {
		return Payment{}, ErrNotFound
	}
	return s.getOne(ctx, `merchant_id = $1 AND merchant_order_id = $2`, merchantID, merchantOrderID)
}

func (s *Store) getOne(ctx context.Context, condition string, args ...any) (Payment, error) {
	p, err := scan(s.db.QueryRow(ctx, `SELECT `+columns+` FROM payments WHERE `+condition, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, ErrNotFound
	}
	if err != nil {
		return Payment{}, fmt.Errorf("read payment: %w", err)
	}
	return p, nil
}

// List returns a page and the cursor of the next page, which is empty on the
// last page.
func (s *Store) List(ctx context.Context, filter ListFilter) (page []Payment, next string, err error) {
	args := []any{string(filter.Status), filter.Limit + 1} // one more shows whether a page follows
	after := ""
	if filter.Cursor != "" {
		c, err := decodeCursor(filter.Cursor)
		if err != nil {
			return nil, "", err
		}
		after = `AND (created_at, transaction_id) < ($3, $4::uuid)`
		args = append(args, c.CreatedAt, c.TransactionID)
	}
	rows, err := s.db.Query(ctx, `
		SELECT `+columns+` FROM payments
		WHERE ($1 = '' OR status = $1) `+after+`
		ORDER BY created_at DESC, transaction_id DESC
		LIMIT $2`, args...)
	if err != nil {
		return nil, "", fmt.Errorf("list payments: %w", err)
	}
	page, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Payment, error) { return scan(row) })
	if err != nil {
		return nil, "", fmt.Errorf("list payments: %w", err)
	}
	if len(page) <= filter.Limit {
		return page, "", nil
	}
	page = page[:filter.Limit]
	last := page[len(page)-1]
	next, err = cursor{CreatedAt: last.CreatedAt, TransactionID: last.TransactionID}.encode()
	if err != nil {
		return nil, "", fmt.Errorf("encode cursor: %w", err)
	}
	return page, next, nil
}
