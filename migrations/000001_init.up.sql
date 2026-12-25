BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS metrics (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id VARCHAR UNIQUE NOT NULL,
    metric_type VARCHAR CHECK (metric_type IN ('counter', 'gauge')),
    delta BIGINT,
    value DOUBLE PRECISION,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS agent_metrics (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id VARCHAR NOT NULL,
    agent_id TEXT NOT NULL,
    metric_type VARCHAR CHECK (metric_type IN ('counter', 'gauge')),
    delta BIGINT,
    value DOUBLE PRECISION,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ,
    CONSTRAINT agent_metrics_agent_id_id_key UNIQUE (agent_id, id)
);

COMMIT;