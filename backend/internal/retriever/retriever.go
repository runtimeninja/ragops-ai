// Package retriever orchestrates the read path: embed query → hybrid search
// (BM25 + ANN + RRF) → optional rerank → optional incident timeline merge.
package retriever

import (
	"context"
	"errors"
	"fmt"

	"github.com/rs/zerolog"

	"github.com/incidentiq/backend/internal/embedder"
	"github.com/incidentiq/backend/internal/models"
	"github.com/incidentiq/backend/internal/reranker"
	"github.com/incidentiq/backend/internal/store/postgres"
	idiqredis "github.com/incidentiq/backend/internal/store/redis"
)

type Retriever struct {
	Embedder embedder.Embedder
	DB       *postgres.Store
	Redis    *idiqredis.Client
	Reranker *reranker.Client // optional; nil disables reranking

	// CandidatePool overrides the post-fusion list size handed to the reranker.
	// Default 25 — the cross-encoder is the most expensive step in the pipeline.
	CandidatePool int
}

func New(e embedder.Embedder, db *postgres.Store, r *idiqredis.Client, rk *reranker.Client) *Retriever {
	return &Retriever{Embedder: e, DB: db, Redis: r, Reranker: rk, CandidatePool: 25}
}

type Result struct {
	Chunks   []models.ScoredChunk
	Timeline []models.IncidentEvent // populated only if RetrievalRequest.IncidentID is set
}

// Retrieve runs the full read pipeline. Each step is best-effort beyond
// hybrid search — reranking and timeline retrieval failures are logged and
// degrade gracefully rather than aborting the whole request.
func (r *Retriever) Retrieve(ctx context.Context, req models.RetrievalRequest) (*Result, error) {
	if req.Query == "" {
		return nil, errors.New("retrieve: empty query")
	}
	if req.Limit <= 0 {
		req.Limit = 10
	}
	log := zerolog.Ctx(ctx)

	// 1. Embed the query.
	embs, err := r.Embedder.EmbedBatch(ctx, []string{req.Query})
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}
	if len(embs) != 1 {
		return nil, fmt.Errorf("embedder returned %d vectors for 1 input", len(embs))
	}

	// 2. Hybrid search — pull a larger candidate pool so the reranker has
	//    enough material to reorder.
	pool := r.CandidatePool
	if pool < req.Limit {
		pool = req.Limit
	}
	candidates, err := r.DB.HybridSearch(ctx, req.TenantID, req.Query, embs[0], pool, req.DocTypeFilter)
	if err != nil {
		return nil, fmt.Errorf("hybrid search: %w", err)
	}

	// 3. Rerank (best effort).
	if r.Reranker != nil && len(candidates) > 1 {
		reranked, err := r.Reranker.Rerank(ctx, req.Query, candidates)
		if err != nil {
			log.Warn().Err(err).Msg("rerank failed; falling back to RRF order")
		} else {
			candidates = reranked
		}
	}

	if len(candidates) > req.Limit {
		candidates = candidates[:req.Limit]
	}

	// 4. Incident timeline (best effort: Redis hot path, postgres fallback).
	var timeline []models.IncidentEvent
	if req.IncidentID != nil {
		t, err := r.Redis.GetIncidentTimeline(ctx, *req.IncidentID)
		if err != nil {
			log.Warn().Err(err).Msg("redis timeline lookup failed; falling back to postgres")
		}
		if len(t) == 0 {
			t, err = r.DB.GetIncidentContext(ctx, *req.IncidentID)
			if err != nil {
				log.Warn().Err(err).Msg("postgres incident timeline lookup failed")
			}
		}
		timeline = t
	}

	return &Result{Chunks: candidates, Timeline: timeline}, nil
}
