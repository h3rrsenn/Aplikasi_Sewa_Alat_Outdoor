






































package gear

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
	cat := testutil.Category(t, pool)
	tests := []struct {
		name string
		in   Input
		want error
	}{
		{"Create/ok", Input{cat, "Tenda", "d", 45000, 3}, nil},
		{"Create/requires_existing_category", Input{9999, "Tenda", "d", 45000, 3}, apperr.ErrInvalid},
		{"Create/requires_name", Input{cat, " ", "d", 45000, 3}, apperr.ErrInvalid},
		{"Create/requires_non_negative_price", Input{cat, "T", "d", -1, 3}, apperr.ErrInvalid},
		{"Create/requires_non_negative_stock", Input{cat, "T", "d", 1, -1}, apperr.ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Create(ctx, tc.in)
			testutil.WantErr(t, err, tc.want)
		})
	}
}

func TestGet(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	id := testutil.Gear(t, pool, 2)
	gone := testutil.Gear(t, pool, 2)
	_ = svc.Archive(ctx, gone)
	tests := []struct {
		name string
		id   int64
		want error
	}{
		{"Get/ok", id, nil},
		{"Get/requires_existing_id", 9999, apperr.ErrNotFound},
		{"Get/requires_active_gear", gone, apperr.ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Get(ctx, tc.id)
			testutil.WantErr(t, err, tc.want)
		})
	}
}

