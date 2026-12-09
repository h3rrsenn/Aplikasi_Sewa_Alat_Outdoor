package user

import (
	"context"
	"testing"

	"sewagear/internal/apperr"
	"sewagear/internal/testutil"
)

var ctx = context.Background()

func TestRegister(t *testing.T) {
	svc := NewService(testutil.Pool(t))
	tests := []struct {
		name, email, uname, pw string
		want                   error
	}{
		{"Register/ok", "a@x.id", "Andi", "password123", nil},
		{"Register/requires_password_min_8", "b@x.id", "Budi", "short", apperr.ErrInvalid},
		{"Register/requires_name", "c@x.id", "  ", "password123", apperr.ErrInvalid},
		{"Register/requires_valid_email", "nope", "Cici", "password123", apperr.ErrInvalid},
		{"Register/requires_unique_email", "A@x.id", "Andi2", "password123", apperr.ErrConflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u, err := svc.Register(ctx, tc.email, tc.uname, tc.pw)
			testutil.WantErr(t, err, tc.want)
			if err == nil && (u.Role != RoleCustomer || u.PasswordHash == tc.pw) {
				t.Errorf("new users must be customers with hashed password, got %+v", u)
			}
		})
	}
}

func TestAuthenticate(t *testing.T) {
	svc := NewService(testutil.Pool(t))
	if _, err := svc.Register(ctx, "a@x.id", "Andi", "password123"); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, email, pw string
		want            error
	}{
		{"Authenticate/ok", "a@x.id", "password123", nil},
		{"Authenticate/ok_case_insensitive_email", " A@X.id ", "password123", nil},
		{"Authenticate/requires_correct_password", "a@x.id", "wrong-password", apperr.ErrUnauthorized},
		{"Authenticate/requires_known_email", "who@x.id", "password123", apperr.ErrUnauthorized},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Authenticate(ctx, tc.email, tc.pw)
			testutil.WantErr(t, err, tc.want)
		})
	}
}

func TestGet(t *testing.T) {
	svc := NewService(testutil.Pool(t))
	u, _ := svc.Register(ctx, "a@x.id", "Andi", "password123")
	t.Run("Get/ok", func(t *testing.T) {
		got, err := svc.Get(ctx, u.ID)
		testutil.WantErr(t, err, nil)
		if got.Email != "a@x.id" {
			t.Errorf("got %q", got.Email)
		}
	})
	t.Run("Get/requires_existing_id", func(t *testing.T) {
		_, err := svc.Get(ctx, 9999)
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
	t.Run("GetByEmail/ok", func(t *testing.T) {
		_, err := svc.GetByEmail(ctx, "A@x.id")
		testutil.WantErr(t, err, nil)
	})
	t.Run("GetByEmail/requires_existing_email", func(t *testing.T) {
		_, err := svc.GetByEmail(ctx, "none@x.id")
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
}

func TestList(t *testing.T) {
	svc := NewService(testutil.Pool(t))
	for _, e := range []string{"a@x.id", "b@x.id", "c@x.id"} {
		_, _ = svc.Register(ctx, e, "Nama", "password123")
	}
	tests := []struct {
		name        string
		limit, off  int64
		wantLen     int
		want        error
	}{
		{"List/ok", 10, 0, 3, nil},
		{"List/ok_pagination", 2, 2, 1, nil},
		{"List/requires_limit_in_range_low", 0, 0, 0, apperr.ErrInvalid},
		{"List/requires_limit_in_range_high", 101, 0, 0, apperr.ErrInvalid},
		{"List/requires_non_negative_offset", 10, -1, 0, apperr.ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			us, err := svc.List(ctx, tc.limit, tc.off)
			testutil.WantErr(t, err, tc.want)
			if err == nil && len(us) != tc.wantLen {
				t.Errorf("got %d users, want %d", len(us), tc.wantLen)
			}
		})
	}
}

func TestChangeRole(t *testing.T) {
	svc := NewService(testutil.Pool(t))
	u, _ := svc.Register(ctx, "a@x.id", "Andi", "password123")
	tests := []struct {
		name string
		id   int64
		role string
		want error
	}{
		{"ChangeRole/ok", u.ID, RoleStaff, nil},
		{"ChangeRole/requires_known_role", u.ID, "root", apperr.ErrInvalid},
		{"ChangeRole/requires_existing_user", 9999, RoleAdmin, apperr.ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := svc.ChangeRole(ctx, tc.id, tc.role)
			testutil.WantErr(t, err, tc.want)
			if err == nil && got.Role != tc.role {
				t.Errorf("role = %s", got.Role)
			}
		})
	}
}

func TestRename(t *testing.T) {
	svc := NewService(testutil.Pool(t))
	u, _ := svc.Register(ctx, "a@x.id", "Andi", "password123")
	tests := []struct {
		name, newName string
		id            int64
		want          error
	}{
		{"Rename/ok", "Andi Baru", u.ID, nil},
		{"Rename/requires_name", "   ", u.ID, apperr.ErrInvalid},
		{"Rename/requires_existing_user", "X", 9999, apperr.ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Rename(ctx, tc.id, tc.newName)
			testutil.WantErr(t, err, tc.want)
		})
	}
}

func TestChangeEmail(t *testing.T) {
	svc := NewService(testutil.Pool(t))
	a, _ := svc.Register(ctx, "a@x.id", "Andi", "password123")
	_, _ = svc.Register(ctx, "taken@x.id", "Budi", "password123")
	tests := []struct {
		name  string
		id    int64
		email string
		pw    string
		want  error
	}{
		{"ChangeEmail/requires_valid_email", a.ID, "bukan-email", "password123", apperr.ErrInvalid},
		{"ChangeEmail/requires_existing_user", 9999, "new@x.id", "password123", apperr.ErrNotFound},
		{"ChangeEmail/requires_current_password", a.ID, "new@x.id", "salah-banget", apperr.ErrInvalid},
		{"ChangeEmail/requires_unique_email", a.ID, "TAKEN@x.id", "password123", apperr.ErrConflict},
		{"ChangeEmail/ok_normalises_case", a.ID, " New@X.id ", "password123", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u, err := svc.ChangeEmail(ctx, tc.id, tc.email, tc.pw)
			testutil.WantErr(t, err, tc.want)
			if err == nil && u.Email != "new@x.id" {
				t.Errorf("email = %q", u.Email)
			}
		})
	}
	t.Run("ChangeEmail/login_uses_new_email", func(t *testing.T) {
		_, err := svc.Authenticate(ctx, "new@x.id", "password123")
		testutil.WantErr(t, err, nil)
		_, err = svc.Authenticate(ctx, "a@x.id", "password123")
		testutil.WantErr(t, err, apperr.ErrUnauthorized)
	})
}

