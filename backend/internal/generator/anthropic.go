package generator

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/rs/zerolog"

	"github.com/incidentiq/backend/internal/httpx"
	"github.com/incidentiq/backend/internal/models"
)

// AnthropicGenerator streams completions from the public Anthropic Messages
// API. Uses raw HTTP rather than the official SDK to keep our SSE wrapping
// fully under our control.
type AnthropicGenerator struct {
	APIKey     string
	Model      string
	HTTPClient *http.Client
	MaxTokens  int
}

// Compile-time interface check.
var _ Generator = (*AnthropicGenerator)(nil)

func NewAnthropicGenerator(apiKey, model string) *AnthropicGenerator {
	return &AnthropicGenerator{
		APIKey:     apiKey,
		Model:      model,
		HTTPClient: &http.Client{},
		MaxTokens:  2048,
	}
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicReq struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	System    string             `json:"system"`
	Messages  []anthropicMessage `json:"messages"`
	Stream    bool               `json:"stream"`
}

// anthropicEvent partially decodes the SSE payload we receive from the API.
// We only care about content_block_delta events with text deltas.
type anthropicEvent struct {
	Type  string `json:"type"`
	Index int    `json:"index"`
	Delta struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"delta"`
	Message struct {
		StopReason string `json:"stop_reason"`
	} `json:"message"`
}

// chunkSummary is the metadata we emit to the client at end-of-stream so the
// UI can render source citations.
type chunkSummary struct {
	ChunkID    string  `json:"chunk_id"`
	DocumentID string  `json:"document_id"`
	Content    string  `json:"content"`
	DocType    string  `json:"doc_type"`
	Score      float64 `json:"score"`
}

func (a *AnthropicGenerator) StreamResponse(ctx context.Context, gen models.GenerationRequest, w io.Writer) error {
	prompt := buildUserPrompt(gen)

	body, err := json.Marshal(anthropicReq{
		Model:     a.Model,
		MaxTokens: a.MaxTokens,
		System:    systemPrompt,
		Messages:  []anthropicMessage{{Role: "user", Content: prompt}},
		Stream:    true,
	})
	if err != nil {
		return fmt.Errorf("marshal anthropic request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", a.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := a.HTTPClient.Do(req)
	if err != nil {
		streamError(w, "upstream connection failed")
		return fmt.Errorf("call anthropic: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		streamError(w, fmt.Sprintf("upstream %d", resp.StatusCode))
		return fmt.Errorf("anthropic %d: %s", resp.StatusCode, raw)
	}

	if err := relaySSE(ctx, resp.Body, w); err != nil {
		return err
	}

	// End-of-stream metadata: include sources for citation rendering.
	sources := make([]chunkSummary, 0, len(gen.Sources))
	for _, s := range gen.Sources {
		if s.Chunk == nil {
			continue
		}
		sources = append(sources, chunkSummary{
			ChunkID:    s.Chunk.ID.String(),
			DocumentID: s.Chunk.DocumentID.String(),
			Content:    s.Chunk.Content,
			DocType:    s.Chunk.DocType,
			Score:      s.Score,
		})
	}
	if err := httpx.WriteSSEEvent(w, map[string]any{
		"type":    "done",
		"sources": sources,
	}); err != nil {
		return fmt.Errorf("write done event: %w", err)
	}
	httpx.WriteSSEDone(w)
	return nil
}

// relaySSE reads Anthropic's SSE stream and emits our own SSE events with
// just the text deltas. Drops keep-alive pings and other event types we don't
// surface to the client.
func relaySSE(ctx context.Context, src io.Reader, dst io.Writer) error {
	scanner := bufio.NewScanner(src)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		payload := strings.TrimPrefix(line, "data: ")
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var ev anthropicEvent
		if err := json.Unmarshal([]byte(payload), &ev); err != nil {
			zerolog.Ctx(ctx).Warn().Err(err).Str("line", line).Msg("unparseable sse event")
			continue
		}
		if ev.Type == "content_block_delta" && ev.Delta.Type == "text_delta" && ev.Delta.Text != "" {
			if err := httpx.WriteSSEEvent(dst, map[string]any{
				"type":    "token",
				"content": ev.Delta.Text,
			}); err != nil {
				return fmt.Errorf("relay token: %w", err)
			}
		}
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("scan sse: %w", err)
	}
	return nil
}

// buildUserPrompt embeds retrieved chunks as XML context blocks. The XML
// structure is recommended in Anthropic's prompting guide for retrieval-
// augmented generation: it gives Claude clear boundaries for what is
// authoritative vs. the user's question.
func buildUserPrompt(gen models.GenerationRequest) string {
	var b strings.Builder
	b.WriteString("<context>\n")
	for i, s := range gen.Sources {
		if s.Chunk == nil {
			continue
		}
		fmt.Fprintf(&b, "  <source index=\"%d\" doc_type=\"%s\" score=\"%.4f\">\n",
			i+1, s.Chunk.DocType, s.Score)
		b.WriteString(escapeForXML(s.Chunk.Content))
		b.WriteString("\n  </source>\n")
	}
	if len(gen.IncidentTimeline) > 0 {
		b.WriteString("  <incident_timeline>\n")
		for _, ev := range gen.IncidentTimeline {
			fmt.Fprintf(&b, "    <event time=\"%s\" type=\"%s\">%s</event>\n",
				ev.OccurredAt.Format("15:04:05"), ev.EventType, escapeForXML(ev.Content))
		}
		b.WriteString("  </incident_timeline>\n")
	}
	b.WriteString("</context>\n\n")
	b.WriteString("Question: ")
	b.WriteString(gen.Query)
	return b.String()
}

// escapeForXML does the bare minimum: enough so chunks containing `<`/`>` in
// code or YAML don't break the structure of the XML wrapper.
func escapeForXML(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
	)
	return r.Replace(s)
}

func streamError(w io.Writer, msg string) {
	_ = httpx.WriteSSEEvent(w, map[string]any{"type": "error", "message": msg})
}
