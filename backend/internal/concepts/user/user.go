// Package user is the User concept: registered accounts, credentials and roles.
package user

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sewagear/internal/apperr"
)

const (
	RoleAdmin    = "admin"
	RoleStaff    = "staff"
	RoleCustomer = "customer"
)

func ValidRole(r string) bool { return r == RoleAdmin || r == RoleStaff || r == RoleCustomer }

type Service struct {
	pool *pgxpool.Pool
	q    *Queries
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool, q: New(pool)} }

// Register creates a customer account with an argon2id password hash.
func (s *Service) Register(ctx context.Context, email, name, password string) (User, error) {
	email, name = strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(name)
	if email == "" || !strings.Contains(email, "@") {
		return User{}, apperr.New(apperr.ErrInvalid, "a valid email is required")
	}
	if name == "" {
		return User{}, apperr.New(apperr.ErrInvalid, "name is required")
	}
	if len(password) < 8 {
		return User{}, apperr.New(apperr.ErrInvalid, "password must be at least 8 characters")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return User{}, err
	}
	u, err := s.q.CreateUser(ctx, CreateUserParams{
		Email: email, Name: name,
		PasswordHash: hash, Role: RoleCustomer,
	})
	if err != nil {
		if e := apperr.FromDB(err); errors.Is(e, apperr.ErrConflict) {
			return User{}, apperr.New(apperr.ErrConflict, "email is already registered")
		}
		return User{}, apperr.FromDB(err)
	}
	return u, nil
}

// Authenticate verifies credentials. The error is identical for unknown email and wrong password.
func (s *Service) Authenticate(ctx context.Context, email, password string) (User, error) {
	bad := apperr.New(apperr.ErrUnauthorized, "invalid email or password")
	u, err := s.q.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if errors.Is(err, pgx.ErrNoRows) {
		_ = VerifyPassword(password, "$argon2id$v=19$m=65536,t=1,p=4$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA") // equalise timing
		return User{}, bad
	}
	if err != nil {
		return User{}, err
	}
	if !VerifyPassword(password, u.PasswordHash) {
		return User{}, bad
	}
	return u, nil
}

func (s *Service) Get(ctx context.Context, id int64) (User, error) {
	u, err := s.q.GetUserByID(ctx, id)
	return u, apperr.FromDB(err)
}

func (s *Service) GetByEmail(ctx context.Context, email string) (User, error) {
	u, err := s.q.GetUserByEmail(ctx, strings.ToLower(email))
	return u, apperr.FromDB(err)
}

func (s *Service) List(ctx context.Context, limit, offset int64) ([]User, error) {
	if err := apperr.CheckPage(limit, offset); err != nil {
		return nil, err
	}
	us, err := s.q.ListUsers(ctx, ListUsersParams{Lim: limit, Off: offset})
	return us, apperr.FromDB(err)
}

func (s *Service) ChangeRole(ctx context.Context, id int64, role string) (User, error) {
	if !ValidRole(role) {
		return User{}, apperr.New(apperr.ErrInvalid, "unknown role")
	}
	u, err := s.q.UpdateUserRole(ctx, UpdateUserRoleParams{ID: id, Role: role})
	return u, apperr.FromDB(err)
}

func (s *Service) Rename(ctx context.Context, id int64, name string) (User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return User{}, apperr.New(apperr.ErrInvalid, "name is required")
	}
	u, err := s.q.UpdateUserName(ctx, UpdateUserNameParams{ID: id, Name: name})
	return u, apperr.FromDB(err)
}

// ---- profile: email, password, avatar ----

func badCurrentPassword() error {
	return apperr.New(apperr.ErrInvalid, "current password is incorrect")
}

// ChangeEmail replaces the login email; it requires the current password.
func (s *Service) ChangeEmail(ctx context.Context, id int64, newEmail, currentPassword string) (User, error) {
	newEmail = strings.ToLower(strings.TrimSpace(newEmail))
	if newEmail == "" || !strings.Contains(newEmail, "@") {
		return User{}, apperr.New(apperr.ErrInvalid, "a valid email is required")
	}
	u, err := s.q.GetUserByID(ctx, id)
	if err != nil {
		return User{}, apperr.FromDB(err)
	}
	if !VerifyPassword(currentPassword, u.PasswordHash) {
		return User{}, badCurrentPassword()
	}
	upd, err := s.q.UpdateUserEmail(ctx, UpdateUserEmailParams{ID: id, Email: newEmail})
	if e := apperr.FromDB(err); e != nil {
		if errors.Is(e, apperr.ErrConflict) {
			return User{}, apperr.New(apperr.ErrConflict, "email is already registered")
		}
		return User{}, e
	}
	return upd, nil
}

// ChangePassword stores a new argon2id hash; it requires the current password.
func (s *Service) ChangePassword(ctx context.Context, id int64, current, next string) error {
	if len(next) < 8 {
		return apperr.New(apperr.ErrInvalid, "new password must be at least 8 characters")
	}
	if next == current {
		return apperr.New(apperr.ErrInvalid, "new password must differ from the current one")
	}
	u, err := s.q.GetUserByID(ctx, id)
	if err != nil {
		return apperr.FromDB(err)
	}
	if !VerifyPassword(current, u.PasswordHash) {
		return badCurrentPassword()
	}
	hash, err := HashPassword(next)
	if err != nil {
		return err
	}
	_, err = s.q.UpdateUserPassword(ctx, UpdateUserPasswordParams{ID: id, PasswordHash: hash})
	return apperr.FromDB(err)
}

// MaxAvatarBytes bounds a stored profile picture (the web app sends ~30 KB, 256x256 JPEG).
const MaxAvatarBytes = 512 * 1024

func validImageType(t string) bool { return t == "image/jpeg" || t == "image/png" || t == "image/webp" }

// SetAvatar stores or replaces the user's profile picture and bumps avatar_version (cache buster).
func (s *Service) SetAvatar(ctx context.Context, id int64, contentType string, data []byte) (User, error) {
	if len(data) == 0 || len(data) > MaxAvatarBytes {
		return User{}, apperr.New(apperr.ErrInvalid, "image must be between 1 byte and 512 KiB")
	}
	if !validImageType(contentType) {
		return User{}, apperr.New(apperr.ErrInvalid, "image must be JPEG, PNG or WebP")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	q := s.q.WithTx(tx)
	if _, err := q.GetUserByID(ctx, id); err != nil {
		return User{}, apperr.FromDB(err)
	}
	if err := q.UpsertAvatar(ctx, UpsertAvatarParams{UserID: id, ContentType: contentType, Data: data}); err != nil {
		return User{}, apperr.FromDB(err)
	}
	u, err := q.BumpAvatarVersion(ctx, id)
	if err != nil {
		return User{}, apperr.FromDB(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return User{}, err
	}
	return u, nil
}

func (s *Service) GetAvatar(ctx context.Context, id int64) (Avatar, error) {
	a, err := s.q.GetAvatar(ctx, id)
	return a, apperr.FromDB(err)
}

// RemoveAvatar deletes the picture; the user falls back to initials.
func (s *Service) RemoveAvatar(ctx context.Context, id int64) (User, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	q := s.q.WithTx(tx)
	n, err := q.DeleteAvatar(ctx, id)
	if err != nil {
		return User{}, apperr.FromDB(err)
	}
	if n == 0 {
		return User{}, apperr.New(apperr.ErrNotFound, "no profile picture to remove")
	}
	u, err := q.ClearAvatarVersion(ctx, id)
	if err != nil {
		return User{}, apperr.FromDB(err)
	}
	return u, tx.Commit(ctx)
}
