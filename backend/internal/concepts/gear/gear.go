// Package gear is the Gear concept: rentable outdoor equipment with price and stock.
package gear

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"sewagear/internal/apperr"
)

type Service struct {
	pool *pgxpool.Pool
	q    *Queries
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool, q: New(pool)} }

type Input struct {
	CategoryID  int64
	Name        string
	Description string
	DailyPrice  int64
	Stock       int64
}

type Filter struct {
	CategoryID int64 // 0 = all
	Q          string
	Limit      int64
	Offset     int64
}

func (in Input) validate() error {
	switch {
	case strings.TrimSpace(in.Name) == "":
		return apperr.New(apperr.ErrInvalid, "name is required")
	case in.DailyPrice < 0:
		return apperr.New(apperr.ErrInvalid, "daily price must not be negative")
	case in.Stock < 0:
		return apperr.New(apperr.ErrInvalid, "stock must not be negative")
	}
	return nil
}

func (s *Service) Create(ctx context.Context, in Input) (Gear, error) {
	if err := in.validate(); err != nil {
		return Gear{}, err
	}
	g, err := s.q.CreateGear(ctx, CreateGearParams{
		CategoryID: in.CategoryID, Name: strings.TrimSpace(in.Name), Description: in.Description,
		DailyPrice: in.DailyPrice, Stock: in.Stock,
	})
	return g, apperr.FromDB(err)
}

// Get returns an active gear; archived gear is reported as not found.
func (s *Service) Get(ctx context.Context, id int64) (Gear, error) {
	g, err := s.q.GetGear(ctx, id)
	if err != nil {
		return Gear{}, apperr.FromDB(err)
	}
	if !g.Active {
		return Gear{}, apperr.New(apperr.ErrNotFound, "gear not found")
	}
	return g, nil
}

func (s *Service) List(ctx context.Context, f Filter) ([]Gear, error) {
	if err := apperr.CheckPage(f.Limit, f.Offset); err != nil {
		return nil, err
	}
	gs, err := s.q.ListGears(ctx, ListGearsParams{CategoryID: f.CategoryID, Q: f.Q, Lim: f.Limit, Off: f.Offset})
	return gs, apperr.FromDB(err)
}

func (s *Service) Update(ctx context.Context, id int64, in Input) (Gear, error) {
	if err := in.validate(); err != nil {
		return Gear{}, err
	}
	g, err := s.q.UpdateGear(ctx, UpdateGearParams{
		ID: id, CategoryID: in.CategoryID, Name: strings.TrimSpace(in.Name), Description: in.Description,
		DailyPrice: in.DailyPrice, Stock: in.Stock,
	})
	return g, apperr.FromDB(err)
}

// Archive soft-deletes gear so past rentals keep their references.
func (s *Service) Archive(ctx context.Context, id int64) error {
	_, err := s.q.ArchiveGear(ctx, id)
	return apperr.FromDB(err)
}

// ListByStatus lists gear for management screens; status is "active", "archived" or "all".
func (s *Service) ListByStatus(ctx context.Context, status string, limit, offset int64) ([]Gear, error) {
	if status != "active" && status != "archived" && status != "all" {
		return nil, apperr.New(apperr.ErrInvalid, "status must be active, archived or all")
	}
	if err := apperr.CheckPage(limit, offset); err != nil {
		return nil, err
	}
	gs, err := s.q.ListGearsByStatus(ctx, ListGearsByStatusParams{Status: status, Lim: limit, Off: offset})
	return gs, apperr.FromDB(err)
}

// Restore brings archived gear back into the catalog; only archived gear can be restored.
func (s *Service) Restore(ctx context.Context, id int64) error {
	_, err := s.q.RestoreGear(ctx, id)
	return apperr.FromDB(err)
}

// MaxImageBytes bounds a stored gear photo (the web app downsizes photos before upload).
const MaxImageBytes = 512 * 1024

func validImageType(t string) bool { return t == "image/jpeg" || t == "image/png" || t == "image/webp" }

// SetImage stores or replaces the single photo of an active gear and bumps image_version (cache buster).
func (s *Service) SetImage(ctx context.Context, id int64, contentType string, data []byte) (Gear, error) {
	if len(data) == 0 || len(data) > MaxImageBytes {
		return Gear{}, apperr.New(apperr.ErrInvalid, "image must be between 1 byte and 512 KiB")
	}
	if !validImageType(contentType) {
		return Gear{}, apperr.New(apperr.ErrInvalid, "image must be JPEG, PNG or WebP")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Gear{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	q := s.q.WithTx(tx)
	g, err := q.GetGear(ctx, id)
	if err != nil {
		return Gear{}, apperr.FromDB(err)
	}
	if !g.Active {
		return Gear{}, apperr.New(apperr.ErrNotFound, "gear not found")
	}
	if err := q.UpsertGearImage(ctx, UpsertGearImageParams{GearID: id, ContentType: contentType, Data: data}); err != nil {
		return Gear{}, apperr.FromDB(err)
	}
	g, err = q.BumpGearImageVersion(ctx, id)
	if err != nil {
		return Gear{}, apperr.FromDB(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Gear{}, err
	}
	return g, nil
}

// GetImage returns the photo of a gear (archived gear keeps its photo for the management screens).
func (s *Service) GetImage(ctx context.Context, id int64) (GearImage, error) {
	img, err := s.q.GetGearImage(ctx, id)
	return img, apperr.FromDB(err)
}

// RemoveImage deletes the photo; the gear falls back to the placeholder.
func (s *Service) RemoveImage(ctx context.Context, id int64) (Gear, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Gear{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	q := s.q.WithTx(tx)
	n, err := q.DeleteGearImage(ctx, id)
	if err != nil {
		return Gear{}, apperr.FromDB(err)
	}
	if n == 0 {
		return Gear{}, apperr.New(apperr.ErrNotFound, "no photo to remove")
	}
	g, err := q.ClearGearImageVersion(ctx, id)
	if err != nil {
		return Gear{}, apperr.FromDB(err)
	}
	return g, tx.Commit(ctx)
}
