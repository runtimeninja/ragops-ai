package chunker

import (
	"regexp"
	"strings"

	"github.com/incidentiq/backend/internal/models"
)

// PostmortemChunker walks canonical postmortem sections and emits one chunk
// per section: Summary, Timeline, Root Cause, Impact, Action Items, Lessons.
//
// Section detection accepts headings of any level and is case-insensitive,
// matching common conventions used in published postmortems. Unknown sections
// stay together as an additional "Other" chunk so we don't drop content.
type PostmortemChunker struct{}

// canonical section names → matched against heading text after lower-casing.
// Order matters: more specific names first (`action items` before `actions`).
var postmortemSections = []string{
	"summary",
	"timeline",
	"root cause",
	"contributing factors",
	"impact",
	"action items",
	"lessons learned",
}

var headingPattern = regexp.MustCompile(`(?m)^#{1,6} +(.+?)\s*$`)

func (p *PostmortemChunker) Chunk(title, content string) []ChunkOutput {
	indices := headingPattern.FindAllStringIndex(content, -1)
	subs := headingPattern.FindAllStringSubmatch(content, -1)
	if len(indices) == 0 {
		return []ChunkOutput{{
			Content:     prefixWithTitle(title, "", content),
			DocType:     models.SourceTypePostmortem,
			ServiceTags: extractServiceTags(content),
			TokenCount:  approxTokenCount(content),
		}}
	}

	out := make([]ChunkOutput, 0, len(indices))
	for i, span := range indices {
		end := len(content)
		if i+1 < len(indices) {
			end = indices[i+1][0]
		}
		section := strings.TrimSpace(content[span[0]:end])
		heading := strings.TrimSpace(subs[i][1])
		body := strings.TrimSpace(stripFirstLine(section))

		// Tag whether this is a canonical section so retrieval can prefer
		// real sections over loose mid-document headings.
		canonical := matchPostmortemSection(heading)
		if canonical == "" {
			canonical = strings.ToLower(heading)
		}

		text := prefixWithTitle(title, heading, body)
		out = append(out, ChunkOutput{
			Content:     text,
			DocType:     models.SourceTypePostmortem,
			ServiceTags: append(extractServiceTags(text), "section:"+slugify(canonical)),
			TokenCount:  approxTokenCount(text),
		})
	}
	return out
}

func stripFirstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[i+1:]
	}
	return ""
}

func matchPostmortemSection(heading string) string {
	h := strings.ToLower(heading)
	for _, canon := range postmortemSections {
		if strings.Contains(h, canon) {
			return canon
		}
	}
	return ""
}

func slugify(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
			out = append(out, c)
		case c >= 'A' && c <= 'Z':
			out = append(out, c+32)
		case c == ' ' || c == '-' || c == '_':
			if len(out) > 0 && out[len(out)-1] != '-' {
				out = append(out, '-')
			}
		}
	}
	return strings.Trim(string(out), "-")
}
