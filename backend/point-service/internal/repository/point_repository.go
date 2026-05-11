// Package repository — data access layer for the Point Service.
// All SQL is parameterised; no string concatenation ever appears in queries.
// Balance-modifying operations accept a context that may carry a pgx.Tx,
// allowing the service layer to compose multiple operations atomically.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/maimelali/point-service/internal/models"
)

// Sentinel errors returned by repository methods.
var (
	ErrRuleNotFound        = errors.New("repository: point rule not found")
	ErrRedemptionNotFound  = errors.New("repository: redemption not found")
	ErrTransactionNotFound = errors.New("repository: transaction not found")
)

// txKey is an unexported context key used to propagate a pgx.Tx through context.
type txKey struct{}

// dbQuerier is the common interface implemented by both *pgxpool.Pool and pgx.Tx.
// Using this interface lets a single set of SQL methods work inside or outside a transaction.
type dbQuerier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// PointRepository is the interface the service layer depends on.
// Keeping it an interface makes mock-based unit testing trivial.
type PointRepository interface {
	// RunInTransaction executes fn inside a single DB transaction.
	// Commits on nil return from fn; rolls back otherwise.
	RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error

	// LockGuideBalance acquires an advisory transaction lock scoped to the guide.
	// Must be called within a RunInTransaction block to be effective.
	LockGuideBalance(ctx context.Context, guideID uuid.UUID) error

	// Point Rules
	CreateRule(ctx context.Context, rule *models.PointRule) error
	GetRulesByBusiness(ctx context.Context, businessID uuid.UUID) ([]*models.PointRule, error)
	GetActiveRuleByBusiness(ctx context.Context, businessID uuid.UUID) (*models.PointRule, error)
	UpdateRule(ctx context.Context, rule *models.PointRule) error

	// Point Transactions
	InsertTransaction(ctx context.Context, t *models.PointTransaction) error
	GetTotalBalance(ctx context.Context, guideID uuid.UUID) (int64, error)
	GetBalanceByBusiness(ctx context.Context, guideID, businessID uuid.UUID) (int64, error)
	GetBalanceBreakdown(ctx context.Context, guideID uuid.UUID) ([]*models.BalanceByBusiness, error)
	ListTransactions(ctx context.Context, guideID uuid.UUID, businessID *uuid.UUID, page, limit int) ([]*models.PointTransaction, int, error)

	// Redemptions
	CreateRedemption(ctx context.Context, r *models.Redemption) error
	GetRedemptionByID(ctx context.Context, id uuid.UUID) (*models.Redemption, error)
	ListRedemptionsByGuide(ctx context.Context, guideID uuid.UUID, page, limit int) ([]*models.Redemption, int, error)
	ListRedemptionsByBusiness(ctx context.Context, businessID uuid.UUID, status string, page, limit int) ([]*models.Redemption, int, error)
	UpdateRedemptionStatus(ctx context.Context, id uuid.UUID, status, notes string, processedBy uuid.UUID) error
}

// postgresRepository is the production PostgreSQL implementation of PointRepository.
type postgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository wraps a pgxpool.Pool behind the PointRepository interface.
func NewPostgresRepository(pool *pgxpool.Pool) PointRepository {
	return &postgresRepository{pool: pool}
}

// NewPostgresPool creates and validates a pgxpool connection pool from a DSN string.
func NewPostgresPool(ctx context.Context, dsn string, maxConns, minConns int) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("pgxpool: parse config: %w", err)
	}
	cfg.MaxConns = int32(maxConns)
	cfg.MinConns = int32(minConns)
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("pgxpool: new pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pgxpool: ping: %w", err)
	}
	return pool, nil
}

// querier returns the active pgx.Tx from ctx if present; otherwise the pool.
// This allows all SQL methods to transparently participate in a transaction.
func (r *postgresRepository) querier(ctx context.Context) dbQuerier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return r.pool
}

// ── Transaction management ────────────────────────────────────────────────────

// RunInTransaction begins a transaction, injects it into ctx, calls fn, and
// commits on success. Any error from fn causes an automatic rollback.
func (r *postgresRepository) RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("repository: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck — rollback on panic/error is intentional

	txCtx := context.WithValue(ctx, txKey{}, tx)
	if err := fn(txCtx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("repository: commit tx: %w", err)
	}
	return nil
}

