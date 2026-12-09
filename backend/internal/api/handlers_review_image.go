package api

import (
	"fmt"
	"io"
	"net/http"

	"sewagear/internal/apperr"
	"sewagear/internal/concepts/review"
)

type reviewImageDTO struct {
	ID  int64  `json:"id"`
	URL string `json:"url"` // public, cacheable image URL
}

// reviewDTO is a review plus the URLs of its photos (always an array, empty when there are none).
type reviewDTO struct {
	review.Review
	Images []reviewImageDTO `json:"images"`
}

func toImageDTO(m review.ImageMeta) reviewImageDTO {
	return reviewImageDTO{ID: m.ID, URL: fmt.Sprintf("/api/v1/reviews/%d/images/%d", m.ReviewID, m.ID)}
}

func (a *API) toReviewDTOs(r *http.Request, rs []review.Review) ([]reviewDTO, error) {
	ids := make([]int64, 0, len(rs))
	for _, rv := range rs {
		ids = append(ids, rv.ID)
	}
	imgs, err := a.S.Reviews.ListImages(r.Context(), ids)
	if err != nil {
		return nil, err
	}
	out := make([]reviewDTO, 0, len(rs))
	for _, rv := range rs {
		d := reviewDTO{Review: rv, Images: []reviewImageDTO{}}
		for _, m := range imgs[rv.ID] {
			d.Images = append(d.Images, toImageDTO(m))
		}
		out = append(out, d)
	}
	return out, nil
}

// addReviewImage accepts the raw image bytes (like the avatar upload); the type is sniffed from the
// content, never trusted from headers.
func (a *API) addReviewImage(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, review.MaxImageBytes+1))
	if err != nil || len(data) > review.MaxImageBytes {
		writeErr(w, apperr.New(apperr.ErrInvalid, "photo must be at most 512 KiB"))
		return
	}
	m, err := a.S.AddReviewImage(r.Context(), actorOf(r), id, http.DetectContentType(data), data)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toImageDTO(m))
}

// getReviewImage is public: reviews are public, so their photos are too.
func (a *API) getReviewImage(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	imageID, err := parseID(chiParam(r, "imageId"))
	if err != nil {
		writeErr(w, err)
		return
	}
	img, err := a.S.Reviews.GetImage(r.Context(), id, imageID)
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", img.ContentType)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write(img.Data)
}

func (a *API) deleteReviewImage(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chiParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	imageID, err := parseID(chiParam(r, "imageId"))
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := a.S.DeleteReviewImage(r.Context(), actorOf(r), id, imageID); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
