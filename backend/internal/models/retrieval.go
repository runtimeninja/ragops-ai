package models

import "github.com/google/uuid"

// RetrievalRequest is the input to retriever.Retrieve.
type RetrievalRequest struct {
	TenantID      uuid.UUID
	Query         string
	IncidentID    *uuid.UUID // optional — pulls live incident timeline if set
	Limit         int        // final number of chunks to return after rerank
	DocTypeFilter []string   // restrict to these source types (empty = all)
}

// GenerationRequest is the input to generator.StreamResponse.
type GenerationRequest struct {
	Query    string
	Sources  []ScoredChunk
	IncidentTimeline []IncidentEvent // empty if no incident_id provided
}
