package auth

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/incidentiq/backend/internal/store/postgres"
)

// Auth0Verifier validates RS256 JWTs against an Auth0 tenant's JWKS, then
// looks up the corresponding User in Postgres so handlers receive a fully
// populated context.
//
// If AutoProvision is true and the user is unknown, we insert a User row
// under DefaultTenantID. This is a dev convenience — production should disable
// it and run a real signup flow that picks the tenant.
type Auth0Verifier struct {
	JWKS     keyfunc.Keyfunc
	Issuer   string // https://{domain}/
	Audience string
	Store    *postgres.Store

	AutoProvision   bool
	DefaultTenantID uuid.UUID
}

func NewAuth0Verifier(jwks keyfunc.Keyfunc, domain, audience string, store *postgres.Store) *Auth0Verifier {
	return &Auth0Verifier{
		JWKS:     jwks,
		Issuer:   "https://" + domain + "/",
		Audience: audience,
		Store:    store,
	}
}

// Middleware returns a chi-compatible middleware that:
//   1. Reads the Bearer token from the Authorization header
//   2. Verifies signature, issuer, audience, expiry
//   3. Loads the User from Postgres by auth0_sub
//   4. Attaches Claims and User to the request context
//
// On any failure it writes 401 and aborts the chain.
func (v *Auth0Verifier) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		log := zerolog.Ctx(ctx)

		raw := bearerToken(r)
		if raw == "" {
			writeAuthError(w, "missing bearer token")
			return
		}

		token, err := jwt.Parse(raw, v.JWKS.Keyfunc,
			jwt.WithValidMethods([]string{"RS256"}),
			jwt.WithIssuer(v.Issuer),
			jwt.WithAudience(v.Audience),
			jwt.WithExpirationRequired(),
		)
		if err != nil || !token.Valid {
			log.Warn().Err(err).Msg("jwt verification failed")
			writeAuthError(w, "invalid token")
			return
		}

		claims, err := extractClaims(token)
		if err != nil {
			log.Warn().Err(err).Msg("could not extract claims")
			writeAuthError(w, "invalid token claims")
			return
		}

		user, err := v.Store.GetUserByAuth0Sub(ctx, claims.Subject)
		if err != nil {
			if !errors.Is(err, postgres.ErrNotFound) {
				log.Error().Err(err).Msg("user lookup failed")
				http.Error(w, `{"error":"internal"}`, http.StatusInternalServerError)
				return
			}
			// User not found. Either auto-provision (dev) or 401 (prod).
			if !v.AutoProvision || v.DefaultTenantID == uuid.Nil {
				log.Warn().Str("sub", claims.Subject).Msg("user not provisioned")
				writeAuthError(w, "user not provisioned")
				return
			}
			email := claims.Email
			if email == "" {
				email = claims.Subject + "@unknown"
			}
			user, err = v.Store.UpsertUser(ctx, v.DefaultTenantID, claims.Subject, email, "member")
			if err != nil {
				log.Error().Err(err).Msg("auto-provision user failed")
				http.Error(w, `{"error":"internal"}`, http.StatusInternalServerError)
				return
			}
			log.Info().
				Str("sub", claims.Subject).
				Str("user_id", user.ID.String()).
				Msg("auto-provisioned user")
		}

		ctx = WithClaims(ctx, claims)
		ctx = WithUser(ctx, user)
		// Enrich the request-scoped logger with tenant + user IDs.
		l := log.With().
			Str("tenant_id", user.TenantID.String()).
			Str("user_id", user.ID.String()).
			Logger()
		ctx = l.WithContext(ctx)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
}

func extractClaims(t *jwt.Token) (*Claims, error) {
	mc, ok := t.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("unexpected claims type %T", t.Claims)
	}
	c := &Claims{}
	if v, ok := mc["sub"].(string); ok {
		c.Subject = v
	}
	if v, ok := mc["email"].(string); ok {
		c.Email = v
	}
	if v, ok := mc["iss"].(string); ok {
		c.Issuer = v
	}
	switch a := mc["aud"].(type) {
	case string:
		c.Audience = []string{a}
	case []any:
		for _, item := range a {
			if s, ok := item.(string); ok {
				c.Audience = append(c.Audience, s)
			}
		}
	}
	if c.Subject == "" {
		return nil, errors.New("missing sub claim")
	}
	return c, nil
}

func writeAuthError(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = fmt.Fprintf(w, `{"error":%q}`, msg)
}
