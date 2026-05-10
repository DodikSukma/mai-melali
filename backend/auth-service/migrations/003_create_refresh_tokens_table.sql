-- =============================================================================
-- Migration: 003_create_refresh_tokens_table.sql
-- Description: Stores hashed refresh tokens for JWT rotation.
--              Only the SHA-256 hash is stored — never the raw token.
--              Supports automatic cleanup of expired tokens via scheduled job.
-- =============================================================================

-- -----------------------------------------------------------------------------
-- TABLE: refresh_tokens
-- Each row represents one active refresh token session.
-- On token rotation: old row is revoked (is_revoked=TRUE), new row inserted.
-- On logout: row is revoked immediately.
-- Expired & revoked rows are cleaned up by CleanExpiredTokens repository method.
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id          UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),

    -- Ownership
    user_id     UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    -- The raw token is NEVER stored. Only its SHA-256 hex hash.
    -- This prevents an attacker with DB read access from using stolen tokens.
    token_hash  VARCHAR(64) NOT NULL,

    -- Lifecycle
    expires_at  TIMESTAMPTZ NOT NULL,
    is_revoked  BOOLEAN     NOT NULL DEFAULT FALSE,
    revoked_at  TIMESTAMPTZ,           -- NULL until revoked

    -- Audit / security context
    ip_address  INET,                  -- client IP at token issuance
    user_agent  TEXT,                  -- client user-agent at token issuance

    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Unique constraint: each hashed token must appear exactly once
CREATE UNIQUE INDEX IF NOT EXISTS idx_refresh_tokens_hash
    ON refresh_tokens (token_hash);

-- Lookup by user — used when revoking all sessions (logout all devices)
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id
    ON refresh_tokens (user_id);

-- Partial index for fast lookup of active (non-revoked, non-expired) tokens
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_active
    ON refresh_tokens (token_hash, expires_at)
    WHERE is_revoked = FALSE;

-- Index to support efficient cleanup job
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires_at
    ON refresh_tokens (expires_at)
    WHERE is_revoked = FALSE;

COMMENT ON TABLE  refresh_tokens                IS 'Hashed JWT refresh tokens for session management';
COMMENT ON COLUMN refresh_tokens.token_hash     IS 'SHA-256 hex digest of the raw refresh token. Never store raw token.';
COMMENT ON COLUMN refresh_tokens.is_revoked     IS 'TRUE after logout or token rotation. Revoked tokens are rejected.';
COMMENT ON COLUMN refresh_tokens.revoked_at     IS 'Timestamp when the token was explicitly revoked';
COMMENT ON COLUMN refresh_tokens.ip_address     IS 'Client IP address at token issuance (INET type for IPv4/IPv6)';
COMMENT ON COLUMN refresh_tokens.user_agent     IS 'HTTP User-Agent header at token issuance';

-- Cleanup function: removes revoked or expired tokens older than 30 days.
-- Called by the application CleanExpiredTokens repository method.
CREATE OR REPLACE FUNCTION cleanup_expired_refresh_tokens()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM refresh_tokens
    WHERE expires_at < NOW() - INTERVAL '30 days'
       OR (is_revoked = TRUE AND revoked_at < NOW() - INTERVAL '30 days');

    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION cleanup_expired_refresh_tokens IS
    'Deletes refresh tokens expired or revoked more than 30 days ago. Call periodically.';
