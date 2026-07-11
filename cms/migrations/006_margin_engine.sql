-- Migration 006: Margin Call engine — 3-layer threshold mechanism

BEGIN;

-- Margin event log (immutable workflow trail)
CREATE TABLE margin_event (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_sequence      BIGSERIAL NOT NULL,
    agreement_id        UUID NOT NULL REFERENCES collateral_agreement(id),
    loan_account_id     UUID NOT NULL REFERENCES loan_account(id),
    previous_level      margin_level NOT NULL,
    new_level           margin_level NOT NULL,
    current_ltv_pct     NUMERIC(9,6) NOT NULL,
    threshold_breached  NUMERIC(9,6) NOT NULL,
    collateral_net      NUMERIC(20,4) NOT NULL,
    loan_exposure       NUMERIC(20,4) NOT NULL,
    -- Workflow actions triggered
    notification_sent   BOOLEAN NOT NULL DEFAULT FALSE,
    notification_channels TEXT[],  -- SMS, PUSH, EMAIL
    account_freeze_applied BOOLEAN NOT NULL DEFAULT FALSE,
    frozen_account_refs TEXT[],
    liquidation_dossier_id UUID,
    correlation_id      UUID NOT NULL DEFAULT uuid_generate_v4(),
    content_hash        TEXT NOT NULL,
    previous_hash       TEXT,
    recorded_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at         TIMESTAMPTZ,
    resolution_notes    TEXT
);

CREATE UNIQUE INDEX idx_margin_event_sequence ON margin_event(event_sequence);
CREATE INDEX idx_margin_event_agreement ON margin_event(agreement_id, recorded_at DESC);
CREATE INDEX idx_margin_event_active ON margin_event(new_level, recorded_at DESC)
    WHERE resolved_at IS NULL AND new_level IN ('WARNING', 'MARGIN_CALL', 'LIQUIDATION');

-- Active margin state (current level per agreement-loan pair)
CREATE TABLE margin_state (
    agreement_id        UUID NOT NULL REFERENCES collateral_agreement(id),
    loan_account_id     UUID NOT NULL REFERENCES loan_account(id),
    current_level       margin_level NOT NULL DEFAULT 'NORMAL',
    current_ltv_pct     NUMERIC(9,6) NOT NULL,
    last_event_id       UUID REFERENCES margin_event(id),
    escalated_at        TIMESTAMPTZ,
    cooldown_until      TIMESTAMPTZ,  -- prevent notification spam
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (agreement_id, loan_account_id)
);

-- Account freeze registry (Orange level — minor retail accounts)
CREATE TABLE account_freeze (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    margin_event_id     UUID NOT NULL REFERENCES margin_event(id),
    customer_id         VARCHAR(64) NOT NULL,
    core_account_ref    VARCHAR(64) NOT NULL,
    account_type        VARCHAR(32) NOT NULL DEFAULT 'RETAIL_MINOR',
    freeze_reason       VARCHAR(64) NOT NULL DEFAULT 'MARGIN_CALL',
    frozen_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    released_at         TIMESTAMPTZ,
    released_by         UUID REFERENCES cms_user(id)
);

CREATE INDEX idx_account_freeze_active ON account_freeze(customer_id)
    WHERE released_at IS NULL;

-- Liquidation dossier (Red level — Legal Foreclosure microservice)
CREATE TABLE liquidation_dossier (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    dossier_reference   VARCHAR(64) NOT NULL UNIQUE,
    margin_event_id     UUID NOT NULL REFERENCES margin_event(id),
    agreement_id        UUID NOT NULL REFERENCES collateral_agreement(id),
    loan_account_id     UUID NOT NULL REFERENCES loan_account(id),
    customer_id         VARCHAR(64) NOT NULL,
    status              VARCHAR(32) NOT NULL DEFAULT 'ROUTED_TO_LEGAL',
    total_exposure      NUMERIC(20,4) NOT NULL,
    collateral_shortfall NUMERIC(20,4) NOT NULL,
  assigned_legal_officer UUID REFERENCES cms_user(id),
    legal_microservice_ref VARCHAR(128),
    routed_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at           TIMESTAMPTZ,
    metadata            JSONB NOT NULL DEFAULT '{}'
);

CREATE INDEX idx_liquidation_dossier_status ON liquidation_dossier(status)
    WHERE status NOT IN ('CLOSED', 'COMPLETED');

-- Notification outbox (reliable multichannel delivery)
CREATE TABLE notification_outbox (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    margin_event_id     UUID REFERENCES margin_event(id),
    customer_id         VARCHAR(64) NOT NULL,
    channel             VARCHAR(16) NOT NULL,  -- SMS, PUSH, EMAIL
    template_code       VARCHAR(64) NOT NULL,
    payload             JSONB NOT NULL,
    status              VARCHAR(32) NOT NULL DEFAULT 'PENDING',
    attempts            SMALLINT NOT NULL DEFAULT 0,
    last_attempt_at     TIMESTAMPTZ,
    sent_at             TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_notification_outbox_pending ON notification_outbox(created_at)
    WHERE status = 'PENDING';

COMMIT;
