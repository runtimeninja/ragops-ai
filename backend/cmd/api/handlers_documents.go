package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/incidentiq/backend/internal/auth"
	"github.com/incidentiq/backend/internal/httpx"
	"github.com/incidentiq/backend/internal/ingestion"
	"github.com/incidentiq/backend/internal/models"
	"github.com/incidentiq/backend/internal/store/postgres"
)

type createDocumentRequest struct {
	Title       string          `json:"title"`
	SourceType  string          `json:"source_type"`
	SourceURL   *string         `json:"source_url,omitempty"`
	Content     string          `json:"content"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
	ServiceTags []string        `json:"service_tags,omitempty"`
}

// CreateDocument persists the document and publishes a docs.updates event so
// the consumer chunks + embeds + indexes asynchronously. Returns 202 Accepted
// with the persisted document; chunks_count is 0 until the consumer processes it.
//
// Failure modes:
//   - DB insert fails -> 500, no Kafka publish
//   - Kafka publish fails after DB insert -> we return 500 but the document
//     row remains. A reconciler (TODO) would re-publish stale rows.
func (h *Handlers) CreateDocument(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := zerolog.Ctx(ctx)

	tenantID, err := auth.TenantIDFrom(ctx)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "")
		return
	}

	var req createDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	if req.Title == "" || req.Content == "" || req.SourceType == "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "title, source_type and content are required")
		return
	}

	doc, err := h.DB.CreateDocument(ctx, &models.Document{
		TenantID:   tenantID,
		Title:      req.Title,
		SourceType: req.SourceType,
		SourceURL:  req.SourceURL,
		Content:    req.Content,
		Metadata:   req.Metadata,
	})
	if err != nil {
		log.Error().Err(err).Msg("create document failed")
		httpx.WriteError(w, http.StatusInternalServerError, "create_failed", "")
		return
	}

	payload, err := json.Marshal(ingestion.DocumentRequested{
		DocumentID:  doc.ID,
		TenantID:    tenantID,
		ServiceTags: req.ServiceTags,
	})
	if err != nil {
		log.Error().Err(err).Msg("marshal docs.updates payload failed")
		httpx.WriteError(w, http.StatusInternalServerError, "marshal_failed", "")
		return
	}
	if err := h.Producer.Publish(ctx, "docs.updates", []byte(doc.ID.String()), payload); err != nil {
		log.Error().Err(err).Msg("publish docs.updates failed")
		httpx.WriteError(w, http.StatusInternalServerError, "publish_failed", "document persisted but indexing not queued")
		return
	}

	httpx.WriteJSON(w, http.StatusAccepted, map[string]any{
		"document": doc,
		"status":   "queued",
		"message":  "document queued for indexing; chunks will appear shortly",
	})
}

func (h *Handlers) ListDocuments(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tenantID, err := auth.TenantIDFrom(ctx)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	docs, err := h.DB.ListDocuments(ctx, tenantID, limit, offset)
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("list documents failed")
		httpx.WriteError(w, http.StatusInternalServerError, "list_failed", "")
		return
	}
	// Marshal as [] not null when empty — frontend list pages assume Array.
	if docs == nil {
		docs = []models.Document{}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"documents": docs})
}

func (h *Handlers) DeleteDocument(w http.ResponseWriter, r *http.Request) {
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
	if err := h.DB.DeleteDocument(ctx, tenantID, id); err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "document not found")
			return
		}
		zerolog.Ctx(ctx).Error().Err(err).Msg("delete document failed")
		httpx.WriteError(w, http.StatusInternalServerError, "delete_failed", "")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
