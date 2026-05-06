// Package embedder computes vector embeddings for text. Two implementations:
//   - Ollama (local, used in dev)
//   - Bedrock + Cohere (production; not yet implemented)
//
// Both produce 1024-dim vectors so the postgres halfvec(1024) schema is
// stable across providers.
package embedder

import "context"

// Embedder is the strategy interface. Production code depends on this and
// never on a concrete implementation.
type Embedder interface {
	// EmbedBatch returns one vector per input string, in the same order.
	// If the upstream provider rejects the request (e.g. payload too large),
	// the implementation must split internally and present a single response.
	EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)

	// Dimensions returns the embedding dimensionality so callers can sanity
	// check before persisting.
	Dimensions() int
}