// LockGuideBalance acquires a PostgreSQL advisory transaction lock keyed to the guide UUID.
// This serialises concurrent balance modifications for the same guide, preventing race conditions.
// Must be called within a RunInTransaction block — advisory *transaction* locks are released on commit/rollback.
func (r *postgresRepository) LockGuideBalance(ctx context.Context, guideID uuid.UUID) error {
	q := r.querier(ctx)
	_, err := q.Exec(ctx,
		`SELECT pg_advisory_xact_lock(hashtext($1)::bigint)`,
		guideID.String(),
	)
	if err != nil {
		return fmt.Errorf("repository: lock guide balance: %w", err)
	}
	return nil
}

// ── Point Rules ───────────────────────────────────────────────────────────────

// CreateRule inserts a new point rule into the database.
func (r *postgresRepository) CreateRule(ctx context.Context, rule *models.PointRule) error {
	const q = `
		INSERT INTO point_rules
		    (id, business_id, points_per_visit, min_visits_for_reward, is_active, description, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at, updated_at`
	err := r.querier(ctx).QueryRow(ctx, q,
		rule.ID, rule.BusinessID, rule.PointsPerVisit,
		rule.MinVisitsForReward, rule.IsActive, rule.Description, rule.CreatedBy,
	).Scan(&rule.CreatedAt, &rule.UpdatedAt)
	if err != nil {
		return fmt.Errorf("repository: create rule: %w", err)
	}
	return nil
}

// GetRulesByBusiness returns all non-deleted rules for a business, newest first.
func (r *postgresRepository) GetRulesByBusiness(ctx context.Context, businessID uuid.UUID) ([]*models.PointRule, error) {
	const q = `
		SELECT id, business_id, points_per_visit, min_visits_for_reward,
		       is_active, description, created_by, created_at, updated_at, deleted_at
		FROM point_rules
		WHERE business_id = $1 AND deleted_at IS NULL
		ORDER BY created_at DESC`
	rows, err := r.querier(ctx).Query(ctx, q, businessID)
	if err != nil {
		return nil, fmt.Errorf("repository: get rules by business: %w", err)
	}
	defer rows.Close()
	return scanRules(rows)
}

// GetActiveRuleByBusiness returns the single active rule for a business.
func (r *postgresRepository) GetActiveRuleByBusiness(ctx context.Context, businessID uuid.UUID) (*models.PointRule, error) {
	const q = `
		SELECT id, business_id, points_per_visit, min_visits_for_reward,
		       is_active, description, created_by, created_at, updated_at, deleted_at
		FROM point_rules
		WHERE business_id = $1 AND is_active = true AND deleted_at IS NULL
		LIMIT 1`
	var rule models.PointRule
	err := r.querier(ctx).QueryRow(ctx, q, businessID).Scan(
		&rule.ID, &rule.BusinessID, &rule.PointsPerVisit, &rule.MinVisitsForReward,
		&rule.IsActive, &rule.Description, &rule.CreatedBy,
		&rule.CreatedAt, &rule.UpdatedAt, &rule.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrRuleNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: get active rule: %w", err)
	}
	return &rule, nil
}

// UpdateRule updates mutable fields on an existing point rule.
func (r *postgresRepository) UpdateRule(ctx context.Context, rule *models.PointRule) error {
	const q = `
		UPDATE point_rules
		SET points_per_visit      = $2,
		    min_visits_for_reward = $3,
		    is_active             = $4,
		    description           = $5
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING updated_at`
	err := r.querier(ctx).QueryRow(ctx, q,
		rule.ID, rule.PointsPerVisit, rule.MinVisitsForReward, rule.IsActive, rule.Description,
	).Scan(&rule.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrRuleNotFound
	}
	if err != nil {
		return fmt.Errorf("repository: update rule: %w", err)
	}
	return nil
}

// ── Point Transactions ────────────────────────────────────────────────────────

