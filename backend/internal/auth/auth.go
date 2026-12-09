// Package auth defines the authenticated actor shared by the api and syncs layers.
package auth

import "context"

const (
	Admin    = "admin"
	Staff    = "staff"
	Customer = "customer"
)

type Actor struct {
	ID   int64
	Role string
}

func (a Actor) IsStaff() bool { return a.Role == Admin || a.Role == Staff }

type ctxKey struct{}

func WithActor(ctx context.Context, a Actor) context.Context { return context.WithValue(ctx, ctxKey{}, a) }

func FromContext(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(ctxKey{}).(Actor)
	return a, ok
}
