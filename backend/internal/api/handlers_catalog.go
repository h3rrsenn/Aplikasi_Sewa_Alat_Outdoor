package api

import (
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"sewagear/internal/apperr"
	"sewagear/internal/concepts/gear"
)

func chiParam(r *http.Request, k string) string { return chi.URLParam(r, k) }

type categoryReq struct {
	Name        string `json:"name" validate:"required,min=2,max=60"`
	Description string `json:"description" validate:"max=500"`
}
type gearReq struct {
	CategoryID  int64  `json:"category_id" validate:"required,gt=0"`
	Name        string `json:"name" validate:"required,min=2,max=120"`
	Description string `json:"description" validate:"max=2000"`
	DailyPrice  int64  `json:"daily_price" validate:"gte=0,lte=100000000"`
	Stock       int64  `json:"stock" validate:"gte=0,lte=10000"`
}
type reviewReq struct {
	Rating  int64  `json:"rating" validate:"required,gte=1,lte=5"`
	Comment string `json:"comment" validate:"max=1000"`
}

func (r gearReq) input() gear.Input {
	return gear.Input{CategoryID: r.CategoryID, Name: r.Name, Description: r.Description, DailyPrice: r.DailyPrice, Stock: r.Stock}
}

// ---- categories ----

func (a *API) listCategories(w http.ResponseWriter, r *http.Request) {
	cs, err := a.S.Categories.List(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

func (a *API) createCategory(w http.ResponseWriter, r *http.Request) {
	var req categoryReq
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	c, err := a.S.Categories.Create(r.Context(), req.Name, req.Description)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (a *API) updateCategory(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req categoryReq
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	c, err := a.S.Categories.Update(r.Context(), id, req.Name, req.Description)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (a *API) deleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := a.S.Categories.Delete(r.Context(), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- gears ----

func (a *API) listGears(w http.ResponseWriter, r *http.Request) {
	lim, off, err := pageParams(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var cat int64
	if v := r.URL.Query().Get("category_id"); v != "" {
		if cat, err = parseID(v); err != nil {
			writeErr(w, err)
			return
		}
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > 100 {
		writeErr(w, apperr.New(apperr.ErrInvalid, "q must be at most 100 characters"))
		return
	}
	gs, err := a.S.Gears.List(r.Context(), gear.Filter{CategoryID: cat, Q: q, Limit: lim, Offset: off})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, gs)
}

func (a *API) getGear(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	g, err := a.S.Gears.Get(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

// putGearImage accepts the raw image bytes (like the avatar upload); the type is sniffed from the
// content, never trusted from headers. Staff and admin only.
func (a *API) putGearImage(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, gear.MaxImageBytes+1))
	if err != nil || len(data) > gear.MaxImageBytes {
		writeErr(w, apperr.New(apperr.ErrInvalid, "image must be at most 512 KiB"))
		return
	}
	g, err := a.S.Gears.SetImage(r.Context(), id, http.DetectContentType(data), data)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

// getGearImage is public (the catalog shows it); the URL carries ?v=<image_version> for caching.
func (a *API) getGearImage(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	img, err := a.S.Gears.GetImage(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", img.ContentType)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write(img.Data)
}

func (a *API) deleteGearImage(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	g, err := a.S.Gears.RemoveImage(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (a *API) gearAvailability(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	start, err := parseDate(r.URL.Query().Get("start"))
	if err != nil {
		writeErr(w, err)
		return
	}
	end, err := parseDate(r.URL.Query().Get("end"))
	if err != nil {
		writeErr(w, err)
		return
	}
	n, err := a.S.Availability(r.Context(), id, start, end)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"gear_id": id, "available": n})
}

func (a *API) createGear(w http.ResponseWriter, r *http.Request) {
	var req gearReq
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	g, err := a.S.Gears.Create(r.Context(), req.input())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (a *API) updateGear(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req gearReq
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	g, err := a.S.Gears.Update(r.Context(), id, req.input())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (a *API) deleteGear(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := a.S.Gears.Archive(r.Context(), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- reviews ----

func (a *API) listReviews(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	lim, off, err := pageParams(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	rs, err := a.S.Reviews.ListByGear(r.Context(), id, lim, off)
	if err != nil {
		writeErr(w, err)
		return
	}
	out, err := a.toReviewDTOs(r, rs)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) createReview(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req reviewReq
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	rv, err := a.S.PostReview(r.Context(), actorOf(r), id, req.Rating, req.Comment)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, reviewDTO{Review: rv, Images: []reviewImageDTO{}})
}

func (a *API) deleteReview(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := a.S.DeleteReview(r.Context(), actorOf(r), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// listGearsAdmin lists gear for the management screen, including archived items.
func (a *API) listGearsAdmin(w http.ResponseWriter, r *http.Request) {
	lim, off, err := pageParams(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "active"
	}
	gs, err := a.S.Gears.ListByStatus(r.Context(), status, lim, off)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, gs)
}

func (a *API) restoreGear(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := a.S.Gears.Restore(r.Context(), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
