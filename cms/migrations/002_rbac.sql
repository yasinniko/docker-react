-- Migration 002: RBAC — granular separation for banking roles

BEGIN;

CREATE TABLE cms_user (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    external_id     VARCHAR(128) UNIQUE,  -- Core banking / LDAP subject
    username        VARCHAR(128) NOT NULL UNIQUE,
    email           VARCHAR(256) NOT NULL,
    branch_code     VARCHAR(16),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE cms_role (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    role            rbac_role NOT NULL UNIQUE,
    description     TEXT NOT NULL
);

CREATE TABLE cms_permission (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    permission_code VARCHAR(64) NOT NULL UNIQUE,
    resource        VARCHAR(64) NOT NULL,
    action          VARCHAR(32) NOT NULL,
    description     TEXT
);

CREATE TABLE cms_user_role (
    user_id         UUID NOT NULL REFERENCES cms_user(id) ON DELETE CASCADE,
    role_id         UUID NOT NULL REFERENCES cms_role(id) ON DELETE CASCADE,
    granted_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    granted_by      UUID REFERENCES cms_user(id),
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE cms_role_permission (
    role_id         UUID NOT NULL REFERENCES cms_role(id) ON DELETE CASCADE,
    permission_id   UUID NOT NULL REFERENCES cms_permission(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

-- Seed roles
INSERT INTO cms_role (role, description) VALUES
    ('BRANCH_OFFICER', 'Onboard assets, initiate agreements, view branch portfolios'),
    ('VALUATOR', 'Perform and approve manual valuations'),
    ('RISK_MANAGER', 'Configure haircuts, LTV thresholds, margin policies'),
    ('LEGAL_OFFICER', 'Review liquidation dossiers, foreclosure workflows'),
    ('SYSTEM_INTEGRATION', 'Machine-to-machine API access for core banking'),
    ('AUDITOR', 'Read-only access to audit trail and compliance reports'),
    ('ADMIN', 'Full system administration');

-- Seed permissions
INSERT INTO cms_permission (permission_code, resource, action, description) VALUES
    ('asset:create', 'collateral_asset', 'CREATE', 'Onboard new collateral assets'),
    ('asset:read', 'collateral_asset', 'READ', 'View collateral assets'),
    ('asset:update', 'collateral_asset', 'UPDATE', 'Update asset metadata'),
    ('valuation:create', 'valuation', 'CREATE', 'Submit valuations'),
    ('valuation:approve', 'valuation', 'APPROVE', 'Approve external/manual valuations'),
    ('agreement:create', 'collateral_agreement', 'CREATE', 'Create pledging agreements'),
    ('agreement:sign', 'collateral_agreement', 'SIGN', 'Digitally sign agreements'),
    ('allocation:create', 'collateral_allocation', 'CREATE', 'Allocate assets to loans'),
    ('allocation:release', 'collateral_allocation', 'RELEASE', 'Release collateral'),
    ('margin:configure', 'margin_threshold', 'CONFIGURE', 'Set LTV thresholds'),
    ('margin:trigger', 'margin_event', 'TRIGGER', 'Manually trigger margin actions'),
    ('margin:liquidate', 'margin_event', 'LIQUIDATE', 'Initiate liquidation'),
    ('audit:read', 'audit_trail', 'READ', 'View immutable audit log');

COMMIT;
