package session

import (
	"context"
	"testing"
	"time"

	"sewagear/internal/apperr"
	"sewagear/internal/testutil"
)

var ctx = context.Background()

func TestStart(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	uid := testutil.User(t, pool)
	tests := []struct {
		name string
		user int64
		ttl  time.Duration
		want error
	}{
		{"Start/ok", uid, time.Hour, nil},
		{"Start/requires_existing_user", 9999, time.Hour, apperr.ErrInvalid},
		{"Start/requires_positive_ttl", uid, 0, apperr.ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tok, exp, err := svc.Start(ctx, tc.user, tc.ttl)
			testutil.WantErr(t, err, tc.want)
			if err == nil && (len(tok) < 40 || !exp.After(time.Now())) {
				t.Errorf("weak token or past expiry: %q %v", tok, exp)
			}
		})
	}
}

func TestResolve(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	uid := testutil.User(t, pool)
	live, _, _ := svc.Start(ctx, uid, time.Hour)
	short, _, _ := svc.Start(ctx, uid, time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	tests := []struct {
		name, token string
		want        error
	}{
		{"Resolve/ok", live, nil},
		{"Resolve/requires_known_token", "nonsense", apperr.ErrUnauthorized},
		{"Resolve/requires_unexpired_session", short, apperr.ErrUnauthorized},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			id, err := svc.Resolve(ctx, tc.token)
			testutil.WantErr(t, err, tc.want)
			if err == nil && id != uid {
				t.Errorf("resolved user %d, want %d", id, uid)
			}
		})
	}
}

func TestEnd(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	tok, _, _ := svc.Start(ctx, testutil.User(t, pool), time.Hour)
	t.Run("End/ok", func(t *testing.T) {
		testutil.WantErr(t, svc.End(ctx, tok), nil)
		if _, err := svc.Resolve(ctx, tok); err == nil {
			t.Error("session still valid after End")
		}
	})
	t.Run("End/requires_existing_session", func(t *testing.T) {
		testutil.WantErr(t, svc.End(ctx, tok), apperr.ErrNotFound)
	})
}

func TestTokenIsHashedAtRest(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	tok, _, _ := svc.Start(ctx, testutil.User(t, pool), time.Hour)
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE token_hash = $1`, tok).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Error("raw token found in database")
	}
}

func TestStartRemovesExpiredSessionsOfUser(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	uid := testutil.User(t, pool)
	_, _, _ = svc.Start(ctx, uid, time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	_, _, _ = svc.Start(ctx, uid, time.Hour)
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE user_id = $1`, uid).Scan(&n)
	if n != 1 {
		t.Errorf("sessions = %d, want 1 (expired one purged)", n)
	}
}

func TestEndOthers(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	uid, other := testutil.User(t, pool), testutil.User(t, pool)
	keep, _, _ := svc.Start(ctx, uid, time.Hour)
	gone, _, _ := svc.Start(ctx, uid, time.Hour)
	foreign, _, _ := svc.Start(ctx, other, time.Hour)
	t.Run("EndOthers/requires_current_token", func(t *testing.T) {
		testutil.WantErr(t, svc.EndOthers(ctx, uid, ""), apperr.ErrInvalid)
	})
	t.Run("EndOthers/ok_keeps_current_and_other_users", func(t *testing.T) {
		testutil.WantErr(t, svc.EndOthers(ctx, uid, keep), nil)
		if _, err := svc.Resolve(ctx, keep); err != nil {
			t.Error("current session must survive")
		}
		if _, err := svc.Resolve(ctx, gone); err == nil {
			t.Error("other session of the same user must be closed")
		}
		if _, err := svc.Resolve(ctx, foreign); err != nil {
			t.Error("sessions of other users must be untouched")
		}
	})
}

func TestEndAll(t *testing.T) {
	pool := testutil.Pool(t)
	svc := NewService(pool)
	uid, other := testutil.User(t, pool), testutil.User(t, pool)
	a, _, _ := svc.Start(ctx, uid, time.Hour)
	b, _, _ := svc.Start(ctx, uid, time.Hour)
	foreign, _, _ := svc.Start(ctx, other, time.Hour)
	t.Run("EndAll/ok_closes_every_session_of_the_user", func(t *testing.T) {
		testutil.WantErr(t, svc.EndAll(ctx, uid), nil)
		for _, tok := range []string{a, b} {
			if _, err := svc.Resolve(ctx, tok); err == nil {
				t.Error("session still valid after EndAll")
			}
		}
	})
	t.Run("EndAll/keeps_other_users_sessions", func(t *testing.T) {
		if _, err := svc.Resolve(ctx, foreign); err != nil {
			t.Error("another user's session must survive")
		}
	})
	t.Run("EndAll/ok_when_user_has_no_sessions", func(t *testing.T) {
		testutil.WantErr(t, svc.EndAll(ctx, uid), nil)
	})
}
