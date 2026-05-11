-- Migration 003 — Redemptions
-- Tracks guide requests to redeem accumulated points for a reward.
-- Points are deducted at request time; business approves/rejects at their discretion.
-- On rejection, an 'adjustment' transaction restores the guide's points.

CREATE TABLE IF NOT EXISTS redemptions (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    guide_id     UUID        NOT NULL,                              -- FK → auth-service users (guide)
    business_id  UUID        NOT NULL,                              -- FK → auth-service users (business_owner)
    reward_id    UUID,                                              -- Optional FK → future reward catalog
    points_used  INT         NOT NULL,                              -- Points deducted at request time
    status       VARCHAR(20) NOT NULL DEFAULT 'pending',            -- Lifecycle state
    notes        TEXT,                                              -- Guide's reason / business feedback
    requested_at TIMESTAMPTZ NOT NULL DEFAULT now(),                -- When the guide submitted the request
    processed_at TIMESTAMPTZ,                                       -- When the business owner took action
    processed_by UUID,                                              -- UUID of the business owner who acted
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at   TIMESTAMPTZ,                                       -- Soft delete

    CONSTRAINT redemptions_points_positive  CHECK (points_used > 0),
    CONSTRAINT redemptions_status_valid     CHECK (status IN ('pending', 'approved', 'rejected', 'completed'))
);

COMMENT ON TABLE  redemptions              IS 'Guide reward redemption requests. Points are deducted at creation and restored on rejection.';
COMMENT ON COLUMN redemptions.guide_id     IS 'The guide who requested the redemption.';
COMMENT ON COLUMN redemptions.business_id  IS 'The business the guide is redeeming from.';
COMMENT ON COLUMN redemptions.reward_id    IS 'Optional link to a specific reward item in the future reward catalog.';
COMMENT ON COLUMN redemptions.points_used  IS 'Points deducted from the guide when this redemption was created. Must be > 0.';
COMMENT ON COLUMN redemptions.status       IS 'pending → approved/rejected → completed. Rejection triggers a point refund.';
COMMENT ON COLUMN redemptions.notes        IS 'Freetext from guide (reason for redemption) or business owner (rejection reason).';
COMMENT ON COLUMN redemptions.requested_at IS 'Timestamp when the guide submitted this redemption request.';
COMMENT ON COLUMN redemptions.processed_at IS 'Timestamp when business owner approved or rejected the request.';
COMMENT ON COLUMN redemptions.processed_by IS 'UUID of the business owner user who approved or rejected.';
COMMENT ON COLUMN redemptions.deleted_at   IS 'Soft delete — excluded from active queries.';

-- Indexes
CREATE INDEX IF NOT EXISTS idx_redemptions_guide_id    ON redemptions (guide_id)    WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_redemptions_business_id ON redemptions (business_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_redemptions_status      ON redemptions (status)      WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_redemptions_requested   ON redemptions (requested_at DESC) WHERE deleted_at IS NULL;

-- Auto-update updated_at
CREATE TRIGGER set_redemptions_updated_at
    BEFORE UPDATE ON redemptions
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();
