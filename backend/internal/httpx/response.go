package httpx

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// WriteJSON marshals v and writes it with the given status code. On marshal
// failure it logs the error and writes a generic 500.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		http.Error(w, `{"error":"encoding"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// SetSSEHeaders prepares the response for Server-Sent Events. After calling
// this, handlers must use WriteSSEEvent to emit data; the writer must
// implement http.Flusher for incremental delivery.
func SetSSEHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // disable nginx-style proxy buffering
}

// WriteSSEEvent writes a single SSE event in the form `data: <json>\n\n`,
// flushes the buffer if w implements http.Flusher, and returns any write error.
//
// Takes io.Writer (not http.ResponseWriter) so generators can write to any
// sink — useful in tests that capture output to a bytes.Buffer.
func WriteSSEEvent(w io.Writer, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal sse payload: %w", err)
	}
	if _, err := fmt.Fprintf(w, "data: %s\n\n", body); err != nil {
		return fmt.Errorf("write sse event: %w", err)
	}
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	return nil
}

// WriteSSEDone signals end-of-stream to clients (mirrors OpenAI's convention).
func WriteSSEDone(w io.Writer) {
	_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}
