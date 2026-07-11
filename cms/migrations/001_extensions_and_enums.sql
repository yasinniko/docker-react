-- Smart & Dynamic Collateral Management System (CMS)
-- Migration 001: Extensions, enums, and reference catalogs
-- Basel III aligned | PostgreSQL 15+

BEGIN;

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "btree_gist";

-- ---------------------------------------------------------------------------
-- Asset taxonomy (multi-asset engine)
-- ---------------------------------------------------------------------------
CREATE TYPE asset_class AS ENUM (
    'REAL_ESTATE',
    'VEHICLE',
    'GOLD_PRECIOUS_METAL',
    'CORPORATE_STOCK',
    'GOVERNMENT_COLLATERAL_HUB',
    'MOBILE_SIM',
    'DIGITAL_PROMISSORY_NOTE',  -- Sifta / Cheque
    'CASH_DEPOSIT',
    'OTHER'
);

CREATE TYPE asset_status AS ENUM (
    'DRAFT',
    'PENDING_VALUATION',
    'ACTIVE',
    'PARTIALLY_RELEASED',
    'FULLY_RELEASED',
    'FROZEN',
    'LIQUIDATION',
    'WRITTEN_OFF'
);

CREATE TYPE agreement_status AS ENUM (
    'DRAFT',
    'PENDING_SIGNATURE',
    'ACTIVE',
    'AMENDED',
    'CLOSED',
    'DEFAULTED'
);

CREATE TYPE allocation_status AS ENUM (
    'PENDING',
    'ACTIVE',
    'PARTIALLY_RELEASED',
    'RELEASED',
    'FROZEN',
    'LIQUIDATED'
);

CREATE TYPE valuation_source AS ENUM (
    'MANUAL',
    'EXTERNAL_API',
    'STOCK_MARKET',
    'GOLD_CURRENCY_HUB',
    'CADASTRAL_MUNICIPALITY',
    'GOVERNMENT_HUB',
    'CRON_REVALUATION',
    'WEBHOOK'
);

CREATE TYPE margin_level AS ENUM (
    'NORMAL',
    'WARNING',       -- Yellow: SMS/Push
    'MARGIN_CALL',   -- Orange: account freeze
    'LIQUIDATION'    -- Red: legal foreclosure
);

CREATE TYPE release_strategy AS ENUM (
    'NONE',
    'GRADUAL_LINEAR',
    'INSTALLMENT_LINKED',
    'MANUAL'
);

CREATE TYPE audit_action AS ENUM (
    'CREATE',
    'UPDATE',
    'DELETE',
    'VALUATION',
    'PLEDGE',
    'RELEASE',
    'FREEZE',
    'UNFREEZE',
    'MARGIN_WARNING',
    'MARGIN_CALL',
    'LIQUIDATION_INITIATED',
    'SIGNATURE_VERIFIED',
    'SIGNATURE_REJECTED'
);

CREATE TYPE rbac_role AS ENUM (
    'BRANCH_OFFICER',
    'VALUATOR',
    'RISK_MANAGER',
    'LEGAL_OFFICER',
    'SYSTEM_INTEGRATION',
    'AUDITOR',
    'ADMIN'
);

-- Haircut rule catalog (Basel III risk-weight drivers)
CREATE TABLE haircut_rule_catalog (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    asset_class     asset_class NOT NULL,
    rule_code       VARCHAR(32) NOT NULL UNIQUE,
    description     TEXT NOT NULL,
    base_haircut_pct NUMERIC(7,4) NOT NULL CHECK (base_haircut_pct >= 0 AND base_haircut_pct < 100),
    min_haircut_pct  NUMERIC(7,4) NOT NULL CHECK (min_haircut_pct >= 0),
    max_haircut_pct  NUMERIC(7,4) NOT NULL CHECK (max_haircut_pct >= min_haircut_pct),
    volatility_factor NUMERIC(7,4) NOT NULL DEFAULT 1.0,
    currency_code   CHAR(3) NOT NULL DEFAULT 'USD',
    effective_from  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    effective_to    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- External valuation provider registry
CREATE TABLE valuation_provider (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    provider_code   VARCHAR(64) NOT NULL UNIQUE,
    provider_name   VARCHAR(256) NOT NULL,
    asset_classes   asset_class[] NOT NULL,
    api_base_url    TEXT,
    webhook_secret  TEXT,
    cron_schedule   VARCHAR(64),  -- e.g. '0 */4 * * *'
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMIT;
