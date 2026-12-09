package syncs

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"sewagear/internal/apperr"
	"sewagear/internal/auth"
	"sewagear/internal/concepts/category"
	"sewagear/internal/concepts/gear"
	"sewagear/internal/concepts/payment"
	"sewagear/internal/concepts/rental"
	"sewagear/internal/concepts/review"
	"sewagear/internal/concepts/session"
	"sewagear/internal/concepts/user"
	"sewagear/internal/integrations/qris"
	"sewagear/internal/testutil"
)

var ctx = context.Background()

func newSyncs(t *testing.T) *Syncs {
	s, _ := newSyncsPool(t)
	return s
}

// newSyncsPool also returns the pool for tests that need to change data directly (e.g. backdate a row).
func newSyncsPool(t *testing.T) (*Syncs, *pgxpool.Pool) {
	pool := testutil.Pool(t)
	return &Syncs{
		Users: user.NewService(pool), Sessions: session.NewService(pool), Categories: category.NewService(pool),
		Gears: gear.NewService(pool), Rentals: rental.NewService(pool), Payments: payment.NewService(pool),
		Reviews: review.NewService(pool), SessionTTL: time.Hour,
	}, pool
}

func mkActor(t *testing.T, s *Syncs, email, role string) auth.Actor {
	t.Helper()
	u, err := s.Users.Register(ctx, email, "Tester", "password123")
	if err != nil {
		t.Fatal(err)
	}
	if role != user.RoleCustomer {
		if u, err = s.Users.ChangeRole(ctx, u.ID, role); err != nil {
			t.Fatal(err)
		}
	}
	return auth.Actor{ID: u.ID, Role: u.Role}
}

func mkGear(t *testing.T, s *Syncs, stock int64) gear.Gear {
	t.Helper()
	c, err := s.Categories.Create(ctx, fmt.Sprintf("c-%d", time.Now().UnixNano()), "")
	if err != nil {
		t.Fatal(err)
	}
	g, err := s.Gears.Create(ctx, gear.Input{CategoryID: c.ID, Name: "Tenda", DailyPrice: 10000, Stock: stock})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func inDays(n int) time.Time { return time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, n) }

