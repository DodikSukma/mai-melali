// Package repository — reward data access layer for the Business Service.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/maimelali/business-service/internal/models"
)

// ErrRewardNotFound is returned when a reward row does not exist or is soft-deleted.
var ErrRewardNotFound = errors.New("repository: reward not found")

// RewardRepository defines all data operations for the reward catalogue.
type RewardRepository interface {
	Create(ctx context.Context, r *models.Reward) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Reward, error)
	ListByBusiness(ctx context.Context, businessID uuid.UUID, page, perPage int) ([]*models.Reward, int, error)
	Update(ctx context.Context, r *models.Reward) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
}

// postgresRewardRepository is the production PostgreSQL implementation.
type postgresRewardRepository struct {
	pool *pgxpool.Pool
}

// NewRewardRepository wraps a pgxpool.Pool behind the RewardRepository interface.
func NewRewardRepository(pool *pgxpool.Pool) RewardRepository {
	return &postgresRewardRepository{pool: pool}
}

// querier returns a transaction-aware executor from ctx, falling back to the pool.
func (r *postgresRewardRepository) querier(ctx context.Context) dbQuerier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return r.pool
}

// Create inserts a new reward row and returns timestamps.
func (r *postgresRewardRepository) Create(ctx context.Context, rw *models.Reward) error {
	const q = `
		INSERT INTO rewards
		  (id, business_id, name, description, points_required, stock,
		   is_active, valid_until, image_url, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING created_at, updated_at`
	return r.querier(ctx).QueryRow(ctx, q,
		rw.ID, rw.BusinessID, rw.Name, rw.Description, rw.PointsRequired,
		rw.Stock, rw.IsActive, rw.ValidUntil, rw.ImageURL, rw.CreatedBy,
	).Scan(&rw.CreatedAt, &rw.UpdatedAt)
}

// GetByID fetches a non-deleted reward by primary key.
func (r *postgresRewardRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Reward, error) {
	const q = `
		SELECT id, business_id, name, description, points_required, stock,
		       is_active, valid_until, image_url, created_by, created_at, updated_at, deleted_at
		FROM rewards WHERE id=$1 AND deleted_at IS NULL`
	rw := &models.Reward{}
	err := r.querier(ctx).QueryRow(ctx, q, id).Scan(
		&rw.ID, &rw.BusinessID, &rw.Name, &rw.Description, &rw.PointsRequired,
		&rw.Stock, &rw.IsActive, &rw.ValidUntil, &rw.ImageURL, &rw.CreatedBy,
		&rw.CreatedAt, &rw.UpdatedAt, &rw.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrRewardNotFound
	}
	return rw, err
}

// ListByBusiness returns paginated non-deleted rewards for a business.
func (r *postgresRewardRepository) ListByBusiness(ctx context.Context, businessID uuid.UUID, page, perPage int) ([]*models.Reward, int, error) {
	offset := (page - 1) * perPage
	const q = `
		SELECT id, business_id, name, description, points_required, stock,
		       is_active, valid_until, image_url, created_by, created_at, updated_at, deleted_at
		FROM rewards WHERE business_id=$1 AND deleted_at IS NULL
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	const countQ = `SELECT COUNT(*) FROM rewards WHERE business_id=$1 AND deleted_at IS NULL`

	var total int
	if err := r.querier(ctx).QueryRow(ctx, countQ, businessID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count rewards: %w", err)
	}
	rows, err := r.querier(ctx).Query(ctx, q, businessID, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list rewards: %w", err)
	}
	defer rows.Close()

	var out []*models.Reward
	for rows.Next() {
		rw := &models.Reward{}
		if err := rows.Scan(
			&rw.ID, &rw.BusinessID, &rw.Name, &rw.Description, &rw.PointsRequired,
			&rw.Stock, &rw.IsActive, &rw.ValidUntil, &rw.ImageURL, &rw.CreatedBy,
			&rw.CreatedAt, &rw.UpdatedAt, &rw.DeletedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan reward: %w", err)
		}
		out = append(out, rw)
	}
	if out == nil {
		out = []*models.Reward{}
	}
	return out, total, rows.Err()
}

// Update writes all mutable fields back to the database.
func (r *postgresRewardRepository) Update(ctx context.Context, rw *models.Reward) error {
	const q = `
		UPDATE rewards SET
		  name=$2, description=$3, points_required=$4, stock=$5,
		  is_active=$6, valid_until=$7, image_url=$8
		WHERE id=$1 AND deleted_at IS NULL
		RETURNING updated_at`
	err := r.querier(ctx).QueryRow(ctx, q,
		rw.ID, rw.Name, rw.Description, rw.PointsRequired,
		rw.Stock, rw.IsActive, rw.ValidUntil, rw.ImageURL,
	).Scan(&rw.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrRewardNotFound
	}
	return err
}

// SoftDelete marks a reward as deleted.
func (r *postgresRewardRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	const q = `UPDATE rewards SET deleted_at=NOW(), is_active=false WHERE id=$1 AND deleted_at IS NULL`
	tag, err := r.querier(ctx).Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("soft delete reward: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrRewardNotFound
	}
	return nil
}
