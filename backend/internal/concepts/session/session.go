// Package session is the Session concept: opaque server-side login sessions.
// Only a SHA-256 hash of the token is stored, so a database leak does not leak live sessions.
package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"sewagear/internal/apperr"
)

type Service struct{ q *Queries }

func NewService(db DBTX) *Service { return &Service{q: New(db)} }

func hash(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// Start opens a session for userID and returns the raw token (shown only once).
func (s *Service) Start(ctx context.Context, userID int64, ttl time.Duration) (string, time.Time, error) {
	if ttl <= 0 {
		return "", time.Time{}, apperr.New(apperr.ErrInvalid, "session ttl must be positive")
	}
	_ = s.q.DeleteExpiredSessionsForUser(ctx, userID) // housekeeping
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	exp := time.Now().Add(ttl)
	_, err := s.q.CreateSession(ctx, CreateSessionParams{TokenHash: hash(token), UserID: userID, ExpiresAt: exp})
	return token, exp, apperr.FromDB(err)
}

// Resolve returns the user id that owns a live session token.
func (s *Service) Resolve(ctx context.Context, token string) (int64, error) {
	row, err := s.q.GetActiveSession(ctx, hash(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, apperr.New(apperr.ErrUnauthorized, "session expired or invalid")
	}
	if err != nil {
		return 0, err
	}
	return row.UserID, nil
}

// End closes a session; ending an unknown session is a not-found error.
func (s *Service) End(ctx context.Context, token string) error {
	n, err := s.q.DeleteSession(ctx, hash(token))
	if err != nil {
		return err
	}
	if n == 0 {
		return apperr.New(apperr.ErrNotFound, "session not found")
	}
	return nil
}

// EndOthers closes every session of a user except the one identified by keepToken.
func (s *Service) EndOthers(ctx context.Context, userID int64, keepToken string) error {
	if keepToken == "" {
		return apperr.New(apperr.ErrInvalid, "current session token is required")
	}
	return apperr.FromDB(s.q.DeleteOtherSessions(ctx, DeleteOtherSessionsParams{UserID: userID, KeepHash: hash(keepToken)}))
}

// EndAll closes every session of a user (all devices, including the caller's).
func (s *Service) EndAll(ctx context.Context, userID int64) error {
	return apperr.FromDB(s.q.DeleteAllSessions(ctx, userID))
}
