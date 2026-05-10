-- =============================================================================
-- MAIMELALI DATABASE SCHEMA OVERVIEW
-- =============================================================================
-- Auth Service:         users, roles, user_roles, refresh_tokens
-- Point Service:        point_rules, point_transactions, redemptions
-- Business Service:     businesses, rewards, guide_business_links
-- Visit Service:        visits, qr_codes
-- Notification Service: notifications, notification_preferences
-- =============================================================================
-- Migration: 001_create_users_table.sql
-- Description: Creates the core users table for all platform participants.
--              All user types (guide, business_owner, admin) share this table;
--              roles are managed via the user_roles junction table.
-- =============================================================================

-- Enable UUID generation
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- -----------------------------------------------------------------------------
-- TABLE: users
-- Stores every registered user on the platform regardless of role.
-- Role assignment is handled via user_roles. A user may hold multiple roles
-- (e.g., someone who is both a guide and a business owner).
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS users (
    -- Primary key — always UUID, never expose sequential integers to clients
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),

    -- Authentication credentials
    email           VARCHAR(255)    NOT NULL,
    password_hash   TEXT            NOT NULL,  -- bcrypt hash, cost=12

    -- Profile
    full_name       VARCHAR(255)    NOT NULL,
    phone           VARCHAR(20)     NOT NULL,  -- Indonesian format: +628...
    avatar_url      TEXT,                      -- NULL until user uploads a photo

    -- Account status
    is_verified     BOOLEAN         NOT NULL DEFAULT FALSE, -- email/phone verified
    is_active       BOOLEAN         NOT NULL DEFAULT TRUE,  -- soft-disable without delete

    -- Audit
    last_login_at   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ     -- NULL = not deleted; soft delete only

    -- Constraints enforced at DB level as a second line of defence
    -- (application layer validates first, DB is the final guard)
    CONSTRAINT users_email_check    CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$'),
    CONSTRAINT users_phone_check    CHECK (phone ~ '^\+62[0-9]{8,13}$')
);

-- Unique constraints (separate from PK)
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email
    ON users (email)
    WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_phone
    ON users (phone)
    WHERE deleted_at IS NULL;

-- Performance indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_users_is_active     ON users (is_active)     WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_users_is_verified   ON users (is_verified)   WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_users_created_at    ON users (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at    ON users (deleted_at)    WHERE deleted_at IS NOT NULL;

-- Auto-update updated_at on every row change
CREATE OR REPLACE FUNCTION trigger_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_updated_at();

-- Comments for documentation
COMMENT ON TABLE  users                  IS 'All platform users: guides, business owners, admins';
COMMENT ON COLUMN users.id              IS 'UUID primary key — never expose sequential IDs';
COMMENT ON COLUMN users.email           IS 'Unique login email address (case-insensitive)';
COMMENT ON COLUMN users.password_hash   IS 'bcrypt hash with cost=12. Never store plaintext.';
COMMENT ON COLUMN users.phone           IS 'Indonesian phone number, format: +628xxxxxxxxxx';
COMMENT ON COLUMN users.is_verified     IS 'TRUE after email or phone verification is complete';
COMMENT ON COLUMN users.is_active       IS 'FALSE = account suspended. Can be reactivated by admin.';
COMMENT ON COLUMN users.deleted_at      IS 'Soft delete timestamp. NULL means record is active.';
