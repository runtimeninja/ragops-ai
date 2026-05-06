package main

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/incidentiq/backend/internal/auth"
	"github.com/incidentiq/backend/internal/httpx"
	"github.com/incidentiq/backend/internal/models"
	"github.com/incidentiq/backend/internal/store/postgres"
)

// TriggerPostmortem creates a draft postmortem record so the writer worker
// can pick it up. The actual generation happens asynchronously in the
// postmortem worker (cmd/postmortem) — Phase 1G wires the trigger via Kafka.
//
// For Phase 1C we just persist a draft shell; Phase 1G replaces this body
// with a Kafka publish to incidents.resolved.
func (h *Handlers) TriggerPostmortem(w http.ResponseWriter, r *http.Request) {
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

	// Verify the incident exists and belongs to this tenant.
	if _, err := h.DB.GetIncident(ctx, tenantID, id); err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "incident not found")
			return
		}
		zerolog.Ctx(ctx).Error().Err(err).Msg("get incident for postmortem trigger failed")
		httpx.WriteError(w, http.StatusInternalServerError, "lookup_failed", "")
		return
	}

	pm, err := h.DB.SavePostmortem(ctx, &models.Postmortem{
		IncidentID: id,
		TenantID:   tenantID,
		Content:    json.RawMessage(`{}`),
		Status:     models.PostmortemStatusDraft,
	})
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("save postmortem draft failed")
		httpx.WriteError(w, http.StatusInternalServerError, "save_failed", "")
		return
	}

	httpx.WriteJSON(w, http.StatusAccepted, map[string]any{
		"postmortem": pm,
		"message":    "draft created; generation will run asynchronously",
	})
}

func (h *Handlers) GetPostmortem(w http.ResponseWriter, r *http.Request) {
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
	pm, err := h.DB.GetPostmortemByIncident(ctx, tenantID, id)
	if err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "postmortem not found")
			return
		}
		zerolog.Ctx(ctx).Error().Err(err).Msg("get postmortem failed")
		httpx.WriteError(w, http.StatusInternalServerError, "get_failed", "")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pm)
}
