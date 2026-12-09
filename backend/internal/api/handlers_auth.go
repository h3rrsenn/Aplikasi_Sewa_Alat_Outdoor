package api

import (
	"fmt"
	"net/http"
	"time"

	"sewagear/internal/concepts/user"
)

const cookieName = "sg_session"

type registerReq struct {
	Email    string `json:"email" validate:"required,email,max=254"`
	Name     string `json:"name" validate:"required,min=2,max=80"`
	Password string `json:"password" validate:"required,min=8,max=128"`
}
type loginReq struct {
	Email    string `json:"email" validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,max=128"`
}
type profileReq struct {
	Name string `json:"name" validate:"required,min=2,max=80"`
}

type userDTO struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	AvatarURL string    `json:"avatar_url"` // empty when the user has no picture
}

func toUserDTO(u user.User) userDTO {
	d := userDTO{ID: u.ID, Email: u.Email, Name: u.Name, Role: u.Role, CreatedAt: u.CreatedAt}
	if u.AvatarVersion > 0 {
		d.AvatarURL = fmt.Sprintf("/api/v1/users/me/avatar?v=%d", u.AvatarVersion)
	}
	return d
}

func (a *API) setSession(w http.ResponseWriter, token string, exp time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", Expires: exp,
		HttpOnly: true, Secure: a.Opt.CookieSecure, SameSite: a.Opt.SameSite,
	})
}

func (a *API) register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	u, tok, exp, err := a.S.Register(r.Context(), req.Email, req.Name, req.Password)
	if err != nil {
		writeErr(w, err)
		return
	}
	a.setSession(w, tok, exp)
	writeJSON(w, http.StatusCreated, toUserDTO(u))
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	u, tok, exp, err := a.S.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		writeErr(w, err)
		return
	}
	a.setSession(w, tok, exp)
	writeJSON(w, http.StatusOK, toUserDTO(u))
}

func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		_ = a.S.Sessions.End(r.Context(), c.Value)
	}
	a.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// clearSessionCookie tells the browser to drop the session cookie.
func (a *API) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: a.Opt.CookieSecure, SameSite: a.Opt.SameSite})
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	u, err := a.S.Users.Get(r.Context(), actorOf(r).ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserDTO(u))
}

func (a *API) updateProfile(w http.ResponseWriter, r *http.Request) {
	var req profileReq
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	u, err := a.S.Users.Rename(r.Context(), actorOf(r).ID, req.Name)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserDTO(u))
}

func (a *API) listUsers(w http.ResponseWriter, r *http.Request) {
	lim, off, err := pageParams(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	us, err := a.S.Users.List(r.Context(), lim, off)
	if err != nil {
		writeErr(w, err)
		return
	}
	out := make([]userDTO, 0, len(us))
	for _, u := range us {
		out = append(out, toUserDTO(u))
	}
	writeJSON(w, http.StatusOK, out)
}
