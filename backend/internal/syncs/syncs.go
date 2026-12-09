// Package syncs is the only place where concepts are combined.
// Each sync is one function; business rules that span concepts live here.
package syncs

import (
	"context"
	"errors"
	"fmt"
	"time"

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
)

const maxRentalDays = 30

type Syncs struct {
	Users      *user.Service
	Sessions   *session.Service
	Categories *category.Service
	Gears      *gear.Service
	Rentals    *rental.Service
	Payments   *payment.Service
	Reviews    *review.Service
	SessionTTL time.Duration

	// QRISStatic is the shop's static QRIS string (from the payment provider or bank). When empty,
	// QRIS payments use a sandbox payload that real apps will not accept.
	QRISStatic string
}

func invalid(msg string) error   { return apperr.New(apperr.ErrInvalid, msg) }
func conflict(msg string) error  { return apperr.New(apperr.ErrConflict, msg) }
func forbidden(msg string) error { return apperr.New(apperr.ErrForbidden, msg) }

// ---- Auth ----

// Register = User.Register + Session.Start
func (s *Syncs) Register(ctx context.Context, email, name, password string) (user.User, string, time.Time, error) {
	u, err := s.Users.Register(ctx, email, name, password)
	if err != nil {
		return user.User{}, "", time.Time{}, err
	}
	tok, exp, err := s.Sessions.Start(ctx, u.ID, s.SessionTTL)
	return u, tok, exp, err
}

// Login = User.Authenticate + Session.Start
func (s *Syncs) Login(ctx context.Context, email, password string) (user.User, string, time.Time, error) {
	u, err := s.Users.Authenticate(ctx, email, password)
	if err != nil {
		return user.User{}, "", time.Time{}, err
	}
	tok, exp, err := s.Sessions.Start(ctx, u.ID, s.SessionTTL)
	return u, tok, exp, err
}

// Authenticate = Session.Resolve + User.Get -> the acting user and role.
func (s *Syncs) Authenticate(ctx context.Context, token string) (auth.Actor, error) {
	id, err := s.Sessions.Resolve(ctx, token)
	if err != nil {
		return auth.Actor{}, err
	}
	u, err := s.Users.Get(ctx, id)
	if err != nil {
		return auth.Actor{}, apperr.New(apperr.ErrUnauthorized, "session expired or invalid")
	}
	return auth.Actor{ID: u.ID, Role: u.Role}, nil
}

// ChangeEmail = User.ChangeEmail + Session.EndAll: after the login email changes, every device
// (including the one that made the change) must sign in again with the new email.
// A failed change (wrong password, email taken) leaves all sessions untouched.
func (s *Syncs) ChangeEmail(ctx context.Context, actor auth.Actor, newEmail, password string) (user.User, error) {
	u, err := s.Users.ChangeEmail(ctx, actor.ID, newEmail, password)
	if err != nil {
		return user.User{}, err
	}
	if err := s.Sessions.EndAll(ctx, actor.ID); err != nil {
		return user.User{}, err
	}
	return u, nil
}

// ChangePassword = User.ChangePassword + Session.EndOthers: every other device is signed out.
func (s *Syncs) ChangePassword(ctx context.Context, actor auth.Actor, current, next, sessionToken string) error {
	if err := s.Users.ChangePassword(ctx, actor.ID, current, next); err != nil {
		return err
	}
	return s.Sessions.EndOthers(ctx, actor.ID, sessionToken)
}

// ---- Rentals ----

type RequestItem struct {
	GearID   int64
	Quantity int64
}

// Availability = Gear.Get + Rental.ReservedQuantity
func (s *Syncs) Availability(ctx context.Context, gearID int64, start, end time.Time) (int64, error) {
	if end.Before(start) {
		return 0, invalid("end date must not be before start date")
	}
	g, err := s.Gears.Get(ctx, gearID)
	if err != nil {
		return 0, err
	}
	reserved, err := s.Rentals.ReservedQuantity(ctx, g.ID, start, end)
	if err != nil {
		return 0, err
	}
	if left := g.Stock - reserved; left > 0 {
		return left, nil
	}
	return 0, nil
}

