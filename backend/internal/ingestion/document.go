// Package ingestion contains topic handlers shared between the Kafka consumer
// and direct callers (tests, sync paths). Keeping the per-message logic out
// of cmd/consumer makes it unit-testable without spinning up a broker.
package ingestion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/incidentiq/backend/internal/chunker"
	"github.com/incidentiq/backend/internal/embedder"
	"github.com/incidentiq/backend/internal/kafka"
	"github.com/incidentiq/backend/internal/models"
	"github.com/incidentiq/backend/internal/store/postgres"
)

// DocumentRequested is the wire shape on the docs.updates topic. The API
// publishes one of these after inserting a document; the consumer fetches the
// row, chunks it, embeds, and writes chunks back.
type DocumentRequested struct {
	DocumentID  uuid.UUID `json:"document_id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	ServiceTags []string  `json:"service_tags,omitempty"`
}

// DocumentHandler implements kafka.Handler for the docs.updates topic.
type DocumentHandler struct {
	DB       *postgres.Store
	Embedder embedder.Embedder
	Chunker  *chunker.Dispatcher
	Logger   zerolog.Logger
}

func NewDocumentHandler(db *postgres.Store, e embedder.Embedder, c *chunker.Dispatcher, l zerolog.Logger) *DocumentHandler {
	return &DocumentHandler{DB: db, Embedder: e, Chunker: c, Logger: l}
}

// Handle satisfies kafka.Handler.
func (h *DocumentHandler) Handle(ctx context.Context, msg kafka.Message) error {
	var req DocumentRequested
	if err := json.Unmarshal(msg.Value, &req); err != nil {
		return fmt.Errorf("unmarshal docs.updates: %w", err)
	}
	if req.DocumentID == uuid.Nil || req.TenantID == uuid.Nil {
		return errors.New("docs.updates: missing document_id or tenant_id")
	}
	return h.Process(ctx, req)
}

// Process runs the chunk → embed → upsert pipeline for a single document.
// Exposed separately so tests can drive the pipeline without Kafka.
func (h *DocumentHandler) Process(ctx context.Context, req DocumentRequested) error {
	log := h.Logger.With().
		Str("document_id", req.DocumentID.String()).
		Str("tenant_id", req.TenantID.String()).
		Logger()

	doc, err := h.DB.GetDocument(ctx, req.TenantID, req.DocumentID)
	if err != nil {
		return fmt.Errorf("get document: %w", err)
	}

	chunkOuts := h.Chunker.For(doc.SourceType).Chunk(doc.Title, doc.Content)
	if len(chunkOuts) == 0 {
		log.Warn().Msg("chunker produced 0 chunks; skipping embed")
		return nil
	}

	texts := make([]string, len(chunkOuts))
	for i, c := range chunkOuts {
		texts[i] = c.Content
	}
	embeddings, err := h.Embedder.EmbedBatch(ctx, texts)
	if err != nil {
		return fmt.Errorf("embed chunks: %w", err)
	}
	if len(embeddings) != len(chunkOuts) {
		return fmt.Errorf("embed mismatch: got %d for %d chunks", len(embeddings), len(chunkOuts))
	}

	for i, c := range chunkOuts {
		// Caller-provided tags are merged with chunker-extracted ones (later wins).
		tags := append([]string{}, c.ServiceTags...)
		tags = append(tags, req.ServiceTags...)
		if err := h.DB.UpsertChunk(ctx, &models.Chunk{
			DocumentID:  doc.ID,
			TenantID:    req.TenantID,
			Content:     c.Content,
			Embedding:   embeddings[i],
			ChunkIndex:  i,
			DocType:     c.DocType,
			ServiceTags: tags,
			TokenCount:  c.TokenCount,
		}); err != nil {
			return fmt.Errorf("upsert chunk %d: %w", i, err)
		}
	}

	// TODO(phase-3): also write chunk text to S3/MinIO for audit + replay.

	log.Info().Int("chunks", len(chunkOuts)).Msg("document indexed")
	return nil
}
