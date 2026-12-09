// Package category is the Category concept: groups of gear (tents, bags, ...).
package category

import (
	"context"
	"errors"
	"strings"

	"sewagear/internal/apperr"
)

type Service struct{ q *Queries }

func NewService(db DBTX) *Service { return &Service{q: New(db)} }

func (s *Service) Create(ctx context.Context, name, description string) (Category, error) {
	if name = strings.TrimSpace(name); name == "" {
		return Category{}, apperr.New(apperr.ErrInvalid, "name is required")
	}
	c, err := s.q.CreateCategory(ctx, CreateCategoryParams{Name: name, Description: description})
	return c, apperr.FromDB(err)
}

func (s *Service) Get(ctx context.Context, id int64) (Category, error) {
	c, err := s.q.GetCategory(ctx, id)
	return c, apperr.FromDB(err)
}

func (s *Service) List(ctx context.Context) ([]Category, error) {
	cs, err := s.q.ListCategories(ctx)
	return cs, apperr.FromDB(err)
}

func (s *Service) Update(ctx context.Context, id int64, name, description string) (Category, error) {
	if name = strings.TrimSpace(name); name == "" {
		return Category{}, apperr.New(apperr.ErrInvalid, "name is required")
	}
	c, err := s.q.UpdateCategory(ctx, UpdateCategoryParams{ID: id, Name: name, Description: description})
	return c, apperr.FromDB(err)
}

// Delete fails with a conflict while gear still references the category (FK).
func (s *Service) Delete(ctx context.Context, id int64) error {
	_, err := s.q.DeleteCategory(ctx, id)
	e := apperr.FromDB(err)
	if errors.Is(e, apperr.ErrInvalid) {
		return apperr.New(apperr.ErrConflict, "category still has gear; move or archive it first")
	}
	return e
}
