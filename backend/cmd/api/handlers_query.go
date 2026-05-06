package main

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/incidentiq/backend/internal/auth"
	"github.com/incidentiq/backend/internal/httpx"
	"github.com/incidentiq/backend/internal/models"
)

type queryRequest struct {
	Query      string   `json:"query"`
	IncidentID *string  `json:"incident_id,omitempty"`
	DocTypes   []string `json:"doc_types,omitempty"`
	Limit      int      `json:"limit,omitempty"`
}

// Query is the SSE-streaming RAG endpoint. It runs retrieval synchronously
// (fast: ~50ms) then streams the LLM response token-by-token.
//
// Stream protocol matches what the frontend's useSSEQuery hook expects:
//   data: {"type":"token","content":"..."}\n\n
//   data: {"type":"done","sources":[...]}\n\n
//   data: [DONE]\n\n
//
// Errors after headers have been sent become inline error events. Errors
// before headers are sent are JSON 4xx/5xx responses.
func (h *Handlers) Query(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := zerolog.Ctx(ctx)

	var req queryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid json body")
		return
	}
	if req.Query == "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "query is required")
		return
	}
	if req.Limit <= 0 || req.Limit > 50 {
		req.Limit = 10
	}

	tenantID, err := auth.TenantIDFrom(ctx)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "auth required")
		return
	}

	var incID *uuid.UUID
	if req.IncidentID != nil && *req.IncidentID != "" {
		id, err := uuid.Parse(*req.IncidentID)
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid incident_id")
			return
		}
		incID = &id
	}

	res, err := h.Retriever.Retrieve(ctx, models.RetrievalRequest{
		TenantID:      tenantID,
		Query:         req.Query,
		IncidentID:    incID,
		Limit:         req.Limit,
		DocTypeFilter: req.DocTypes,
	})
	if err != nil {
		log.Error().Err(err).Msg("retrieve failed")
		httpx.WriteError(w, http.StatusInternalServerError, "retrieve_failed", "")
		return
	}

	// From here on we stream — failures must be inline events, not status codes.
	httpx.SetSSEHeaders(w)
	w.WriteHeader(http.StatusOK)

	if err := h.Generator.StreamResponse(ctx, models.GenerationRequest{
		Query:            req.Query,
		Sources:          res.Chunks,
		IncidentTimeline: res.Timeline,
	}, w); err != nil {
		log.Error().Err(err).Msg("generation stream failed")
		_ = httpx.WriteSSEEvent(w, map[string]any{"type": "error", "message": "generation failed"})
	}
}
