package payment

import (
	"context"
	"testing"

	"sewagear/internal/apperr"
	"sewagear/internal/testutil"
)

var ctx = context.Background()

func TestRecord(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	r := testutil.Rental(t, pool, testutil.User(t, pool), "approved")
	tests := []struct {
		name   string
		rental int64
		amount int64
		method string
		want   error
	}{
		{"Record/requires_existing_rental", 9999, 100, "cash", apperr.ErrInvalid},
		{"Record/requires_valid_method", r, 100, "bitcoin", apperr.ErrInvalid},
		{"Record/requires_non_negative_amount", r, -5, "cash", apperr.ErrInvalid},
		{"Record/ok", r, 30000, "transfer", nil},
		{"Record/requires_one_payment_per_rental", r, 30000, "transfer", apperr.ErrConflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, err := svc.Record(ctx, tc.rental, tc.amount, tc.method)
			testutil.WantErr(t, err, tc.want)
			if err == nil && p.Status != StatusPending {
				t.Errorf("status = %s", p.Status)
			}
		})
	}
}

func TestByRental(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	r := testutil.Rental(t, pool, testutil.User(t, pool), "approved")
	_, _ = svc.Record(ctx, r, 10, "cash")
	t.Run("ByRental/ok", func(t *testing.T) {
		_, err := svc.ByRental(ctx, r)
		testutil.WantErr(t, err, nil)
	})
	t.Run("ByRental/requires_existing_payment", func(t *testing.T) {
		_, err := svc.ByRental(ctx, 9999)
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
}

func TestMarkPaidAndRefund(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	r := testutil.Rental(t, pool, testutil.User(t, pool), "approved")
	_, _ = svc.Record(ctx, r, 10, "cash")
	t.Run("Refund/requires_paid_payment", func(t *testing.T) {
		_, err := svc.Refund(ctx, r)
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	t.Run("MarkPaid/ok", func(t *testing.T) {
		p, err := svc.MarkPaid(ctx, r)
		testutil.WantErr(t, err, nil)
		if p.Status != StatusPaid {
			t.Errorf("status = %s", p.Status)
		}
	})
	t.Run("MarkPaid/requires_pending_payment", func(t *testing.T) {
		_, err := svc.MarkPaid(ctx, r)
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	t.Run("MarkPaid/requires_existing_payment", func(t *testing.T) {
		_, err := svc.MarkPaid(ctx, 9999)
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	t.Run("Refund/ok", func(t *testing.T) {
		p, err := svc.Refund(ctx, r)
		testutil.WantErr(t, err, nil)
		if p.Status != StatusRefunded {
			t.Errorf("status = %s", p.Status)
		}
	})
}

func TestRecordQRIS(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	r := testutil.Rental(t, pool, testutil.User(t, pool), "approved")
	t.Run("Record/requires_payload_for_qris", func(t *testing.T) {
		_, err := svc.Record(ctx, r, 30000, MethodQRIS)
		testutil.WantErr(t, err, apperr.ErrInvalid)
	})
	t.Run("RecordQRIS/requires_payload", func(t *testing.T) {
		_, err := svc.RecordQRIS(ctx, r, 30000, "")
		testutil.WantErr(t, err, apperr.ErrInvalid)
	})
	t.Run("RecordQRIS/requires_positive_amount", func(t *testing.T) {
		_, err := svc.RecordQRIS(ctx, r, 0, "000201")
		testutil.WantErr(t, err, apperr.ErrInvalid)
	})
	t.Run("RecordQRIS/ok_pending_with_payload", func(t *testing.T) {
		p, err := svc.RecordQRIS(ctx, r, 30000, "000201")
		testutil.WantErr(t, err, nil)
		if p.Status != StatusPending || p.Method != MethodQRIS || p.QrisPayload != "000201" {
			t.Errorf("unexpected payment %+v", p)
		}
	})
	t.Run("RecordQRIS/requires_one_payment_per_rental", func(t *testing.T) {
		_, err := svc.RecordQRIS(ctx, r, 30000, "000201")
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	t.Run("MarkPaid/ok_for_qris", func(t *testing.T) {
		p, err := svc.MarkPaid(ctx, r)
		testutil.WantErr(t, err, nil)
		if p.Status != StatusPaid {
			t.Errorf("status = %s", p.Status)
		}
	})
}
