// Package generator turns a retrieval result + user query into a streamed LLM
// response. Two providers planned:
//   - Anthropic (direct API, used in dev — implemented here)
//   - Bedrock (production swap; not yet implemented)
//
// Both speak the same Generator interface so the API server is provider-agnostic.
package generator

import (
	"context"
	"io"

	"github.com/incidentiq/backend/internal/models"
)

// Generator is the LLM streaming interface. Implementations write SSE-shaped
// events to w (data: {token}\n\n format) for direct piping to the HTTP
// response stream.
type Generator interface {
	// StreamResponse writes a sequence of SSE events to w:
	//   data: {"type":"token","content":"..."}\n\n
	//   data: {"type":"done","sources":[...]}\n\n
	// On error mid-stream:
	//   data: {"type":"error","message":"..."}\n\n
	//
	// The function returns nil if the stream finished cleanly; otherwise the
	// terminal error. Callers should not write to w after this returns.
	StreamResponse(ctx context.Context, req models.GenerationRequest, w io.Writer) error
}

// systemPrompt is the IncidentIQ prompt prefix. Kept here so changes are
// reviewed alongside other generator behaviour rather than hidden in env config.
const systemPrompt = `You are an incident response assistant for IncidentIQ.
Answer based ONLY on the provided context. Always cite your sources by document
title and section in the form (Title – Section). If the context is insufficient
to answer, say so explicitly and suggest what additional information would help.
Be concise, actionable, and prioritise unblocking the on-call engineer.`
