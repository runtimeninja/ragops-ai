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

// TriggerPostmortem creates an empty draft (so the editor has something to
// load immediately) and publishes to incidents.resolved so the postmortem
// worker generates real content. The worker upserts the same row keyed by
// incident_id.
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

	// Kick off async generation. Failure here is non-fatal: the user has the
	// empty draft and can re-trigger manually.
	if err := publishIncidentResolved(ctx, h, tenantID, id); err != nil {
		zerolog.Ctx(ctx).Warn().Err(err).Msg("publish incidents.resolved failed (draft saved)")
	}

	httpx.WriteJSON(w, http.StatusAccepted, map[string]any{
		"postmortem": pm,
		"status":     "queued",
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

// updatePostmortemRequest is the body shape for PUT /v1/postmortems/:id.
// `content` is sent as a freeform object — we re-marshal it so we don't trust
// the caller's raw bytes verbatim.
type updatePostmortemRequest struct {
	Content json.RawMessage `json:"content"`
	Status  string          `json:"status,omitempty"`
}

// UpdatePostmortem persists editor changes. Content is required; status is
// optional and defaults to the existing value.
func (h *Handlers) UpdatePostmortem(w http.ResponseWriter, r *http.Request) {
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

	var req updatePostmortemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	if len(req.Content) == 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "content is required")
		return
	}
	status := req.Status
	if status == "" {
		status = models.PostmortemStatusDraft
	}
	if status != models.PostmortemStatusDraft && status != models.PostmortemStatusPublished {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request",
			"status must be draft or published")
		return
	}

	pm, err := h.DB.UpdatePostmortem(ctx, tenantID, id, req.Content, status)
	if err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "postmortem not found")
			return
		}
		zerolog.Ctx(ctx).Error().Err(err).Msg("update postmortem failed")
		httpx.WriteError(w, http.StatusInternalServerError, "update_failed", "")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pm)
}

// PublishPostmortem flips status to "published". Convenience over UpdatePostmortem
// when the editor only wants to change status without resending content.
func (h *Handlers) PublishPostmortem(w http.ResponseWriter, r *http.Request) {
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
	// Re-marshal the existing content with the new status. We could use a
	// dedicated SQL UPDATE that touches only status, but reusing
	// UpdatePostmortem keeps the surface tiny.
	pm, err := h.DB.GetPostmortemByID(ctx, tenantID, id)
	if err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "postmortem not found")
			return
		}
		zerolog.Ctx(ctx).Error().Err(err).Msg("get postmortem failed")
		httpx.WriteError(w, http.StatusInternalServerError, "get_failed", "")
		return
	}
	updated, err := h.DB.UpdatePostmortem(ctx, tenantID, id, pm.Content, models.PostmortemStatusPublished)
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("publish postmortem failed")
		httpx.WriteError(w, http.StatusInternalServerError, "publish_failed", "")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, updated)
}
