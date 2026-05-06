package embedder

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"

	"github.com/rs/zerolog"
)

// OllamaEmbedder calls the local Ollama server's /api/embed endpoint.
//
// mxbai-embed-large outputs 1024-dim float32 vectors. The model is preloaded
// in docker-compose; the first inference per cold start can take a couple of
// seconds while Ollama loads weights into memory.
type OllamaEmbedder struct {
	BaseURL    string
	Model      string
	HTTPClient *http.Client
	BatchSize  int           // input strings per request; default 64
	Retries    int           // retries on 429/5xx; default 3
	BaseDelay  time.Duration // first backoff; doubles each attempt; default 200ms
}

// Compile-time interface check.
var _ Embedder = (*OllamaEmbedder)(nil)

func NewOllamaEmbedder(baseURL, model string) *OllamaEmbedder {
	return &OllamaEmbedder{
		BaseURL: baseURL,
		Model:   model,
		HTTPClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		BatchSize: 64,
		Retries:   3,
		BaseDelay: 200 * time.Millisecond,
	}
}

func (o *OllamaEmbedder) Dimensions() int { return 1024 }

type ollamaEmbedRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type ollamaEmbedResponse struct {
	Model      string      `json:"model"`
	Embeddings [][]float32 `json:"embeddings"`
}

func (o *OllamaEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	out := make([][]float32, 0, len(texts))
	for i := 0; i < len(texts); i += o.BatchSize {
		end := i + o.BatchSize
		if end > len(texts) {
			end = len(texts)
		}
		vecs, err := o.embedOne(ctx, texts[i:end])
		if err != nil {
			return nil, fmt.Errorf("embed batch %d-%d: %w", i, end, err)
		}
		out = append(out, vecs...)
	}
	return out, nil
}

func (o *OllamaEmbedder) embedOne(ctx context.Context, batch []string) ([][]float32, error) {
	payload, err := json.Marshal(ollamaEmbedRequest{Model: o.Model, Input: batch})
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	var lastErr error
	delay := o.BaseDelay
	for attempt := 0; attempt <= o.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
			delay = time.Duration(math.Min(float64(delay*2), float64(5*time.Second)))
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost,
			o.BaseURL+"/api/embed", bytes.NewReader(payload))
		if err != nil {
			return nil, fmt.Errorf("build request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := o.HTTPClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests {
			lastErr = fmt.Errorf("ollama %d: %s", resp.StatusCode, body)
			zerolog.Ctx(ctx).Warn().
				Int("status", resp.StatusCode).
				Int("attempt", attempt+1).
				Msg("ollama transient error, retrying")
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("ollama %d: %s", resp.StatusCode, body)
		}

		var parsed ollamaEmbedResponse
		if err := json.Unmarshal(body, &parsed); err != nil {
			return nil, fmt.Errorf("decode response: %w", err)
		}
		if len(parsed.Embeddings) != len(batch) {
			return nil, fmt.Errorf("ollama returned %d embeddings for %d inputs", len(parsed.Embeddings), len(batch))
		}
		return parsed.Embeddings, nil
	}
	if lastErr == nil {
		lastErr = errors.New("ollama: no response after retries")
	}
	return nil, lastErr
}
