-- Migration 002 — Every QR scan is recorded as a visit row.
-- Visits are auto-confirmed on scan; manual confirm/reject is also supported.

CREATE TYPE visit_status AS ENUM ('pending', 'confirmed', 'rejected');

CREATE TABLE IF NOT EXISTS visits (
    id            UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    guide_id      UUID         NOT NULL,
    business_id   UUID         NOT NULL,
    qr_code_id    UUID         NOT NULL REFERENCES qr_codes(id),
    offer_id      UUID,
    points_earned INT          NOT NULL DEFAULT 0,
    visit_date    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    notes         TEXT,
    status        visit_status NOT NULL DEFAULT 'pending',
    confirmed_by  UUID,
    confirmed_at  TIMESTAMPTZ,
    ip_address    VARCHAR(64),
    device_info   TEXT,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ
);

COMMENT ON TABLE  visits               IS 'Every visit recorded via QR code scan';
COMMENT ON COLUMN visits.guide_id      IS 'UUID of the guide who performed the scan';
COMMENT ON COLUMN visits.business_id   IS 'Denormalized for fast per-business queries';
COMMENT ON COLUMN visits.qr_code_id    IS 'Which QR code was scanned';
COMMENT ON COLUMN visits.offer_id      IS 'Optional: which offer this visit was for';
COMMENT ON COLUMN visits.points_earned IS 'Points awarded to the guide for this visit';
COMMENT ON COLUMN visits.status        IS 'pending | confirmed | rejected';
COMMENT ON COLUMN visits.confirmed_by  IS 'UUID of business_owner who manually confirmed/rejected';
COMMENT ON COLUMN visits.ip_address    IS 'Client IP stored for fraud detection';
COMMENT ON COLUMN visits.device_info   IS 'User-Agent or device fingerprint';

CREATE INDEX idx_visits_guide_id    ON visits (guide_id)    WHERE deleted_at IS NULL;
CREATE INDEX idx_visits_business_id ON visits (business_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_visits_qr_code_id  ON visits (qr_code_id)  WHERE deleted_at IS NULL;
CREATE INDEX idx_visits_visit_date  ON visits (visit_date)  WHERE deleted_at IS NULL;
CREATE INDEX idx_visits_status      ON visits (status)      WHERE deleted_at IS NULL;

-- Composite index for duplicate-scan check (guide + qr + recent time window).
CREATE INDEX idx_visits_dup_check ON visits (guide_id, qr_code_id, visit_date DESC)
    WHERE deleted_at IS NULL;

CREATE TRIGGER set_visits_updated_at
    BEFORE UPDATE ON visits
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();
