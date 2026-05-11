-- Migration 002 — Point Transactions
-- Immutable ledger of every point movement (earn / redeem / adjustment).
-- balance_after stores the guide's TOTAL balance after each transaction,
-- enabling O(1) balance reads without aggregating the entire history.

CREATE TABLE IF NOT EXISTS point_transactions (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    guide_id         UUID        NOT NULL,                              -- FK → auth-service users (guide)
    business_id      UUID        NOT NULL,                              -- FK → auth-service users (business_owner)
    visit_id         UUID,                                              -- Optional FK → visit-service visits
    transaction_type VARCHAR(20) NOT NULL,                              -- 'earn' | 'redeem' | 'adjustment'
    points           INT         NOT NULL,                              -- Positive = credit, Negative = debit
    balance_after    BIGINT      NOT NULL,                              -- Guide's TOTAL balance after this transaction
    description      TEXT        NOT NULL DEFAULT '',                   -- Human-readable reason for the transaction
    reference_id     UUID,                                              -- Optional link (redemption_id for redeem/adjustment)
    created_by       UUID        NOT NULL,                              -- Who triggered the transaction
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at       TIMESTAMPTZ,                                       -- Soft delete (balance queries must filter deleted_at IS NULL)

    CONSTRAINT point_transactions_type_valid    CHECK (transaction_type IN ('earn', 'redeem', 'adjustment')),
    CONSTRAINT point_transactions_points_nonzero CHECK (points <> 0)
);

COMMENT ON TABLE  point_transactions                  IS 'Immutable point ledger. Every earn, redeem, and adjustment creates one row.';
COMMENT ON COLUMN point_transactions.guide_id         IS 'The guide whose balance is being modified.';
COMMENT ON COLUMN point_transactions.business_id      IS 'The business associated with this transaction.';
COMMENT ON COLUMN point_transactions.visit_id         IS 'The visit that triggered this earn (nullable for manual adjustments).';
COMMENT ON COLUMN point_transactions.transaction_type IS 'earn = points added; redeem = points spent; adjustment = manual correction.';
COMMENT ON COLUMN point_transactions.points           IS 'Signed point delta. Positive for credits, negative for debits.';
COMMENT ON COLUMN point_transactions.balance_after    IS 'Snapshot of the guide total balance after this row was inserted. Used for O(1) balance reads.';
COMMENT ON COLUMN point_transactions.reference_id     IS 'Optional link to another entity (e.g. redemption_id when type = redeem or adjustment).';
COMMENT ON COLUMN point_transactions.created_by       IS 'UUID of the user or system that triggered this transaction.';
COMMENT ON COLUMN point_transactions.deleted_at       IS 'Soft-deleted rows are excluded from balance calculations.';

-- Indexes
CREATE INDEX IF NOT EXISTS idx_pt_guide_id            ON point_transactions (guide_id)         WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_pt_business_id         ON point_transactions (business_id)      WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_pt_guide_business      ON point_transactions (guide_id, business_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_pt_transaction_type    ON point_transactions (transaction_type) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_pt_created_at          ON point_transactions (created_at DESC)  WHERE deleted_at IS NULL;

-- Auto-update updated_at
CREATE TRIGGER set_point_transactions_updated_at
    BEFORE UPDATE ON point_transactions
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();
