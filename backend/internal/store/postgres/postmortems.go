package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/incidentiq/backend/internal/models"
)

// SavePostmortem upserts a postmortem keyed by incident_id. Each incident may
// have at most one postmortem (UNIQUE constraint on incident_id).
func (s *Store) SavePostmortem(ctx context.Context, p *models.Postmortem) (*models.Postmortem, error) {
	if len(p.Content) == 0 {
		p.Content = json.RawMessage(`{}`)
	}
	const q = `
		INSERT INTO postmortems (incident_id, tenant_id, content, status)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (incident_id) DO UPDATE SET
			content    = EXCLUDED.content,
			status     = EXCLUDED.status
		RETURNING id, incident_id, tenant_id, content, status, created_at, updated_at
	`
	var out models.Postmortem
	err := s.Pool.QueryRow(ctx, q, p.IncidentID, p.TenantID, p.Content, p.Status).Scan(
		&out.ID, &out.IncidentID, &out.TenantID, &out.Content, &out.Status, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("save postmortem: %w", err)
	}
	return &out, nil
}

// GetPostmortemByIncident returns the postmortem for an incident, scoped by tenant.
func (s *Store) GetPostmortemByIncident(ctx context.Context, tenantID, incidentID uuid.UUID) (*models.Postmortem, error) {
	const q = `
		SELECT id, incident_id, tenant_id, content, status, created_at, updated_at
		FROM postmortems
		WHERE incident_id = $1 AND tenant_id = $2
	`
	var p models.Postmortem
	err := s.Pool.QueryRow(ctx, q, incidentID, tenantID).Scan(
		&p.ID, &p.IncidentID, &p.TenantID, &p.Content, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get postmortem: %w", err)
	}
	return &p, nil
}

// GetPostmortemByID returns a postmortem by primary key, scoped by tenant.
func (s *Store) GetPostmortemByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Postmortem, error) {
	const q = `
		SELECT id, incident_id, tenant_id, content, status, created_at, updated_at
		FROM postmortems
		WHERE id = $1 AND tenant_id = $2
	`
	var p models.Postmortem
	err := s.Pool.QueryRow(ctx, q, id, tenantID).Scan(
		&p.ID, &p.IncidentID, &p.TenantID, &p.Content, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get postmortem by id: %w", err)
	}
	return &p, nil
}

// UpdatePostmortem updates content and/or status of a postmortem, scoped by
// tenant. Both fields are required so callers always pass the current state
// they intend to persist (avoids partial-update ambiguity).
func (s *Store) UpdatePostmortem(ctx context.Context, tenantID, postmortemID uuid.UUID, content json.RawMessage, status string) (*models.Postmortem, error) {
	if len(content) == 0 {
		content = json.RawMessage(`{}`)
	}
	const q = `
		UPDATE postmortems
		SET content = $3, status = $4
		WHERE id = $1 AND tenant_id = $2
		RETURNING id, incident_id, tenant_id, content, status, created_at, updated_at
	`
	var p models.Postmortem
	err := s.Pool.QueryRow(ctx, q, postmortemID, tenantID, content, status).Scan(
		&p.ID, &p.IncidentID, &p.TenantID, &p.Content, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("update postmortem: %w", err)
	}
	return &p, nil
}
