package review

import (
	"context"
	"testing"

	"sewagear/internal/apperr"
	"sewagear/internal/testutil"
)

var ctx = context.Background()

func TestCreate(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	u, g := testutil.User(t, pool), testutil.Gear(t, pool, 1)
	tests := []struct {
		name   string
		gear   int64
		rating int64
		want   error
	}{
		{"Create/requires_rating_at_least_1", g, 0, apperr.ErrInvalid},
		{"Create/requires_rating_at_most_5", g, 6, apperr.ErrInvalid},
		{"Create/requires_existing_gear", 9999, 5, apperr.ErrInvalid},
		{"Create/ok", g, 5, nil},
		{"Create/requires_one_review_per_user_and_gear", g, 4, apperr.ErrConflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Create(ctx, tc.gear, u, "Budi", tc.rating, "mantap")
			testutil.WantErr(t, err, tc.want)
		})
	}
}

func TestGetAndDelete(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	u, g := testutil.User(t, pool), testutil.Gear(t, pool, 1)
	r, _ := svc.Create(ctx, g, u, "Budi", 5, "ok")
	t.Run("Get/ok", func(t *testing.T) {
		got, err := svc.Get(ctx, r.ID)
		testutil.WantErr(t, err, nil)
		if got.AuthorName != "Budi" {
			t.Errorf("author = %s", got.AuthorName)
		}
	})
	t.Run("Get/requires_existing_id", func(t *testing.T) {
		_, err := svc.Get(ctx, 9999)
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
	t.Run("Delete/ok", func(t *testing.T) { testutil.WantErr(t, svc.Delete(ctx, r.ID), nil) })
	t.Run("Delete/requires_existing_id", func(t *testing.T) { testutil.WantErr(t, svc.Delete(ctx, r.ID), apperr.ErrNotFound) })
}

func TestListByGear(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	g, other := testutil.Gear(t, pool, 1), testutil.Gear(t, pool, 1)
	for i := 0; i < 3; i++ {
		_, _ = svc.Create(ctx, g, testutil.User(t, pool), "N", 5, "c")
	}
	tests := []struct {
		name    string
		gear    int64
		limit   int64
		wantLen int
		want    error
	}{
		{"ListByGear/ok", g, 10, 3, nil},
		{"ListByGear/ok_pagination", g, 2, 2, nil},
		{"ListByGear/ok_empty_for_other_gear", other, 10, 0, nil},
		{"ListByGear/requires_limit_in_range", g, 0, 0, apperr.ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rs, err := svc.ListByGear(ctx, tc.gear, tc.limit, 0)
			testutil.WantErr(t, err, tc.want)
			if err == nil && len(rs) != tc.wantLen {
				t.Errorf("got %d, want %d", len(rs), tc.wantLen)
			}
		})
	}
}

func TestImages(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	g := testutil.Gear(t, pool, 1)
	r, _ := svc.Create(ctx, g, testutil.User(t, pool), "Budi", 5, "ok")
	other, _ := svc.Create(ctx, g, testutil.User(t, pool), "Sari", 4, "ok")
	png := []byte("\x89PNG\r\n\x1a\nfoto")
	var ids []int64

	t.Run("AddImage/requires_image_type", func(t *testing.T) {
		_, err := svc.AddImage(ctx, r.ID, "text/plain", []byte("halo"))
		testutil.WantErr(t, err, apperr.ErrInvalid)
	})
	t.Run("AddImage/requires_non_empty_data", func(t *testing.T) {
		_, err := svc.AddImage(ctx, r.ID, "image/png", nil)
		testutil.WantErr(t, err, apperr.ErrInvalid)
	})
	t.Run("AddImage/requires_max_512_KiB", func(t *testing.T) {
		_, err := svc.AddImage(ctx, r.ID, "image/png", make([]byte, MaxImageBytes+1))
		testutil.WantErr(t, err, apperr.ErrInvalid)
	})
	t.Run("AddImage/requires_existing_review", func(t *testing.T) {
		_, err := svc.AddImage(ctx, 9999, "image/png", png)
		testutil.WantErr(t, err, apperr.ErrInvalid)
	})
	t.Run("AddImage/ok_fills_slots_1_to_3", func(t *testing.T) {
		for want := int64(1); want <= MaxImagesPerReview; want++ {
			m, err := svc.AddImage(ctx, r.ID, "image/png", png)
			testutil.WantErr(t, err, nil)
			if m.Position != want || m.ReviewID != r.ID {
				t.Fatalf("got slot %d for review %d, want slot %d for review %d", m.Position, m.ReviewID, want, r.ID)
			}
			ids = append(ids, m.ID)
		}
	})
	t.Run("AddImage/requires_at_most_3_photos", func(t *testing.T) {
		_, err := svc.AddImage(ctx, r.ID, "image/png", png)
		testutil.WantErr(t, err, apperr.ErrConflict)
	})
	t.Run("ListImages/ok_ordered_and_scoped_per_review", func(t *testing.T) {
		got, err := svc.ListImages(ctx, []int64{r.ID, other.ID})
		testutil.WantErr(t, err, nil)
		if len(got[r.ID]) != 3 || len(got[other.ID]) != 0 {
			t.Fatalf("got %d and %d photos, want 3 and 0", len(got[r.ID]), len(got[other.ID]))
		}
		for i, m := range got[r.ID] {
			if m.Position != int64(i+1) {
				t.Errorf("photo %d has slot %d", i, m.Position)
			}
		}
	})
	t.Run("ListImages/ok_empty_input", func(t *testing.T) {
		got, err := svc.ListImages(ctx, nil)
		testutil.WantErr(t, err, nil)
		if len(got) != 0 {
			t.Errorf("got %d entries", len(got))
		}
	})
	t.Run("GetImage/ok", func(t *testing.T) {
		img, err := svc.GetImage(ctx, r.ID, ids[0])
		testutil.WantErr(t, err, nil)
		if img.ContentType != "image/png" || string(img.Data) != string(png) {
			t.Errorf("got %s with %d bytes", img.ContentType, len(img.Data))
		}
	})
	t.Run("GetImage/requires_matching_review", func(t *testing.T) {
		_, err := svc.GetImage(ctx, other.ID, ids[0])
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
	t.Run("DeleteImage/ok_frees_the_slot_for_reuse", func(t *testing.T) {
		testutil.WantErr(t, svc.DeleteImage(ctx, r.ID, ids[1]), nil)
		m, err := svc.AddImage(ctx, r.ID, "image/png", png)
		testutil.WantErr(t, err, nil)
		if m.Position != 2 {
			t.Errorf("reused slot = %d, want 2", m.Position)
		}
	})
	t.Run("DeleteImage/requires_existing_photo", func(t *testing.T) {
		testutil.WantErr(t, svc.DeleteImage(ctx, r.ID, ids[1]), apperr.ErrNotFound)
	})
	t.Run("DeleteImage/requires_matching_review", func(t *testing.T) {
		testutil.WantErr(t, svc.DeleteImage(ctx, other.ID, ids[0]), apperr.ErrNotFound)
	})
	t.Run("Delete/removes_photos_with_the_review", func(t *testing.T) {
		testutil.WantErr(t, svc.Delete(ctx, r.ID), nil)
		got, err := svc.ListImages(ctx, []int64{r.ID})
		testutil.WantErr(t, err, nil)
		if len(got[r.ID]) != 0 {
			t.Errorf("%d photos left after deleting the review", len(got[r.ID]))
		}
	})
}
