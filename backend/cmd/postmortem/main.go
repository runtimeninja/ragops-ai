// Command incidentiq-postmortem reads incidents.resolved from Kafka and
// produces a structured postmortem draft for each resolved incident.
//
// Wiring shape mirrors cmd/consumer: explicit DI in main, single shared
// kafka worker, graceful shutdown on SIGTERM.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/incidentiq/backend/internal/config"
	idiqkafka "github.com/incidentiq/backend/internal/kafka"
	"github.com/incidentiq/backend/internal/postmortem"
	"github.com/incidentiq/backend/internal/store/postgres"
	"github.com/incidentiq/backend/internal/telemetry"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := telemetry.NewLogger("incidentiq-postmortem", cfg.Env, cfg.LogLevel)
	logger.Info().
		Strs("brokers", cfg.Kafka.Brokers).
		Str("group", "incidentiq-postmortem").
		Str("llm_provider", cfg.LLM.Provider).
		Msg("starting incidentiq-postmortem")

	db, err := postgres.New(ctx, cfg.DB.URL, cfg.DB.MaxConns, cfg.DB.MinConns, cfg.DB.MaxConnLifetime)
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	defer db.Close()
	logger.Info().Msg("postgres connected")

	// LLM provider for the writer. Mirror the API's selector.
	var writer postmortem.Writer
	switch cfg.LLM.Provider {
	case "anthropic":
		writer = postmortem.NewAnthropicWriter(cfg.LLM.AnthropicAPIKey, cfg.LLM.AnthropicModel)
	case "bedrock":
		return errors.New("bedrock postmortem writer not yet implemented")
	default:
		return fmt.Errorf("unknown LLM_PROVIDER %q", cfg.LLM.Provider)
	}

	// DLQ producer — shares docs.dlq topic for now (single-tenant, low volume).
	producer := idiqkafka.NewProducer(cfg.Kafka.Brokers)
	defer func() { _ = producer.Close() }()

	handler := postmortem.NewHandler(db, writer, logger)

	worker := &idiqkafka.Worker{
		Brokers:  cfg.Kafka.Brokers,
		Topic:    "incidents.resolved",
		Group:    "incidentiq-postmortem",
		Handler:  handler,
		DLQ:      producer,
		DLQTopic: "docs.dlq",
		Retries:  2, // Anthropic calls are pricey; cap retries lower than docs path.
		Logger:   logger,
	}

	workerErr := make(chan error, 1)
	go func() {
		if err := worker.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			workerErr <- fmt.Errorf("worker: %w", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		logger.Info().Str("signal", sig.String()).Msg("shutdown initiated")
	case err := <-workerErr:
		logger.Error().Err(err).Msg("worker failed; shutting down")
	}

	cancel()
	logger.Info().Msg("shutdown complete")
	return nil
}
