package main

import (
	"github.com/rs/zerolog"

	"github.com/incidentiq/backend/internal/config"
	"github.com/incidentiq/backend/internal/generator"
	idiqkafka "github.com/incidentiq/backend/internal/kafka"
	"github.com/incidentiq/backend/internal/retriever"
	"github.com/incidentiq/backend/internal/store/postgres"
	idiqredis "github.com/incidentiq/backend/internal/store/redis"
)

// Handlers bundles every dependency the HTTP handlers need.
// One instance is created in main and methods are registered with chi.
// Holding deps in a struct (vs. closures) keeps the surface introspectable
// and makes future test wiring trivial.
//
// As of Phase 1E the document/incident pipelines are async via Kafka:
// handlers publish events to docs.updates / incidents.raw and return 202.
// The consumer (cmd/consumer) does the chunk + embed + persist work.
type Handlers struct {
	Cfg       *config.Config
	DB        *postgres.Store
	Redis     *idiqredis.Client
	Producer  *idiqkafka.Producer
	Generator generator.Generator
	Retriever *retriever.Retriever
	Logger    zerolog.Logger
}
