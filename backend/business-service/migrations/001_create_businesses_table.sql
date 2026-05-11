-- Migration 001 — businesses
-- Stores registered business profiles on the MaiMelali platform.
-- A single user (business_owner) may own multiple businesses.

CREATE TABLE IF NOT EXISTS businesses (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id    UUID        NOT NULL,                           -- FK → users.id (Auth Service)
    name        VARCHAR(255) NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    category    VARCHAR(50) NOT NULL DEFAULT 'other'
                CHECK (category IN ('spa','restaurant','activity','souvenir','transport','other')),
    address     TEXT        NOT NULL DEFAULT '',
    city        VARCHAR(100) NOT NULL DEFAULT '',
    phone       VARCHAR(20)  NOT NULL DEFAULT '',
    email       VARCHAR(255) NOT NULL DEFAULT '',
    website     VARCHAR(500),
    logo_url    VARCHAR(500),
    is_active   BOOLEAN     NOT NULL DEFAULT TRUE,
    is_verified BOOLEAN     NOT NULL DEFAULT FALSE,
    total_guides INT        NOT NULL DEFAULT 0,
    total_visits INT        NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

COMMENT ON TABLE  businesses              IS 'Business profiles registered by business_owner users';
COMMENT ON COLUMN businesses.owner_id    IS 'UUID of the business_owner from the Auth Service users table';
COMMENT ON COLUMN businesses.category    IS 'Business category: spa, restaurant, activity, souvenir, transport, other';
COMMENT ON COLUMN businesses.is_active   IS 'Soft-disable flag; false = business hidden from listings';
COMMENT ON COLUMN businesses.is_verified IS 'Set to true by admins after manual verification';
COMMENT ON COLUMN businesses.total_guides IS 'Denormalised count of active guide links';
COMMENT ON COLUMN businesses.total_visits IS 'Denormalised total visit count from point_transactions';

CREATE INDEX IF NOT EXISTS idx_businesses_owner_id   ON businesses (owner_id)   WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_businesses_category   ON businesses (category)   WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_businesses_is_active  ON businesses (is_active)  WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_businesses_is_verified ON businesses (is_verified) WHERE deleted_at IS NULL;

-- Reuse or recreate the updated_at trigger function (safe: CREATE OR REPLACE)
CREATE OR REPLACE FUNCTION trigger_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_businesses_updated_at
    BEFORE UPDATE ON businesses
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();
