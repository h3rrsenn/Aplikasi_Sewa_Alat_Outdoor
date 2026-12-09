package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sewagear/internal/apperr"
	"sewagear/internal/auth"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
}

func TestRequireRole(t *testing.T) {
	h := requireRole(auth.Admin, auth.Staff)(okHandler())
	cases := []struct {
		name  string
		actor *auth.Actor
		want  int
	}{
		{"anonymous", nil, 401},
		{"customer", &auth.Actor{ID: 1, Role: auth.Customer}, 403},
		{"staff", &auth.Actor{ID: 2, Role: auth.Staff}, 204},
		{"admin", &auth.Actor{ID: 3, Role: auth.Admin}, 204},
	}
	for _, c := range cases {
		req := httptest.NewRequest("GET", "/", nil)
		if c.actor != nil {
			req = req.WithContext(auth.WithActor(req.Context(), *c.actor))
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s: got %d, want %d", c.name, rec.Code, c.want)
		}
	}
}

func TestAuthenticateWithoutCookieIs401(t *testing.T) {
	a := &API{}
	rec := httptest.NewRecorder()
	a.authenticate(okHandler()).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 401 {
		t.Errorf("got %d, want 401", rec.Code)
	}
}

func TestWriteErrMapping(t *testing.T) {
	cases := map[error]int{
		apperr.New(apperr.ErrInvalid, "x"):      400,
		apperr.New(apperr.ErrUnauthorized, "x"): 401,
		apperr.New(apperr.ErrForbidden, "x"):    403,
		apperr.New(apperr.ErrNotFound, "x"):     404,
		apperr.New(apperr.ErrConflict, "x"):     409,
		http.ErrAbortHandler:                    500,
	}
	for err, want := range cases {
		rec := httptest.NewRecorder()
		writeErr(rec, err)
		if rec.Code != want {
			t.Errorf("%v: got %d, want %d", err, rec.Code, want)
		}
		var body errBody
		if json.Unmarshal(rec.Body.Bytes(), &body) != nil || body.Error.Code == "" {
			t.Errorf("%v: error body not in the standard format", err)
		}
	}
}

func TestWriteErrHidesInternalDetails(t *testing.T) {
	rec := httptest.NewRecorder()
	writeErr(rec, http.ErrAbortHandler)
	if strings.Contains(rec.Body.String(), "abort") {
		t.Error("internal error text leaked to client")
	}
}

func TestDecodeValidation(t *testing.T) {
	try := func(body string) error {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/", strings.NewReader(body))
		var dst registerReq
		return decode(rec, req, &dst)
	}
	if err := try(`{"email":"a@b.id","name":"Budi","password":"12345678"}`); err != nil {
		t.Errorf("valid body rejected: %v", err)
	}
	bad := []string{
		`{"email":"nope","name":"Budi","password":"12345678"}`,
		`{"email":"a@b.id","name":"B","password":"12345678"}`,
		`{"email":"a@b.id","name":"Budi","password":"short"}`,
		`{"email":"a@b.id","name":"Budi","password":"12345678","role":"admin"}`, // unknown field
		`not json`,
	}
	for _, b := range bad {
		if try(b) == nil {
			t.Errorf("accepted invalid body %s", b)
		}
	}
}

func TestDecodeRejectsOversizedBody(t *testing.T) {
	big := `{"email":"a@b.id","name":"` + strings.Repeat("x", maxBody) + `","password":"12345678"}`
	rec := httptest.NewRecorder()
	var dst registerReq
	if decode(rec, httptest.NewRequest("POST", "/", strings.NewReader(big)), &dst) == nil {
		t.Error("oversized body accepted")
	}
}

func TestPageParams(t *testing.T) {
	good, _ := httptest.NewRequest("GET", "/?limit=50&offset=10", nil), 0
	if l, o, err := pageParams(good); err != nil || l != 50 || o != 10 {
		t.Errorf("got %d %d %v", l, o, err)
	}
	for _, q := range []string{"limit=0", "limit=101", "limit=abc", "offset=-1"} {
		if _, _, err := pageParams(httptest.NewRequest("GET", "/?"+q, nil)); err == nil {
			t.Errorf("accepted %s", q)
		}
	}
}

func TestParseIDAndDate(t *testing.T) {
	if _, err := parseID("0"); err == nil {
		t.Error("id 0 accepted")
	}
	if _, err := parseID("12abc"); err == nil {
		t.Error("garbage id accepted")
	}
	if id, err := parseID("42"); err != nil || id != 42 {
		t.Error("valid id rejected")
	}
	if _, err := parseDate("2026-13-40"); err == nil {
		t.Error("bad date accepted")
	}
}

func TestLimiter(t *testing.T) {
	l := newLimiter(2, time.Minute)
	if !l.allow("ip") || !l.allow("ip") {
		t.Fatal("first two requests must pass")
	}
	if l.allow("ip") {
		t.Error("third request must be limited")
	}
	if !l.allow("other") {
		t.Error("limits must be per key")
	}
}
