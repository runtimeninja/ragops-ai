package chunker

import (
	"regexp"
	"strings"

	"github.com/incidentiq/backend/internal/models"
)

// RunbookChunker splits a markdown runbook at H2 (`## `) headers. Each chunk
// keeps the parent H1 as a context prefix so retrieval results remain useful
// even when only one section is returned. Sub-headings (H3+) stay inside
// their parent H2 chunk.
type RunbookChunker struct{}

var (
	h1Pattern = regexp.MustCompile(`(?m)^# +(.+)$`)
	h2Pattern = regexp.MustCompile(`(?m)^## +(.+)$`)
)

func (r *RunbookChunker) Chunk(title, content string) []ChunkOutput {
	parentH1 := title
	if m := h1Pattern.FindStringSubmatch(content); len(m) == 2 {
		parentH1 = strings.TrimSpace(m[1])
	}

	indices := h2Pattern.FindAllStringIndex(content, -1)
	if len(indices) == 0 {
		// No H2 sections — fall back to treating the whole doc as one chunk.
		return []ChunkOutput{{
			Content:     prefixWithTitle(parentH1, "", content),
			DocType:     models.SourceTypeRunbook,
			ServiceTags: extractServiceTags(content),
			TokenCount:  approxTokenCount(content),
		}}
	}

	// Pre-H2 preamble (if any) gets its own chunk so we don't lose it.
	out := make([]ChunkOutput, 0, len(indices)+1)
	if first := indices[0][0]; first > 0 {
		preamble := strings.TrimSpace(content[:first])
		if preamble != "" {
			out = append(out, ChunkOutput{
				Content:     prefixWithTitle(parentH1, "Overview", preamble),
				DocType:     models.SourceTypeRunbook,
				ServiceTags: extractServiceTags(preamble),
				TokenCount:  approxTokenCount(preamble),
			})
		}
	}

	for i, span := range indices {
		end := len(content)
		if i+1 < len(indices) {
			end = indices[i+1][0]
		}
		section := content[span[0]:end]
		// Section header on first line, rest is body.
		nl := strings.IndexByte(section, '\n')
		var heading, body string
		if nl < 0 {
			heading = strings.TrimPrefix(section, "## ")
			body = ""
		} else {
			heading = strings.TrimSpace(strings.TrimPrefix(section[:nl], "## "))
			body = strings.TrimSpace(section[nl+1:])
		}
		if heading == "" && body == "" {
			continue
		}
		text := prefixWithTitle(parentH1, heading, body)
		out = append(out, ChunkOutput{
			Content:     text,
			DocType:     models.SourceTypeRunbook,
			ServiceTags: extractServiceTags(text),
			TokenCount:  approxTokenCount(text),
		})
	}
	return out
}

// prefixWithTitle adds parent context to a chunk so retrieval matches survive
// when the doc title or H1 is the most relevant signal but the body wasn't
// quoted in the user's query.
func prefixWithTitle(h1, h2, body string) string {
	var b strings.Builder
	if h1 != "" {
		b.WriteString("# ")
		b.WriteString(h1)
		b.WriteString("\n\n")
	}
	if h2 != "" {
		b.WriteString("## ")
		b.WriteString(h2)
		b.WriteString("\n\n")
	}
	b.WriteString(body)
	return b.String()
}
