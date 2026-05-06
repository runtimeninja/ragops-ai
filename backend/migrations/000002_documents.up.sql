BEGIN;

CREATE TABLE documents (
  id           UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
  tenant_id    UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  title        TEXT        NOT NULL,
  source_type  TEXT        NOT NULL
                           CHECK (source_type IN ('runbook', 'postmortem', 'slack', 'github', 'upload', 'other')),
  source_url   TEXT,
  content      TEXT        NOT NULL,
  metadata     JSONB       NOT NULL DEFAULT '{}'::jsonb,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_documents_tenant_id           ON documents(tenant_id);
CREATE INDEX idx_documents_tenant_source_type  ON documents(tenant_id, source_type);

CREATE TRIGGER documents_set_updated_at
  BEFORE UPDATE ON documents
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();


CREATE TABLE chunks (
  id            UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
  document_id   UUID          NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
  tenant_id     UUID          NOT NULL REFERENCES tenants(id)   ON DELETE CASCADE,
  content       TEXT          NOT NULL,
  embedding     halfvec(1024) NOT NULL,
  chunk_index   INT           NOT NULL,
  doc_type      TEXT          NOT NULL,
  service_tags  TEXT[]        NOT NULL DEFAULT '{}',
  token_count   INT           NOT NULL DEFAULT 0,
  tsv           tsvector      GENERATED ALWAYS AS (to_tsvector('english', content)) STORED,
  created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
  UNIQUE (document_id, chunk_index)
);

-- HNSW index for ANN over halfvec embeddings (cosine distance via <=> operator)
CREATE INDEX idx_chunks_embedding_hnsw
  ON chunks USING hnsw (embedding halfvec_cosine_ops);

-- GIN index over the generated tsvector for BM25-style lexical search
CREATE INDEX idx_chunks_tsv_gin
  ON chunks USING gin (tsv);

-- Btree indexes for tenant scoping and filter pushdown alongside vector/text scans
CREATE INDEX idx_chunks_tenant_id        ON chunks(tenant_id);
CREATE INDEX idx_chunks_tenant_doc_type  ON chunks(tenant_id, doc_type);
CREATE INDEX idx_chunks_service_tags     ON chunks USING gin (service_tags);

COMMIT;
