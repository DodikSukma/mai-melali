-- Migration 002 — guide_business_links
-- Many-to-many join table between guides and businesses.
-- A guide may join a business by self-request or by invitation from the owner.
-- The relationship must be approved before becoming 'active'.

CREATE TABLE IF NOT EXISTS guide_business_links (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    guide_id            UUID        NOT NULL,                   -- FK → users.id (Auth Service, role=guide)
    business_id         UUID        NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
    status              VARCHAR(20) NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending','active','inactive')),
    invited_by          UUID,                                   -- FK → users.id; NULL if guide self-joined
    joined_at           TIMESTAMPTZ,                            -- set when status transitions to 'active'
    total_visits        INT         NOT NULL DEFAULT 0,
    total_points_earned INT         NOT NULL DEFAULT 0,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ,
    UNIQUE (guide_id, business_id)
);

COMMENT ON TABLE  guide_business_links                      IS 'Many-to-many relationship between guides and businesses';
COMMENT ON COLUMN guide_business_links.guide_id             IS 'UUID of the guide (role=guide) from Auth Service';
COMMENT ON COLUMN guide_business_links.business_id          IS 'FK to businesses.id';
COMMENT ON COLUMN guide_business_links.status               IS 'pending = awaiting approval; active = approved; inactive = deactivated';
COMMENT ON COLUMN guide_business_links.invited_by           IS 'UUID of the business_owner who sent the invite; NULL if guide self-joined';
COMMENT ON COLUMN guide_business_links.joined_at            IS 'Timestamp when the link became active';
COMMENT ON COLUMN guide_business_links.total_visits         IS 'Denormalised visit count for this guide at this business';
COMMENT ON COLUMN guide_business_links.total_points_earned  IS 'Denormalised points earned by this guide at this business';

CREATE INDEX IF NOT EXISTS idx_gbl_guide_id    ON guide_business_links (guide_id)    WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_gbl_business_id ON guide_business_links (business_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_gbl_status      ON guide_business_links (status)      WHERE deleted_at IS NULL;

CREATE TRIGGER set_guide_business_links_updated_at
    BEFORE UPDATE ON guide_business_links
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();