// InsertTransaction inserts a new point_transactions row.
// Call inside RunInTransaction after LockGuideBalance for race-safe balance updates.
func (r *postgresRepository) InsertTransaction(ctx context.Context, t *models.PointTransaction) error {
	const q = `
		INSERT INTO point_transactions
		    (id, guide_id, business_id, visit_id, transaction_type,
		     points, balance_after, description, reference_id, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING created_at, updated_at`
	err := r.querier(ctx).QueryRow(ctx, q,
		t.ID, t.GuideID, t.BusinessID, t.VisitID, string(t.TransactionType),
		t.Points, t.BalanceAfter, t.Description, t.ReferenceID, t.CreatedBy,
	).Scan(&t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return fmt.Errorf("repository: insert transaction: %w", err)
	}
	return nil
}

// GetTotalBalance returns the guide's current total balance using the
// balance_after snapshot on the most recent non-deleted transaction.
// Returns 0 if the guide has no transactions.
func (r *postgresRepository) GetTotalBalance(ctx context.Context, guideID uuid.UUID) (int64, error) {
	const q = `
		SELECT COALESCE(balance_after, 0)
		FROM   point_transactions
		WHERE  guide_id = $1 AND deleted_at IS NULL
		ORDER  BY created_at DESC
		LIMIT  1`
	var balance int64
	err := r.querier(ctx).QueryRow(ctx, q, guideID).Scan(&balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("repository: get total balance: %w", err)
	}
	return balance, nil
}

// GetBalanceByBusiness returns the guide's net points earned at a specific business.
func (r *postgresRepository) GetBalanceByBusiness(ctx context.Context, guideID, businessID uuid.UUID) (int64, error) {
	const q = `
		SELECT COALESCE(SUM(points), 0)
		FROM   point_transactions
		WHERE  guide_id = $1 AND business_id = $2 AND deleted_at IS NULL`
	var balance int64
	err := r.querier(ctx).QueryRow(ctx, q, guideID, businessID).Scan(&balance)
	if err != nil {
		return 0, fmt.Errorf("repository: get balance by business: %w", err)
	}
	return balance, nil
}

// GetBalanceBreakdown returns a per-business point summary for a guide.
func (r *postgresRepository) GetBalanceBreakdown(ctx context.Context, guideID uuid.UUID) ([]*models.BalanceByBusiness, error) {
	const q = `
		SELECT business_id,
		       COALESCE(SUM(points), 0)                                      AS points,
		       COUNT(*) FILTER (WHERE transaction_type = 'earn')             AS total_visits
		FROM   point_transactions
		WHERE  guide_id = $1 AND deleted_at IS NULL
		GROUP  BY business_id
		ORDER  BY points DESC`
	rows, err := r.querier(ctx).Query(ctx, q, guideID)
	if err != nil {
		return nil, fmt.Errorf("repository: get balance breakdown: %w", err)
	}
	defer rows.Close()

	var result []*models.BalanceByBusiness
	for rows.Next() {
		var b models.BalanceByBusiness
		if err := rows.Scan(&b.BusinessID, &b.Points, &b.TotalVisits); err != nil {
			return nil, fmt.Errorf("repository: scan balance breakdown: %w", err)
		}
		result = append(result, &b)
	}
	if result == nil {
		result = []*models.BalanceByBusiness{}
	}
	return result, rows.Err()
}

// ListTransactions returns a paginated, time-ordered transaction history for a guide.
// If businessID is non-nil, results are further filtered to that business.
func (r *postgresRepository) ListTransactions(ctx context.Context, guideID uuid.UUID, businessID *uuid.UUID, page, limit int) ([]*models.PointTransaction, int, error) {
	offset := (page - 1) * limit

	var (
		countQ string
		listQ  string
		args   []any
	)

	if businessID != nil {
		countQ = `SELECT COUNT(*) FROM point_transactions WHERE guide_id=$1 AND business_id=$2 AND deleted_at IS NULL`
		listQ = `
			SELECT id, guide_id, business_id, visit_id, transaction_type,
			       points, balance_after, description, reference_id, created_by, created_at, updated_at, deleted_at
			FROM   point_transactions
			WHERE  guide_id=$1 AND business_id=$2 AND deleted_at IS NULL
			ORDER  BY created_at DESC
			LIMIT  $3 OFFSET $4`
		args = []any{guideID, *businessID, limit, offset}
	} else {
		countQ = `SELECT COUNT(*) FROM point_transactions WHERE guide_id=$1 AND deleted_at IS NULL`
		listQ = `
			SELECT id, guide_id, business_id, visit_id, transaction_type,
			       points, balance_after, description, reference_id, created_by, created_at, updated_at, deleted_at
			FROM   point_transactions
			WHERE  guide_id=$1 AND deleted_at IS NULL
			ORDER  BY created_at DESC
			LIMIT  $2 OFFSET $3`
		args = []any{guideID, limit, offset}
	}

	var total int
	if err := r.querier(ctx).QueryRow(ctx, countQ, args[:len(args)-2]...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("repository: count transactions: %w", err)
	}

	rows, err := r.querier(ctx).Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("repository: list transactions: %w", err)
	}
	defer rows.Close()

	txs, err := scanTransactions(rows)
	return txs, total, err
}

