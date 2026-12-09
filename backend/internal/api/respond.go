package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"

	"sewagear/internal/apperr"
)

var validate = validator.New(validator.WithRequiredStructEnabled())

const maxBody = 1 << 20 // 1 MiB

type errBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	status, code, msg := http.StatusInternalServerError, "internal_error", "internal server error"
	var ae *apperr.Error
	known := errors.As(err, &ae)
	switch {
	case errors.Is(err, apperr.ErrInvalid):
		status, code = http.StatusBadRequest, "invalid_input"
	case errors.Is(err, apperr.ErrUnauthorized):
		status, code = http.StatusUnauthorized, "unauthorized"
	case errors.Is(err, apperr.ErrForbidden):
		status, code = http.StatusForbidden, "forbidden"
	case errors.Is(err, apperr.ErrNotFound):
		status, code = http.StatusNotFound, "not_found"
	case errors.Is(err, apperr.ErrConflict):
		status, code = http.StatusConflict, "conflict"
	}
	if status == http.StatusInternalServerError {
		slog.Error("request failed", "err", err)
	} else if known {
		msg = ae.Msg
	}
	var b errBody
	b.Error.Code, b.Error.Message = code, msg
	writeJSON(w, status, b)
}

// decode reads a size-limited JSON body, rejects unknown fields and validates struct tags.
func decode(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return apperr.New(apperr.ErrInvalid, "malformed or oversized JSON body")
	}
	if err := validate.Struct(dst); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) && len(ve) > 0 {
			return apperr.New(apperr.ErrInvalid, strings.ToLower(ve[0].Field())+" failed rule '"+ve[0].Tag()+"'")
		}
		return apperr.New(apperr.ErrInvalid, "validation failed")
	}
	return nil
}

func parseID(s string) (int64, error) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id <= 0 {
		return 0, apperr.New(apperr.ErrInvalid, "id must be a positive integer")
	}
	return id, nil
}

func parseDate(s string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, apperr.New(apperr.ErrInvalid, "date must use format YYYY-MM-DD")
	}
	return t, nil
}

// pageParams validates ?limit (1..100, default 20) and ?offset (>=0).
func pageParams(r *http.Request) (limit, offset int64, err error) {
	limit, offset = 20, 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if limit, err = strconv.ParseInt(v, 10, 64); err != nil || limit < 1 || limit > 100 {
			return 0, 0, apperr.New(apperr.ErrInvalid, "limit must be between 1 and 100")
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if offset, err = strconv.ParseInt(v, 10, 64); err != nil || offset < 0 {
			return 0, 0, apperr.New(apperr.ErrInvalid, "offset must be 0 or greater")
		}
	}
	return limit, offset, nil
}
