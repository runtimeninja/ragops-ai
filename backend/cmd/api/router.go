package main

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/incidentiq/backend/internal/auth"
	"github.com/incidentiq/backend/internal/config"
	"github.com/incidentiq/backend/internal/httpx"
)

// buildRouter wires the chi router. Three groups:
//
//   - public: /health (no auth, short timeout)
//   - authed-standard: /api/v1/* JSON endpoints (auth, rate limit, 30s timeout)
//   - authed-stream:   /api/v1/query (auth, rate limit, 5min timeout for SSE)
//
// The split exists because the standard timeout middleware would cancel an
// in-flight SSE stream at 30s. Streaming endpoints opt into a longer ceiling.
func buildRouter(
	h *Handlers,
	authMW func(http.Handler) http.Handler,
	rl *auth.RateLimiter,
	baseLogger zerolog.Logger,
	cfg *config.Config,
) http.Handler {
	r := chi.NewRouter()

	r.Use(httpx.RequestID)
	r.Use(httpx.Logger(baseLogger))
	r.Use(httpx.Recover)
	r.Use(otelhttp.NewMiddleware("incidentiq-api"))

	// CORS — wide open in local; production overrides via env-driven origins.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "X-Request-ID"},
		ExposedHeaders:   []string{"X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Public — short timeout, no auth.
	r.Group(func(r chi.Router) {
		r.Use(httpx.Timeout(5 * time.Second))
		r.Get("/health", h.Health)
	})

	// Authed JSON — standard timeout.
	r.Group(func(r chi.Router) {
		r.Use(httpx.Timeout(cfg.API.RequestTimeout))
		r.Use(authMW)
		if rl != nil {
			r.Use(rl.Middleware)
		}
		r.Route("/api/v1", func(r chi.Router) {
			r.Post("/documents", h.CreateDocument)
			r.Get("/documents", h.ListDocuments)
			r.Delete("/documents/{id}", h.DeleteDocument)

			r.Get("/incidents", h.ListIncidents)
			r.Post("/incidents", h.UpsertIncident)
			r.Get("/incidents/{id}", h.GetIncident)
			r.Post("/incidents/{id}/postmortem", h.TriggerPostmortem)
			r.Get("/incidents/{id}/postmortem", h.GetPostmortem)

			r.Put("/postmortems/{id}", h.UpdatePostmortem)
			r.Post("/postmortems/{id}/publish", h.PublishPostmortem)
		})
	})

	// Authed SSE — extended timeout.
	r.Group(func(r chi.Router) {
		r.Use(httpx.Timeout(5 * time.Minute))
		r.Use(authMW)
		if rl != nil {
			r.Use(rl.Middleware)
		}
		r.Post("/api/v1/query", h.Query)
	})

	return r
}
