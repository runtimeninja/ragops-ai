// Package auth implements Auth0 JWT verification and per-tenant rate limiting.
package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/MicahParks/keyfunc/v3"
)

// NewJWKS fetches and caches Auth0's JWKS from the standard well-known URL.
// keyfunc refreshes the keys in the background; cancellation propagates
// through ctx into the refresh goroutine on shutdown.
func NewJWKS(ctx context.Context, domain string) (keyfunc.Keyfunc, error) {
	if domain == "" {
		return nil, errors.New("auth0 domain is empty")
	}
	url := fmt.Sprintf("https://%s/.well-known/jwks.json", domain)

	jwks, err := keyfunc.NewDefaultCtx(ctx, []string{url})
	if err != nil {
		return nil, fmt.Errorf("init JWKS keyfunc: %w", err)
	}
	return jwks, nil
}
