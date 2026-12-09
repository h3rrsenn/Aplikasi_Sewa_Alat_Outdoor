// Package api is the thin HTTP layer: decode + validate, authenticate/authorize,
// call a sync or a concept action, map the result to HTTP. No SQL and no business rules here.
package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"sewagear/internal/auth"
	"sewagear/internal/syncs"
)

type Options struct {
	CookieSecure      bool
	SameSite          http.SameSite
	FrontendOrigin    string
	AuthRatePerMin    int // login/register per IP (default 10)
	WriteRatePerMin   int // mutating requests per IP (default 60)
	GeneralRatePerMin int // all requests per IP (default 300)
}

type API struct {
	S            *syncs.Syncs
	Opt          Options
	authLimit    *limiter
	writeLimit   *limiter
	generalLimit *limiter
}

func orDefault(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}

func New(s *syncs.Syncs, opt Options) *API {
	return &API{
		S: s, Opt: opt,
		authLimit:    newLimiter(orDefault(opt.AuthRatePerMin, 10), time.Minute),
		writeLimit:   newLimiter(orDefault(opt.WriteRatePerMin, 60), time.Minute),
		generalLimit: newLimiter(orDefault(opt.GeneralRatePerMin, 300), time.Minute),
	}
}

func (a *API) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer, middleware.Logger, a.securityHeaders)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{a.Opt.FrontendOrigin},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })

	staff := requireRole(auth.Admin, auth.Staff)
	admin := requireRole(auth.Admin)
	customer := requireRole(auth.Customer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(limit(a.generalLimit, nil), limit(a.writeLimit, isWrite), a.originCheck)

		// --- public ---
		r.With(a.rateLimit).Post("/auth/register", a.register)
		r.With(a.rateLimit).Post("/auth/login", a.login)
		r.Post("/auth/logout", a.logout)
		r.Get("/categories", a.listCategories)
		r.Get("/gears", a.listGears)
		r.Get("/gears/{id}", a.getGear)
		r.Get("/gears/{id}/image", a.getGearImage)
		r.Get("/gears/{id}/availability", a.gearAvailability)
		r.Get("/gears/{id}/reviews", a.listReviews)
		r.Get("/reviews/{id}/images/{imageId}", a.getReviewImage)

		// --- authenticated ---
		r.Group(func(r chi.Router) {
			r.Use(a.authenticate)
			r.Get("/auth/me", a.me)
			r.Patch("/users/me", a.updateProfile)
			r.With(a.rateLimit).Patch("/users/me/email", a.changeEmail)
			r.With(a.rateLimit).Put("/users/me/password", a.changePassword)
			r.Get("/users/me/avatar", a.getAvatar)
			r.Put("/users/me/avatar", a.putAvatar)
			r.Delete("/users/me/avatar", a.deleteAvatar)

			r.With(staff).Post("/categories", a.createCategory)
			r.With(staff).Put("/categories/{id}", a.updateCategory)
			r.With(admin).Delete("/categories/{id}", a.deleteCategory)

			r.With(staff).Post("/gears", a.createGear)
			r.With(staff).Put("/gears/{id}", a.updateGear)
			r.With(staff).Put("/gears/{id}/image", a.putGearImage)
			r.With(staff).Delete("/gears/{id}/image", a.deleteGearImage)
			r.With(admin).Delete("/gears/{id}", a.deleteGear)
			r.With(staff).Get("/admin/gears", a.listGearsAdmin)
			r.With(admin).Post("/gears/{id}/restore", a.restoreGear)

			r.With(customer).Post("/gears/{id}/reviews", a.createReview)
			r.Delete("/reviews/{id}", a.deleteReview) // owner or admin, checked in sync
			// review photos: only the author may add (checked in sync); author or admin may delete
			r.With(customer).Post("/reviews/{id}/images", a.addReviewImage)
			r.Delete("/reviews/{id}/images/{imageId}", a.deleteReviewImage)

			r.With(customer).Post("/rentals", a.createRental)
			r.Get("/rentals", a.listRentals)
			r.Get("/rentals/{id}", a.getRental)
			r.Post("/rentals/{id}/cancel", a.cancelRental) // owner or staff, checked in sync
			r.With(staff).Post("/rentals/{id}/approve", a.approveRental)
			r.With(staff).Post("/rentals/{id}/reject", a.rejectRental)
			r.With(staff).Post("/rentals/{id}/pickup", a.pickupRental)
			r.With(staff).Post("/rentals/{id}/return", a.returnRental)
			r.With(customer).Post("/rentals/{id}/payment", a.payRental)
			r.With(staff).Post("/rentals/{id}/payment/confirm", a.confirmPayment)
			r.Get("/rentals/{id}/payment", a.getPayment)

			r.With(admin).Get("/users", a.listUsers)
		})
	})
	return r
}
