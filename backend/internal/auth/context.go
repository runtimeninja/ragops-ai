package auth

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/incidentiq/backend/internal/models"
)

// ctxKey is unexported so callers must use the typed accessors below —
// this keeps context value lookups type-safe and self-documenting.
type ctxKey int

const (
	ctxKeyUser ctxKey = iota + 1
	ctxKeyTenant
	ctxKeyClaims
	ctxKeyTraceID
)

var ErrNoUser = errors.New("no user in context")

// WithUser attaches a User to the context. Called by the auth middleware
// after a successful JWT verification + DB lookup.
func WithUser(ctx context.Context, u *models.User) context.Context {
	return context.WithValue(ctx, ctxKeyUser, u)
}

func UserFrom(ctx context.Context) (*models.User, error) {
	u, ok := ctx.Value(ctxKeyUser).(*models.User)
	if !ok || u == nil {
		return nil, ErrNoUser
	}
	return u, nil
}

func TenantIDFrom(ctx context.Context) (uuid.UUID, error) {
	u, err := UserFrom(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	return u.TenantID, nil
}

// Claims is a minimal view of the validated JWT.
type Claims struct {
	Subject  string
	Email    string
	Audience []string
	Issuer   string
}

func WithClaims(ctx context.Context, c *Claims) context.Context {
	return context.WithValue(ctx, ctxKeyClaims, c)
}

func ClaimsFrom(ctx context.Context) (*Claims, bool) {
	c, ok := ctx.Value(ctxKeyClaims).(*Claims)
	return c, ok
}

func WithTraceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKeyTraceID, id)
}

func TraceIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(ctxKeyTraceID).(string)
	return id
}
