# IncidentIQ

Production-grade SaaS RAG platform for real-time incident response. Engineers
query it during live incidents and receive context-aware answers grounded in
runbooks, postmortems, logs, and deploy history. Auto-drafts postmortems on
incident resolution.

> Status: scaffolding (Phase 1 in progress). Sections marked TODO will be
> populated as each phase lands.

## Stack at a glance

Provider-pluggable design — local dev uses free/local services, prod swaps to AWS
via env vars (`LLM_PROVIDER`, `EMBED_PROVIDER`) with no code changes.

- **Backend:** Go (pgx, zerolog, OTEL), Kafka consumer, postmortem worker
- **LLM (generation):** Claude Sonnet 4.6 — Anthropic API (local) or Bedrock (prod)
- **Embeddings:** 1024-dim halfvec — Ollama `mxbai-embed-large` (local) or Cohere `embed-english-v3` via Bedrock (prod)
- **Postgres + pgvector (HNSW):** docker (local) or Aurora (prod)
- **Redis:** docker (local) or ElastiCache (prod)
- **Kafka:** docker (local) or MSK (prod)
- **Object storage:** MinIO (local) or S3 (prod) — both via S3 API
- **Reranker:** Python FastAPI cross-encoder (ms-marco-MiniLM-L-6-v2)
- **Frontend:** Next.js 14, TypeScript, Tailwind, shadcn/ui, Auth0
- **Infra:** Terraform for AWS (Aurora, ElastiCache, MSK, ECS Fargate, Lambda, S3) — applied in Phase 3

## Repo layout

```
ragops-ai/
├── backend/        Go services (api, consumer, postmortem) + internal packages
├── frontend/       Next.js 14 app (Auth0, dashboard, query UI, postmortem editor)
├── infra/
│   ├── terraform/  AWS infrastructure-as-code
│   └── docker/     Reranker FastAPI service container
├── docker-compose.yml   Local dev stack (postgres+pgvector, redis, kafka)
└── Makefile        Dev shortcuts (dev, migrate, seed, test, build)
```

## Quick start (local)

TODO — populated when Phase 1 lands. Outline:
1. `cp .env.example .env` and fill required vars (see below)
2. `make dev` — bring up docker stack + run backend + run frontend
3. `make migrate` — create schema
4. `make seed` — load sample tenant + runbooks + incidents
5. Open http://localhost:3000

## Environment variables

See `.env.example` for the full list with comments. Required for Phase 1:
`ANTHROPIC_API_KEY`, `AWS_*`, `DATABASE_URL`, `REDIS_URL`, `MSK_BROKERS`.
Auth0 vars are required from Phase 2 onward.

## Architecture overview

TODO — diagram + flow narrative for: query path, ingestion path, postmortem path.

## Adding a new document source

TODO — checklist for: chunker selection, source_type enum, Kafka topic schema,
embedder batching, frontend ingestion UI hook.

## Kafka topic schemas

TODO — JSON shapes for `incidents.raw`, `docs.updates`, `logs.stream`, `docs.dlq`.

## API endpoint reference

TODO — all routes under `/api/v1/*`, request/response shapes, auth requirements.

## Conventions (non-negotiables)

1. Every Go function returns `error` as last return value
2. Every error logged with `tenant_id` + `trace_id` before returning
3. No global state — DI everything
4. All DB queries parameterized
5. Secrets only via env vars
6. 30s timeout on every HTTP handler
7. Graceful shutdown on SIGTERM
8. JSON struct tags on all public API types
9. No `any` in TypeScript
10. Every Terraform resource tagged with `Name` + `Environment`
