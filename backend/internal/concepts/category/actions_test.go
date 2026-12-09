package category

import (
	"context"
	"testing"

	"sewagear/internal/apperr"
	"sewagear/internal/testutil"
)

var ctx = context.Background()

func TestCreate(t *testing.T) {
	svc := NewService(testutil.Pool(t))
	tests := []struct {
		name, cname string
		want        error
	}{
		{"Create/ok", "Tenda", nil},
		{"Create/requires_name", "  ", apperr.ErrInvalid},
		{"Create/requires_unique_name", "Tenda", apperr.ErrConflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Create(ctx, tc.cname, "")
			testutil.WantErr(t, err, tc.want)
		})
	}
}

func TestGetAndList(t *testing.T) {
	svc := NewService(testutil.Pool(t))
	b, _ := svc.Create(ctx, "B-cat", "")
	_, _ = svc.Create(ctx, "A-cat", "")
	t.Run("Get/ok", func(t *testing.T) {
		c, err := svc.Get(ctx, b.ID)
		testutil.WantErr(t, err, nil)
		if c.Name != "B-cat" {
			t.Errorf("got %s", c.Name)
		}
	})
	t.Run("Get/requires_existing_id", func(t *testing.T) {
		_, err := svc.Get(ctx, 9999)
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
	t.Run("List/ok_sorted_by_name", func(t *testing.T) {
		cs, err := svc.List(ctx)
		testutil.WantErr(t, err, nil)
		if len(cs) != 2 || cs[0].Name != "A-cat" {
			t.Errorf("unexpected list %+v", cs)
		}
	})
}

func TestUpdate(t *testing.T) {
	svc := NewService(testutil.Pool(t))
	a, _ := svc.Create(ctx, "A", "")
	_, _ = svc.Create(ctx, "B", "")
	tests := []struct {
		name  string
		id    int64
		cname string
		want  error
	}{
		{"Update/ok", a.ID, "A2", nil},
		{"Update/requires_existing_id", 9999, "X", apperr.ErrNotFound},
		{"Update/requires_name", a.ID, "", apperr.ErrInvalid},
		{"Update/requires_unique_name", a.ID, "B", apperr.ErrConflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Update(ctx, tc.id, tc.cname, "d")
			testutil.WantErr(t, err, tc.want)
		})
	}
}

func TestDelete(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	empty, _ := svc.Create(ctx, "Empty", "")
	used := testutil.Category(t, pool)
	_, err := pool.Exec(ctx, `INSERT INTO gears (category_id,name,daily_price,stock) VALUES ($1,'g',1,1)`, used)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		id   int64
		want error
	}{
		{"Delete/ok", empty.ID, nil},
		{"Delete/requires_existing_id", 9999, apperr.ErrNotFound},
		{"Delete/requires_no_gear_in_category", used, apperr.ErrConflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			testutil.WantErr(t, svc.Delete(ctx, tc.id), tc.want)
		})
	}
}
