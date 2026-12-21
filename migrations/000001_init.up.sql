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
    id VARCHAR UNIQUE NOT NULL,
    metric_type VARCHAR CHECK (metric_type IN ('counter', 'gauge')),
    delta BIGINT,
    value DOUBLE PRECISION,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ
);

COMMIT;