// PlaceRental places a reservation with default details (pickup 09:00, no notes).
func (s *Syncs) PlaceRental(ctx context.Context, actor auth.Actor, start, end time.Time, req []RequestItem) (rental.Detail, error) {
	return s.PlaceReservation(ctx, actor, start, end, req, rental.Booking{})
}

// PlaceReservation = Gear.Get (price snapshot) + Rental.ReservedQuantity (stock check) + Rental.CreateReservation.
// The reservation holds stock for its dates immediately (status pending), before staff approval and payment.
func (s *Syncs) PlaceReservation(ctx context.Context, actor auth.Actor, start, end time.Time, req []RequestItem, bk rental.Booking) (rental.Detail, error) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	switch {
	case start.Before(today):
		return rental.Detail{}, invalid("start date cannot be in the past")
	case end.Before(start):
		return rental.Detail{}, invalid("end date must not be before start date")
	case rental.Days(start, end) > maxRentalDays:
		return rental.Detail{}, invalid(fmt.Sprintf("a rental can last at most %d days", maxRentalDays))
	}
	qty := map[int64]int64{}
	var order []int64
	for _, it := range req { // merge duplicates, keep order
		if _, seen := qty[it.GearID]; !seen {
			order = append(order, it.GearID)
		}
		qty[it.GearID] += it.Quantity
	}
	items := make([]rental.Item, 0, len(order))
	for _, id := range order {
		g, err := s.Gears.Get(ctx, id)
		if err != nil {
			return rental.Detail{}, err
		}
		reserved, err := s.Rentals.ReservedQuantity(ctx, id, start, end)
		if err != nil {
			return rental.Detail{}, err
		}
		if g.Stock-reserved < qty[id] {
			return rental.Detail{}, conflict(fmt.Sprintf("not enough stock for %q on those dates", g.Name))
		}
		items = append(items, rental.Item{GearID: id, GearName: g.Name, Quantity: qty[id], UnitPrice: g.DailyPrice})
	}
	return s.Rentals.CreateReservation(ctx, actor.ID, start, end, items, bk)
}

// loadVisible returns a rental only to its owner or to staff.
func (s *Syncs) loadVisible(ctx context.Context, actor auth.Actor, id int64) (rental.Detail, error) {
	d, err := s.Rentals.Detail(ctx, id)
	if err != nil {
		return rental.Detail{}, err
	}
	if !actor.IsStaff() && d.CustomerID != actor.ID {
		return rental.Detail{}, forbidden("this rental belongs to another user")
	}
	return d, nil
}

func (s *Syncs) GetRental(ctx context.Context, actor auth.Actor, id int64) (rental.Detail, error) {
	return s.loadVisible(ctx, actor, id)
}

// ListRentals: staff see everything, customers only their own.
func (s *Syncs) ListRentals(ctx context.Context, actor auth.Actor, status string, limit, offset int64) ([]rental.Rental, error) {
	if actor.IsStaff() {
		return s.Rentals.List(ctx, status, limit, offset)
	}
	return s.Rentals.ListByCustomer(ctx, actor.ID, limit, offset)
}

// CancelRental = visibility check + Rental.Transition + Payment.Refund (when already paid)
func (s *Syncs) CancelRental(ctx context.Context, actor auth.Actor, id int64) (rental.Rental, error) {
	if _, err := s.loadVisible(ctx, actor, id); err != nil {
		return rental.Rental{}, err
	}
	r, err := s.Rentals.Transition(ctx, id, rental.StatusCancelled)
	if err != nil {
		return rental.Rental{}, err
	}
	if p, err := s.Payments.ByRental(ctx, id); err == nil && p.Status == payment.StatusPaid {
		if _, err := s.Payments.Refund(ctx, id); err != nil {
			return rental.Rental{}, err
		}
	}
	return r, nil
}

