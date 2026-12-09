package api

import (
	"io"
	"net/http"

	"sewagear/internal/apperr"
	"sewagear/internal/concepts/user"
)

type emailReq struct {
	Email    string `json:"email" validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,max=128"`
}
type passwordReq struct {
	CurrentPassword string `json:"current_password" validate:"required,max=128"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=128"`
}

func (a *API) changeEmail(w http.ResponseWriter, r *http.Request) {
	var req emailReq
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	u, err := a.S.ChangeEmail(r.Context(), actorOf(r), req.Email, req.Password)
	if err != nil {
		writeErr(w, err)
		return
	}
	// All sessions of this user are closed, so this browser must sign in again with the new email.
	a.clearSessionCookie(w)
	writeJSON(w, http.StatusOK, toUserDTO(u))
}

func (a *API) changePassword(w http.ResponseWriter, r *http.Request) {
	var req passwordReq
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	token := ""
	if c, err := r.Cookie(cookieName); err == nil {
		token = c.Value
	}
	if err := a.S.ChangePassword(r.Context(), actorOf(r), req.CurrentPassword, req.NewPassword, token); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// putAvatar accepts the raw image bytes; the type is sniffed from the content, not trusted from headers.
func (a *API) putAvatar(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, user.MaxAvatarBytes+1))
	if err != nil || len(data) > user.MaxAvatarBytes {
		writeErr(w, apperr.New(apperr.ErrInvalid, "image must be at most 512 KiB"))
		return
	}
	u, err := a.S.Users.SetAvatar(r.Context(), actorOf(r).ID, http.DetectContentType(data), data)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserDTO(u))
}

func (a *API) getAvatar(w http.ResponseWriter, r *http.Request) {
	av, err := a.S.Users.GetAvatar(r.Context(), actorOf(r).ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", av.ContentType)
	w.Header().Set("Cache-Control", "private, max-age=3600") // URL carries ?v=<version>
	_, _ = w.Write(av.Data)
}

func (a *API) deleteAvatar(w http.ResponseWriter, r *http.Request) {
	u, err := a.S.Users.RemoveAvatar(r.Context(), actorOf(r).ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserDTO(u))
}
