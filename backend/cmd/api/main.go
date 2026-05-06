// Command incidentiq-api is the HTTP API server for IncidentIQ.
//
// Wiring is intentionally explicit: every dependency is built in main and
// passed by value or pointer through the Handlers struct. No init(), no
// package-level state. Per non-negotiable #3.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"

	"github.com/incidentiq/backend/internal/auth"
	"github.com/incidentiq/backend/internal/config"
	"github.com/incidentiq/backend/internal/embedder"
	"github.com/incidentiq/backend/internal/generator"
	idiqkafka "github.com/incidentiq/backend/internal/kafka"
	"github.com/incidentiq/backend/internal/reranker"
	"github.com/incidentiq/backend/internal/retriever"
	"github.com/incidentiq/backend/internal/store/postgres"
	idiqredis "github.com/incidentiq/backend/internal/store/redis"
	"github.com/incidentiq/backend/internal/telemetry"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := telemetry.NewLogger("incidentiq-api", cfg.Env, cfg.LogLevel)
	logger.Info().
		Str("llm_provider", cfg.LLM.Provider).
		Str("embed_provider", cfg.Embed.Provider).
		Msg("starting incidentiq-api")

	shutdownTracer, err := telemetry.InitTracer(ctx, "incidentiq-api", cfg.Env)
	if err != nil {
		logger.Warn().Err(err).Msg("tracing init failed — continuing without tracer")
	}
	defer func() {
		if shutdownTracer != nil {
			_ = shutdownTracer(context.Background())
		}
	}()

	// --- stores -----------------------------------------------------------
	db, err := postgres.New(ctx, cfg.DB.URL, cfg.DB.MaxConns, cfg.DB.MinConns, cfg.DB.MaxConnLifetime)
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	defer db.Close()
	logger.Info().Msg("postgres connected")

	rdb, err := idiqredis.New(ctx, cfg.Redis.URL)
	if err != nil {
		return fmt.Errorf("redis: %w", err)
	}
	defer func() { _ = rdb.Close() }()
	logger.Info().Msg("redis connected")

	// --- providers --------------------------------------------------------
	emb, err := buildEmbedder(cfg)
	if err != nil {
		return fmt.Errorf("embedder: %w", err)
	}
	gen, err := buildGenerator(cfg)
	if err != nil {
		return fmt.Errorf("generator: %w", err)
	}
	rrk := reranker.New(cfg.Reranker.URL)
	rtr := retriever.New(emb, db, rdb, rrk)

	// --- kafka producer ---------------------------------------------------
	producer := idiqkafka.NewProducer(cfg.Kafka.Brokers)
	defer func() { _ = producer.Close() }()

	// --- auth -------------------------------------------------------------
	authMW, err := buildAuthMiddleware(ctx, cfg, db)
	if err != nil {
		return err
	}
	rateLimiter := auth.NewRateLimiter(rdb, 60, 1.0) // 60 req sustained, 60 burst

	// --- HTTP -------------------------------------------------------------
	handlers := &Handlers{
		Cfg:       cfg,
		DB:        db,
		Redis:     rdb,
		Producer:  producer,
		Generator: gen,
		Retriever: rtr,
		Logger:    logger,
	}
	router := buildRouter(handlers, authMW, rateLimiter, logger, cfg)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.API.Port),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info().Int("port", cfg.API.Port).Msg("http listening")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		logger.Info().Str("signal", sig.String()).Msg("shutdown initiated")
	case err := <-serverErr:
		return fmt.Errorf("server crashed: %w", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	logger.Info().Msg("shutdown complete")
	return nil
}

func buildEmbedder(cfg *config.Config) (embedder.Embedder, error) {
	switch cfg.Embed.Provider {
	case "ollama":
		return embedder.NewOllamaEmbedder(cfg.Embed.OllamaURL, cfg.Embed.OllamaModel), nil
	case "bedrock":
		return nil, errors.New("bedrock embedder not yet implemented")
	default:
		return nil, fmt.Errorf("unknown EMBED_PROVIDER %q", cfg.Embed.Provider)
	}
}

func buildGenerator(cfg *config.Config) (generator.Generator, error) {
	switch cfg.LLM.Provider {
	case "anthropic":
		return generator.NewAnthropicGenerator(cfg.LLM.AnthropicAPIKey, cfg.LLM.AnthropicModel), nil
	case "bedrock":
		return nil, errors.New("bedrock generator not yet implemented")
	default:
		return nil, fmt.Errorf("unknown LLM_PROVIDER %q", cfg.LLM.Provider)
	}
}

// buildAuthMiddleware returns the JWT verifier middleware in normal operation
// or a no-op middleware in local dev when Auth0 is not yet configured.
// Production startup fails loudly if Auth0 is missing — non-negotiable #5.
func buildAuthMiddleware(
	ctx context.Context,
	cfg *config.Config,
	db *postgres.Store,
) (func(http.Handler) http.Handler, error) {
	if cfg.Auth0.Domain != "" && cfg.Auth0.Audience != "" {
		jwks, err := auth.NewJWKS(ctx, cfg.Auth0.Domain)
		if err != nil {
			return nil, fmt.Errorf("jwks init: %w", err)
		}
		v := auth.NewAuth0Verifier(jwks, cfg.Auth0.Domain, cfg.Auth0.Audience, db)
		v.AutoProvision = cfg.Auth0.AutoProvision
		if cfg.Auth0.DefaultTenantID != "" {
			tid, err := uuid.Parse(cfg.Auth0.DefaultTenantID)
			if err != nil {
				return nil, fmt.Errorf("AUTH0_DEFAULT_TENANT_ID is not a UUID: %w", err)
			}
			v.DefaultTenantID = tid
		}
		return v.Middleware, nil
	}
	if cfg.Env == "local" {
		// No-op middleware: requests pass through without a User in context.
		// Handlers that need a tenant will return 401, which is correct.
		return func(next http.Handler) http.Handler { return next }, nil
	}
	return nil, errors.New("AUTH0_DOMAIN and AUTH0_AUDIENCE are required outside local mode")
}
