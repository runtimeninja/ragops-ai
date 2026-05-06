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
