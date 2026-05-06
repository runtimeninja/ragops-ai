package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	PostmortemStatusDraft     = "draft"
	PostmortemStatusPublished = "published"
)

// Postmortem.Content is intentionally a free-form JSON blob: the LLM-generated
// structure (summary/timeline/root_cause/etc.) may evolve, and storing it as
// JSONB lets us add sections without DB migrations.
type Postmortem struct {
	ID         uuid.UUID       `json:"id"`
	IncidentID uuid.UUID       `json:"incident_id"`
	TenantID   uuid.UUID       `json:"tenant_id"`
	Content    json.RawMessage `json:"content"`
	Status     string          `json:"status"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

// PostmortemContent is the canonical structure emitted by the postmortem
// writer. Stored serialised in Postmortem.Content; consumers that want
// structured access decode into this type.
type PostmortemContent struct {
	Summary             string                 `json:"summary"`
	Timeline            []TimelineEntry        `json:"timeline"`
	RootCause           string                 `json:"root_cause"`
	ContributingFactors []string               `json:"contributing_factors"`
	Impact              ImpactSummary          `json:"impact"`
	ActionItems         []ActionItem           `json:"action_items"`
	LessonsLearned      string                 `json:"lessons_learned"`
}

type TimelineEntry struct {
	Time   time.Time `json:"time"`
	Event  string    `json:"event"`
	Source string    `json:"source"`
}

type ImpactSummary struct {
	DurationMins           int      `json:"duration_mins"`
	AffectedUsersEstimate  int      `json:"affected_users_estimate"`
	Services               []string `json:"services"`
}

type ActionItem struct {
	Owner    string     `json:"owner"`
	Task     string     `json:"task"`
	Priority string     `json:"priority"`
	DueDate  *time.Time `json:"due_date,omitempty"`
}
