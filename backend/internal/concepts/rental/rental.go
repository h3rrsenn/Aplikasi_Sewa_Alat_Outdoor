// Package rental is the Rental concept: a booking of gear for a date range and its lifecycle.
// Lifecycle: pending -> approved -> picked_up -> returned (or rejected / cancelled).
package rental

import (
	"context"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sewagear/internal/apperr"
)

const (
	StatusPending   = "pending"
	StatusApproved  = "approved"
	StatusRejected  = "rejected"
	StatusPickedUp  = "picked_up"
	StatusReturned  = "returned"
	StatusCancelled = "cancelled"
)

var transitions = map[string][]string{
	StatusPending:  {StatusApproved, StatusRejected, StatusCancelled},
	StatusApproved: {StatusPickedUp, StatusCancelled},
	StatusPickedUp: {StatusReturned},
}

func ValidStatus(s string) bool {
	switch s {
	case StatusPending, StatusApproved, StatusRejected, StatusPickedUp, StatusReturned, StatusCancelled:
		return true
	}
	return false
}

func CanTransition(from, to string) bool {
	for _, t := range transitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

const (
	// DefaultPickupTime is used when a reservation does not name a collection time.
	DefaultPickupTime = "09:00"

	// Warehouse opening hours; a reservation can only be collected inside them (HH:MM, zero padded).
	OpenTime  = "08:00"
	CloseTime = "17:00"

	// MaxNotesLen is the longest note (in characters) a customer can leave for the warehouse.
	MaxNotesLen = 300

	// DefaultPaymentWindow is how long an approved reservation is held while waiting for payment.
	DefaultPaymentWindow = 24 * time.Hour
)

// ValidPickupTime reports whether t is a zero-padded HH:MM time inside the warehouse opening hours.
func ValidPickupTime(t string) bool {
	if _, err := time.Parse("15:04", t); err != nil || len(t) != 5 {
		return false
	}
	return t >= OpenTime && t <= CloseTime // fixed-width strings compare correctly
}

// Booking holds the reservation details chosen by the customer besides dates and items.
type Booking struct {
	PickupTime string // HH:MM, defaults to DefaultPickupTime
	Notes      string // optional, at most MaxNotesLen characters
}

// Item is one line of a booking; prices are snapshotted at booking time.
type Item struct {
	GearID    int64
	GearName  string
	Quantity  int64
	UnitPrice int64
}

// Days counts rental days inclusively (same start and end date = 1 day).
func Days(start, end time.Time) int64 {
	return int64(end.Sub(start).Hours()/24+0.5) + 1
}

func Total(start, end time.Time, items []Item) int64 {
	var perDay int64
	for _, it := range items {
		perDay += it.UnitPrice * it.Quantity
	}
	return perDay * Days(start, end)
}

// Detail is a rental together with its items. PaymentDueAt is only set while the reservation is
// approved and waiting for payment; after that moment the reservation is cancelled automatically.
type Detail struct {
	Rental
	Items        []RentalItem `json:"items"`
	PaymentDueAt *time.Time   `json:"payment_due_at,omitempty"`
}

type Service struct {
	pool          *pgxpool.Pool
	q             *Queries
	paymentWindow time.Duration
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, q: New(pool), paymentWindow: DefaultPaymentWindow}
}

// WithPaymentWindow sets how long an approved reservation waits for payment (values <= 0 keep the default).
func (s *Service) WithPaymentWindow(d time.Duration) *Service {
	if d > 0 {
		s.paymentWindow = d
	}
	return s
}

// PaymentWindow is how long an approved reservation is held while unpaid.
func (s *Service) PaymentWindow() time.Duration { return s.paymentWindow }

// Create stores a rental with default reservation details; see CreateReservation.
func (s *Service) Create(ctx context.Context, customerID int64, start, end time.Time, items []Item) (Detail, error) {
	return s.CreateReservation(ctx, customerID, start, end, items, Booking{})
}

