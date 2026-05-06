// Command incidentiq-consumer reads docs.updates and incidents.raw from
// Kafka, runs the corresponding ingestion handler, and commits offsets only
// on success. Persistent failures (after retry) route to docs.dlq.
//
// Wiring is fully explicit (no init(), no globals) — same shape as cmd/api.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/incidentiq/backend/internal/chunker"
	"github.com/incidentiq/backend/internal/config"
	"github.com/incidentiq/backend/internal/embedder"
	"github.com/incidentiq/backend/internal/ingestion"
	idiqkafka "github.com/incidentiq/backend/internal/kafka"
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
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := telemetry.NewLogger("incidentiq-consumer", cfg.Env, cfg.LogLevel)
	logger.Info().
		Strs("brokers", cfg.Kafka.Brokers).
		Str("group", cfg.Kafka.ConsumerGroup).
		Msg("starting incidentiq-consumer")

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
	var emb embedder.Embedder
	switch cfg.Embed.Provider {
	case "ollama":
		emb = embedder.NewOllamaEmbedder(cfg.Embed.OllamaURL, cfg.Embed.OllamaModel)
	default:
		return fmt.Errorf("unsupported EMBED_PROVIDER %q", cfg.Embed.Provider)
	}

	// --- DLQ producer (also reused for any inter-service publishes) -------
	producer := idiqkafka.NewProducer(cfg.Kafka.Brokers)
	defer func() { _ = producer.Close() }()

	// --- topic handlers ---------------------------------------------------
	docHandler := ingestion.NewDocumentHandler(db, emb, chunker.NewDispatcher(), logger)
	incHandler := ingestion.NewIncidentHandler(db, rdb, logger)

	workers := []*idiqkafka.Worker{
		{
			Brokers:  cfg.Kafka.Brokers,
			Topic:    "docs.updates",
			Group:    cfg.Kafka.ConsumerGroup,
			Handler:  docHandler,
			DLQ:      producer,
			DLQTopic: "docs.dlq",
			Retries:  3,
			Logger:   logger,
		},
		{
			Brokers:  cfg.Kafka.Brokers,
			Topic:    "incidents.raw",
			Group:    cfg.Kafka.ConsumerGroup,
			Handler:  incHandler,
			DLQ:      producer,
			DLQTopic: "docs.dlq", // shared DLQ — single-tenant, low volume in dev
			Retries:  3,
			Logger:   logger,
		},
	}

	var wg sync.WaitGroup
	workerErrs := make(chan error, len(workers))
	for _, w := range workers {
		wg.Add(1)
		go func(w *idiqkafka.Worker) {
			defer wg.Done()
			if err := w.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
				workerErrs <- fmt.Errorf("worker %s: %w", w.Topic, err)
			}
		}(w)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		logger.Info().Str("signal", sig.String()).Msg("shutdown initiated; draining in-flight messages")
	case err := <-workerErrs:
		logger.Error().Err(err).Msg("worker failed; shutting down")
	}

	cancel()
	wg.Wait()
	logger.Info().Msg("shutdown complete")
	return nil
}
