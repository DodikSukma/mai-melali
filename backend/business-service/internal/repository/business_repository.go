// Package repository — data access layer for the Business Service.
// All SQL is parameterised. The PointRepository-style dbQuerier pattern is used
// so that future multi-step writes can share a transaction context.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/maimelali/business-service/internal/models"
)

// Sentinel errors returned by business repository methods.
var (
	ErrBusinessNotFound = errors.New("repository: business not found")
	ErrLinkNotFound     = errors.New("repository: guide-business link not found")
	ErrLinkExists       = errors.New("repository: guide-business link already exists")
)

// dbQuerier is satisfied by both *pgxpool.Pool and pgx.Tx, enabling
// transparent use of the same SQL inside or outside a transaction.
type dbQuerier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// txKey is an unexported context key for propagating a pgx.Tx.
type txKey struct{}

// BusinessRepository defines all data operations for the business domain.
type BusinessRepository interface {
	// RunInTransaction executes fn inside a single DB transaction.
	RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error

	// Business CRUD
	Create(ctx context.Context, b *models.Business) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Business, error)
	GetByOwnerID(ctx context.Context, ownerID uuid.UUID, page, perPage int) ([]*models.Business, int, error)
	List(ctx context.Context, category string, page, perPage int) ([]*models.Business, int, error)
	Update(ctx context.Context, b *models.Business) error
	SoftDelete(ctx context.Context, id uuid.UUID) error

	// Guide-business links
	CreateLink(ctx context.Context, link *models.GuideBusiness) error
	GetLink(ctx context.Context, guideID, businessID uuid.UUID) (*models.GuideBusiness, error)
	GetLinkByID(ctx context.Context, id uuid.UUID) (*models.GuideBusiness, error)
	UpdateLinkStatus(ctx context.Context, id uuid.UUID, status models.LinkStatus, joinedAt *int64) error
	ListGuidesByBusiness(ctx context.Context, businessID uuid.UUID, page, perPage int) ([]*models.GuideBusiness, int, error)
	ListBusinessesByGuide(ctx context.Context, guideID uuid.UUID, page, perPage int) ([]*models.GuideBusiness, int, error)
}

// postgresBusinessRepository is the production PostgreSQL implementation.
type postgresBusinessRepository struct {
	pool *pgxpool.Pool
}

// NewBusinessRepository wraps a pgxpool.Pool behind the BusinessRepository interface.
func NewBusinessRepository(pool *pgxpool.Pool) BusinessRepository {
	return &postgresBusinessRepository{pool: pool}
}

// querier returns the active pgx.Tx if one is present in ctx, otherwise the pool.
func (r *postgresBusinessRepository) querier(ctx context.Context) dbQuerier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return r.pool
}