// PickupRental = Payment.ByRental (must be paid) + Rental.Transition
func (s *Syncs) PickupRental(ctx context.Context, id int64) (rental.Rental, error) {
	p, err := s.Payments.ByRental(ctx, id)
	if err != nil || p.Status != payment.StatusPaid {
		return rental.Rental{}, conflict("payment must be completed before pickup")
	}
	return s.Rentals.Transition(ctx, id, rental.StatusPickedUp)
}

// PayRental = visibility (owner only) + Rental status check + Payment.Record (+ Payment.MarkPaid).
// transfer / ewallet / cash are a sandbox: no external gateway is called and the payment is marked paid at once.
// qris creates a pending payment holding a dynamic QR payload for the exact total; it becomes paid
// when staff confirm that the money arrived (ConfirmPayment).
func (s *Syncs) PayRental(ctx context.Context, actor auth.Actor, id int64, method string) (payment.Payment, error) {
	d, err := s.Rentals.Detail(ctx, id)
	if err != nil {
		return payment.Payment{}, err
	}
	if d.CustomerID != actor.ID {
		return payment.Payment{}, forbidden("only the renter can pay for this rental")
	}
	if d.Status != rental.StatusApproved {
		return payment.Payment{}, conflict("rental must be approved before payment")
	}
	if method == payment.MethodQRIS {
		return s.startQRIS(ctx, id, d.TotalPrice)
	}
	if _, err := s.Payments.Record(ctx, id, d.TotalPrice, method); err != nil {
		return payment.Payment{}, err
	}
	return s.Payments.MarkPaid(ctx, id)
}

// startQRIS = Payment.ByRental (idempotent) + qris.Build + Payment.RecordQRIS.
// Asking again for the same pending QRIS payment returns it, so a page refresh never fails.
func (s *Syncs) startQRIS(ctx context.Context, id, amount int64) (payment.Payment, error) {
	existing, err := s.Payments.ByRental(ctx, id)
	switch {
	case err == nil:
		if existing.Method == payment.MethodQRIS && existing.Status == payment.StatusPending {
			return existing, nil
		}
		return payment.Payment{}, conflict("this rental already has a payment")
	case !errors.Is(err, apperr.ErrNotFound):
		return payment.Payment{}, err
	}
	payload, err := qris.Build(s.QRISStatic, amount)
	if err != nil {
		return payment.Payment{}, invalid("cannot build a QRIS code for this amount")
	}
	return s.Payments.RecordQRIS(ctx, id, amount, payload)
}

// ConfirmPayment = Rental status check + Payment.ByRental (must be a pending QRIS payment) + Payment.MarkPaid.
// Staff call it after seeing the money in the shop's QRIS account.
func (s *Syncs) ConfirmPayment(ctx context.Context, id int64) (payment.Payment, error) {
	d, err := s.Rentals.Detail(ctx, id)
	if err != nil {
		return payment.Payment{}, err
	}
	if d.Status != rental.StatusApproved {
		return payment.Payment{}, conflict("only an approved rental can have its payment confirmed")
	}
	p, err := s.Payments.ByRental(ctx, id)
	if err != nil {
		return payment.Payment{}, err
	}
	if p.Method != payment.MethodQRIS {
		return payment.Payment{}, conflict("only QRIS payments need manual confirmation")
	}
	return s.Payments.MarkPaid(ctx, id)
}