func advance(t *testing.T, s *Syncs, id int64, to ...string) {
	t.Helper()
	for _, st := range to {
		if _, err := s.Rentals.Transition(ctx, id, st); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAuthSyncs(t *testing.T) {
	s := newSyncs(t)
	_, tok, _, err := s.Register(ctx, "a@x.id", "Andi", "password123")
	t.Run("Register/ok_starts_session", func(t *testing.T) {
		testutil.WantErr(t, err, nil)
		actor, err := s.Authenticate(ctx, tok)
		testutil.WantErr(t, err, nil)
		if actor.Role != auth.Customer {
			t.Errorf("role = %s", actor.Role)
		}
	})
	t.Run("Register/requires_unique_email", func(t *testing.T) {
		_, _, _, err := s.Register(ctx, "a@x.id", "Andi", "password123")
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	t.Run("Login/ok", func(t *testing.T) {
		_, _, _, err := s.Login(ctx, "a@x.id", "password123")
		testutil.WantErr(t, err, nil)
	})
	t.Run("Login/requires_correct_password", func(t *testing.T) {
		_, _, _, err := s.Login(ctx, "a@x.id", "wrong-password")
		testutil.WantErr(t, err, apperr.ErrUnauthorized)
	})
	t.Run("Authenticate/requires_valid_token", func(t *testing.T) {
		_, err := s.Authenticate(ctx, "garbage")
		testutil.WantErr(t, err, apperr.ErrUnauthorized)
	})
}

func TestPlaceRental(t *testing.T) {
	s := newSyncs(t)
	cust := mkActor(t, s, "c@x.id", user.RoleCustomer)
	g := mkGear(t, s, 2)
	start, end := inDays(5), inDays(7)
	one := []RequestItem{{g.ID, 1}}
	tests := []struct {
		name       string
		start, end time.Time
		items      []RequestItem
		want       error
	}{
		{"PlaceRental/ok", start, end, one, nil},
		{"PlaceRental/requires_start_not_in_past", inDays(-2), end, one, apperr.ErrInvalid},
		{"PlaceRental/requires_end_not_before_start", end, start, one, apperr.ErrInvalid},
		{"PlaceRental/requires_max_30_days", start, inDays(50), one, apperr.ErrInvalid},
		{"PlaceRental/requires_existing_gear", start, end, []RequestItem{{9999, 1}}, apperr.ErrNotFound},
		{"PlaceRental/requires_available_stock", start, end, []RequestItem{{g.ID, 2}}, apperr.ErrConflict},
		{"PlaceRental/ok_other_dates_still_free", inDays(20), inDays(21), []RequestItem{{g.ID, 2}}, nil},
		{"PlaceRental/ok_merges_duplicate_lines", inDays(40), inDays(41), []RequestItem{{g.ID, 1}, {g.ID, 1}}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d, err := s.PlaceRental(ctx, cust, tc.start, tc.end, tc.items)
			testutil.WantErr(t, err, tc.want)
			if err == nil && (d.Status != rental.StatusPending || d.CustomerID != cust.ID) {
				t.Errorf("unexpected rental %+v", d.Rental)
			}
		})
	}
}

func TestAvailability(t *testing.T) {
	s := newSyncs(t)
	cust := mkActor(t, s, "c@x.id", user.RoleCustomer)
	g := mkGear(t, s, 3)
	_, _ = s.PlaceRental(ctx, cust, inDays(5), inDays(6), []RequestItem{{g.ID, 2}})
	t.Run("Availability/ok_subtracts_reserved", func(t *testing.T) {
		n, err := s.Availability(ctx, g.ID, inDays(5), inDays(5))
		testutil.WantErr(t, err, nil)
		if n != 1 {
			t.Errorf("available = %d, want 1", n)
		}
	})
	t.Run("Availability/requires_end_not_before_start", func(t *testing.T) {
		_, err := s.Availability(ctx, g.ID, inDays(6), inDays(5))
		testutil.WantErr(t, err, apperr.ErrInvalid)
	})
	t.Run("Availability/requires_existing_gear", func(t *testing.T) {
		_, err := s.Availability(ctx, 9999, inDays(5), inDays(6))
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
}

func TestRentalVisibility(t *testing.T) {
	s := newSyncs(t)
	a := mkActor(t, s, "a@x.id", user.RoleCustomer)
	b := mkActor(t, s, "b@x.id", user.RoleCustomer)
	staff := mkActor(t, s, "s@x.id", user.RoleStaff)
	g := mkGear(t, s, 5)
	d, _ := s.PlaceRental(ctx, a, inDays(5), inDays(6), []RequestItem{{g.ID, 1}})
	t.Run("GetRental/ok_owner", func(t *testing.T) {
		_, err := s.GetRental(ctx, a, d.ID)
		testutil.WantErr(t, err, nil)
	})
	t.Run("GetRental/ok_staff", func(t *testing.T) {
		_, err := s.GetRental(ctx, staff, d.ID)
		testutil.WantErr(t, err, nil)
	})
	t.Run("GetRental/requires_owner_or_staff", func(t *testing.T) {
		_, err := s.GetRental(ctx, b, d.ID)
		testutil.WantErr(t, err, apperr.ErrForbidden)
	})
	t.Run("ListRentals/customer_sees_only_own", func(t *testing.T) {
		rs, _ := s.ListRentals(ctx, b, "", 10, 0)
		if len(rs) != 0 {
			t.Errorf("got %d", len(rs))
		}
	})
	t.Run("ListRentals/staff_sees_all", func(t *testing.T) {
		rs, _ := s.ListRentals(ctx, staff, "", 10, 0)
		if len(rs) != 1 {
			t.Errorf("got %d", len(rs))
		}
	})
}

func TestPayAndPickup(t *testing.T) {
	s := newSyncs(t)
	a := mkActor(t, s, "a@x.id", user.RoleCustomer)
	b := mkActor(t, s, "b@x.id", user.RoleCustomer)
	g := mkGear(t, s, 5)
	d, _ := s.PlaceRental(ctx, a, inDays(5), inDays(6), []RequestItem{{g.ID, 1}})
	t.Run("PayRental/requires_approved_rental", func(t *testing.T) {
		_, err := s.PayRental(ctx, a, d.ID, "cash")
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	advance(t, s, d.ID, rental.StatusApproved)
	t.Run("PayRental/requires_renter", func(t *testing.T) {
		_, err := s.PayRental(ctx, b, d.ID, "cash")
		testutil.WantErr(t, err, apperr.ErrForbidden)
	})
	t.Run("PickupRental/requires_payment", func(t *testing.T) {
		_, err := s.PickupRental(ctx, d.ID)
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	t.Run("PayRental/ok", func(t *testing.T) {
		p, err := s.PayRental(ctx, a, d.ID, "transfer")
		testutil.WantErr(t, err, nil)
		if p.Status != payment.StatusPaid || p.Amount != d.TotalPrice {
			t.Errorf("unexpected payment %+v", p)
		}
	})
	t.Run("PayRental/requires_unpaid_rental", func(t *testing.T) {
		_, err := s.PayRental(ctx, a, d.ID, "transfer")
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	t.Run("PickupRental/ok_when_paid", func(t *testing.T) {
		r, err := s.PickupRental(ctx, d.ID)
		testutil.WantErr(t, err, nil)
		if r.Status != rental.StatusPickedUp {
			t.Errorf("status = %s", r.Status)
		}
	})
	t.Run("GetPayment/requires_owner_or_staff", func(t *testing.T) {
		_, err := s.GetPayment(ctx, b, d.ID)
		testutil.WantErr(t, err, apperr.ErrForbidden)
	})
}

func TestCancelRental(t *testing.T) {
	s := newSyncs(t)
	a := mkActor(t, s, "a@x.id", user.RoleCustomer)
	b := mkActor(t, s, "b@x.id", user.RoleCustomer)
	g := mkGear(t, s, 5)
	d1, _ := s.PlaceRental(ctx, a, inDays(5), inDays(6), []RequestItem{{g.ID, 1}})
	t.Run("CancelRental/requires_owner_or_staff", func(t *testing.T) {
		_, err := s.CancelRental(ctx, b, d1.ID)
		testutil.WantErr(t, err, apperr.ErrForbidden)
	})
	t.Run("CancelRental/ok_pending", func(t *testing.T) {
		r, err := s.CancelRental(ctx, a, d1.ID)
		testutil.WantErr(t, err, nil)
		if r.Status != rental.StatusCancelled {
			t.Errorf("status = %s", r.Status)
		}
	})
	t.Run("CancelRental/requires_open_rental", func(t *testing.T) {
		_, err := s.CancelRental(ctx, a, d1.ID)
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	t.Run("CancelRental/refunds_paid_payment", func(t *testing.T) {
		d2, _ := s.PlaceRental(ctx, a, inDays(10), inDays(11), []RequestItem{{g.ID, 1}})
		advance(t, s, d2.ID, rental.StatusApproved)
		if _, err := s.PayRental(ctx, a, d2.ID, "cash"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.CancelRental(ctx, a, d2.ID); err != nil {
			t.Fatal(err)
		}
		p, _ := s.Payments.ByRental(ctx, d2.ID)
		if p.Status != payment.StatusRefunded {
			t.Errorf("payment status = %s", p.Status)
		}
	})
}

func TestChangeEmailSync(t *testing.T) {
	s := newSyncs(t)
	a := mkActor(t, s, "a@x.id", user.RoleCustomer)
	mkActor(t, s, "taken@x.id", user.RoleCustomer)
	t1, _, _ := s.Sessions.Start(ctx, a.ID, time.Hour)
	t2, _, _ := s.Sessions.Start(ctx, a.ID, time.Hour)
	live := func(tok string) bool { _, err := s.Sessions.Resolve(ctx, tok); return err == nil }
	t.Run("ChangeEmail/requires_current_password_and_keeps_sessions", func(t *testing.T) {
		_, err := s.ChangeEmail(ctx, a, "new@x.id", "salah-banget")
		testutil.WantErr(t, err, apperr.ErrInvalid)
		if !live(t1) || !live(t2) {
			t.Error("sessions must survive a failed change")
		}
	})
	t.Run("ChangeEmail/requires_unique_email_and_keeps_sessions", func(t *testing.T) {
		_, err := s.ChangeEmail(ctx, a, "taken@x.id", "password123")
		testutil.WantErr(t, err, apperr.ErrConflict)
		if !live(t1) || !live(t2) {
			t.Error("sessions must survive a failed change")
		}
	})
	t.Run("ChangeEmail/ok_signs_out_every_device", func(t *testing.T) {
		u, err := s.ChangeEmail(ctx, a, "new@x.id", "password123")
		testutil.WantErr(t, err, nil)
		if u.Email != "new@x.id" {
			t.Errorf("email = %s", u.Email)
		}
		if live(t1) || live(t2) {
			t.Error("every session must be closed after the change")
		}
	})
	t.Run("ChangeEmail/login_works_with_new_email_only", func(t *testing.T) {
		_, _, _, err := s.Login(ctx, "a@x.id", "password123")
		testutil.WantErr(t, err, apperr.ErrUnauthorized)
		_, _, _, err = s.Login(ctx, "new@x.id", "password123")
		testutil.WantErr(t, err, nil)
	})
}

func TestReviewSyncs(t *testing.T) {
	s := newSyncs(t)
	a := mkActor(t, s, "a@x.id", user.RoleCustomer)
	b := mkActor(t, s, "b@x.id", user.RoleCustomer)
	admin := mkActor(t, s, "adm@x.id", user.RoleAdmin)
	g := mkGear(t, s, 5)
	t.Run("PostReview/requires_returned_rental", func(t *testing.T) {
		_, err := s.PostReview(ctx, a, g.ID, 5, "bagus")
		testutil.WantErr(t, err, apperr.ErrForbidden)
	})
	d, _ := s.PlaceRental(ctx, a, inDays(5), inDays(6), []RequestItem{{g.ID, 1}})
	advance(t, s, d.ID, rental.StatusApproved, rental.StatusPickedUp, rental.StatusReturned)
	var id int64
	t.Run("PostReview/ok_after_return", func(t *testing.T) {
		r, err := s.PostReview(ctx, a, g.ID, 5, "bagus")
		testutil.WantErr(t, err, nil)
		id = r.ID
	})
	t.Run("PostReview/requires_existing_gear", func(t *testing.T) {
		_, err := s.PostReview(ctx, a, 9999, 5, "x")
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
	t.Run("PostReview/requires_one_review_per_gear", func(t *testing.T) {
		_, err := s.PostReview(ctx, a, g.ID, 4, "lagi")
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	t.Run("DeleteReview/requires_owner_or_admin", func(t *testing.T) {
		testutil.WantErr(t, s.DeleteReview(ctx, b, id), apperr.ErrForbidden)
	})
	t.Run("DeleteReview/ok_admin", func(t *testing.T) {
		testutil.WantErr(t, s.DeleteReview(ctx, admin, id), nil)
	})
	t.Run("DeleteReview/requires_existing_review", func(t *testing.T) {
		testutil.WantErr(t, s.DeleteReview(ctx, admin, id), apperr.ErrNotFound)
	})
}

func TestReviewImageSyncs(t *testing.T) {
	s := newSyncs(t)
	a := mkActor(t, s, "a@x.id", user.RoleCustomer)
	b := mkActor(t, s, "b@x.id", user.RoleCustomer)
	admin := mkActor(t, s, "adm@x.id", user.RoleAdmin)
	g := mkGear(t, s, 5)
	d, _ := s.PlaceRental(ctx, a, inDays(5), inDays(6), []RequestItem{{g.ID, 1}})
	advance(t, s, d.ID, rental.StatusApproved, rental.StatusPickedUp, rental.StatusReturned)
	rv, err := s.PostReview(ctx, a, g.ID, 5, "bagus")
	if err != nil {
		t.Fatal(err)
	}
	png := []byte("\x89PNG\r\n\x1a\nfoto")
	var first, second int64
	t.Run("AddReviewImage/requires_author", func(t *testing.T) {
		_, err := s.AddReviewImage(ctx, b, rv.ID, "image/png", png)
		testutil.WantErr(t, err, apperr.ErrForbidden)
	})
	t.Run("AddReviewImage/requires_author_even_for_admin", func(t *testing.T) {
		_, err := s.AddReviewImage(ctx, admin, rv.ID, "image/png", png)
		testutil.WantErr(t, err, apperr.ErrForbidden)
	})
	t.Run("AddReviewImage/requires_existing_review", func(t *testing.T) {
		_, err := s.AddReviewImage(ctx, a, 9999, "image/png", png)
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
	t.Run("AddReviewImage/ok_author", func(t *testing.T) {
		m, err := s.AddReviewImage(ctx, a, rv.ID, "image/png", png)
		testutil.WantErr(t, err, nil)
		first = m.ID
		m, err = s.AddReviewImage(ctx, a, rv.ID, "image/png", png)
		testutil.WantErr(t, err, nil)
		second = m.ID
	})
	t.Run("DeleteReviewImage/requires_author_or_admin", func(t *testing.T) {
		testutil.WantErr(t, s.DeleteReviewImage(ctx, b, rv.ID, first), apperr.ErrForbidden)
	})
	t.Run("DeleteReviewImage/ok_author", func(t *testing.T) {
		testutil.WantErr(t, s.DeleteReviewImage(ctx, a, rv.ID, first), nil)
	})
	t.Run("DeleteReviewImage/ok_admin", func(t *testing.T) {
		testutil.WantErr(t, s.DeleteReviewImage(ctx, admin, rv.ID, second), nil)
	})
	t.Run("DeleteReviewImage/requires_existing_photo", func(t *testing.T) {
		testutil.WantErr(t, s.DeleteReviewImage(ctx, admin, rv.ID, second), apperr.ErrNotFound)
	})
	t.Run("DeleteReviewImage/requires_existing_review", func(t *testing.T) {
		testutil.WantErr(t, s.DeleteReviewImage(ctx, admin, 9999, first), apperr.ErrNotFound)
	})
}

func TestReviewImageWindow(t *testing.T) {
	s, pool := newSyncsPool(t)
	a := mkActor(t, s, "a@x.id", user.RoleCustomer)
	g := mkGear(t, s, 5)
	d, _ := s.PlaceRental(ctx, a, inDays(5), inDays(6), []RequestItem{{g.ID, 1}})
	advance(t, s, d.ID, rental.StatusApproved, rental.StatusPickedUp, rental.StatusReturned)
	rv, err := s.PostReview(ctx, a, g.ID, 5, "bagus")
	if err != nil {
		t.Fatal(err)
	}
	png := []byte("\x89PNG\r\n\x1a\nfoto")
	var photo int64
	t.Run("AddReviewImage/ok_right_after_sending", func(t *testing.T) {
		m, err := s.AddReviewImage(ctx, a, rv.ID, "image/png", png)
		testutil.WantErr(t, err, nil)
		photo = m.ID
	})
	if _, err := pool.Exec(ctx, `UPDATE reviews SET created_at = now() - interval '1 hour' WHERE id = $1`, rv.ID); err != nil {
		t.Fatal(err)
	}
	t.Run("AddReviewImage/requires_review_still_being_sent_409", func(t *testing.T) {
		_, err := s.AddReviewImage(ctx, a, rv.ID, "image/png", png)
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	t.Run("DeleteReviewImage/still_ok_on_older_review", func(t *testing.T) {
		testutil.WantErr(t, s.DeleteReviewImage(ctx, a, rv.ID, photo), nil)
	})
}

func TestPlaceReservation(t *testing.T) {
	s := newSyncs(t)
	a := mkActor(t, s, "a@x.id", user.RoleCustomer)
	g := mkGear(t, s, 5)
	one := []RequestItem{{g.ID, 1}}
	t.Run("PlaceReservation/ok_stores_pickup_and_notes", func(t *testing.T) {
		d, err := s.PlaceReservation(ctx, a, inDays(5), inDays(6), one, rental.Booking{PickupTime: "10:00", Notes: "Ambil sore"})
		testutil.WantErr(t, err, nil)
		if d.PickupTime != "10:00" || d.Notes != "Ambil sore" || d.Status != rental.StatusPending {
			t.Errorf("unexpected reservation %+v", d)
		}
	})
	t.Run("PlaceReservation/requires_pickup_inside_opening_hours", func(t *testing.T) {
		_, err := s.PlaceReservation(ctx, a, inDays(5), inDays(6), one, rental.Booking{PickupTime: "23:00"})
		testutil.WantErr(t, err, apperr.ErrInvalid)
	})
	t.Run("PlaceReservation/holds_stock_before_approval", func(t *testing.T) {
		left, err := s.Availability(ctx, g.ID, inDays(5), inDays(6))
		testutil.WantErr(t, err, nil)
		if left != 4 {
			t.Errorf("left = %d, want 4", left)
		}
	})
}

func TestQRISPayment(t *testing.T) {
	s := newSyncs(t)
	a := mkActor(t, s, "a@x.id", user.RoleCustomer)
	b := mkActor(t, s, "b@x.id", user.RoleCustomer)
	g := mkGear(t, s, 5)
	d, _ := s.PlaceRental(ctx, a, inDays(5), inDays(6), []RequestItem{{g.ID, 1}})
	advance(t, s, d.ID, rental.StatusApproved)

	var first payment.Payment
	t.Run("PayRental/qris_requires_renter", func(t *testing.T) {
		_, err := s.PayRental(ctx, b, d.ID, payment.MethodQRIS)
		testutil.WantErr(t, err, apperr.ErrForbidden)
	})
	t.Run("PayRental/qris_creates_pending_payment_with_exact_amount", func(t *testing.T) {
		p, err := s.PayRental(ctx, a, d.ID, payment.MethodQRIS)
		testutil.WantErr(t, err, nil)
		first = p
		want := fmt.Sprintf("54%02d%d", len(fmt.Sprint(d.TotalPrice)), d.TotalPrice)
		if p.Status != payment.StatusPending || p.Method != payment.MethodQRIS || p.Amount != d.TotalPrice ||
			!qris.Valid(p.QrisPayload) || !strings.Contains(p.QrisPayload, want) {
			t.Errorf("unexpected payment %+v", p)
		}
	})
	t.Run("PayRental/qris_is_idempotent", func(t *testing.T) {
		p, err := s.PayRental(ctx, a, d.ID, payment.MethodQRIS)
		testutil.WantErr(t, err, nil)
		if p.ID != first.ID || p.QrisPayload != first.QrisPayload {
			t.Errorf("second call returned a different payment: %+v", p)
		}
	})
	t.Run("PayRental/other_method_conflicts_with_pending_qris", func(t *testing.T) {
		_, err := s.PayRental(ctx, a, d.ID, payment.MethodCash)
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	t.Run("PickupRental/requires_confirmed_qris", func(t *testing.T) {
		_, err := s.PickupRental(ctx, d.ID)
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	t.Run("ConfirmPayment/ok", func(t *testing.T) {
		p, err := s.ConfirmPayment(ctx, d.ID)
		testutil.WantErr(t, err, nil)
		if p.Status != payment.StatusPaid {
			t.Errorf("status = %s", p.Status)
		}
	})
	t.Run("ConfirmPayment/requires_pending_payment", func(t *testing.T) {
		_, err := s.ConfirmPayment(ctx, d.ID)
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	t.Run("PickupRental/ok_after_confirmation", func(t *testing.T) {
		_, err := s.PickupRental(ctx, d.ID)
		testutil.WantErr(t, err, nil)
	})

	// confirmation preconditions on other rentals
	d2, _ := s.PlaceRental(ctx, a, inDays(10), inDays(11), []RequestItem{{g.ID, 1}})
	t.Run("ConfirmPayment/requires_approved_rental", func(t *testing.T) {
		_, err := s.ConfirmPayment(ctx, d2.ID)
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	advance(t, s, d2.ID, rental.StatusApproved)
	t.Run("ConfirmPayment/requires_existing_payment", func(t *testing.T) {
		_, err := s.ConfirmPayment(ctx, d2.ID)
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
	if _, err := s.PayRental(ctx, a, d2.ID, payment.MethodCash); err != nil {
		t.Fatal(err)
	}
	t.Run("ConfirmPayment/requires_qris_method", func(t *testing.T) {
		_, err := s.ConfirmPayment(ctx, d2.ID)
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
}

func TestExpireUnpaidReservations(t *testing.T) {
	s := newSyncs(t)
	s.Rentals.WithPaymentWindow(time.Hour)
	a := mkActor(t, s, "a@x.id", user.RoleCustomer)
	g := mkGear(t, s, 5)
	place := func(from int, st ...string) rental.Detail {
		t.Helper()
		d, err := s.PlaceRental(ctx, a, inDays(from), inDays(from+1), []RequestItem{{g.ID, 1}})
		if err != nil {
			t.Fatal(err)
		}
		advance(t, s, d.ID, st...)
		return d
	}
	unpaid := place(5, rental.StatusApproved)
	qrisPending := place(10, rental.StatusApproved)
	if _, err := s.PayRental(ctx, a, qrisPending.ID, payment.MethodQRIS); err != nil {
		t.Fatal(err)
	}
	waiting := place(15) // still pending staff approval

	later := time.Now().Add(2 * time.Hour)
	t.Run("Expire/does_nothing_inside_window", func(t *testing.T) {
		n, err := s.ExpireUnpaidReservations(ctx, time.Now())
		testutil.WantErr(t, err, nil)
		if n != 0 {
			t.Errorf("cancelled = %d, want 0", n)
		}
	})
	t.Run("Expire/cancels_only_unpaid_approved_after_window", func(t *testing.T) {
		n, err := s.ExpireUnpaidReservations(ctx, later)
		testutil.WantErr(t, err, nil)
		if n != 1 {
			t.Errorf("cancelled = %d, want 1", n)
		}
		status := func(id int64) string {
			d, err := s.Rentals.Detail(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			return d.Status
		}
		if got := status(unpaid.ID); got != rental.StatusCancelled {
			t.Errorf("unpaid status = %s, want cancelled", got)
		}
		if got := status(qrisPending.ID); got != rental.StatusApproved {
			t.Errorf("qris-pending status = %s, want approved (staff settle it)", got)
		}
		if got := status(waiting.ID); got != rental.StatusPending {
			t.Errorf("waiting status = %s, want pending", got)
		}
	})
	t.Run("Expire/releases_stock", func(t *testing.T) {
		left, err := s.Availability(ctx, g.ID, inDays(5), inDays(6))
		testutil.WantErr(t, err, nil)
		if left != 5 {
			t.Errorf("left = %d, want 5", left)
		}
	})
	t.Run("Expire/is_idempotent", func(t *testing.T) {
		n, err := s.ExpireUnpaidReservations(ctx, later)
		testutil.WantErr(t, err, nil)
		if n != 0 {
			t.Errorf("cancelled = %d, want 0", n)
		}
	})
}
