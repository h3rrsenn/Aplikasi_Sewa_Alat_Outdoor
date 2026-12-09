package api

import (
	"net/http"
	"strings"

	"sewagear/internal/apperr"
	"sewagear/internal/concepts/rental"
	"sewagear/internal/syncs"
)

type rentalItemReq struct {
	GearID   int64 `json:"gear_id" validate:"required,gt=0"`
	Quantity int64 `json:"quantity" validate:"required,gte=1,lte=20"`
}
type rentalReq struct {
	StartDate string          `json:"start_date" validate:"required,datetime=2006-01-02"`
	EndDate   string          `json:"end_date" validate:"required,datetime=2006-01-02"`
	Items     []rentalItemReq `json:"items" validate:"required,min=1,max=20,dive"`

	// Reservation details (optional): pickup time inside warehouse hours, note for the warehouse.
	PickupTime string `json:"pickup_time" validate:"omitempty,datetime=15:04"`
	Notes      string `json:"notes" validate:"max=300"`
}
type payReq struct {
	Method string `json:"method" validate:"required,oneof=transfer ewallet cash qris"`
}

func (a *API) rentalID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return 0, false
	}
	return id, true
}

func (a *API) createRental(w http.ResponseWriter, r *http.Request) {
	var req rentalReq
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	start, _ := parseDate(req.StartDate) // format already validated
	end, _ := parseDate(req.EndDate)
	items := make([]syncs.RequestItem, 0, len(req.Items))
	for _, it := range req.Items {
		items = append(items, syncs.RequestItem{GearID: it.GearID, Quantity: it.Quantity})
	}
	d, err := a.S.PlaceReservation(r.Context(), actorOf(r), start, end, items, rental.Booking{PickupTime: req.PickupTime, Notes: strings.TrimSpace(req.Notes)})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (a *API) listRentals(w http.ResponseWriter, r *http.Request) {
	lim, off, err := pageParams(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	status := r.URL.Query().Get("status")
	if status != "" && !rental.ValidStatus(status) {
		writeErr(w, apperr.New(apperr.ErrInvalid, "unknown status filter"))
		return
	}
	rs, err := a.S.ListRentals(r.Context(), actorOf(r), status, lim, off)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rs)
}

func (a *API) getRental(w http.ResponseWriter, r *http.Request) {
	id, ok := a.rentalID(w, r)
	if !ok {
		return
	}
	d, err := a.S.GetRental(r.Context(), actorOf(r), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (a *API) cancelRental(w http.ResponseWriter, r *http.Request) {
	id, ok := a.rentalID(w, r)
	if !ok {
		return
	}
	res, err := a.S.CancelRental(r.Context(), actorOf(r), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) transition(to string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := a.rentalID(w, r)
		if !ok {
			return
		}
		res, err := a.S.Rentals.Transition(r.Context(), id, to)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}
}

func (a *API) approveRental(w http.ResponseWriter, r *http.Request) {
	a.transition(rental.StatusApproved)(w, r)
}
func (a *API) rejectRental(w http.ResponseWriter, r *http.Request) {
	a.transition(rental.StatusRejected)(w, r)
}
func (a *API) returnRental(w http.ResponseWriter, r *http.Request) {
	a.transition(rental.StatusReturned)(w, r)
}

func (a *API) pickupRental(w http.ResponseWriter, r *http.Request) {
	id, ok := a.rentalID(w, r)
	if !ok {
		return
	}
	res, err := a.S.PickupRental(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) payRental(w http.ResponseWriter, r *http.Request) {
	id, ok := a.rentalID(w, r)
	if !ok {
		return
	}
	var req payReq
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	p, err := a.S.PayRental(r.Context(), actorOf(r), id, req.Method)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

// confirmPayment lets staff mark a pending QRIS payment as paid once the money has arrived.
func (a *API) confirmPayment(w http.ResponseWriter, r *http.Request) {
	id, ok := a.rentalID(w, r)
	if !ok {
		return
	}
	p, err := a.S.ConfirmPayment(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (a *API) getPayment(w http.ResponseWriter, r *http.Request) {
	id, ok := a.rentalID(w, r)
	if !ok {
		return
	}
	p, err := a.S.GetPayment(r.Context(), actorOf(r), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}
