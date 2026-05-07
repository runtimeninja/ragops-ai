package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/incidentiq/backend/internal/auth"
	"github.com/incidentiq/backend/internal/httpx"
	"github.com/incidentiq/backend/internal/models"
	"github.com/incidentiq/backend/internal/postmortem"
	"github.com/incidentiq/backend/internal/store/postgres"
)

type incidentRequest struct {
	ExternalID       *string    `json:"external_id,omitempty"`
	Title            string     `json:"title"`
	Severity         string     `json:"severity"`
	Status           string     `json:"status"`
	AffectedServices []string   `json:"affected_services"`
	StartedAt        time.Time  `json:"started_at"`
	ResolvedAt       *time.Time `json:"resolved_at,omitempty"`
}

func (h *Handlers) ListIncidents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tenantID, err := auth.TenantIDFrom(ctx)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	incs, err := h.DB.ListIncidents(ctx, tenantID, limit, offset)
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("list incidents failed")
		httpx.WriteError(w, http.StatusInternalServerError, "list_failed", "")
		return
	}
	// Marshal as [] not null when empty — frontend list pages assume Array.
	if incs == nil {
		incs = []models.Incident{}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"incidents": incs})
}

func (h *Handlers) UpsertIncident(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tenantID, err := auth.TenantIDFrom(ctx)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "")
		return
	}
	var req incidentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	if req.Title == "" || req.Severity == "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "title and severity are required")
		return
	}
	if req.Status == "" {
		req.Status = models.IncidentStatusFiring
	}
	if req.StartedAt.IsZero() {
		req.StartedAt = time.Now().UTC()
	}
	// If the caller marked the incident resolved but didn't supply a
	// resolved_at, stamp it now so the worker can compute duration.
	if req.Status == models.IncidentStatusResolved && req.ResolvedAt == nil {
		now := time.Now().UTC()
		req.ResolvedAt = &now
	}

	out, err := h.DB.UpsertIncident(ctx, &models.Incident{
		TenantID:         tenantID,
		ExternalID:       req.ExternalID,
		Title:            req.Title,
		Severity:         req.Severity,
		Status:           req.Status,
		AffectedServices: req.AffectedServices,
		StartedAt:        req.StartedAt,
		ResolvedAt:       req.ResolvedAt,
	})
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("upsert incident failed")
		httpx.WriteError(w, http.StatusInternalServerError, "upsert_failed", "")
		return
	}

	// If this upsert resolved the incident, kick off async postmortem generation.
	// Publish failures only log — the incident state is already saved and the
	// user can re-trigger from the detail page if needed.
	if out.Status == models.IncidentStatusResolved {
		if err := publishIncidentResolved(ctx, h, out.TenantID, out.ID); err != nil {
			zerolog.Ctx(ctx).Warn().Err(err).Msg("publish incidents.resolved failed (incident saved)")
		}
	}

	httpx.WriteJSON(w, http.StatusOK, out)
}

// publishIncidentResolved publishes a tiny envelope to incidents.resolved so
// the postmortem worker can pick the incident up and generate a draft. Kept
// in this file (not the postmortem handler) because both UpsertIncident and
// TriggerPostmortem call it.
func publishIncidentResolved(ctx context.Context, h *Handlers, tenantID, incidentID uuid.UUID) error {
	payload, err := json.Marshal(postmortem.ResolvedMessage{
		TenantID:   tenantID,
		IncidentID: incidentID,
	})
	if err != nil {
		return err
	}
	return h.Producer.Publish(ctx, "incidents.resolved", []byte(incidentID.String()), payload)
}

func (h *Handlers) GetIncident(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tenantID, err := auth.TenantIDFrom(ctx)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid id")
		return
	}

	inc, err := h.DB.GetIncident(ctx, tenantID, id)
	if err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "incident not found")
			return
		}
		zerolog.Ctx(ctx).Error().Err(err).Msg("get incident failed")
		httpx.WriteError(w, http.StatusInternalServerError, "get_failed", "")
		return
	}

	// Live timeline: prefer Redis, fall back to Postgres.
	timeline, _ := h.Redis.GetIncidentTimeline(ctx, id)
	if len(timeline) == 0 {
		t, err := h.DB.GetIncidentContext(ctx, id)
		if err != nil {
			zerolog.Ctx(ctx).Warn().Err(err).Msg("postgres timeline lookup failed")
		}
		timeline = t
	}
	if timeline == nil {
		timeline = []models.IncidentEvent{}
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"incident": inc,
		"timeline": timeline,
	})
}
