package httpapi

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/chiwenchen/payrecon-demo/internal/payment"
)

// PaymentStore is the storage behind the payment routes.
type PaymentStore interface {
	Create(ctx context.Context, req payment.NewPayment) (p payment.Payment, created bool, err error)
	Get(ctx context.Context, transactionID string) (payment.Payment, error)
	GetByOrder(ctx context.Context, merchantID, merchantOrderID string) (payment.Payment, error)
	List(ctx context.Context, filter payment.ListFilter) (page []payment.Payment, next string, err error)
}

// WithPayments adds the /payments routes.
func WithPayments(store PaymentStore) Option {
	return func(mux *http.ServeMux, logger *slog.Logger) {
		notImplemented := func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotImplemented) // TODO(T-02): implemented after gate 3.
		}
		mux.HandleFunc("POST /payments", notImplemented)
		mux.HandleFunc("GET /payments", notImplemented)
		mux.HandleFunc("GET /payments/{transaction_id}", notImplemented)
	}
}