// RunInTransaction begins a transaction, injects it into ctx, calls fn, then commits or rolls back.
func (r *postgresBusinessRepository) RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	txCtx := context.WithValue(ctx, txKey{}, tx)
	if err := fn(txCtx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Create inserts a new business row.
func (r *postgresBusinessRepository) Create(ctx context.Context, b *models.Business) error {
	const q = `
		INSERT INTO businesses
		  (id, owner_id, name, description, category, address, city, phone, email,
		   website, logo_url, is_active, is_verified, total_guides, total_visits)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		RETURNING created_at, updated_at`
	return r.querier(ctx).QueryRow(ctx, q,
		b.ID, b.OwnerID, b.Name, b.Description, b.Category,
		b.Address, b.City, b.Phone, b.Email,
		b.Website, b.LogoURL, b.IsActive, b.IsVerified,
		b.TotalGuides, b.TotalVisits,
	).Scan(&b.CreatedAt, &b.UpdatedAt)
}

// GetByID fetches a non-deleted business by its primary key.
func (r *postgresBusinessRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Business, error) {
	const q = `
		SELECT id, owner_id, name, description, category, address, city, phone, email,
		       website, logo_url, is_active, is_verified, total_guides, total_visits,
		       created_at, updated_at, deleted_at
		FROM businesses WHERE id = $1 AND deleted_at IS NULL`
	b := &models.Business{}
	err := r.querier(ctx).QueryRow(ctx, q, id).Scan(
		&b.ID, &b.OwnerID, &b.Name, &b.Description, &b.Category,
		&b.Address, &b.City, &b.Phone, &b.Email,
		&b.Website, &b.LogoURL, &b.IsActive, &b.IsVerified,
		&b.TotalGuides, &b.TotalVisits,
		&b.CreatedAt, &b.UpdatedAt, &b.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrBusinessNotFound
	}
	return b, err
}

// GetByOwnerID returns paginated businesses owned by a specific user.
func (r *postgresBusinessRepository) GetByOwnerID(ctx context.Context, ownerID uuid.UUID, page, perPage int) ([]*models.Business, int, error) {
	offset := (page - 1) * perPage
	const q = `
		SELECT id, owner_id, name, description, category, address, city, phone, email,
		       website, logo_url, is_active, is_verified, total_guides, total_visits,
		       created_at, updated_at, deleted_at
		FROM businesses WHERE owner_id = $1 AND deleted_at IS NULL
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	const countQ = `SELECT COUNT(*) FROM businesses WHERE owner_id = $1 AND deleted_at IS NULL`

	var total int
	if err := r.querier(ctx).QueryRow(ctx, countQ, ownerID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count owner businesses: %w", err)
	}

	rows, err := r.querier(ctx).Query(ctx, q, ownerID, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query owner businesses: %w", err)
	}
	defer rows.Close()

	businesses, err := scanBusinessRows(rows)
	return businesses, total, err
}

// List returns paginated active businesses, optionally filtered by category.
func (r *postgresBusinessRepository) List(ctx context.Context, category string, page, perPage int) ([]*models.Business, int, error) {
	offset := (page - 1) * perPage

	var (
		q      string
		countQ string
		args   []interface{}
	)
	if category != "" {
		q = `SELECT id, owner_id, name, description, category, address, city, phone, email,
		            website, logo_url, is_active, is_verified, total_guides, total_visits,
		            created_at, updated_at, deleted_at
		     FROM businesses WHERE is_active=true AND deleted_at IS NULL AND category=$1
		     ORDER BY created_at DESC LIMIT $2 OFFSET $3`
		countQ = `SELECT COUNT(*) FROM businesses WHERE is_active=true AND deleted_at IS NULL AND category=$1`
		args = []interface{}{category, perPage, offset}
	} else {
		q = `SELECT id, owner_id, name, description, category, address, city, phone, email,
		            website, logo_url, is_active, is_verified, total_guides, total_visits,
		            created_at, updated_at, deleted_at
		     FROM businesses WHERE is_active=true AND deleted_at IS NULL
		     ORDER BY created_at DESC LIMIT $1 OFFSET $2`
		countQ = `SELECT COUNT(*) FROM businesses WHERE is_active=true AND deleted_at IS NULL`
		args = []interface{}{perPage, offset}
	}

	var total int
	countArgs := args[:len(args)-2]
	if category != "" {
		countArgs = args[:1]
	}
	if err := r.querier(ctx).QueryRow(ctx, countQ, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count businesses: %w", err)
	}

	rows, err := r.querier(ctx).Query(ctx, q, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list businesses: %w", err)
	}
	defer rows.Close()

	businesses, err := scanBusinessRows(rows)
	return businesses, total, err
}

// Update writes updated fields for a business (full replacement).
func (r *postgresBusinessRepository) Update(ctx context.Context, b *models.Business) error {
	const q = `
		UPDATE businesses SET
		  name=$2, description=$3, category=$4, address=$5, city=$6,
		  phone=$7, email=$8, website=$9, logo_url=$10, is_active=$11
		WHERE id=$1 AND deleted_at IS NULL
		RETURNING updated_at`
	err := r.querier(ctx).QueryRow(ctx, q,
		b.ID, b.Name, b.Description, b.Category,
		b.Address, b.City, b.Phone, b.Email,
		b.Website, b.LogoURL, b.IsActive,
	).Scan(&b.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrBusinessNotFound
	}
	return err
}

// SoftDelete sets deleted_at to now, hiding the business from all queries.
func (r *postgresBusinessRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	const q = `UPDATE businesses SET deleted_at=NOW(), is_active=false WHERE id=$1 AND deleted_at IS NULL`
	tag, err := r.querier(ctx).Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("soft delete business: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrBusinessNotFound
	}
	return nil
}

// CreateLink inserts a new guide-business link row.
func (r *postgresBusinessRepository) CreateLink(ctx context.Context, link *models.GuideBusiness) error {
	const q = `
		INSERT INTO guide_business_links
		  (id, guide_id, business_id, status, invited_by, joined_at, total_visits, total_points_earned)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING created_at, updated_at`
	return r.querier(ctx).QueryRow(ctx, q,
		link.ID, link.GuideID, link.BusinessID, link.Status,
		link.InvitedBy, link.JoinedAt, link.TotalVisits, link.TotalPointsEarned,
	).Scan(&link.CreatedAt, &link.UpdatedAt)
}

// GetLink finds the non-deleted link between a specific guide and business.
func (r *postgresBusinessRepository) GetLink(ctx context.Context, guideID, businessID uuid.UUID) (*models.GuideBusiness, error) {
	const q = `
		SELECT id, guide_id, business_id, status, invited_by, joined_at,
		       total_visits, total_points_earned, created_at, updated_at, deleted_at
		FROM guide_business_links
		WHERE guide_id=$1 AND business_id=$2 AND deleted_at IS NULL`
	return scanLinkRow(r.querier(ctx).QueryRow(ctx, q, guideID, businessID))
}

// GetLinkByID fetches a link by its primary key.
func (r *postgresBusinessRepository) GetLinkByID(ctx context.Context, id uuid.UUID) (*models.GuideBusiness, error) {
	const q = `
		SELECT id, guide_id, business_id, status, invited_by, joined_at,
		       total_visits, total_points_earned, created_at, updated_at, deleted_at
		FROM guide_business_links WHERE id=$1 AND deleted_at IS NULL`
	return scanLinkRow(r.querier(ctx).QueryRow(ctx, q, id))
}

// UpdateLinkStatus changes the status of a guide-business link.
// joinedAtUnix is the joined_at timestamp as Unix seconds; nil means no change.
func (r *postgresBusinessRepository) UpdateLinkStatus(ctx context.Context, id uuid.UUID, status models.LinkStatus, joinedAtUnix *int64) error {
	const q = `
		UPDATE guide_business_links
		SET status=$2,
		    joined_at = CASE WHEN $3::bigint IS NOT NULL THEN to_timestamp($3) ELSE joined_at END
		WHERE id=$1 AND deleted_at IS NULL
		RETURNING id`
	var dummy uuid.UUID
	err := r.querier(ctx).QueryRow(ctx, q, id, string(status), joinedAtUnix).Scan(&dummy)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrLinkNotFound
	}
	return err
}

// ListGuidesByBusiness returns paginated guide links for a business.
func (r *postgresBusinessRepository) ListGuidesByBusiness(ctx context.Context, businessID uuid.UUID, page, perPage int) ([]*models.GuideBusiness, int, error) {
	offset := (page - 1) * perPage
	const q = `
		SELECT id, guide_id, business_id, status, invited_by, joined_at,
		       total_visits, total_points_earned, created_at, updated_at, deleted_at
		FROM guide_business_links WHERE business_id=$1 AND deleted_at IS NULL
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	const countQ = `SELECT COUNT(*) FROM guide_business_links WHERE business_id=$1 AND deleted_at IS NULL`

	var total int
	if err := r.querier(ctx).QueryRow(ctx, countQ, businessID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count guides: %w", err)
	}
	rows, err := r.querier(ctx).Query(ctx, q, businessID, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list guides: %w", err)
	}
	defer rows.Close()
	links, err := scanLinkRows(rows)
	return links, total, err
}

// ListBusinessesByGuide returns paginated business links for a guide.
func (r *postgresBusinessRepository) ListBusinessesByGuide(ctx context.Context, guideID uuid.UUID, page, perPage int) ([]*models.GuideBusiness, int, error) {
	offset := (page - 1) * perPage
	const q = `
		SELECT id, guide_id, business_id, status, invited_by, joined_at,
		       total_visits, total_points_earned, created_at, updated_at, deleted_at
		FROM guide_business_links WHERE guide_id=$1 AND deleted_at IS NULL
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	const countQ = `SELECT COUNT(*) FROM guide_business_links WHERE guide_id=$1 AND deleted_at IS NULL`

	var total int
	if err := r.querier(ctx).QueryRow(ctx, countQ, guideID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count businesses for guide: %w", err)
	}
	rows, err := r.querier(ctx).Query(ctx, q, guideID, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list businesses for guide: %w", err)
	}
	defer rows.Close()
	links, err := scanLinkRows(rows)
	return links, total, err
}

// ── Scan helpers ──────────────────────────────────────────────────────────────

func scanBusinessRows(rows pgx.Rows) ([]*models.Business, error) {
	var out []*models.Business
	for rows.Next() {
		b := &models.Business{}
		if err := rows.Scan(
			&b.ID, &b.OwnerID, &b.Name, &b.Description, &b.Category,
			&b.Address, &b.City, &b.Phone, &b.Email,
			&b.Website, &b.LogoURL, &b.IsActive, &b.IsVerified,
			&b.TotalGuides, &b.TotalVisits,
			&b.CreatedAt, &b.UpdatedAt, &b.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan business row: %w", err)
		}
		out = append(out, b)
	}
	if out == nil {
		out = []*models.Business{}
	}
	return out, rows.Err()
}

func scanLinkRow(row pgx.Row) (*models.GuideBusiness, error) {
	l := &models.GuideBusiness{}
	err := row.Scan(
		&l.ID, &l.GuideID, &l.BusinessID, &l.Status,
		&l.InvitedBy, &l.JoinedAt,
		&l.TotalVisits, &l.TotalPointsEarned,
		&l.CreatedAt, &l.UpdatedAt, &l.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrLinkNotFound
	}
	return l, err
}

func scanLinkRows(rows pgx.Rows) ([]*models.GuideBusiness, error) {
	var out []*models.GuideBusiness
	for rows.Next() {
		l := &models.GuideBusiness{}
		if err := rows.Scan(
			&l.ID, &l.GuideID, &l.BusinessID, &l.Status,
			&l.InvitedBy, &l.JoinedAt,
			&l.TotalVisits, &l.TotalPointsEarned,
			&l.CreatedAt, &l.UpdatedAt, &l.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan link row: %w", err)
		}
		out = append(out, l)
	}
	if out == nil {
		out = []*models.GuideBusiness{}
	}
	return out, rows.Err()
}

// NewPostgresPool creates and validates a pgxpool connection pool.
func NewPostgresPool(ctx context.Context, dsn string, maxOpen, maxIdle int) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse pool config: %w", err)
	}
	cfg.MaxConns = int32(maxOpen)
	cfg.MinConns = int32(maxIdle)

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}
