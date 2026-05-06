package chunker

import (
	"bufio"
	"regexp"
	"strings"
)

// LogChunker groups log lines by correlation or trace ID rather than fixed
// token windows. A single trace ID's lines are far more useful together as a
// retrieval unit than as a span across two arbitrary chunk boundaries.
//
// Falls back to GenericChunker behaviour if no IDs are detected.
type LogChunker struct {
	// MaxChunkChars caps a single trace's chunk size; very long traces are
	// split into smaller chunks at line boundaries to avoid running out of
	// embed context.
	MaxChunkChars int
}

// Recognises trace_id, request_id, correlation_id, x-request-id (case-insens).
// Matches both `trace_id=abc123` and `"trace_id":"abc123"` formats.
var idPattern = regexp.MustCompile(`(?i)(?:trace[_-]id|request[_-]id|correlation[_-]id|x-request-id)["':= ]+([a-zA-Z0-9-]{6,})`)

func (l *LogChunker) Chunk(title, content string) []ChunkOutput {
	if l.MaxChunkChars == 0 {
		l.MaxChunkChars = 4000
	}

	groups := map[string]*strings.Builder{}
	order := []string{} // preserve first-seen order for deterministic output
	noID := &strings.Builder{}

	scanner := bufio.NewScanner(strings.NewReader(content))
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // tolerate long log lines
	for scanner.Scan() {
		line := scanner.Text()
		m := idPattern.FindStringSubmatch(line)
		if len(m) < 2 {
			noID.WriteString(line)
			noID.WriteByte('\n')
			continue
		}
		id := m[1]
		bldr, ok := groups[id]
		if !ok {
			bldr = &strings.Builder{}
			groups[id] = bldr
			order = append(order, id)
		}
		bldr.WriteString(line)
		bldr.WriteByte('\n')
	}

	out := make([]ChunkOutput, 0, len(order)+1)
	for _, id := range order {
		text := strings.TrimRight(groups[id].String(), "\n")
		// Split oversized traces at line boundaries (rare but possible for
		// a chatty service over a long session).
		for _, slice := range splitOnLines(text, l.MaxChunkChars) {
			out = append(out, ChunkOutput{
				Content:     "trace_id=" + id + "\n" + slice,
				DocType:     "logs",
				ServiceTags: append(extractServiceTags(slice), "trace:"+id),
				TokenCount:  approxTokenCount(slice),
			})
		}
	}

	// Stragglers (lines with no detectable ID) get bundled together so they
	// remain searchable. If completely empty, skip.
	if rest := strings.TrimSpace(noID.String()); rest != "" {
		for _, slice := range splitOnLines(rest, l.MaxChunkChars) {
			out = append(out, ChunkOutput{
				Content:     slice,
				DocType:     "logs",
				ServiceTags: extractServiceTags(slice),
				TokenCount:  approxTokenCount(slice),
			})
		}
	}
	return out
}

// splitOnLines greedily packs lines into slices ≤ maxChars. Never breaks a
// single line, so a malformed multi-MB line yields one oversized chunk
// (acceptable: it will get truncated by the embedder if needed).
func splitOnLines(s string, maxChars int) []string {
	if len(s) <= maxChars {
		return []string{s}
	}
	var out []string
	var b strings.Builder
	for _, line := range strings.Split(s, "\n") {
		if b.Len() > 0 && b.Len()+len(line)+1 > maxChars {
			out = append(out, b.String())
			b.Reset()
		}
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(line)
	}
	if b.Len() > 0 {
		out = append(out, b.String())
	}
	return out
}
