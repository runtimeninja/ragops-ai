package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/incidentiq/backend/internal/models"
)

// UpsertChunk inserts or updates a chunk. The (document_id, chunk_index)
// uniqueness lets the embedder safely re-process documents without duplicating
// rows; the embedding is replaced with the freshly-computed value.
func (s *Store) UpsertChunk(ctx context.Context, c *models.Chunk) error {
	if len(c.Embedding) == 0 {
		return fmt.Errorf("upsert chunk: embedding required")
	}
	const q = `
		INSERT INTO chunks (
			document_id, tenant_id, content, embedding, chunk_index,
			doc_type, service_tags, token_count
		)
		VALUES ($1, $2, $3, $4::halfvec, $5, $6, $7, $8)
		ON CONFLICT (document_id, chunk_index) DO UPDATE SET
			content      = EXCLUDED.content,
			embedding    = EXCLUDED.embedding,
			doc_type     = EXCLUDED.doc_type,
			service_tags = EXCLUDED.service_tags,
			token_count  = EXCLUDED.token_count
	`
	_, err := s.Pool.Exec(ctx, q,
		c.DocumentID, c.TenantID, c.Content, formatHalfvec(c.Embedding),
		c.ChunkIndex, c.DocType, c.ServiceTags, c.TokenCount,
	)
	if err != nil {
		return fmt.Errorf("upsert chunk: %w", err)
	}
	return nil
}

// HybridSearch combines BM25 (lexical) and ANN (semantic) retrieval and merges
// the two ranked lists with Reciprocal Rank Fusion (RRF):
//
//	rrf_score = 1/(k + rank_bm25) + 1/(k + rank_ann)
//
// where k=60 is the constant from the original Cormack et al. paper.
//
// The function returns at most `limit` chunks, ordered by RRF score desc.
// Results are scoped by tenant_id and optionally filtered by doc_type.
//
// candidatePool controls how many results each side retrieves before fusion.
// 50 is a good default; raising it improves recall at modest cost.
func (s *Store) HybridSearch(
	ctx context.Context,
	tenantID uuid.UUID,
	query string,
	embedding []float32,
	limit int,
	docTypeFilter []string,
) ([]models.ScoredChunk, error) {
	if limit <= 0 {
		limit = 10
	}
	const candidatePool = 50

	// Build optional doc_type filter as an additional WHERE predicate. We pass
	// the slice as $5 (text[]) and use ANY() — pgx encodes []string natively.
	var docFilterSQL string
	args := []any{tenantID, query, formatHalfvec(embedding), candidatePool}
	if len(docTypeFilter) > 0 {
		docFilterSQL = " AND doc_type = ANY($5)"
		args = append(args, docTypeFilter)
	}
	args = append(args, limit) // last param: final LIMIT
	limitParam := fmt.Sprintf("$%d", len(args))

	q := fmt.Sprintf(`
		WITH bm25 AS (
			SELECT id,
			       ROW_NUMBER() OVER (
			           ORDER BY ts_rank(tsv, plainto_tsquery('english', $2)) DESC
			       ) AS rnk
			FROM chunks
			WHERE tenant_id = $1
			  AND tsv @@ plainto_tsquery('english', $2)
			  %s
			LIMIT $4
		),
		ann AS (
			SELECT id,
			       ROW_NUMBER() OVER (ORDER BY embedding <=> $3::halfvec) AS rnk
			FROM (
				SELECT id, embedding
				FROM chunks
				WHERE tenant_id = $1 %s
				ORDER BY embedding <=> $3::halfvec
				LIMIT $4
			) t
		),
		combined AS (
			SELECT
				COALESCE(b.id, a.id) AS id,
				COALESCE(1.0/(60.0 + b.rnk), 0) + COALESCE(1.0/(60.0 + a.rnk), 0) AS score
			FROM bm25 b
			FULL OUTER JOIN ann a ON b.id = a.id
		)
		SELECT
			c.id, c.document_id, c.tenant_id, c.content, c.chunk_index,
			c.doc_type, c.service_tags, c.token_count, c.created_at,
			cb.score
		FROM combined cb
		JOIN chunks c ON c.id = cb.id
		WHERE c.tenant_id = $1
		ORDER BY cb.score DESC
		LIMIT %s
	`, docFilterSQL, docFilterSQL, limitParam)

	rows, err := s.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("hybrid search: %w", err)
	}
	defer rows.Close()

	var out []models.ScoredChunk
	for rows.Next() {
		var c models.Chunk
		var score float64
		if err := rows.Scan(
			&c.ID, &c.DocumentID, &c.TenantID, &c.Content, &c.ChunkIndex,
			&c.DocType, &c.ServiceTags, &c.TokenCount, &c.CreatedAt,
			&score,
		); err != nil {
			return nil, fmt.Errorf("scan hybrid result: %w", err)
		}
		cc := c
		out = append(out, models.ScoredChunk{Chunk: &cc, Score: score})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate hybrid results: %w", err)
	}
	return out, nil
}

// CountChunksForDocument returns the number of chunks indexed for a document.
// Used by the documents list endpoint to show indexing progress.
func (s *Store) CountChunksForDocument(ctx context.Context, documentID uuid.UUID) (int, error) {
	const q = `SELECT COUNT(*) FROM chunks WHERE document_id = $1`
	var n int
	if err := s.Pool.QueryRow(ctx, q, documentID).Scan(&n); err != nil {
		return 0, fmt.Errorf("count chunks: %w", err)
	}
	return n, nil
}
