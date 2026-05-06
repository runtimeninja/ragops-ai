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

// UpsertIncident inserts a new incident or updates an existing one keyed by
// (tenant_id, external_id). Used by the consumer for PagerDuty/OpsGenie
// webhook ingestion as well as the API for manual creation.
func (s *Store) UpsertIncident(ctx context.Context, in *models.Incident) (*models.Incident, error) {
	// pgx encodes a nil []string as SQL NULL; the column is NOT NULL, so coerce.
	if in.AffectedServices == nil {
		in.AffectedServices = []string{}
	}
	const q = `
		INSERT INTO incidents (
			tenant_id, external_id, title, severity, status,
			affected_services, started_at, resolved_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (tenant_id, external_id) DO UPDATE SET
			title             = EXCLUDED.title,
			severity          = EXCLUDED.severity,
			status            = EXCLUDED.status,
			affected_services = EXCLUDED.affected_services,
			resolved_at       = EXCLUDED.resolved_at
		RETURNING id, tenant_id, external_id, title, severity, status,
		          affected_services, started_at, resolved_at, created_at
	`
	var out models.Incident
	err := s.Pool.QueryRow(ctx, q,
		in.TenantID, in.ExternalID, in.Title, in.Severity, in.Status,
		in.AffectedServices, in.StartedAt, in.ResolvedAt,
	).Scan(
		&out.ID, &out.TenantID, &out.ExternalID, &out.Title, &out.Severity, &out.Status,
		&out.AffectedServices, &out.StartedAt, &out.ResolvedAt, &out.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert incident: %w", err)
	}
	return &out, nil
}

// ListIncidents returns incidents for a tenant, newest first.
func (s *Store) ListIncidents(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]models.Incident, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	const q = `
		SELECT id, tenant_id, external_id, title, severity, status,
		       affected_services, started_at, resolved_at, created_at
		FROM incidents
		WHERE tenant_id = $1
		ORDER BY started_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := s.Pool.Query(ctx, q, tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list incidents: %w", err)
	}
	defer rows.Close()

	var out []models.Incident
	for rows.Next() {
		var i models.Incident
		if err := rows.Scan(
			&i.ID, &i.TenantID, &i.ExternalID, &i.Title, &i.Severity, &i.Status,
			&i.AffectedServices, &i.StartedAt, &i.ResolvedAt, &i.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan incident: %w", err)
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// GetIncident returns one incident scoped by tenant. ErrNotFound on miss.
func (s *Store) GetIncident(ctx context.Context, tenantID, id uuid.UUID) (*models.Incident, error) {
	const q = `
		SELECT id, tenant_id, external_id, title, severity, status,
		       affected_services, started_at, resolved_at, created_at
		FROM incidents WHERE id = $1 AND tenant_id = $2
	`
	var i models.Incident
	err := s.Pool.QueryRow(ctx, q, id, tenantID).Scan(
		&i.ID, &i.TenantID, &i.ExternalID, &i.Title, &i.Severity, &i.Status,
		&i.AffectedServices, &i.StartedAt, &i.ResolvedAt, &i.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get incident: %w", err)
	}
	return &i, nil
}

// AppendIncidentEvent persists an event from the Kafka stream. The Redis
// timeline cache is updated separately by the consumer for low-latency reads
// during a live incident.
func (s *Store) AppendIncidentEvent(ctx context.Context, e *models.IncidentEvent) error {
	if len(e.Metadata) == 0 {
		e.Metadata = json.RawMessage(`{}`)
	}
	const q = `
		INSERT INTO incident_events (incident_id, event_type, content, metadata, occurred_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := s.Pool.Exec(ctx, q, e.IncidentID, e.EventType, e.Content, e.Metadata, e.OccurredAt)
	if err != nil {
		return fmt.Errorf("append incident event: %w", err)
	}
	return nil
}

// GetIncidentContext returns the full event timeline for an incident, ordered
// by occurrence time. Used as input to retrieval and postmortem generation.
func (s *Store) GetIncidentContext(ctx context.Context, incidentID uuid.UUID) ([]models.IncidentEvent, error) {
	const q = `
		SELECT id, incident_id, event_type, content, metadata, occurred_at
		FROM incident_events
		WHERE incident_id = $1
		ORDER BY occurred_at ASC
	`
	rows, err := s.Pool.Query(ctx, q, incidentID)
	if err != nil {
		return nil, fmt.Errorf("get incident events: %w", err)
	}
	defer rows.Close()

	var out []models.IncidentEvent
	for rows.Next() {
		var e models.IncidentEvent
		if err := rows.Scan(&e.ID, &e.IncidentID, &e.EventType, &e.Content, &e.Metadata, &e.OccurredAt); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
