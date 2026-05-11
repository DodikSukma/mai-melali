-- Migration 004 — offers
-- Promotional campaigns posted by business owners to attract and incentivise guides.
-- Offer types: visits (bring N guests), points (accumulate N points), both.

CREATE TABLE IF NOT EXISTS offers (
    id                   UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    business_id          UUID        NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
    title                VARCHAR(255) NOT NULL,
    description          TEXT        NOT NULL DEFAULT '',
    offer_type           VARCHAR(20) NOT NULL DEFAULT 'visits'
                         CHECK (offer_type IN ('visits','points','both')),
    target_visits        INT,                                   -- required when offer_type = visits | both
    target_points        INT,                                   -- required when offer_type = points | both
    reward_description   TEXT        NOT NULL DEFAULT '',
    reward_id            UUID        REFERENCES rewards(id) ON DELETE SET NULL,
    points_per_visit     INT         NOT NULL DEFAULT 100,
    is_active            BOOLEAN     NOT NULL DEFAULT TRUE,
    start_date           TIMESTAMPTZ NOT NULL,
    end_date             TIMESTAMPTZ,                           -- NULL = no end date
    max_participants     INT,                                   -- NULL = unlimited
    current_participants INT         NOT NULL DEFAULT 0,
    image_url            VARCHAR(500),
    created_by           UUID        NOT NULL,                  -- FK → users.id (Auth Service)
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at           TIMESTAMPTZ
);

COMMENT ON TABLE  offers                      IS 'Promotional campaigns/offers posted by business owners';
COMMENT ON COLUMN offers.business_id          IS 'FK to businesses.id — offer belongs to this business';
COMMENT ON COLUMN offers.offer_type           IS 'visits = bring N guests; points = earn N points; both = achieve both targets';
COMMENT ON COLUMN offers.target_visits        IS 'Number of guest visits required (offer_type=visits or both)';
COMMENT ON COLUMN offers.target_points        IS 'Points to accumulate (offer_type=points or both)';
COMMENT ON COLUMN offers.reward_description   IS 'Human-readable description of what the guide receives';
COMMENT ON COLUMN offers.reward_id            IS 'Optional FK to rewards catalogue; NULL = custom reward';
COMMENT ON COLUMN offers.points_per_visit     IS 'Points credited to guide per confirmed visit under this offer';
COMMENT ON COLUMN offers.is_active            IS 'Auto-set to false when current_participants >= max_participants';
COMMENT ON COLUMN offers.max_participants     IS 'Cap on guide participants; NULL = unlimited';
COMMENT ON COLUMN offers.current_participants IS 'Running count of guides who joined this offer';
COMMENT ON COLUMN offers.created_by           IS 'UUID of the business_owner who created the offer';

CREATE INDEX IF NOT EXISTS idx_offers_business_id  ON offers (business_id)  WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_offers_is_active    ON offers (is_active)    WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_offers_start_date   ON offers (start_date)   WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_offers_end_date     ON offers (end_date)     WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_offers_offer_type   ON offers (offer_type)   WHERE deleted_at IS NULL;

CREATE TRIGGER set_offers_updated_at
    BEFORE UPDATE ON offers
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();
