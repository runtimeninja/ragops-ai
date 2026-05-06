package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Source types accepted at ingestion. Matches the CHECK constraint in
// migrations/000002_documents.up.sql.
const (
	SourceTypeRunbook    = "runbook"
	SourceTypePostmortem = "postmortem"
	SourceTypeSlack      = "slack"
	SourceTypeGitHub     = "github"
	SourceTypeUpload     = "upload"
	SourceTypeOther      = "other"
)

type Document struct {
	ID         uuid.UUID       `json:"id"`
	TenantID   uuid.UUID       `json:"tenant_id"`
	Title      string          `json:"title"`
	SourceType string          `json:"source_type"`
	SourceURL  *string         `json:"source_url,omitempty"`
	Content    string          `json:"content"`
	Metadata   json.RawMessage `json:"metadata"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

type Chunk struct {
	ID          uuid.UUID `json:"id"`
	DocumentID  uuid.UUID `json:"document_id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	Content     string    `json:"content"`
	// Embedding is omitted from JSON responses; transmitting 1024 floats per
	// chunk would balloon the API payload with no value to the client.
	Embedding   []float32 `json:"-"`
	ChunkIndex  int       `json:"chunk_index"`
	DocType     string    `json:"doc_type"`
	ServiceTags []string  `json:"service_tags"`
	TokenCount  int       `json:"token_count"`
	CreatedAt   time.Time `json:"created_at"`
}

// ScoredChunk pairs a chunk with the relevance score returned by retrieval
// or reranking. The score scale depends on the source: RRF returns 0..~0.03,
// reranker returns logits roughly -10..10.
type ScoredChunk struct {
	Chunk *Chunk  `json:"chunk"`
	Score float64 `json:"score"`
}
