package httpapi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/chiwenchen/payrecon-demo/internal/payment"
)

const (
	maxBodyBytes = 64 << 10
	defaultLimit = 50
	maxLimit     = 200
)

// PaymentStore is the storage behind the payment routes.
type PaymentStore interface {
	Create(ctx context.Context, req payment.NewPayment) (p payment.Payment, created bool, err error)
	Get(ctx context.Context, transactionID string) (payment.Payment, error)
	GetByOrder(ctx context.Context, merchantID, merchantOrderID string) (payment.Payment, error)
	List(ctx context.Context, filter payment.ListFilter) (page []payment.Payment, next string, err error)
}

type paymentRoutes struct {
	store  PaymentStore
	logger *slog.Logger
}

// WithPayments adds the /payments routes.
func WithPayments(store PaymentStore) Option {
	return func(mux *http.ServeMux, logger *slog.Logger) {
		routes := paymentRoutes{store: store, logger: logger}
		mux.HandleFunc("POST /payments", routes.create)
		mux.HandleFunc("GET /payments", routes.list)
		mux.HandleFunc("GET /payments/{transaction_id}", routes.get)
	}
}

type paymentResponse struct {
	TransactionID   string         `json:"transaction_id"`
	MerchantID      string         `json:"merchant_id"`
	MerchantOrderID string         `json:"merchant_order_id"`
	Amount          string         `json:"amount"`
	Currency        string         `json:"currency"`
	Status          payment.Status `json:"status"`
	PSPReference    *string        `json:"psp_reference"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

type pageResponse struct {
	Payments   []paymentResponse `json:"payments"`
	NextCursor string            `json:"next_cursor,omitempty"`
}

func newPaymentResponse(p payment.Payment) paymentResponse {
	return paymentResponse{
		TransactionID:   p.TransactionID,
		MerchantID:      p.MerchantID,
		MerchantOrderID: p.MerchantOrderID,
		Amount:          p.Amount.Decimal(),
		Currency:        p.Amount.Currency,
		Status:          p.Status,
		PSPReference:    p.PSPReference,
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
	}
}

func newPageResponse(payments []payment.Payment, next string) pageResponse {
	page := pageResponse{Payments: make([]paymentResponse, 0, len(payments)), NextCursor: next}
	for _, p := range payments {
		page.Payments = append(page.Payments, newPaymentResponse(p))
	}
	return page
}

func (h paymentRoutes) create(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	req, err := payment.ParseNewPayment(body)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	p, created, err := h.store.Create(r.Context(), req)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, r, h.logger, status, newPaymentResponse(p))
}

func (h paymentRoutes) get(w http.ResponseWriter, r *http.Request) {
	p, err := h.store.Get(r.Context(), r.PathValue("transaction_id"))
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	writeJSON(w, r, h.logger, http.StatusOK, newPaymentResponse(p))
}

func (h paymentRoutes) list(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	if query.Has("merchant_id") || query.Has("merchant_order_id") {
		h.listByOrder(w, r, query)
		return
	}
	filter, err := parseListFilter(query)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	payments, next, err := h.store.List(r.Context(), filter)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	writeJSON(w, r, h.logger, http.StatusOK, newPageResponse(payments, next))
}

// listByOrder answers with a list of zero or one payment.
func (h paymentRoutes) listByOrder(w http.ResponseWriter, r *http.Request, query url.Values) {
	for _, name := range []string{"merchant_id", "merchant_order_id"} {
		if query.Get(name) == "" {
			writeError(w, r, h.logger, &payment.ValidationError{Field: name, Message: "is required to look up an order"})
			return
		}
	}
	p, err := h.store.GetByOrder(r.Context(), query.Get("merchant_id"), query.Get("merchant_order_id"))
	switch {
	case errors.Is(err, payment.ErrNotFound):
		writeJSON(w, r, h.logger, http.StatusOK, newPageResponse(nil, ""))
	case err != nil:
		writeError(w, r, h.logger, err)
	default:
		writeJSON(w, r, h.logger, http.StatusOK, newPageResponse([]payment.Payment{p}, ""))
	}
}

func parseListFilter(query url.Values) (payment.ListFilter, error) {
	filter := payment.ListFilter{
		Status: payment.Status(query.Get("status")),
		Limit:  defaultLimit,
		Cursor: query.Get("cursor"),
	}
	if filter.Status != "" && !filter.Status.Valid() {
		return payment.ListFilter{}, &payment.ValidationError{Field: "status", Message: "unknown status"}
	}
	if query.Has("limit") {
		limit, err := strconv.Atoi(query.Get("limit"))
		if err != nil || limit < 1 || limit > maxLimit {
			return payment.ListFilter{}, &payment.ValidationError{Field: "limit", Message: "must be from 1 to " + strconv.Itoa(maxLimit)}
		}
		filter.Limit = limit
	}
	return filter, nil
}
