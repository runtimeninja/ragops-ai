BEGIN;

CREATE TABLE incidents (
  id                 UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
  tenant_id          UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  external_id        TEXT,
  title              TEXT        NOT NULL,
  severity           TEXT        NOT NULL
                                 CHECK (severity IN ('critical', 'high', 'medium', 'low', 'info')),
  status             TEXT        NOT NULL DEFAULT 'firing'
                                 CHECK (status IN ('firing', 'acknowledged', 'resolved')),
  affected_services  TEXT[]      NOT NULL DEFAULT '{}',
  started_at         TIMESTAMPTZ NOT NULL,
  resolved_at        TIMESTAMPTZ,
  created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  -- One external_id per tenant (when present); allows multiple NULLs.
  UNIQUE (tenant_id, external_id)
);

CREATE INDEX idx_incidents_tenant_id     ON incidents(tenant_id);
CREATE INDEX idx_incidents_tenant_status ON incidents(tenant_id, status);
CREATE INDEX idx_incidents_started_desc  ON incidents(tenant_id, started_at DESC);


CREATE TABLE incident_events (
  id           UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
  incident_id  UUID        NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
  event_type   TEXT        NOT NULL,
  content      TEXT        NOT NULL,
  metadata     JSONB       NOT NULL DEFAULT '{}'::jsonb,
  occurred_at  TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_incident_events_incident_time
  ON incident_events(incident_id, occurred_at);


CREATE TABLE postmortems (
  id           UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
  incident_id  UUID        NOT NULL UNIQUE REFERENCES incidents(id) ON DELETE CASCADE,
  tenant_id    UUID        NOT NULL REFERENCES tenants(id)          ON DELETE CASCADE,
  content      JSONB       NOT NULL DEFAULT '{}'::jsonb,
  status       TEXT        NOT NULL DEFAULT 'draft'
                           CHECK (status IN ('draft', 'published')),
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_postmortems_tenant_id     ON postmortems(tenant_id);
CREATE INDEX idx_postmortems_tenant_status ON postmortems(tenant_id, status);

CREATE TRIGGER postmortems_set_updated_at
  BEFORE UPDATE ON postmortems
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

COMMIT;