// ── Redemptions ───────────────────────────────────────────────────────────────

// CreateRedemption inserts a new redemption record with status 'pending'.
func (r *postgresRepository) CreateRedemption(ctx context.Context, red *models.Redemption) error {
	const q = `
		INSERT INTO redemptions
		    (id, guide_id, business_id, reward_id, points_used, status, notes, requested_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING created_at, updated_at`
	err := r.querier(ctx).QueryRow(ctx, q,
		red.ID, red.GuideID, red.BusinessID, red.RewardID,
		red.PointsUsed, string(red.Status), red.Notes, red.RequestedAt,
	).Scan(&red.CreatedAt, &red.UpdatedAt)
	if err != nil {
		return fmt.Errorf("repository: create redemption: %w", err)
	}
	return nil
}

// GetRedemptionByID fetches a single redemption by primary key.
func (r *postgresRepository) GetRedemptionByID(ctx context.Context, id uuid.UUID) (*models.Redemption, error) {
	const q = `
		SELECT id, guide_id, business_id, reward_id, points_used,
		       status, notes, requested_at, processed_at, processed_by,
		       created_at, updated_at, deleted_at
		FROM   redemptions
		WHERE  id = $1 AND deleted_at IS NULL`
	var red models.Redemption
	err := r.querier(ctx).QueryRow(ctx, q, id).Scan(
		&red.ID, &red.GuideID, &red.BusinessID, &red.RewardID, &red.PointsUsed,
		&red.Status, &red.Notes, &red.RequestedAt, &red.ProcessedAt, &red.ProcessedBy,
		&red.CreatedAt, &red.UpdatedAt, &red.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrRedemptionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: get redemption: %w", err)
	}
	return &red, nil
}

// ListRedemptionsByGuide returns a guide's own redemptions, newest first.
func (r *postgresRepository) ListRedemptionsByGuide(ctx context.Context, guideID uuid.UUID, page, limit int) ([]*models.Redemption, int, error) {
	offset := (page - 1) * limit
	const countQ = `SELECT COUNT(*) FROM redemptions WHERE guide_id=$1 AND deleted_at IS NULL`
	const listQ = `
		SELECT id, guide_id, business_id, reward_id, points_used,
		       status, notes, requested_at, processed_at, processed_by,
		       created_at, updated_at, deleted_at
		FROM   redemptions
		WHERE  guide_id=$1 AND deleted_at IS NULL
		ORDER  BY requested_at DESC
		LIMIT  $2 OFFSET $3`

	var total int
	if err := r.querier(ctx).QueryRow(ctx, countQ, guideID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("repository: count guide redemptions: %w", err)
	}
	rows, err := r.querier(ctx).Query(ctx, listQ, guideID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("repository: list guide redemptions: %w", err)
	}
	defer rows.Close()
	reds, err := scanRedemptions(rows)
	return reds, total, err
}

