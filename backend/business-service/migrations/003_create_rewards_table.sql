-- Migration 003 — rewards
-- Reward catalogue items offered by business owners.
-- Guides redeem rewards using accumulated points (handled by Point Service).

CREATE TABLE IF NOT EXISTS rewards (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    business_id     UUID        NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    description     TEXT        NOT NULL DEFAULT '',
    points_required INT         NOT NULL CHECK (points_required > 0),
    stock           INT,                                        -- NULL = unlimited stock
    is_active       BOOLEAN     NOT NULL DEFAULT TRUE,
    valid_until     TIMESTAMPTZ,                                -- NULL = no expiry
    image_url       VARCHAR(500),
    created_by      UUID        NOT NULL,                       -- FK → users.id (Auth Service)
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);

COMMENT ON TABLE  rewards                  IS 'Redeemable reward catalogue items offered by businesses';
COMMENT ON COLUMN rewards.business_id      IS 'FK to businesses.id — reward belongs to this business';
COMMENT ON COLUMN rewards.points_required  IS 'Number of points a guide must spend to claim this reward';
COMMENT ON COLUMN rewards.stock           IS 'Remaining stock; NULL means unlimited';
COMMENT ON COLUMN rewards.is_active       IS 'False = reward is hidden and cannot be redeemed';
COMMENT ON COLUMN rewards.valid_until     IS 'Expiry timestamp; NULL means reward never expires';
COMMENT ON COLUMN rewards.created_by      IS 'UUID of the business_owner who created the reward';

CREATE INDEX IF NOT EXISTS idx_rewards_business_id      ON rewards (business_id)      WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_rewards_is_active        ON rewards (is_active)        WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_rewards_points_required  ON rewards (points_required)  WHERE deleted_at IS NULL;

CREATE TRIGGER set_rewards_updated_at
    BEFORE UPDATE ON rewards
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();
