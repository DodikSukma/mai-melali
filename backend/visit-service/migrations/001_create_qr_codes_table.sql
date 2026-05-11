-- Migration 001 — QR codes generated per business.
-- Each business can have multiple QR codes; only active ones are scannable.

CREATE TABLE IF NOT EXISTS qr_codes (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    business_id UUID        NOT NULL,
    code        VARCHAR(64) NOT NULL,
    qr_image_url VARCHAR(512),
    is_active   BOOLEAN     NOT NULL DEFAULT TRUE,
    expires_at  TIMESTAMPTZ,
    scan_count  INT         NOT NULL DEFAULT 0,
    created_by  UUID        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

COMMENT ON TABLE  qr_codes              IS 'QR codes generated per business for guide scanning';
COMMENT ON COLUMN qr_codes.code         IS 'Unique scannable code — format: mai-<12 alphanumeric>';
COMMENT ON COLUMN qr_codes.is_active    IS 'Only active QR codes may be scanned';
COMMENT ON COLUMN qr_codes.expires_at   IS 'NULL means the code never expires';
COMMENT ON COLUMN qr_codes.scan_count   IS 'Cumulative number of successful scans';
COMMENT ON COLUMN qr_codes.created_by   IS 'UUID of the business_owner who generated this code';

ALTER TABLE qr_codes ADD CONSTRAINT qr_codes_code_unique UNIQUE (code);

CREATE INDEX idx_qr_codes_business_id ON qr_codes (business_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_qr_codes_code        ON qr_codes (code)        WHERE deleted_at IS NULL;
CREATE INDEX idx_qr_codes_is_active   ON qr_codes (is_active)   WHERE deleted_at IS NULL;

-- Reuse trigger function from business-service (idempotent).
CREATE OR REPLACE FUNCTION trigger_set_updated_at()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$;

CREATE TRIGGER set_qr_codes_updated_at
    BEFORE UPDATE ON qr_codes
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();
