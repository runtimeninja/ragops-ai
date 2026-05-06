package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	IncidentStatusFiring       = "firing"
	IncidentStatusAcknowledged = "acknowledged"
	IncidentStatusResolved     = "resolved"

	SeverityCritical = "critical"
	SeverityHigh     = "high"
	SeverityMedium   = "medium"
	SeverityLow      = "low"
	SeverityInfo     = "info"
)

type Incident struct {
	ID               uuid.UUID  `json:"id"`
	TenantID         uuid.UUID  `json:"tenant_id"`
	ExternalID       *string    `json:"external_id,omitempty"`
	Title            string     `json:"title"`
	Severity         string     `json:"severity"`
	Status           string     `json:"status"`
	AffectedServices []string   `json:"affected_services"`
	StartedAt        time.Time  `json:"started_at"`
	ResolvedAt       *time.Time `json:"resolved_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

type IncidentEvent struct {
	ID         uuid.UUID       `json:"id"`
	IncidentID uuid.UUID       `json:"incident_id"`
	EventType  string          `json:"event_type"`
	Content    string          `json:"content"`
	Metadata   json.RawMessage `json:"metadata"`
	OccurredAt time.Time       `json:"occurred_at"`
}
