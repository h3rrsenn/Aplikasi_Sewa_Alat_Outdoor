package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sewagear/internal/api"
	"sewagear/internal/concepts/category"
	"sewagear/internal/concepts/gear"
	"sewagear/internal/concepts/payment"
	"sewagear/internal/concepts/rental"
	"sewagear/internal/concepts/review"
	"sewagear/internal/concepts/session"
	"sewagear/internal/concepts/user"
	"sewagear/internal/config"
	"sewagear/internal/db"
	"sewagear/internal/syncs"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

// expireLoop cancels approved reservations that were not paid within the payment window.
func expireLoop(ctx context.Context, s *syncs.Syncs) {
	tick := time.NewTicker(5 * time.Minute)
	defer tick.Stop()
	for {
		n, err := s.ExpireUnpaidReservations(ctx, time.Now())
		switch {
		case err != nil && ctx.Err() == nil:
			slog.Error("expire unpaid reservations", "err", err)
		case n > 0:
			slog.Info("expired unpaid reservations", "count", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.Migrate(pool); err != nil { // migrations run automatically on deploy
		return err
	}

	s := &syncs.Syncs{
		Users: user.NewService(pool), Sessions: session.NewService(pool), Categories: category.NewService(pool),
		Gears: gear.NewService(pool), Rentals: rental.NewService(pool).WithPaymentWindow(cfg.PaymentWindow), Payments: payment.NewService(pool),
		Reviews: review.NewService(pool), SessionTTL: cfg.SessionTTL, QRISStatic: cfg.QRISStatic,
	}
	if cfg.QRISStatic == "" {
		slog.Warn("QRIS_STATIC_PAYLOAD is not set: QRIS payments use a sandbox QR that real apps will not accept")
	}
	go expireLoop(ctx, s)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.New(s, api.Options{CookieSecure: cfg.CookieSecure, SameSite: cfg.SameSite, FrontendOrigin: cfg.FrontendOrigin,
			AuthRatePerMin: cfg.RateAuth, WriteRatePerMin: cfg.RateWrite, GeneralRatePerMin: cfg.RateGeneral}).Router(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	slog.Info("SewaGear API listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
