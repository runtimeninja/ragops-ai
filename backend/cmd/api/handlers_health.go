package main

import (
	"net/http"
	"time"

	"github.com/incidentiq/backend/internal/httpx"
)

// version is overridden at build time via -ldflags "-X main.version=...".
var version = "0.1.0-dev"

// Health is a public liveness probe. Intentionally does *not* exercise any
// dependencies — that's the role of /readiness (not yet implemented).
// Public health checks should be cheap and unauthenticated so that load
// balancers can hammer them without rate-limiting impact.
func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"version":   version,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