// ListRedemptionsByBusiness returns redemptions targeting a business.
// If status is non-empty, it filters by that status.
func (r *postgresRepository) ListRedemptionsByBusiness(ctx context.Context, businessID uuid.UUID, status string, page, limit int) ([]*models.Redemption, int, error) {
	offset := (page - 1) * limit
	var (
		countQ string
		listQ  string
		args   []any
	)
	if status != "" {
		countQ = `SELECT COUNT(*) FROM redemptions WHERE business_id=$1 AND status=$2 AND deleted_at IS NULL`
		listQ = `
			SELECT id, guide_id, business_id, reward_id, points_used,
			       status, notes, requested_at, processed_at, processed_by,
			       created_at, updated_at, deleted_at
			FROM   redemptions
			WHERE  business_id=$1 AND status=$2 AND deleted_at IS NULL
			ORDER  BY requested_at DESC
			LIMIT  $3 OFFSET $4`
		args = []any{businessID, status, limit, offset}
	} else {
		countQ = `SELECT COUNT(*) FROM redemptions WHERE business_id=$1 AND deleted_at IS NULL`
		listQ = `
			SELECT id, guide_id, business_id, reward_id, points_used,
			       status, notes, requested_at, processed_at, processed_by,
			       created_at, updated_at, deleted_at
			FROM   redemptions
			WHERE  business_id=$1 AND deleted_at IS NULL
			ORDER  BY requested_at DESC
			LIMIT  $2 OFFSET $3`
		args = []any{businessID, limit, offset}
	}

	var total int
	if err := r.querier(ctx).QueryRow(ctx, countQ, args[:len(args)-2]...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("repository: count business redemptions: %w", err)
	}
	rows, err := r.querier(ctx).Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("repository: list business redemptions: %w", err)
	}
	defer rows.Close()
	reds, err := scanRedemptions(rows)
	return reds, total, err
}

// UpdateRedemptionStatus sets a redemption's status, notes, processed_at, and processed_by.
func (r *postgresRepository) UpdateRedemptionStatus(ctx context.Context, id uuid.UUID, status, notes string, processedBy uuid.UUID) error {
	const q = `
		UPDATE redemptions
		SET    status       = $2,
		       notes        = CASE WHEN $3 <> '' THEN $3 ELSE notes END,
		       processed_at = now(),
		       processed_by = $4,
		       updated_at   = now()
		WHERE  id = $1 AND deleted_at IS NULL`
	tag, err := r.querier(ctx).Exec(ctx, q, id, status, notes, processedBy)
	if err != nil {
		return fmt.Errorf("repository: update redemption status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrRedemptionNotFound
	}
	return nil
}

// ── Scan helpers ──────────────────────────────────────────────────────────────

func scanRules(rows pgx.Rows) ([]*models.PointRule, error) {
	var rules []*models.PointRule
	for rows.Next() {
		var r models.PointRule
		if err := rows.Scan(
			&r.ID, &r.BusinessID, &r.PointsPerVisit, &r.MinVisitsForReward,
			&r.IsActive, &r.Description, &r.CreatedBy,
			&r.CreatedAt, &r.UpdatedAt, &r.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("repository: scan rule: %w", err)
		}
		rules = append(rules, &r)
	}
	if rules == nil {
		rules = []*models.PointRule{}
	}
	return rules, rows.Err()
}

func scanTransactions(rows pgx.Rows) ([]*models.PointTransaction, error) {
	var txs []*models.PointTransaction
	for rows.Next() {
		var t models.PointTransaction
		if err := rows.Scan(
			&t.ID, &t.GuideID, &t.BusinessID, &t.VisitID, &t.TransactionType,
			&t.Points, &t.BalanceAfter, &t.Description, &t.ReferenceID,
			&t.CreatedBy, &t.CreatedAt, &t.UpdatedAt, &t.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("repository: scan transaction: %w", err)
		}
		txs = append(txs, &t)
	}
	if txs == nil {
		txs = []*models.PointTransaction{}
	}
	return txs, rows.Err()
}

func scanRedemptions(rows pgx.Rows) ([]*models.Redemption, error) {
	var reds []*models.Redemption
	for rows.Next() {
		var red models.Redemption
		if err := rows.Scan(
			&red.ID, &red.GuideID, &red.BusinessID, &red.RewardID, &red.PointsUsed,
			&red.Status, &red.Notes, &red.RequestedAt, &red.ProcessedAt, &red.ProcessedBy,
			&red.CreatedAt, &red.UpdatedAt, &red.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("repository: scan redemption: %w", err)
		}
		reds = append(reds, &red)
	}
	if reds == nil {
		reds = []*models.Redemption{}
	}
	return reds, rows.Err()
}