func TestList(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	c1, c2 := testutil.Category(t, pool), testutil.Category(t, pool)
	_, _ = svc.Create(ctx, Input{c1, "Tenda Dome", "", 1, 1})
	_, _ = svc.Create(ctx, Input{c1, "Carrier 60L", "", 1, 1})
	_, _ = svc.Create(ctx, Input{c2, "Headlamp", "", 1, 1})
	arch, _ := svc.Create(ctx, Input{c2, "Tenda Lama", "", 1, 1})
	_ = svc.Archive(ctx, arch.ID)
	tests := []struct {
		name    string
		f       Filter
		wantLen int
		want    error
	}{
		{"List/ok_all_active", Filter{Limit: 10}, 3, nil},
		{"List/ok_filter_category", Filter{CategoryID: c1, Limit: 10}, 2, nil},
		{"List/ok_search_case_insensitive", Filter{Q: "tenda", Limit: 10}, 1, nil},
		{"List/ok_pagination", Filter{Limit: 2, Offset: 2}, 1, nil},
		{"List/requires_limit_in_range", Filter{Limit: 0}, 0, apperr.ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gs, err := svc.List(ctx, tc.f)
			testutil.WantErr(t, err, tc.want)
			if err == nil && len(gs) != tc.wantLen {
				t.Errorf("got %d, want %d", len(gs), tc.wantLen)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	cat := testutil.Category(t, pool)
	g, _ := svc.Create(ctx, Input{cat, "Tenda", "", 10, 1})
	tests := []struct {
		name string
		id   int64
		in   Input
		want error
	}{
		{"Update/ok", g.ID, Input{cat, "Tenda v2", "", 20, 5}, nil},
		{"Update/requires_existing_id", 9999, Input{cat, "X", "", 1, 1}, apperr.ErrNotFound},
		{"Update/requires_valid_input", g.ID, Input{cat, "", "", 1, 1}, apperr.ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := svc.Update(ctx, tc.id, tc.in)
			testutil.WantErr(t, err, tc.want)
			if err == nil && got.Stock != 5 {
				t.Errorf("stock = %d", got.Stock)
			}
		})
	}
}

func TestArchive(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	id := testutil.Gear(t, pool, 1)
	t.Run("Archive/ok", func(t *testing.T) { testutil.WantErr(t, svc.Archive(ctx, id), nil) })
	t.Run("Archive/requires_active_gear", func(t *testing.T) { testutil.WantErr(t, svc.Archive(ctx, id), apperr.ErrNotFound) })
	t.Run("Archive/requires_existing_id", func(t *testing.T) { testutil.WantErr(t, svc.Archive(ctx, 9999), apperr.ErrNotFound) })
}

func TestListByStatus(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	cat := testutil.Category(t, pool)
	_, _ = svc.Create(ctx, Input{cat, "Aktif 1", "", 1, 1})
	_, _ = svc.Create(ctx, Input{cat, "Aktif 2", "", 1, 1})
	old, _ := svc.Create(ctx, Input{cat, "Lama", "", 1, 1})
	_ = svc.Archive(ctx, old.ID)
	tests := []struct {
		name, status string
		limit        int64
		wantLen      int
		want         error
	}{
		{"ListByStatus/ok_active", "active", 10, 2, nil},
		{"ListByStatus/ok_archived", "archived", 10, 1, nil},
		{"ListByStatus/ok_all", "all", 10, 3, nil},
		{"ListByStatus/requires_known_status", "deleted", 10, 0, apperr.ErrInvalid},
		{"ListByStatus/requires_limit_in_range", "all", 0, 0, apperr.ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gs, err := svc.ListByStatus(ctx, tc.status, tc.limit, 0)
			testutil.WantErr(t, err, tc.want)
			if err == nil && len(gs) != tc.wantLen {
				t.Errorf("got %d, want %d", len(gs), tc.wantLen)
			}
		})
	}
}

func TestRestore(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	g, _ := svc.Create(ctx, Input{testutil.Category(t, pool), "Tenda", "", 1, 1})
	t.Run("Restore/requires_archived_gear", func(t *testing.T) { testutil.WantErr(t, svc.Restore(ctx, g.ID), apperr.ErrNotFound) })
	_ = svc.Archive(ctx, g.ID)
	t.Run("Restore/ok", func(t *testing.T) {
		testutil.WantErr(t, svc.Restore(ctx, g.ID), nil)
		_, err := svc.Get(ctx, g.ID)
		testutil.WantErr(t, err, nil)
	})
	t.Run("Restore/requires_existing_id", func(t *testing.T) { testutil.WantErr(t, svc.Restore(ctx, 9999), apperr.ErrNotFound) })
}

func TestGearImage(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	id := testutil.Gear(t, pool, 2)
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 100)...)

	t.Run("GetImage/not_found_without_photo", func(t *testing.T) {
		_, err := svc.GetImage(ctx, id)
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
	t.Run("RemoveImage/requires_existing_photo", func(t *testing.T) {
		_, err := svc.RemoveImage(ctx, id)
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
	invalid := []struct {
		name string
		ct   string
		data []byte
	}{
		{"SetImage/requires_content", "image/png", nil},
		{"SetImage/requires_max_512_KiB", "image/png", make([]byte, MaxImageBytes+1)},
		{"SetImage/requires_image_type", "text/plain", png},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.SetImage(ctx, id, tc.ct, tc.data)
			testutil.WantErr(t, err, apperr.ErrInvalid)
		})
	}
	t.Run("SetImage/requires_existing_gear", func(t *testing.T) {
		_, err := svc.SetImage(ctx, 999999, "image/png", png)
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
	t.Run("SetImage/ok_bumps_version", func(t *testing.T) {
		g, err := svc.SetImage(ctx, id, "image/png", png)
		testutil.WantErr(t, err, nil)
		if g.ImageVersion != 1 {
			t.Errorf("image_version = %d, want 1", g.ImageVersion)
		}
		img, err := svc.GetImage(ctx, id)
		testutil.WantErr(t, err, nil)
		if img.ContentType != "image/png" || len(img.Data) != len(png) {
			t.Errorf("unexpected stored image: %s, %d bytes", img.ContentType, len(img.Data))
		}
	})
	t.Run("SetImage/replaces_the_single_photo", func(t *testing.T) {
		g, err := svc.SetImage(ctx, id, "image/jpeg", []byte("\xff\xd8\xff\xe0jpeg"))
		testutil.WantErr(t, err, nil)
		if g.ImageVersion != 2 {
			t.Errorf("image_version = %d, want 2", g.ImageVersion)
		}
		img, _ := svc.GetImage(ctx, id)
		if img.ContentType != "image/jpeg" {
			t.Errorf("content type = %s, want image/jpeg", img.ContentType)
		}
	})
	t.Run("RemoveImage/ok_resets_version", func(t *testing.T) {
		g, err := svc.RemoveImage(ctx, id)
		testutil.WantErr(t, err, nil)
		if g.ImageVersion != 0 {
			t.Errorf("image_version = %d, want 0", g.ImageVersion)
		}
		_, err = svc.GetImage(ctx, id)
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
	t.Run("SetImage/requires_active_gear", func(t *testing.T) {
		if err := svc.Archive(ctx, id); err != nil {
			t.Fatal(err)
		}
		_, err := svc.SetImage(ctx, id, "image/png", png)
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
}
