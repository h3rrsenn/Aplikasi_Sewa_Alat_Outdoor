package rental

import (
	"context"
	"testing"
	"time"

	"sewagear/internal/apperr"
	"sewagear/internal/testutil"
)

var ctx = context.Background()

func day(s string) time.Time { t, _ := time.Parse("2006-01-02", s); return t }

func TestCreate(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	cust, g1, g2 := testutil.User(t, pool), testutil.Gear(t, pool, 5), testutil.Gear(t, pool, 5)
	ok := []Item{{g1, "A", 2, 50000}, {g2, "B", 1, 25000}}
	tests := []struct {
		name       string
		cust       int64
		start, end string
		items      []Item
		want       error
	}{
		{"Create/ok", cust, "2030-05-01", "2030-05-03", ok, nil},
		{"Create/requires_end_not_before_start", cust, "2030-05-03", "2030-05-01", ok, apperr.ErrInvalid},
		{"Create/requires_at_least_one_item", cust, "2030-05-01", "2030-05-03", nil, apperr.ErrInvalid},
		{"Create/requires_positive_quantity", cust, "2030-05-01", "2030-05-03", []Item{{g1, "A", 0, 1}}, apperr.ErrInvalid},
		{"Create/requires_existing_customer", 9999, "2030-05-01", "2030-05-03", ok, apperr.ErrInvalid},
		{"Create/requires_existing_gear", cust, "2030-05-01", "2030-05-03", []Item{{9999, "?", 1, 1}}, apperr.ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d, err := svc.Create(ctx, tc.cust, day(tc.start), day(tc.end), tc.items)
			testutil.WantErr(t, err, tc.want)
			if err == nil && (d.Status != StatusPending || d.TotalPrice != 125000*3 || len(d.Items) != 2) {
				t.Errorf("unexpected rental %+v", d)
			}
		})
	}
}

func TestDetail(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	cust, g := testutil.User(t, pool), testutil.Gear(t, pool, 5)
	d, _ := svc.Create(ctx, cust, day("2030-05-01"), day("2030-05-01"), []Item{{g, "A", 1, 10}})
	t.Run("Detail/ok", func(t *testing.T) {
		got, err := svc.Detail(ctx, d.ID)
		testutil.WantErr(t, err, nil)
		if len(got.Items) != 1 {
			t.Errorf("items = %d", len(got.Items))
		}
	})
	t.Run("Detail/requires_existing_id", func(t *testing.T) {
		_, err := svc.Detail(ctx, 9999)
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
}

func TestLists(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	u1, u2 := testutil.User(t, pool), testutil.User(t, pool)
	testutil.Rental(t, pool, u1, "pending")
	testutil.Rental(t, pool, u1, "approved")
	testutil.Rental(t, pool, u2, "pending")
	t.Run("ListByCustomer/ok_only_own", func(t *testing.T) {
		rs, err := svc.ListByCustomer(ctx, u1, 10, 0)
		testutil.WantErr(t, err, nil)
		if len(rs) != 2 {
			t.Errorf("got %d", len(rs))
		}
	})
	t.Run("ListByCustomer/requires_limit_in_range", func(t *testing.T) {
		_, err := svc.ListByCustomer(ctx, u1, 0, 0)
		testutil.WantErr(t, err, apperr.ErrInvalid)
	})
	t.Run("List/ok_all", func(t *testing.T) {
		rs, err := svc.List(ctx, "", 10, 0)
		testutil.WantErr(t, err, nil)
		if len(rs) != 3 {
			t.Errorf("got %d", len(rs))
		}
	})
	t.Run("List/ok_filter_status", func(t *testing.T) {
		rs, _ := svc.List(ctx, StatusPending, 10, 0)
		if len(rs) != 2 {
			t.Errorf("got %d", len(rs))
		}
	})
	t.Run("List/requires_known_status", func(t *testing.T) {
		_, err := svc.List(ctx, "lost", 10, 0)
		testutil.WantErr(t, err, apperr.ErrInvalid)
	})
	t.Run("List/requires_limit_in_range", func(t *testing.T) {
		_, err := svc.List(ctx, "", 500, 0)
		testutil.WantErr(t, err, apperr.ErrInvalid)
	})
}

func TestTransition(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	r := testutil.Rental(t, pool, testutil.User(t, pool), "pending")
	tests := []struct {
		name string
		id   int64
		to   string
		want error
	}{
		{"Transition/ok_pending_to_approved", r, StatusApproved, nil},
		{"Transition/requires_legal_transition", r, StatusReturned, apperr.ErrConflict},
		{"Transition/requires_not_finished_rental", r, StatusPending, apperr.ErrConflict},
		{"Transition/ok_approved_to_picked_up", r, StatusPickedUp, nil},
		{"Transition/requires_existing_id", 9999, StatusApproved, apperr.ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := svc.Transition(ctx, tc.id, tc.to)
			testutil.WantErr(t, err, tc.want)
			if err == nil && got.Status != tc.to {
				t.Errorf("status = %s", got.Status)
			}
		})
	}
}

func TestReservedQuantity(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	cust, g := testutil.User(t, pool), testutil.Gear(t, pool, 10)
	a, _ := svc.Create(ctx, cust, day("2030-06-01"), day("2030-06-05"), []Item{{g, "G", 3, 1}})
	b, _ := svc.Create(ctx, cust, day("2030-06-04"), day("2030-06-08"), []Item{{g, "G", 2, 1}})
	_, _ = svc.Transition(ctx, b.ID, StatusCancelled)
	_ = a
	tests := []struct {
		name       string
		start, end string
		want       int64
		err        error
	}{
		{"ReservedQuantity/ok_counts_overlap", "2030-06-03", "2030-06-04", 3, nil},
		{"ReservedQuantity/ok_ignores_cancelled", "2030-06-06", "2030-06-08", 0, nil},
		{"ReservedQuantity/ok_no_overlap", "2030-07-01", "2030-07-02", 0, nil},
		{"ReservedQuantity/requires_end_not_before_start", "2030-06-05", "2030-06-01", 0, apperr.ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			n, err := svc.ReservedQuantity(ctx, g, day(tc.start), day(tc.end))
			testutil.WantErr(t, err, tc.err)
			if err == nil && n != tc.want {
				t.Errorf("reserved = %d, want %d", n, tc.want)
			}
		})
	}
}