func TestChangePassword(t *testing.T) {
	svc := NewService(testutil.Pool(t))
	a, _ := svc.Register(ctx, "a@x.id", "Andi", "password123")
	tests := []struct {
		name      string
		id        int64
		cur, next string
		want      error
	}{
		{"ChangePassword/requires_new_password_min_8", a.ID, "password123", "short", apperr.ErrInvalid},
		{"ChangePassword/requires_new_password_different", a.ID, "password123", "password123", apperr.ErrInvalid},
		{"ChangePassword/requires_existing_user", 9999, "password123", "brand-new-pass", apperr.ErrNotFound},
		{"ChangePassword/requires_current_password", a.ID, "salah-banget", "brand-new-pass", apperr.ErrInvalid},
		{"ChangePassword/ok", a.ID, "password123", "brand-new-pass", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			testutil.WantErr(t, svc.ChangePassword(ctx, tc.id, tc.cur, tc.next), tc.want)
		})
	}
	t.Run("ChangePassword/new_password_replaces_old", func(t *testing.T) {
		_, err := svc.Authenticate(ctx, "a@x.id", "brand-new-pass")
		testutil.WantErr(t, err, nil)
		_, err = svc.Authenticate(ctx, "a@x.id", "password123")
		testutil.WantErr(t, err, apperr.ErrUnauthorized)
	})
}

func TestAvatar(t *testing.T) {
	svc := NewService(testutil.Pool(t))
	a, _ := svc.Register(ctx, "a@x.id", "Andi", "password123")
	img := []byte{0x89, 'P', 'N', 'G', 1, 2, 3}
	t.Run("GetAvatar/requires_existing_avatar", func(t *testing.T) {
		_, err := svc.GetAvatar(ctx, a.ID)
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
	t.Run("RemoveAvatar/requires_existing_avatar", func(t *testing.T) {
		_, err := svc.RemoveAvatar(ctx, a.ID)
		testutil.WantErr(t, err, apperr.ErrNotFound)
	})
	tests := []struct {
		name string
		id   int64
		ct   string
		data []byte
		want error
	}{
		{"SetAvatar/requires_non_empty_image", a.ID, "image/png", nil, apperr.ErrInvalid},
		{"SetAvatar/requires_max_512_KiB", a.ID, "image/png", make([]byte, MaxAvatarBytes+1), apperr.ErrInvalid},
		{"SetAvatar/requires_image_type", a.ID, "text/html", img, apperr.ErrInvalid},
		{"SetAvatar/requires_existing_user", 9999, "image/png", img, apperr.ErrNotFound},
		{"SetAvatar/ok", a.ID, "image/png", img, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u, err := svc.SetAvatar(ctx, tc.id, tc.ct, tc.data)
			testutil.WantErr(t, err, tc.want)
			if err == nil && u.AvatarVersion != 1 {
				t.Errorf("avatar_version = %d, want 1", u.AvatarVersion)
			}
		})
	}
	t.Run("SetAvatar/ok_replacing_bumps_version", func(t *testing.T) {
		u, err := svc.SetAvatar(ctx, a.ID, "image/jpeg", []byte{0xFF, 0xD8, 0xFF})
		testutil.WantErr(t, err, nil)
		if u.AvatarVersion != 2 {
			t.Errorf("avatar_version = %d, want 2", u.AvatarVersion)
		}
	})
	t.Run("GetAvatar/ok", func(t *testing.T) {
		av, err := svc.GetAvatar(ctx, a.ID)
		testutil.WantErr(t, err, nil)
		if av.ContentType != "image/jpeg" || len(av.Data) != 3 {
			t.Errorf("unexpected avatar %+v", av)
		}
	})
	t.Run("RemoveAvatar/ok_resets_version", func(t *testing.T) {
		u, err := svc.RemoveAvatar(ctx, a.ID)
		testutil.WantErr(t, err, nil)
		if u.AvatarVersion != 0 {
			t.Errorf("avatar_version = %d, want 0", u.AvatarVersion)
		}
	})
}
