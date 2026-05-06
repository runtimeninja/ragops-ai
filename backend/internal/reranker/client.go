// Package reranker is an HTTP client for the FastAPI cross-encoder service.
// The service itself is built in Phase 1F (infra/docker/reranker/).
package reranker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/incidentiq/backend/internal/models"
)

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

func New(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type rerankRequest struct {
	Query    string         `json:"query"`
	Passages []rerankInput  `json:"passages"`
}

type rerankInput struct {
	ID      string `json:"id"`
	Content string `json:"content"`
}

type rerankResponse struct {
	Results []struct {
		ID    string  `json:"id"`
		Score float64 `json:"score"`
	} `json:"results"`
}

// Rerank rescore`s the candidates against the query and returns them sorted by
// the cross-encoder's relevance score (higher = more relevant). On error the
// caller should fall back to the input ordering rather than 500ing the request
// — reranking is a quality knob, not a correctness invariant.
func (c *Client) Rerank(ctx context.Context, query string, candidates []models.ScoredChunk) ([]models.ScoredChunk, error) {
	if len(candidates) == 0 {
		return candidates, nil
	}
	in := make([]rerankInput, 0, len(candidates))
	byID := make(map[string]models.ScoredChunk, len(candidates))
	for _, c := range candidates {
		if c.Chunk == nil {
			continue
		}
		id := c.Chunk.ID.String()
		in = append(in, rerankInput{ID: id, Content: c.Chunk.Content})
		byID[id] = c
	}

	body, err := json.Marshal(rerankRequest{Query: query, Passages: in})
	if err != nil {
		return nil, fmt.Errorf("marshal rerank request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.BaseURL+"/rerank", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build rerank request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call rerank: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("reranker %d: %s", resp.StatusCode, raw)
	}

	var parsed rerankResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode rerank response: %w", err)
	}

	out := make([]models.ScoredChunk, 0, len(parsed.Results))
	for _, r := range parsed.Results {
		orig, ok := byID[r.ID]
		if !ok {
			continue
		}
		out = append(out, models.ScoredChunk{Chunk: orig.Chunk, Score: r.Score})
	}
	return out, nil
}