func TestHasReturnedGear(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	cust, g := testutil.User(t, pool), testutil.Gear(t, pool, 5)
	d, _ := svc.Create(ctx, cust, day("2030-06-01"), day("2030-06-02"), []Item{{g, "G", 1, 1}})
	t.Run("HasReturnedGear/ok_false_before_return", func(t *testing.T) {
		ok, err := svc.HasReturnedGear(ctx, cust, g)
		testutil.WantErr(t, err, nil)
		if ok {
			t.Error("must be false before the rental is returned")
		}
	})
	for _, to := range []string{StatusApproved, StatusPickedUp, StatusReturned} {
		_, _ = svc.Transition(ctx, d.ID, to)
	}
	t.Run("HasReturnedGear/ok_true_after_return", func(t *testing.T) {
		ok, _ := svc.HasReturnedGear(ctx, cust, g)
		if !ok {
			t.Error("must be true after return")
		}
	})
	t.Run("HasReturnedGear/requires_positive_ids", func(t *testing.T) {
		_, err := svc.HasReturnedGear(ctx, 0, g)
		testutil.WantErr(t, err, apperr.ErrInvalid)
	})
}

func TestValidPickupTime(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"08:00", true}, {"09:30", true}, {"17:00", true},
		{"07:59", false}, {"17:01", false}, {"9:00", false}, {"25:00", false}, {"", false}, {"abc", false},
	}
	for _, tc := range tests {
		t.Run("ValidPickupTime/"+tc.in, func(t *testing.T) {
			if got := ValidPickupTime(tc.in); got != tc.want {
				t.Errorf("ValidPickupTime(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestCreateReservation(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	cust, g := testutil.User(t, pool), testutil.Gear(t, pool, 5)
	items := []Item{{g, "A", 1, 10}}
	long := make([]rune, MaxNotesLen+1)
	for i := range long {
		long[i] = 'x'
	}
	tests := []struct {
		name string
		bk   Booking
		want error
	}{
		{"CreateReservation/ok_with_pickup_and_notes", Booking{PickupTime: "10:30", Notes: "Tolong siapkan rain cover"}, nil},
		{"CreateReservation/ok_defaults_pickup_time", Booking{}, nil},
		{"CreateReservation/requires_pickup_inside_opening_hours", Booking{PickupTime: "21:00"}, apperr.ErrInvalid},
		{"CreateReservation/requires_valid_pickup_format", Booking{PickupTime: "morning"}, apperr.ErrInvalid},
		{"CreateReservation/requires_notes_within_limit", Booking{Notes: string(long)}, apperr.ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d, err := svc.CreateReservation(ctx, cust, day("2030-05-01"), day("2030-05-02"), items, tc.bk)
			testutil.WantErr(t, err, tc.want)
			if err != nil {
				return
			}
			wantPickup := tc.bk.PickupTime
			if wantPickup == "" {
				wantPickup = DefaultPickupTime
			}
			if d.PickupTime != wantPickup || d.Notes != tc.bk.Notes {
				t.Errorf("pickup/notes = %q/%q, want %q/%q", d.PickupTime, d.Notes, wantPickup, tc.bk.Notes)
			}
		})
	}
}

func TestPaymentWindow(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool).WithPaymentWindow(time.Hour)
	cust, g := testutil.User(t, pool), testutil.Gear(t, pool, 5)
	d, _ := svc.Create(ctx, cust, day("2030-05-01"), day("2030-05-02"), []Item{{g, "A", 1, 10}})

	t.Run("Detail/no_payment_deadline_while_pending", func(t *testing.T) {
		got, err := svc.Detail(ctx, d.ID)
		testutil.WantErr(t, err, nil)
		if got.PaymentDueAt != nil {
			t.Errorf("PaymentDueAt = %v, want nil", got.PaymentDueAt)
		}
	})
	if _, err := svc.Transition(ctx, d.ID, StatusApproved); err != nil {
		t.Fatal(err)
	}
	t.Run("Detail/payment_deadline_after_approval", func(t *testing.T) {
		got, err := svc.Detail(ctx, d.ID)
		testutil.WantErr(t, err, nil)
		if got.PaymentDueAt == nil || !got.PaymentDueAt.Equal(got.StatusChangedAt.Add(time.Hour)) {
			t.Errorf("PaymentDueAt = %v, StatusChangedAt = %v", got.PaymentDueAt, got.StatusChangedAt)
		}
	})
	t.Run("StaleApproved/not_yet_stale", func(t *testing.T) {
		ids, err := svc.StaleApproved(ctx, time.Now())
		testutil.WantErr(t, err, nil)
		if len(ids) != 0 {
			t.Errorf("ids = %v, want none", ids)
		}
	})
	t.Run("StaleApproved/lists_after_window", func(t *testing.T) {
		ids, err := svc.StaleApproved(ctx, time.Now().Add(2*time.Hour))
		testutil.WantErr(t, err, nil)
		if len(ids) != 1 || ids[0] != d.ID {
			t.Errorf("ids = %v, want [%d]", ids, d.ID)
		}
	})
}
