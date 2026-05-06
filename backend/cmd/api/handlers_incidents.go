package main

import (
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
	httpx.WriteJSON(w, http.StatusOK, out)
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

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"incident": inc,
		"timeline": timeline,
	})
}
