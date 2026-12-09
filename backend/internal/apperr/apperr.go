// Package apperr holds the shared error kinds that every layer maps to HTTP statuses.
package apperr

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrInvalid      = errors.New("invalid input")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)

// Error carries a user-facing message and a kind that can be tested with errors.Is.
type Error struct {
	Kind error
	Msg  string
}

func (e *Error) Error() string { return e.Msg }
func (e *Error) Unwrap() error { return e.Kind }

func New(kind error, msg string) error { return &Error{Kind: kind, Msg: msg} }

// CheckPage validates pagination arguments shared by every list action.
func CheckPage(limit, offset int64) error {
	if limit < 1 || limit > 100 {
		return New(ErrInvalid, "limit must be between 1 and 100")
	}
	if offset < 0 {
		return New(ErrInvalid, "offset must be 0 or greater")
	}
	return nil
}

// FromDB translates pgx / PostgreSQL errors into application errors.
func FromDB(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return New(ErrNotFound, "resource not found")
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505":
			return New(ErrConflict, "resource already exists")
		case "23503":
			return New(ErrInvalid, "referenced resource does not exist")
		case "23514":
			return New(ErrInvalid, "value violates a constraint")
		}
	}
	return err
}
