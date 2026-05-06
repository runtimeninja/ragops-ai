package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/incidentiq/backend/internal/models"
)

// ErrNotFound is returned when a query expecting exactly one row finds none.
var ErrNotFound = errors.New("not found")

// GetTenantByID fetches a tenant by UUID. Returns ErrNotFound if no row exists.
func (s *Store) GetTenantByID(ctx context.Context, id uuid.UUID) (*models.Tenant, error) {
	const q = `SELECT id, name, plan, created_at FROM tenants WHERE id = $1`
	var t models.Tenant
	err := s.Pool.QueryRow(ctx, q, id).Scan(&t.ID, &t.Name, &t.Plan, &t.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get tenant: %w", err)
	}
	return &t, nil
}

// GetUserByAuth0Sub looks up a user by their Auth0 subject claim.
// Used by the auth middleware to populate request context.
// Returns ErrNotFound if the user has not been provisioned yet.
func (s *Store) GetUserByAuth0Sub(ctx context.Context, sub string) (*models.User, error) {
	const q = `
		SELECT id, tenant_id, auth0_sub, email, role, created_at
		FROM users WHERE auth0_sub = $1
	`
	var u models.User
	err := s.Pool.QueryRow(ctx, q, sub).Scan(
		&u.ID, &u.TenantID, &u.Auth0Sub, &u.Email, &u.Role, &u.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get user by sub: %w", err)
	}
	return &u, nil
}

// UpsertUser is called on first login from the auth middleware to provision
// a user record. Tenant must already exist.
func (s *Store) UpsertUser(ctx context.Context, tenantID uuid.UUID, sub, email, role string) (*models.User, error) {
	const q = `
		INSERT INTO users (tenant_id, auth0_sub, email, role)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (auth0_sub) DO UPDATE
		  SET email = EXCLUDED.email, role = EXCLUDED.role
		RETURNING id, tenant_id, auth0_sub, email, role, created_at
	`
	var u models.User
	err := s.Pool.QueryRow(ctx, q, tenantID, sub, email, role).Scan(
		&u.ID, &u.TenantID, &u.Auth0Sub, &u.Email, &u.Role, &u.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert user: %w", err)
	}
	return &u, nil
}
