// Package review is the Review concept: one rating + comment per user per gear,
// optionally with up to three photos.
package review

import (
	"context"
	"errors"
	"time"

	"sewagear/internal/apperr"
)

const (
	// MaxImagesPerReview is the number of photo slots on one review.
	MaxImagesPerReview = 3
	// MaxImageBytes bounds one stored photo (the web app downsizes to well under this).
	MaxImageBytes = 512 * 1024
)

type Service struct{ q *Queries }

func NewService(db DBTX) *Service { return &Service{q: New(db)} }

func (s *Service) Create(ctx context.Context, gearID, userID int64, authorName string, rating int64, comment string) (Review, error) {
	if rating < 1 || rating > 5 {
		return Review{}, apperr.New(apperr.ErrInvalid, "rating must be between 1 and 5")
	}
	r, err := s.q.CreateReview(ctx, CreateReviewParams{
		GearID: gearID, UserID: userID, AuthorName: authorName, Rating: rating, Comment: comment,
	})
	if e := apperr.FromDB(err); e != nil {
		if errors.Is(e, apperr.ErrConflict) {
			return Review{}, apperr.New(apperr.ErrConflict, "you already reviewed this gear")
		}
		return Review{}, e
	}
	return r, nil
}

func (s *Service) Get(ctx context.Context, id int64) (Review, error) {
	r, err := s.q.GetReview(ctx, id)
	return r, apperr.FromDB(err)
}

func (s *Service) ListByGear(ctx context.Context, gearID, limit, offset int64) ([]Review, error) {
	if err := apperr.CheckPage(limit, offset); err != nil {
		return nil, err
	}
	rs, err := s.q.ListReviewsByGear(ctx, ListReviewsByGearParams{GearID: gearID, Lim: limit, Off: offset})
	return rs, apperr.FromDB(err)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	_, err := s.q.DeleteReview(ctx, id)
	return apperr.FromDB(err)
}

// ---- photos ----

// ImageMeta describes one photo without its bytes.
type ImageMeta struct {
	ID          int64     `json:"id"`
	ReviewID    int64     `json:"review_id"`
	Position    int64     `json:"position"`
	ContentType string    `json:"content_type"`
	CreatedAt   time.Time `json:"created_at"`
}

// Image is a stored photo with its bytes.
type Image struct {
	ContentType string
	Data        []byte
}

func validImageType(t string) bool { return t == "image/jpeg" || t == "image/png" || t == "image/webp" }

// AddImage stores a photo in the lowest free slot of a review.
// It fails with ErrInvalid for a bad type/size and ErrConflict when all three slots are taken.
func (s *Service) AddImage(ctx context.Context, reviewID int64, contentType string, data []byte) (ImageMeta, error) {
	if len(data) == 0 || len(data) > MaxImageBytes {
		return ImageMeta{}, apperr.New(apperr.ErrInvalid, "photo must be between 1 byte and 512 KiB")
	}
	if !validImageType(contentType) {
		return ImageMeta{}, apperr.New(apperr.ErrInvalid, "photo must be JPEG, PNG or WebP")
	}
	used, err := s.q.ListReviewImages(ctx, []int64{reviewID})
	if err != nil {
		return ImageMeta{}, apperr.FromDB(err)
	}
	taken := map[int64]bool{}
	for _, u := range used {
		taken[u.Position] = true
	}
	slot := int64(0)
	for p := int64(1); p <= MaxImagesPerReview; p++ {
		if !taken[p] {
			slot = p
			break
		}
	}
	if slot == 0 {
		return ImageMeta{}, apperr.New(apperr.ErrConflict, "a review can have at most 3 photos")
	}
	row, err := s.q.AddReviewImage(ctx, AddReviewImageParams{ReviewID: reviewID, Position: slot, ContentType: contentType, Data: data})
	if e := apperr.FromDB(err); e != nil {
		if errors.Is(e, apperr.ErrConflict) { // two uploads raced for the same slot
			return ImageMeta{}, apperr.New(apperr.ErrConflict, "photo slot was just taken, please try again")
		}
		return ImageMeta{}, e
	}
	return ImageMeta{ID: row.ID, ReviewID: row.ReviewID, Position: row.Position, ContentType: row.ContentType, CreatedAt: row.CreatedAt}, nil
}

// ListImages returns the photos' metadata of many reviews, keyed by review id and ordered by slot.
func (s *Service) ListImages(ctx context.Context, reviewIDs []int64) (map[int64][]ImageMeta, error) {
	out := map[int64][]ImageMeta{}
	if len(reviewIDs) == 0 {
		return out, nil
	}
	rows, err := s.q.ListReviewImages(ctx, reviewIDs)
	if err != nil {
		return nil, apperr.FromDB(err)
	}
	for _, r := range rows {
		out[r.ReviewID] = append(out[r.ReviewID], ImageMeta{ID: r.ID, ReviewID: r.ReviewID, Position: r.Position, ContentType: r.ContentType, CreatedAt: r.CreatedAt})
	}
	return out, nil
}

// GetImage returns one photo of a review (the review id is part of the lookup, so ids cannot be mixed up).
func (s *Service) GetImage(ctx context.Context, reviewID, imageID int64) (Image, error) {
	row, err := s.q.GetReviewImage(ctx, GetReviewImageParams{ID: imageID, ReviewID: reviewID})
	if err != nil {
		return Image{}, apperr.FromDB(err)
	}
	return Image{ContentType: row.ContentType, Data: row.Data}, nil
}

// DeleteImage removes one photo; its slot becomes free for a new upload.
func (s *Service) DeleteImage(ctx context.Context, reviewID, imageID int64) error {
	n, err := s.q.DeleteReviewImage(ctx, DeleteReviewImageParams{ID: imageID, ReviewID: reviewID})
	if err != nil {
		return apperr.FromDB(err)
	}
	if n == 0 {
		return apperr.New(apperr.ErrNotFound, "photo not found")
	}
	return nil
}
