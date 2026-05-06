// Package chunker turns a raw document into retrieval-friendly chunks.
//
// Strategies are picked based on source_type. Each strategy produces text
// chunks plus structural metadata (doc_type, service_tags, token_count).
// The embedder adds the vector; the postgres store persists the row.
package chunker

import (
	"regexp"
	"strings"

	"github.com/incidentiq/backend/internal/models"
)

// ChunkOutput is the pre-embedding representation of a chunk.
type ChunkOutput struct {
	Content     string
	DocType     string
	ServiceTags []string
	TokenCount  int
}

// Chunker is the strategy interface. Implementations are stateless so a
// single instance is safe for concurrent use.
type Chunker interface {
	Chunk(title, content string) []ChunkOutput
}

// Dispatcher routes a document to the right chunker by source_type.
// Falls back to GenericChunker for unknown types.
type Dispatcher struct {
	Runbook    Chunker
	Postmortem Chunker
	Log        Chunker
	Generic    Chunker
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		Runbook:    &RunbookChunker{},
		Postmortem: &PostmortemChunker{},
		Log:        &LogChunker{},
		Generic:    &GenericChunker{TokensPerChunk: 512, OverlapTokens: 50},
	}
}

// For routes the document to the right chunker by source_type and returns
// the chunks. Caller passes title separately so chunkers can include it as
// context (e.g. as a prefix on each chunk).
func (d *Dispatcher) For(sourceType string) Chunker {
	switch sourceType {
	case models.SourceTypeRunbook:
		return d.Runbook
	case models.SourceTypePostmortem:
		return d.Postmortem
	case "logs", "log":
		return d.Log
	default:
		return d.Generic
	}
}

// approxTokenCount is the cheap ceiling used across chunkers. Real tokeniser
// agreement is not required — this drives sizing decisions only, not billing.
// English text averages ~4 chars/token across BPE tokenisers.
func approxTokenCount(s string) int {
	return (len(s) + 3) / 4
}

// extractServiceTags pulls likely service identifiers out of free-form text.
// Conservative: only matches identifiers that *look* like service names
// (contain a recognisable suffix like -service, -api, -worker, -db).
//
// False positives here just add noise to filtering; false negatives degrade
// the doc-type filter. Lean toward recall.
var serviceTagPattern = regexp.MustCompile(`(?i)\b([a-z][a-z0-9]*(?:-[a-z0-9]+)*-(?:service|api|worker|db|queue|cache))\b`)

func extractServiceTags(s string) []string {
	matches := serviceTagPattern.FindAllStringSubmatch(s, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(matches))
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		tag := strings.ToLower(m[1])
		if _, ok := seen[tag]; ok {
			continue
		}
		seen[tag] = struct{}{}
		out = append(out, tag)
	}
	return out
}
