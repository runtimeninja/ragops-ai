package ingestion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/incidentiq/backend/internal/kafka"
	"github.com/incidentiq/backend/internal/models"
	"github.com/incidentiq/backend/internal/store/postgres"
	idiqredis "github.com/incidentiq/backend/internal/store/redis"
)

// IncidentEventMessage is the wire shape on the incidents.raw topic. Either
// IncidentID is provided (event for a known incident) or (TenantID + ExternalID),
// in which case the consumer upserts the incident before logging the event.
type IncidentEventMessage struct {
	IncidentID *uuid.UUID      `json:"incident_id,omitempty"`
	TenantID   uuid.UUID       `json:"tenant_id"`
	ExternalID *string         `json:"external_id,omitempty"`
	Title      *string         `json:"title,omitempty"`
	Severity   *string         `json:"severity,omitempty"`
	Status     *string         `json:"status,omitempty"`
	EventType  string          `json:"event_type"`
	Content    string          `json:"content"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
	OccurredAt *time.Time      `json:"occurred_at,omitempty"`
}

// IncidentHandler implements kafka.Handler for the incidents.raw topic.
//
// Postgres write is the source of truth — failure here returns an error so the
// worker retries. The Redis timeline write is best-effort (warn on failure)
// because durability is owned by Postgres; Redis is a hot read cache.
type IncidentHandler struct {
	DB     *postgres.Store
	Redis  *idiqredis.Client
	Logger zerolog.Logger
}

func NewIncidentHandler(db *postgres.Store, r *idiqredis.Client, l zerolog.Logger) *IncidentHandler {
	return &IncidentHandler{DB: db, Redis: r, Logger: l}
}

func (h *IncidentHandler) Handle(ctx context.Context, msg kafka.Message) error {
	var ev IncidentEventMessage
	if err := json.Unmarshal(msg.Value, &ev); err != nil {
		return fmt.Errorf("unmarshal incidents.raw: %w", err)
	}
	if ev.TenantID == uuid.Nil {
		return errors.New("incidents.raw: missing tenant_id")
	}
	if ev.OccurredAt == nil {
		now := time.Now().UTC()
		ev.OccurredAt = &now
	}
	if len(ev.Metadata) == 0 {
		ev.Metadata = json.RawMessage(`{}`)
	}

	incidentID, err := h.resolveIncident(ctx, ev)
	if err != nil {
		return fmt.Errorf("resolve incident: %w", err)
	}

	event := &models.IncidentEvent{
		IncidentID: incidentID,
		EventType:  ev.EventType,
		Content:    ev.Content,
		Metadata:   ev.Metadata,
		OccurredAt: *ev.OccurredAt,
	}

	if err := h.DB.AppendIncidentEvent(ctx, event); err != nil {
		return fmt.Errorf("postgres append event: %w", err)
	}

	if err := h.Redis.AppendIncidentEvent(ctx, event); err != nil {
		// Best-effort: Postgres has the durable copy.
		h.Logger.Warn().Err(err).
			Str("incident_id", incidentID.String()).
			Msg("redis timeline write failed (postgres ok)")
	}

	return nil
}

// resolveIncident returns the incident ID, upserting from external_id if needed.
func (h *IncidentHandler) resolveIncident(ctx context.Context, ev IncidentEventMessage) (uuid.UUID, error) {
	if ev.IncidentID != nil {
		return *ev.IncidentID, nil
	}
	if ev.ExternalID == nil {
		return uuid.Nil, errors.New("need incident_id or external_id")
	}

	title := "Incident " + *ev.ExternalID
	if ev.Title != nil {
		title = *ev.Title
	}
	severity := models.SeverityMedium
	if ev.Severity != nil {
		severity = *ev.Severity
	}
	status := models.IncidentStatusFiring
	if ev.Status != nil {
		status = *ev.Status
	}

	incident, err := h.DB.UpsertIncident(ctx, &models.Incident{
		TenantID:   ev.TenantID,
		ExternalID: ev.ExternalID,
		Title:      title,
		Severity:   severity,
		Status:     status,
		StartedAt:  *ev.OccurredAt,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert incident: %w", err)
	}
	return incident.ID, nil
}
