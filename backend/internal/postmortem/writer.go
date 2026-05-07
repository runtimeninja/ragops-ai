// Package postmortem turns a resolved incident into a structured
// PostmortemContent draft via the Anthropic Messages API.
//
// The flow the worker executes:
//
//  1. Read incidents.resolved message → {tenant_id, incident_id}
//  2. Load incident + timeline + similar past postmortems via RAG
//  3. Call Claude with a single non-streaming prompt asking for STRICT JSON
//  4. Parse + validate → upsert postmortems row with status=draft
//
// Streaming is intentionally not used: the editor consumes a finished
// PostmortemContent blob, not tokens. Non-streaming keeps retry semantics
// simple — partial writes are never persisted.
package postmortem

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/incidentiq/backend/internal/models"
)

// Writer generates a PostmortemContent for one incident.
type Writer interface {
	Write(ctx context.Context, in WriteInput) (*models.PostmortemContent, error)
}

// WriteInput is the bundle passed to the writer. The caller (Handler)
// is responsible for assembling it from postgres + the retriever.
type WriteInput struct {
	Incident         *models.Incident
	Timeline         []models.IncidentEvent
	SimilarPostmortems []SimilarPostmortem
}

// SimilarPostmortem is a redacted view of a past postmortem we surface as
// retrieval context. We pass the title + key fields, not the full content,
// to keep prompts small.
type SimilarPostmortem struct {
	Title          string
	Summary        string
	RootCause      string
	LessonsLearned string
}

// AnthropicWriter implements Writer using the Anthropic Messages API.
// Same auth/model knobs as generator.AnthropicGenerator but a different
// prompt and a non-streaming call.
type AnthropicWriter struct {
	APIKey     string
	Model      string
	HTTPClient *http.Client
	MaxTokens  int
}

func NewAnthropicWriter(apiKey, model string) *AnthropicWriter {
	return &AnthropicWriter{
		APIKey:     apiKey,
		Model:      model,
		HTTPClient: &http.Client{Timeout: 120 * time.Second},
		MaxTokens:  4096,
	}
}

const writerSystemPrompt = `You are a senior SRE writing a post-incident review.

Output MUST be a single JSON object matching this exact schema (no prose, no
markdown, no preamble — only the JSON object):

{
  "summary": string,                      // 2-4 sentences
  "timeline": [{"time": ISO8601, "event": string, "source": string}],
  "root_cause": string,                   // 2-5 sentences naming the underlying cause
  "contributing_factors": [string],       // 2-5 items
  "impact": {
    "duration_mins": integer,
    "affected_users_estimate": integer,
    "services": [string]
  },
  "action_items": [{"owner": string, "task": string, "priority": "high"|"medium"|"low", "due_date": null}],
  "lessons_learned": string               // 2-4 sentences, focused on systemic improvements
}

Be specific and technical. Reference services, error types, and metrics by
name when present in the input. If a field cannot be determined from the input,
emit a sensible default ("unknown" for strings, [] for arrays, 0 for ints).
NEVER invent specific numbers — if affected users isn't in the input, use 0.
`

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

type anthropicContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type anthropicResp struct {
	Content []anthropicContentBlock `json:"content"`
}

