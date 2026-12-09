package api

import (
	"net"
	"net/http"
	"slices"
	"sync"
	"time"

	"sewagear/internal/apperr"
	"sewagear/internal/auth"
)

// authenticate resolves the session cookie into an actor stored in the request context.
func (a *API) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil || c.Value == "" {
			writeErr(w, apperr.New(apperr.ErrUnauthorized, "login required"))
			return
		}
		actor, err := a.S.Authenticate(r.Context(), c.Value)
		if err != nil {
			writeErr(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithActor(r.Context(), actor)))
	})
}

// requireRole allows only the listed roles. It must run after authenticate.
func requireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, ok := auth.FromContext(r.Context())
			if !ok {
				writeErr(w, apperr.New(apperr.ErrUnauthorized, "login required"))
				return
			}
			if !slices.Contains(roles, actor.Role) {
				writeErr(w, apperr.New(apperr.ErrForbidden, "your role is not allowed to do this"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func actorOf(r *http.Request) auth.Actor {
	a, _ := auth.FromContext(r.Context())
	return a
}

// securityHeaders sets defensive headers on every response (the API only serves JSON)
// and caps every request body.
func (a *API) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("Permissions-Policy", "geolocation=(), camera=(), microphone=()")
		h.Set("Cache-Control", "no-store")
		if a.Opt.CookieSecure {
			h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		}
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		}
		next.ServeHTTP(w, r)
	})
}

func isSafeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}

// originCheck is the CSRF defence for cookie sessions, on top of SameSite: a state-changing
// request whose Origin (or Sec-Fetch-Site) says it came from another site is rejected.
func (a *API) originCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isSafeMethod(r.Method) {
			origin := r.Header.Get("Origin")
			crossSite := r.Header.Get("Sec-Fetch-Site") == "cross-site"
			if (origin != "" && origin != a.Opt.FrontendOrigin) || (origin == "" && crossSite) {
				writeErr(w, apperr.New(apperr.ErrForbidden, "cross-site request blocked"))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// limiter is a small in-memory sliding-window limiter.
type limiter struct {
	mu     sync.Mutex
	hits   map[string][]time.Time
	max    int
	window time.Duration
}

func newLimiter(max int, window time.Duration) *limiter {
	return &limiter{hits: map[string][]time.Time{}, max: max, window: window}
}

func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if len(l.hits) > 5000 { // sweep stale keys so memory stays bounded
		for k, ts := range l.hits {
			if len(ts) == 0 || now.Sub(ts[len(ts)-1]) > l.window {
				delete(l.hits, k)
			}
		}
	}
	recent := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if now.Sub(t) < l.window {
			recent = append(recent, t)
		}
	}
	if len(recent) >= l.max {
		l.hits[key] = recent
		return false
	}
	l.hits[key] = append(recent, now)
	return true
}

func clientIP(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

func tooMany(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "60")
	writeJSON(w, http.StatusTooManyRequests, map[string]any{
		"error": map[string]string{"code": "rate_limited", "message": "too many requests, try again later"},
	})
}

// limit applies l to requests selected by when (nil = all requests).
func limit(l *limiter, when func(*http.Request) bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if (when == nil || when(r)) && !l.allow(clientIP(r)) {
				tooMany(w)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func isWrite(r *http.Request) bool { return !isSafeMethod(r.Method) }

// rateLimit is the strict limiter for credential endpoints (login, register).
func (a *API) rateLimit(next http.Handler) http.Handler { return limit(a.authLimit, nil)(next) }