// ExpireUnpaidReservations = Rental.StaleApproved + Payment.ByRental + Rental.Transition.
// An approved reservation whose payment window has passed is cancelled so the stock is released.
// A reservation that already has a payment record (e.g. a QRIS code the customer may have paid)
// is left alone for staff to settle. Returns how many reservations were cancelled.
func (s *Syncs) ExpireUnpaidReservations(ctx context.Context, now time.Time) (int, error) {
	ids, err := s.Rentals.StaleApproved(ctx, now)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, id := range ids {
		_, perr := s.Payments.ByRental(ctx, id)
		if perr == nil {
			continue
		}
		if !errors.Is(perr, apperr.ErrNotFound) {
			return n, perr
		}
		if _, err := s.Rentals.Transition(ctx, id, rental.StatusCancelled); err != nil {
			if errors.Is(err, apperr.ErrConflict) {
				continue // status changed concurrently (e.g. cancelled by the customer)
			}
			return n, err
		}
		n++
	}
	return n, nil
}

// GetPayment = visibility check + Payment.ByRental
func (s *Syncs) GetPayment(ctx context.Context, actor auth.Actor, id int64) (payment.Payment, error) {
	if _, err := s.loadVisible(ctx, actor, id); err != nil {
		return payment.Payment{}, err
	}
	return s.Payments.ByRental(ctx, id)
}

// ---- Reviews ----

// PostReview = Rental.HasReturnedGear (must have rented it) + User.Get (name) + Review.Create
func (s *Syncs) PostReview(ctx context.Context, actor auth.Actor, gearID, rating int64, comment string) (review.Review, error) {
	if _, err := s.Gears.Get(ctx, gearID); err != nil {
		return review.Review{}, err
	}
	ok, err := s.Rentals.HasReturnedGear(ctx, actor.ID, gearID)
	if err != nil {
		return review.Review{}, err
	}
	if !ok {
		return review.Review{}, forbidden("you can only review gear you have rented and returned")
	}
	u, err := s.Users.Get(ctx, actor.ID)
	if err != nil {
		return review.Review{}, err
	}
	return s.Reviews.Create(ctx, gearID, actor.ID, u.Name, rating, comment)
}

// DeleteReview = Review.Get (ownership) + Review.Delete. Admins may delete any review.
func (s *Syncs) DeleteReview(ctx context.Context, actor auth.Actor, id int64) error {
	r, err := s.Reviews.Get(ctx, id)
	if err != nil {
		return err
	}
	if actor.Role != auth.Admin && r.UserID != actor.ID {
		return forbidden("you cannot delete this review")
	}
	return s.Reviews.Delete(ctx, id)
}

// ReviewPhotoWindow is how long after sending a review its photos may still be uploaded. The web app
// sends the review first and then uploads the picked photos, so a short window covers that; photos
// cannot be added to an older review.
const ReviewPhotoWindow = 5 * time.Minute

// AddReviewImage = Review.Get (ownership + age) + Review.AddImage. Only the author may attach photos,
// and only while the review is being sent (ReviewPhotoWindow); at most three per review (enforced by
// the review concept).
func (s *Syncs) AddReviewImage(ctx context.Context, actor auth.Actor, reviewID int64, contentType string, data []byte) (review.ImageMeta, error) {
	r, err := s.Reviews.Get(ctx, reviewID)
	if err != nil {
		return review.ImageMeta{}, err
	}
	if r.UserID != actor.ID {
		return review.ImageMeta{}, forbidden("you can only add photos to your own review")
	}
	if time.Since(r.CreatedAt) > ReviewPhotoWindow {
		return review.ImageMeta{}, conflict("photos can only be added while sending the review")
	}
	return s.Reviews.AddImage(ctx, reviewID, contentType, data)
}

// DeleteReviewImage = Review.Get (ownership) + Review.DeleteImage. Admins may remove any photo.
func (s *Syncs) DeleteReviewImage(ctx context.Context, actor auth.Actor, reviewID, imageID int64) error {
	r, err := s.Reviews.Get(ctx, reviewID)
	if err != nil {
		return err
	}
	if actor.Role != auth.Admin && r.UserID != actor.ID {
		return forbidden("you cannot delete this photo")
	}
	return s.Reviews.DeleteImage(ctx, reviewID, imageID)
}
