package postmortem

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	idiqkafka "github.com/incidentiq/backend/internal/kafka"
	"github.com/incidentiq/backend/internal/models"
	"github.com/incidentiq/backend/internal/store/postgres"
)

// ResolvedMessage is the kafka payload published on incidents.resolved.
// Kept tiny on purpose — the worker pulls full state from postgres.
type ResolvedMessage struct {
	TenantID   uuid.UUID `json:"tenant_id"`
	IncidentID uuid.UUID `json:"incident_id"`
}

// Handler implements idiqkafka.Handler. One Handler instance is shared
// across worker goroutines; all dependencies are read-only after construction.
type Handler struct {
	DB     *postgres.Store
	Writer Writer
	Logger zerolog.Logger
}

func NewHandler(db *postgres.Store, w Writer, logger zerolog.Logger) *Handler {
	return &Handler{DB: db, Writer: w, Logger: logger}
}

// Handle processes one ResolvedMessage: fetch context → generate → persist.
// Returning an error triggers retry-with-backoff in the kafka worker; on
// final failure the message routes to the shared DLQ.
func (h *Handler) Handle(ctx context.Context, msg idiqkafka.Message) error {
	var rm ResolvedMessage
	if err := json.Unmarshal(msg.Value, &rm); err != nil {
		// Malformed payloads are non-retriable — fail fast so the DLQ
		// captures them on the first attempt.
		return fmt.Errorf("decode resolved msg: %w", err)
	}

	log := h.Logger.With().
		Str("tenant_id", rm.TenantID.String()).
		Str("incident_id", rm.IncidentID.String()).
		Logger()

	inc, err := h.DB.GetIncident(ctx, rm.TenantID, rm.IncidentID)
	if err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			// Incident was deleted between resolve + worker pickup. Don't retry.
			log.Warn().Msg("incident not found; skipping postmortem generation")
			return nil
		}
		return fmt.Errorf("get incident: %w", err)
	}

	timeline, err := h.DB.GetIncidentContext(ctx, rm.IncidentID)
	if err != nil {
		log.Warn().Err(err).Msg("timeline lookup failed; continuing with empty timeline")
		timeline = nil
	}

	// TODO Phase 1G+: fetch similar past postmortems via the retriever.
	// Skipped for v1 — empty similar list still produces a useful draft and
	// keeps the worker independent of the API's retriever wiring.
	in := WriteInput{
		Incident:           inc,
		Timeline:           timeline,
		SimilarPostmortems: nil,
	}

	content, err := h.Writer.Write(ctx, in)
	if err != nil {
		return fmt.Errorf("write postmortem: %w", err)
	}

	contentJSON, err := json.Marshal(content)
	if err != nil {
		return fmt.Errorf("marshal content: %w", err)
	}

	pm, err := h.DB.SavePostmortem(ctx, &models.Postmortem{
		IncidentID: rm.IncidentID,
		TenantID:   rm.TenantID,
		Content:    contentJSON,
		Status:     models.PostmortemStatusDraft,
	})
	if err != nil {
		return fmt.Errorf("save postmortem: %w", err)
	}

	log.Info().
		Str("postmortem_id", pm.ID.String()).
		Int("content_bytes", len(contentJSON)).
		Msg("postmortem draft generated")
	return nil
}
