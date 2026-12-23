// Command api serves the payrecon HTTP API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chiwenchen/payrecon-demo/internal/database"
	"github.com/chiwenchen/payrecon-demo/internal/httpapi"
	"github.com/chiwenchen/payrecon-demo/internal/payment"
	"github.com/chiwenchen/payrecon-demo/migrations"
)

const (
	connectRetryEvery = time.Second
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second // whole request, so a slow body cannot hold a connection
	idleTimeout       = time.Minute
	shutdownTimeout   = 5 * time.Second
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := loadConfig(os.Getenv)
	if err == nil {
		err = run(ctx, cfg, logger)
	}
	if err != nil {
		logger.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

// run serves HTTP right away and connects to Postgres in the background, so
// /healthz can report 503 while the database is unavailable. It returns nil
// when parent ends, or the first failure of the server or the migrations.
func run(parent context.Context, cfg config, logger *slog.Logger) error {
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)

	var db database.Database
	connected := make(chan struct{})
	go func() {
		defer close(connected)
		err := db.Connect(ctx, cfg.databaseURL, migrations.FS, connectRetryEvery, logger)
		if err != nil && ctx.Err() == nil {
			cancel(fmt.Errorf("connect to the database: %w", err))
		}
	}()

	server := &http.Server{
		Addr:              cfg.httpAddr,
		Handler:           httpapi.NewHandler(&db, logger, httpapi.WithPayments(payment.NewStore(&db))),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		IdleTimeout:       idleTimeout,
	}
	go func() {
		logger.Info("listening", "addr", cfg.httpAddr)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			cancel(fmt.Errorf("serve HTTP: %w", err))
		}
	}()

	<-ctx.Done()
	stopErr := stopError(parent, ctx)

	shutdownCtx, cancelShutdown := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancelShutdown()
	if err := server.Shutdown(shutdownCtx); err != nil {
		stopErr = errors.Join(stopErr, fmt.Errorf("shut down: %w", err))
	}
	// A running migration cannot be canceled, so do not wait for it forever.
	select {
	case <-connected:
		db.Close()
	case <-shutdownCtx.Done():
		stopErr = errors.Join(stopErr, errors.New("shut down: database setup is still running"))
	}
	return stopErr
}

// stopError explains why ctx, a child of parent, ended: nil when parent asked
// for the stop, otherwise the failure that canceled ctx.
func stopError(parent, ctx context.Context) error {
	if errors.Is(context.Cause(ctx), context.Cause(parent)) {
		return nil
	}
	return context.Cause(ctx)
}