// Write calls Anthropic and returns parsed PostmortemContent. Returns an error
// if the upstream call fails or the response isn't valid JSON in our schema.
func (w *AnthropicWriter) Write(ctx context.Context, in WriteInput) (*models.PostmortemContent, error) {
	if in.Incident == nil {
		return nil, fmt.Errorf("incident is required")
	}

	prompt := buildUserPrompt(in)

	body, err := json.Marshal(anthropicReq{
		Model:     w.Model,
		MaxTokens: w.MaxTokens,
		System:    writerSystemPrompt,
		Messages:  []anthropicMessage{{Role: "user", Content: prompt}},
		Stream:    false,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", w.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := w.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call anthropic: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("anthropic %d: %s", resp.StatusCode, raw)
	}

	var ar anthropicResp
	if err := json.Unmarshal(raw, &ar); err != nil {
		return nil, fmt.Errorf("decode anthropic envelope: %w (body: %s)", err, raw)
	}

	// Concatenate all text blocks (usually one); strip code fences if Claude
	// added them despite the system prompt.
	var sb strings.Builder
	for _, c := range ar.Content {
		if c.Type == "text" {
			sb.WriteString(c.Text)
		}
	}
	jsonBlob := stripCodeFence(sb.String())

	var content models.PostmortemContent
	if err := json.Unmarshal([]byte(jsonBlob), &content); err != nil {
		return nil, fmt.Errorf("parse postmortem json: %w (body: %s)", err, jsonBlob)
	}

	// Backfill impact.services from the incident if Claude didn't set it.
	if len(content.Impact.Services) == 0 {
		content.Impact.Services = in.Incident.AffectedServices
	}
	// Backfill duration if we have both timestamps and Claude left it at 0.
	if content.Impact.DurationMins == 0 && in.Incident.ResolvedAt != nil {
		dur := in.Incident.ResolvedAt.Sub(in.Incident.StartedAt)
		content.Impact.DurationMins = int(dur.Minutes())
	}

	return &content, nil
}

func buildUserPrompt(in WriteInput) string {
	var b strings.Builder

	b.WriteString("<incident>\n")
	fmt.Fprintf(&b, "  <title>%s</title>\n", escapeXML(in.Incident.Title))
	fmt.Fprintf(&b, "  <severity>%s</severity>\n", in.Incident.Severity)
	fmt.Fprintf(&b, "  <status>%s</status>\n", in.Incident.Status)
	fmt.Fprintf(&b, "  <started_at>%s</started_at>\n", in.Incident.StartedAt.UTC().Format(time.RFC3339))
	if in.Incident.ResolvedAt != nil {
		fmt.Fprintf(&b, "  <resolved_at>%s</resolved_at>\n", in.Incident.ResolvedAt.UTC().Format(time.RFC3339))
	}
	if len(in.Incident.AffectedServices) > 0 {
		fmt.Fprintf(&b, "  <affected_services>%s</affected_services>\n",
			escapeXML(strings.Join(in.Incident.AffectedServices, ", ")))
	}
	b.WriteString("</incident>\n\n")

	if len(in.Timeline) > 0 {
		b.WriteString("<timeline>\n")
		for _, ev := range in.Timeline {
			fmt.Fprintf(&b, "  <event time=\"%s\" type=\"%s\">%s</event>\n",
				ev.OccurredAt.UTC().Format(time.RFC3339),
				ev.EventType, escapeXML(ev.Content))
		}
		b.WriteString("</timeline>\n\n")
	}

	if len(in.SimilarPostmortems) > 0 {
		b.WriteString("<similar_past_postmortems>\n")
		for _, sp := range in.SimilarPostmortems {
			b.WriteString("  <postmortem>\n")
			fmt.Fprintf(&b, "    <title>%s</title>\n", escapeXML(sp.Title))
			fmt.Fprintf(&b, "    <summary>%s</summary>\n", escapeXML(sp.Summary))
			fmt.Fprintf(&b, "    <root_cause>%s</root_cause>\n", escapeXML(sp.RootCause))
			fmt.Fprintf(&b, "    <lessons_learned>%s</lessons_learned>\n", escapeXML(sp.LessonsLearned))
			b.WriteString("  </postmortem>\n")
		}
		b.WriteString("</similar_past_postmortems>\n\n")
	}

	b.WriteString("Generate the postmortem JSON now. Output only the JSON object, no other text.")
	return b.String()
}

func escapeXML(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
	)
	return r.Replace(s)
}

// stripCodeFence removes ```json ... ``` wrappers if Claude includes them
// despite the system prompt's "no markdown" instruction.
func stripCodeFence(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		// drop first line (``` or ```json)
		if nl := strings.IndexByte(s, '\n'); nl != -1 {
			s = s[nl+1:]
		}
		// drop trailing fence
		s = strings.TrimSpace(s)
		s = strings.TrimSuffix(s, "```")
	}
	return strings.TrimSpace(s)
}