// CreateReservation stores a rental, its items and the reservation details atomically with status "pending".
func (s *Service) CreateReservation(ctx context.Context, customerID int64, start, end time.Time, items []Item, bk Booking) (Detail, error) {
	if bk.PickupTime == "" {
		bk.PickupTime = DefaultPickupTime
	}
	if !ValidPickupTime(bk.PickupTime) {
		return Detail{}, apperr.New(apperr.ErrInvalid, "pickup time must be HH:MM between "+OpenTime+" and "+CloseTime)
	}
	if utf8.RuneCountInString(bk.Notes) > MaxNotesLen {
		return Detail{}, apperr.New(apperr.ErrInvalid, "notes must be at most 300 characters")
	}
	if end.Before(start) {
		return Detail{}, apperr.New(apperr.ErrInvalid, "end date must not be before start date")
	}
	if len(items) == 0 {
		return Detail{}, apperr.New(apperr.ErrInvalid, "at least one item is required")
	}
	for _, it := range items {
		if it.Quantity <= 0 || it.UnitPrice < 0 {
			return Detail{}, apperr.New(apperr.ErrInvalid, "item quantity must be positive and price not negative")
		}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Detail{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	q := s.q.WithTx(tx)

	r, err := q.CreateRental(ctx, CreateRentalParams{
		CustomerID: customerID, StartDate: start, EndDate: end, TotalPrice: Total(start, end, items),
		PickupTime: bk.PickupTime, Notes: bk.Notes,
	})
	if err != nil {
		return Detail{}, apperr.FromDB(err)
	}
	d := Detail{Rental: r, Items: make([]RentalItem, 0, len(items))}
	for _, it := range items {
		ri, err := q.AddRentalItem(ctx, AddRentalItemParams{
			RentalID: r.ID, GearID: it.GearID, GearName: it.GearName, Quantity: it.Quantity, UnitPrice: it.UnitPrice,
		})
		if err != nil {
			return Detail{}, apperr.FromDB(err)
		}
		d.Items = append(d.Items, ri)
	}
	if err := tx.Commit(ctx); err != nil {
		return Detail{}, err
	}
	return d, nil
}

func (s *Service) Detail(ctx context.Context, id int64) (Detail, error) {
	r, err := s.q.GetRental(ctx, id)
	if err != nil {
		return Detail{}, apperr.FromDB(err)
	}
	items, err := s.q.ListRentalItems(ctx, id)
	if err != nil {
		return Detail{}, apperr.FromDB(err)
	}
	d := Detail{Rental: r, Items: items}
	if r.Status == StatusApproved {
		due := r.StatusChangedAt.Add(s.paymentWindow)
		d.PaymentDueAt = &due
	}
	return d, nil
}

func (s *Service) ListByCustomer(ctx context.Context, customerID, limit, offset int64) ([]Rental, error) {
	if err := apperr.CheckPage(limit, offset); err != nil {
		return nil, err
	}
	rs, err := s.q.ListRentalsByCustomer(ctx, ListRentalsByCustomerParams{CustomerID: customerID, Lim: limit, Off: offset})
	return rs, apperr.FromDB(err)
}

func (s *Service) List(ctx context.Context, status string, limit, offset int64) ([]Rental, error) {
	if status != "" && !ValidStatus(status) {
		return nil, apperr.New(apperr.ErrInvalid, "unknown status filter")
	}
	if err := apperr.CheckPage(limit, offset); err != nil {
		return nil, err
	}
	rs, err := s.q.ListRentals(ctx, ListRentalsParams{Status: status, Lim: limit, Off: offset})
	return rs, apperr.FromDB(err)
}

// Transition moves a rental along its lifecycle; illegal moves are conflicts.
func (s *Service) Transition(ctx context.Context, id int64, to string) (Rental, error) {
	cur, err := s.q.GetRental(ctx, id)
	if err != nil {
		return Rental{}, apperr.FromDB(err)
	}
	if !CanTransition(cur.Status, to) {
		return Rental{}, apperr.New(apperr.ErrConflict, "cannot change rental from "+cur.Status+" to "+to)
	}
	r, err := s.q.TransitionRental(ctx, TransitionRentalParams{ID: id, FromStatus: cur.Status, ToStatus: to})
	if errors.Is(err, pgx.ErrNoRows) {
		return Rental{}, apperr.New(apperr.ErrConflict, "rental status changed concurrently, please retry")
	}
	return r, apperr.FromDB(err)
}

// StaleApproved lists approved reservations whose payment window has passed (oldest first).
// The caller decides, per rental, whether to cancel it (see syncs.ExpireUnpaidReservations).
func (s *Service) StaleApproved(ctx context.Context, now time.Time) ([]int64, error) {
	ids, err := s.q.ListStaleApproved(ctx, now.Add(-s.paymentWindow))
	return ids, apperr.FromDB(err)
}

// ReservedQuantity is how many units of a gear are held by open rentals overlapping [start,end].
func (s *Service) ReservedQuantity(ctx context.Context, gearID int64, start, end time.Time) (int64, error) {
	if end.Before(start) {
		return 0, apperr.New(apperr.ErrInvalid, "end date must not be before start date")
	}
	n, err := s.q.ReservedQuantity(ctx, ReservedQuantityParams{GearID: gearID, StartDate: start, EndDate: end})
	return n, apperr.FromDB(err)
}

func (s *Service) HasReturnedGear(ctx context.Context, customerID, gearID int64) (bool, error) {
	if customerID <= 0 || gearID <= 0 {
		return false, apperr.New(apperr.ErrInvalid, "customer and gear ids must be positive")
	}
	ok, err := s.q.HasReturnedGear(ctx, HasReturnedGearParams{CustomerID: customerID, GearID: gearID})
	return ok, apperr.FromDB(err)
}
