-- Migration 001 — Point Rules
-- Stores per-business configuration for the loyalty point system.
-- Each active rule governs how many points a guide earns per visit.

CREATE TABLE IF NOT EXISTS point_rules (
    id                    UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    business_id           UUID        NOT NULL,                             -- FK → auth-service users (business_owner)
    points_per_visit      INT         NOT NULL DEFAULT 100,                 -- Points awarded per confirmed visit
    min_visits_for_reward INT         NOT NULL DEFAULT 5,                   -- Minimum visits before redemption is allowed
    is_active             BOOLEAN     NOT NULL DEFAULT true,                -- Only one active rule per business at a time
    description           TEXT        NOT NULL DEFAULT '',                  -- Human-readable description for the rule
    created_by            UUID        NOT NULL,                             -- FK → auth-service users (who created the rule)
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at            TIMESTAMPTZ,                                      -- Soft delete

    CONSTRAINT point_rules_points_positive       CHECK (points_per_visit      > 0),
    CONSTRAINT point_rules_min_visits_positive   CHECK (min_visits_for_reward > 0)
);

COMMENT ON TABLE  point_rules                        IS 'Per-business configuration: how many points a guide earns per visit.';
COMMENT ON COLUMN point_rules.business_id            IS 'UUID of the business owner — references auth-service users table.';
COMMENT ON COLUMN point_rules.points_per_visit       IS 'Points credited to the guide per approved visit. Must be > 0.';
COMMENT ON COLUMN point_rules.min_visits_for_reward  IS 'Guide must accumulate at least this many visits before redeeming.';
COMMENT ON COLUMN point_rules.is_active              IS 'Only one rule should be active per business. Deactivate old rules before creating a new one.';
COMMENT ON COLUMN point_rules.description            IS 'Optional human-readable description shown to guides.';
COMMENT ON COLUMN point_rules.created_by             IS 'UUID of the user who created this rule.';
COMMENT ON COLUMN point_rules.deleted_at             IS 'Non-NULL means soft-deleted; exclude from queries with WHERE deleted_at IS NULL.';

-- Indexes
CREATE INDEX IF NOT EXISTS idx_point_rules_business_id ON point_rules (business_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_point_rules_is_active   ON point_rules (is_active)   WHERE deleted_at IS NULL;

-- Auto-update updated_at trigger (reuse the function from auth-service if present, else create)
CREATE OR REPLACE FUNCTION trigger_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_point_rules_updated_at
    BEFORE UPDATE ON point_rules
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();
