-- Migration 003: Core collateral entities — Asset, Agreement, Loan reference

BEGIN;

-- Core Banking loan account reference (read-only mirror / integration stub)
CREATE TABLE loan_account (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    core_banking_ref    VARCHAR(64) NOT NULL UNIQUE,
    customer_id         VARCHAR(64) NOT NULL,
    product_code        VARCHAR(32) NOT NULL,
    currency_code       CHAR(3) NOT NULL,
    principal_amount    NUMERIC(20,4) NOT NULL CHECK (principal_amount > 0),
    outstanding_balance NUMERIC(20,4) NOT NULL CHECK (outstanding_balance >= 0),
    interest_rate_pct   NUMERIC(9,6) NOT NULL,
    maturity_date       DATE NOT NULL,
    status              VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',
    branch_code         VARCHAR(16),
  synced_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_loan_account_customer ON loan_account(customer_id);
CREATE INDEX idx_loan_account_status ON loan_account(status) WHERE status = 'ACTIVE';

-- Collateral Asset — physical/financial asset metadata
CREATE TABLE collateral_asset (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    asset_reference     VARCHAR(64) NOT NULL UNIQUE,
    asset_class         asset_class NOT NULL,
    status              asset_status NOT NULL DEFAULT 'DRAFT',
    customer_id         VARCHAR(64) NOT NULL,
    branch_code         VARCHAR(16),
    currency_code       CHAR(3) NOT NULL DEFAULT 'USD',
    description         TEXT,
    -- Class-specific metadata (JSONB for flexibility across asset types)
    metadata            JSONB NOT NULL DEFAULT '{}',
    -- Examples stored in metadata:
    -- REAL_ESTATE: { "cadastral_id", "address", "sq_meters", "title_deed_no" }
    -- VEHICLE: { "vin", "plate_no", "make", "model", "year" }
    -- GOLD: { "weight_grams", "purity", "vault_location" }
    -- STOCK: { "isin", "ticker", "exchange", "quantity" }
    -- GOV_HUB: { "hub_ref", "registry_id" }
    -- SIM: { "msisdn", "operator" }
    -- PROMISSORY: { "instrument_no", "issuer", "maturity" }
    external_registry_id VARCHAR(128),
    haircut_rule_id     UUID REFERENCES haircut_rule_catalog(id),
    current_value       NUMERIC(20,4) CHECK (current_value >= 0),
    last_valued_at      TIMESTAMPTZ,
    encumbrance_pct     NUMERIC(7,4) NOT NULL DEFAULT 0
        CHECK (encumbrance_pct >= 0 AND encumbrance_pct <= 100),
    version             BIGINT NOT NULL DEFAULT 1,  -- optimistic locking
    created_by          UUID REFERENCES cms_user(id),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_collateral_asset_customer ON collateral_asset(customer_id);
CREATE INDEX idx_collateral_asset_class ON collateral_asset(asset_class);
CREATE INDEX idx_collateral_asset_status ON collateral_asset(status);
CREATE INDEX idx_collateral_asset_metadata ON collateral_asset USING GIN (metadata);

-- Collateral Agreement — legal pledging terms, haircuts, Basel parameters
CREATE TABLE collateral_agreement (
    id                      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    agreement_reference     VARCHAR(64) NOT NULL UNIQUE,
    customer_id             VARCHAR(64) NOT NULL,
    status                  agreement_status NOT NULL DEFAULT 'DRAFT',
    currency_code           CHAR(3) NOT NULL,
    -- Basel III / internal risk parameters
    max_ltv_pct             NUMERIC(7,4) NOT NULL CHECK (max_ltv_pct > 0 AND max_ltv_pct <= 100),
    warning_ltv_pct         NUMERIC(7,4) NOT NULL,  -- Yellow threshold
    margin_call_ltv_pct     NUMERIC(7,4) NOT NULL,  -- Orange threshold
    liquidation_ltv_pct     NUMERIC(7,4) NOT NULL,  -- Red threshold
    aggregate_haircut_pct   NUMERIC(7,4) NOT NULL DEFAULT 0,
    rwa_optimization_weight NUMERIC(9,6) DEFAULT 1.0,  -- RWA bucket weight
    release_strategy        release_strategy NOT NULL DEFAULT 'NONE',
    release_pct_per_installment NUMERIC(7,4) DEFAULT 0,
    legal_jurisdiction      VARCHAR(8) NOT NULL DEFAULT 'US',
    effective_from          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    effective_to            TIMESTAMPTZ,
    signed_at               TIMESTAMPTZ,
    signature_hash          TEXT,
    version                 BIGINT NOT NULL DEFAULT 1,
    created_by              UUID REFERENCES cms_user(id),
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_ltv_threshold_order CHECK (
        warning_ltv_pct < margin_call_ltv_pct
        AND margin_call_ltv_pct < liquidation_ltv_pct
        AND liquidation_ltv_pct <= max_ltv_pct
    )
);

CREATE INDEX idx_agreement_customer ON collateral_agreement(customer_id);
CREATE INDEX idx_agreement_status ON collateral_agreement(status);

-- Agreement ↔ Asset (many assets can secure one agreement)
CREATE TABLE agreement_asset (
    agreement_id    UUID NOT NULL REFERENCES collateral_agreement(id) ON DELETE CASCADE,
    asset_id        UUID NOT NULL REFERENCES collateral_asset(id) ON DELETE RESTRICT,
    pledged_pct     NUMERIC(7,4) NOT NULL DEFAULT 100
        CHECK (pledged_pct > 0 AND pledged_pct <= 100),
    pledged_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (agreement_id, asset_id)
);

CREATE INDEX idx_agreement_asset_asset ON agreement_asset(asset_id);

-- Collateral Allocation — M:N mapping: assets ↔ loan accounts (cross-collateralization)
CREATE TABLE collateral_allocation (
    id                      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    allocation_reference    VARCHAR(64) NOT NULL UNIQUE,
    agreement_id            UUID NOT NULL REFERENCES collateral_agreement(id),
    asset_id                UUID NOT NULL REFERENCES collateral_asset(id),
    loan_account_id         UUID NOT NULL REFERENCES loan_account(id),
    status                  allocation_status NOT NULL DEFAULT 'PENDING',
    allocated_amount        NUMERIC(20,4) NOT NULL CHECK (allocated_amount > 0),
    allocated_pct_of_asset  NUMERIC(7,4) NOT NULL CHECK (allocated_pct_of_asset > 0 AND allocated_pct_of_asset <= 100),
    haircut_pct_at_allocation NUMERIC(7,4) NOT NULL,
    effective_collateral_value NUMERIC(20,4) NOT NULL,  -- post-haircut
    release_strategy        release_strategy NOT NULL DEFAULT 'NONE',
    released_amount         NUMERIC(20,4) NOT NULL DEFAULT 0,
    released_pct            NUMERIC(7,4) NOT NULL DEFAULT 0,
    priority_rank           SMALLINT NOT NULL DEFAULT 1,  -- liquidation waterfall
    allocated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    released_at               TIMESTAMPTZ,
    version                 BIGINT NOT NULL DEFAULT 1,
    created_by              UUID REFERENCES cms_user(id),
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (asset_id, loan_account_id, agreement_id)
);

CREATE INDEX idx_allocation_loan ON collateral_allocation(loan_account_id);
CREATE INDEX idx_allocation_asset ON collateral_allocation(asset_id);
CREATE INDEX idx_allocation_agreement ON collateral_allocation(agreement_id);
CREATE INDEX idx_allocation_status ON collateral_allocation(status)
    WHERE status IN ('ACTIVE', 'PARTIALLY_RELEASED', 'FROZEN');

-- Prevent over-allocation: total allocated % per asset cannot exceed available encumbrance
CREATE OR REPLACE FUNCTION check_asset_allocation_capacity()
RETURNS TRIGGER AS $$
DECLARE
    total_pct NUMERIC;
    asset_encumbrance NUMERIC;
BEGIN
    SELECT encumbrance_pct INTO asset_encumbrance
    FROM collateral_asset WHERE id = NEW.asset_id FOR UPDATE;

    SELECT COALESCE(SUM(allocated_pct_of_asset), 0) INTO total_pct
    FROM collateral_allocation
    WHERE asset_id = NEW.asset_id
      AND status IN ('PENDING', 'ACTIVE', 'PARTIALLY_RELEASED', 'FROZEN')
      AND id IS DISTINCT FROM NEW.id;

    IF total_pct + NEW.allocated_pct_of_asset > (100 - asset_encumbrance) THEN
        RAISE EXCEPTION 'Asset % over-allocated: %.2f%% + %.2f%% exceeds capacity',
            NEW.asset_id, total_pct, NEW.allocated_pct_of_asset;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_check_allocation_capacity
    BEFORE INSERT OR UPDATE ON collateral_allocation
    FOR EACH ROW EXECUTE FUNCTION check_asset_allocation_capacity();

COMMIT;
