-- Migration 004: Valuation history, event sourcing, digital signatures

BEGIN;

-- Immutable valuation event stream (append-only)
CREATE TABLE valuation_event (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_sequence      BIGSERIAL NOT NULL,
    asset_id            UUID NOT NULL REFERENCES collateral_asset(id),
    event_type          VARCHAR(32) NOT NULL,  -- VALUATION_SUBMITTED, VALUATION_APPROVED, etc.
    source              valuation_source NOT NULL,
    provider_id         UUID REFERENCES valuation_provider(id),
    currency_code       CHAR(3) NOT NULL,
    gross_value         NUMERIC(20,4) NOT NULL CHECK (gross_value >= 0),
    haircut_pct         NUMERIC(7,4) NOT NULL,
    net_collateral_value NUMERIC(20,4) NOT NULL,
    previous_value      NUMERIC(20,4),
    delta_pct           NUMERIC(9,6),
    payload             JSONB NOT NULL DEFAULT '{}',  -- raw API response snapshot
    correlation_id      UUID NOT NULL DEFAULT uuid_generate_v4(),
    causation_id        UUID,
    actor_id            UUID REFERENCES cms_user(id),
    actor_type          VARCHAR(16) NOT NULL DEFAULT 'SYSTEM',  -- USER | SYSTEM | WEBHOOK
    recorded_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    -- Integrity chain (hash-linked audit for non-repudiation)
    content_hash        TEXT NOT NULL,
    previous_hash       TEXT,
    signature           TEXT,
    signature_verified  BOOLEAN
);

CREATE UNIQUE INDEX idx_valuation_event_sequence ON valuation_event(event_sequence);
CREATE INDEX idx_valuation_event_asset ON valuation_event(asset_id, recorded_at DESC);
CREATE INDEX idx_valuation_event_correlation ON valuation_event(correlation_id);

-- Materialized current valuation (projection from events)
CREATE TABLE asset_valuation_snapshot (
    asset_id            UUID PRIMARY KEY REFERENCES collateral_asset(id),
    latest_event_id     UUID NOT NULL REFERENCES valuation_event(id),
    gross_value         NUMERIC(20,4) NOT NULL,
    haircut_pct         NUMERIC(7,4) NOT NULL,
    net_value           NUMERIC(20,4) NOT NULL,
    currency_code       CHAR(3) NOT NULL,
    valued_at           TIMESTAMPTZ NOT NULL,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Digital signature registry for agreements and critical state changes
CREATE TABLE digital_signature (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    entity_type         VARCHAR(64) NOT NULL,  -- collateral_agreement, collateral_allocation, etc.
    entity_id           UUID NOT NULL,
    signer_id           UUID REFERENCES cms_user(id),
    signer_external_ref VARCHAR(128),
    algorithm           VARCHAR(32) NOT NULL DEFAULT 'RS256',
    public_key_fingerprint TEXT NOT NULL,
    signature           TEXT NOT NULL,
    signed_payload_hash TEXT NOT NULL,
    verified_at         TIMESTAMPTZ,
    is_valid            BOOLEAN,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_digital_signature_entity ON digital_signature(entity_type, entity_id);

-- Webhook ingestion log for external valuation APIs
CREATE TABLE valuation_webhook_inbox (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    provider_id         UUID NOT NULL REFERENCES valuation_provider(id),
    idempotency_key     VARCHAR(128) NOT NULL,
    payload             JSONB NOT NULL,
    signature_header    TEXT,
    processed           BOOLEAN NOT NULL DEFAULT FALSE,
    processed_at        TIMESTAMPTZ,
    error_message       TEXT,
    received_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (provider_id, idempotency_key)
);

-- CRON revaluation job tracking
CREATE TABLE revaluation_job (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    provider_id         UUID REFERENCES valuation_provider(id),
    asset_class         asset_class,
    job_status          VARCHAR(32) NOT NULL DEFAULT 'SCHEDULED',
    assets_processed    INTEGER NOT NULL DEFAULT 0,
    assets_failed       INTEGER NOT NULL DEFAULT 0,
    started_at          TIMESTAMPTZ,
    completed_at        TIMESTAMPTZ,
    error_details       JSONB,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMIT;
