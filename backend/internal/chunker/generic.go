package chunker

import "strings"

// GenericChunker is the recursive character splitter used when no structural
// strategy applies. Splits at the most "natural" boundaries first
// (paragraph → sentence → word) and falls back to hard char cuts only as a
// last resort.
type GenericChunker struct {
	TokensPerChunk int // approx target size; default 512
	OverlapTokens  int // approx overlap between adjacent chunks; default 50
}

func (g *GenericChunker) Chunk(title, content string) []ChunkOutput {
	if g.TokensPerChunk == 0 {
		g.TokensPerChunk = 512
	}
	maxChars := g.TokensPerChunk * 4
	overlap := g.OverlapTokens * 4

	if len(content) <= maxChars {
		return []ChunkOutput{{
			Content:     prefixWithTitle(title, "", content),
			DocType:     "generic",
			ServiceTags: extractServiceTags(content),
			TokenCount:  approxTokenCount(content),
		}}
	}

	pieces := recursiveSplit(content, maxChars, []string{"\n\n", "\n", ". ", " ", ""})
	pieces = mergeWithOverlap(pieces, maxChars, overlap)

	out := make([]ChunkOutput, 0, len(pieces))
	for _, p := range pieces {
		text := prefixWithTitle(title, "", p)
		out = append(out, ChunkOutput{
			Content:     text,
			DocType:     "generic",
			ServiceTags: extractServiceTags(p),
			TokenCount:  approxTokenCount(text),
		})
	}
	return out
}

// recursiveSplit splits text along the first separator that yields pieces
// fitting under maxChars. The empty separator at the end is the hard-cut fallback.
func recursiveSplit(text string, maxChars int, seps []string) []string {
	if len(text) <= maxChars {
		return []string{text}
	}
	for _, sep := range seps {
		var parts []string
		if sep == "" {
			// last resort: chop at maxChars boundaries
			for i := 0; i < len(text); i += maxChars {
				end := i + maxChars
				if end > len(text) {
					end = len(text)
				}
				parts = append(parts, text[i:end])
			}
			return parts
		}
		parts = strings.Split(text, sep)
		// If splitting by this separator gives any usable pieces, recurse on
		// pieces that are still too big.
		var out []string
		for _, p := range parts {
			if len(p) > maxChars {
				out = append(out, recursiveSplit(p, maxChars, seps)...)
			} else if p != "" {
				out = append(out, p)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return []string{text}
}

// mergeWithOverlap glues small pieces back together so each merged chunk is
// close to (but not over) maxChars, repeating the last `overlap` characters
// of the previous chunk at the start of the next one.
func mergeWithOverlap(pieces []string, maxChars, overlap int) []string {
	if len(pieces) == 0 {
		return nil
	}
	var out []string
	current := pieces[0]
	for i := 1; i < len(pieces); i++ {
		if len(current)+len(pieces[i])+1 <= maxChars {
			if current != "" {
				current += " "
			}
			current += pieces[i]
			continue
		}
		out = append(out, current)
		// Carry overlap from end of previous chunk.
		tail := current
		if len(tail) > overlap {
			tail = tail[len(tail)-overlap:]
		}
		current = tail + " " + pieces[i]
	}
	if current != "" {
		out = append(out, current)
	}
	return out
}
