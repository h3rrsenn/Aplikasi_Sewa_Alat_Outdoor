// Package payment is the Payment concept: one payment record per rental (sandbox/manual).
// Methods transfer, ewallet and cash are recorded as-is; qris stores the dynamic QR payload and
// stays "pending" until MarkPaid is called (a QR code cannot tell us by itself that it was scanned).
package payment

import (
	"context"

	"sewagear/internal/apperr"
)

const (
	StatusPending  = "pending"
	StatusPaid     = "paid"
	StatusRefunded = "refunded"

	MethodTransfer = "transfer"
	MethodEwallet  = "ewallet"
	MethodCash     = "cash"
	MethodQRIS     = "qris"
)

type Service struct{ q *Queries }

func NewService(db DBTX) *Service { return &Service{q: New(db)} }

func validMethod(m string) bool {
	return m == MethodTransfer || m == MethodEwallet || m == MethodCash || m == MethodQRIS
}

// Record stores a payment for a rental. QRIS payments need a QR payload: use RecordQRIS.
func (s *Service) Record(ctx context.Context, rentalID, amount int64, method string) (Payment, error) {
	if method == MethodQRIS {
		return Payment{}, apperr.New(apperr.ErrInvalid, "qris payments need a QR payload")
	}
	return s.record(ctx, rentalID, amount, method, "")
}

// RecordQRIS stores a pending QRIS payment together with the dynamic QR payload shown to the customer.
func (s *Service) RecordQRIS(ctx context.Context, rentalID, amount int64, payload string) (Payment, error) {
	if payload == "" {
		return Payment{}, apperr.New(apperr.ErrInvalid, "qris payload is required")
	}
	if amount <= 0 {
		return Payment{}, apperr.New(apperr.ErrInvalid, "qris amount must be greater than zero")
	}
	return s.record(ctx, rentalID, amount, MethodQRIS, payload)
}

func (s *Service) record(ctx context.Context, rentalID, amount int64, method, qrisPayload string) (Payment, error) {
	if amount < 0 {
		return Payment{}, apperr.New(apperr.ErrInvalid, "amount must not be negative")
	}
	if !validMethod(method) {
		return Payment{}, apperr.New(apperr.ErrInvalid, "unknown payment method")
	}
	p, err := s.q.CreatePayment(ctx, CreatePaymentParams{RentalID: rentalID, Amount: amount, Method: method, QrisPayload: qrisPayload})
	return p, apperr.FromDB(err)
}

func (s *Service) ByRental(ctx context.Context, rentalID int64) (Payment, error) {
	p, err := s.q.GetPaymentByRental(ctx, rentalID)
	return p, apperr.FromDB(err)
}

func (s *Service) move(ctx context.Context, rentalID int64, from, to string) (Payment, error) {
	p, err := s.q.TransitionPayment(ctx, TransitionPaymentParams{RentalID: rentalID, FromStatus: from, ToStatus: to})
	if e := apperr.FromDB(err); e != nil {
		return Payment{}, apperr.New(apperr.ErrConflict, "payment is not in a state that allows this change")
	}
	return p, nil
}

func (s *Service) MarkPaid(ctx context.Context, rentalID int64) (Payment, error) {
	return s.move(ctx, rentalID, StatusPending, StatusPaid)
}

func (s *Service) Refund(ctx context.Context, rentalID int64) (Payment, error) {
	return s.move(ctx, rentalID, StatusPaid, StatusRefunded)
}
