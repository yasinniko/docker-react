-- Migration 007: Comprehensive immutable audit trail

BEGIN;

CREATE TABLE audit_trail (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_sequence      BIGSERIAL NOT NULL,
    entity_type         VARCHAR(64) NOT NULL,
    entity_id           UUID NOT NULL,
    action              audit_action NOT NULL,
    actor_id            UUID REFERENCES cms_user(id),
    actor_ip            INET,
    actor_role          rbac_role,
    before_state        JSONB,
    after_state         JSONB,
    correlation_id      UUID NOT NULL,
    recorded_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    content_hash        TEXT NOT NULL,
    previous_hash       TEXT,
    digital_signature   TEXT
);

CREATE UNIQUE INDEX idx_audit_trail_sequence ON audit_trail(event_sequence);
CREATE INDEX idx_audit_trail_entity ON audit_trail(entity_type, entity_id, recorded_at DESC);
CREATE INDEX idx_audit_trail_correlation ON audit_trail(correlation_id);
CREATE INDEX idx_audit_trail_actor ON audit_trail(actor_id, recorded_at DESC);

-- Prevent UPDATE/DELETE on immutable tables
CREATE OR REPLACE FUNCTION prevent_audit_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Immutable table %: % operations are forbidden', TG_TABLE_NAME, TG_OP;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_audit_trail_immutable
    BEFORE UPDATE OR DELETE ON audit_trail
    FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();

CREATE TRIGGER trg_valuation_event_immutable
    BEFORE UPDATE OR DELETE ON valuation_event
    FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();

CREATE TRIGGER trg_margin_event_immutable
    BEFORE UPDATE OR DELETE ON margin_event
    FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();

-- Hash chain verification helper
CREATE OR REPLACE FUNCTION compute_audit_hash(
    p_entity_type TEXT,
    p_entity_id UUID,
    p_action TEXT,
    p_after_state JSONB,
    p_previous_hash TEXT
) RETURNS TEXT AS $$
BEGIN
    RETURN encode(
        digest(
            COALESCE(p_previous_hash, '') || '|' ||
            p_entity_type || '|' ||
            p_entity_id::TEXT || '|' ||
            p_action || '|' ||
            COALESCE(p_after_state::TEXT, '') || '|' ||
            NOW()::TEXT,
            'sha256'
        ),
        'hex'
    );
END;
$$ LANGUAGE plpgsql IMMUTABLE;

COMMIT;
