-- Migration 005: Gradual/linear release schedules and cross-collateral optimization

BEGIN;

-- Installment-linked gradual release ledger
CREATE TABLE release_schedule_entry (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    allocation_id       UUID NOT NULL REFERENCES collateral_allocation(id),
    installment_number  INTEGER NOT NULL,
    release_pct         NUMERIC(7,4) NOT NULL CHECK (release_pct > 0),
    release_amount      NUMERIC(20,4) NOT NULL CHECK (release_amount > 0),
    trigger_balance     NUMERIC(20,4),  -- loan balance threshold
    status              VARCHAR(32) NOT NULL DEFAULT 'PENDING',
    scheduled_at        TIMESTAMPTZ,
    executed_at         TIMESTAMPTZ,
    executed_by         UUID REFERENCES cms_user(id),
    correlation_id      UUID NOT NULL DEFAULT uuid_generate_v4(),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (allocation_id, installment_number)
);

CREATE INDEX idx_release_schedule_pending ON release_schedule_entry(allocation_id)
    WHERE status = 'PENDING';

-- Portfolio LTV snapshot (denormalized for sub-500ms reads)
CREATE TABLE portfolio_ltv_snapshot (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    agreement_id        UUID NOT NULL REFERENCES collateral_agreement(id),
    loan_account_id     UUID NOT NULL REFERENCES loan_account(id),
    total_collateral_net NUMERIC(20,4) NOT NULL,
    total_loan_exposure  NUMERIC(20,4) NOT NULL,
    current_ltv_pct      NUMERIC(9,6) NOT NULL,
    margin_level         margin_level NOT NULL DEFAULT 'NORMAL',
    rwa_estimate         NUMERIC(20,4),
    calculated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (agreement_id, loan_account_id)
);

CREATE INDEX idx_portfolio_ltv_margin ON portfolio_ltv_snapshot(margin_level, calculated_at DESC)
    WHERE margin_level != 'NORMAL';

-- Cross-collateralization optimization proposals (RWA / LTV)
CREATE TABLE allocation_optimization_run (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    customer_id         VARCHAR(64) NOT NULL,
    objective           VARCHAR(32) NOT NULL,  -- MIN_LTV | MIN_RWA | BALANCED
    input_snapshot      JSONB NOT NULL,
    proposed_allocations JSONB NOT NULL,
    expected_ltv_delta  NUMERIC(9,6),
    expected_rwa_delta  NUMERIC(20,4),
    status              VARCHAR(32) NOT NULL DEFAULT 'PROPOSED',
    approved_by         UUID REFERENCES cms_user(id),
    approved_at         TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMIT;
