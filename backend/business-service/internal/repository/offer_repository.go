// Package repository — offer data access layer for the Business Service.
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

// ErrOfferNotFound is returned when an offer row does not exist or is soft-deleted.
var ErrOfferNotFound = errors.New("repository: offer not found")

// OfferRepository defines all data operations for the offers domain.
type OfferRepository interface {
	Create(ctx context.Context, o *models.Offer) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Offer, error)
	ListByBusiness(ctx context.Context, businessID uuid.UUID, page, perPage int) ([]*models.Offer, int, error)
	ListActive(ctx context.Context, category string, page, perPage int) ([]*models.OfferWithBusiness, int, error)
	Update(ctx context.Context, o *models.Offer) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	IncrementParticipants(ctx context.Context, offerID uuid.UUID) error
}

// postgresOfferRepository is the production PostgreSQL implementation.
type postgresOfferRepository struct {
	pool *pgxpool.Pool
}

// NewOfferRepository wraps a pgxpool.Pool behind the OfferRepository interface.
func NewOfferRepository(pool *pgxpool.Pool) OfferRepository {
	return &postgresOfferRepository{pool: pool}
}

// querier returns a transaction-aware executor from ctx, falling back to the pool.
func (r *postgresOfferRepository) querier(ctx context.Context) dbQuerier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return r.pool
}

// Create inserts a new offer row.
func (r *postgresOfferRepository) Create(ctx context.Context, o *models.Offer) error {
	const q = `
		INSERT INTO offers
		  (id, business_id, title, description, offer_type, target_visits, target_points,
		   reward_description, reward_id, points_per_visit, is_active,
		   start_date, end_date, max_participants, current_participants,
		   image_url, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)
		RETURNING created_at, updated_at`
	return r.querier(ctx).QueryRow(ctx, q,
		o.ID, o.BusinessID, o.Title, o.Description, string(o.OfferType),
		o.TargetVisits, o.TargetPoints, o.RewardDescription, o.RewardID,
		o.PointsPerVisit, o.IsActive, o.StartDate, o.EndDate,
		o.MaxParticipants, o.CurrentParticipants, o.ImageURL, o.CreatedBy,
	).Scan(&o.CreatedAt, &o.UpdatedAt)
}

// GetByID fetches a non-deleted offer by primary key.
func (r *postgresOfferRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Offer, error) {
	const q = `
		SELECT id, business_id, title, description, offer_type, target_visits, target_points,
		       reward_description, reward_id, points_per_visit, is_active,
		       start_date, end_date, max_participants, current_participants,
		       image_url, created_by, created_at, updated_at, deleted_at
		FROM offers WHERE id=$1 AND deleted_at IS NULL`
	o := &models.Offer{}
	err := r.querier(ctx).QueryRow(ctx, q, id).Scan(
		&o.ID, &o.BusinessID, &o.Title, &o.Description, &o.OfferType,
		&o.TargetVisits, &o.TargetPoints, &o.RewardDescription, &o.RewardID,
		&o.PointsPerVisit, &o.IsActive, &o.StartDate, &o.EndDate,
		&o.MaxParticipants, &o.CurrentParticipants,
		&o.ImageURL, &o.CreatedBy, &o.CreatedAt, &o.UpdatedAt, &o.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrOfferNotFound
	}
	return o, err
}

// ListByBusiness returns paginated non-deleted offers for a business.
func (r *postgresOfferRepository) ListByBusiness(ctx context.Context, businessID uuid.UUID, page, perPage int) ([]*models.Offer, int, error) {
	offset := (page - 1) * perPage
	const q = `
		SELECT id, business_id, title, description, offer_type, target_visits, target_points,
		       reward_description, reward_id, points_per_visit, is_active,
		       start_date, end_date, max_participants, current_participants,
		       image_url, created_by, created_at, updated_at, deleted_at
		FROM offers WHERE business_id=$1 AND deleted_at IS NULL
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	const countQ = `SELECT COUNT(*) FROM offers WHERE business_id=$1 AND deleted_at IS NULL`

	var total int
	if err := r.querier(ctx).QueryRow(ctx, countQ, businessID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count offers: %w", err)
	}
	rows, err := r.querier(ctx).Query(ctx, q, businessID, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list offers: %w", err)
	}
	defer rows.Close()
	offers, err := scanOfferRows(rows)
	return offers, total, err
}

// ListActive returns paginated active offers with joined business summary.
// Optionally filtered by business category.
func (r *postgresOfferRepository) ListActive(ctx context.Context, category string, page, perPage int) ([]*models.OfferWithBusiness, int, error) {
	offset := (page - 1) * perPage

	baseWhere := `o.is_active=true AND o.deleted_at IS NULL
	              AND b.deleted_at IS NULL
	              AND (o.end_date IS NULL OR o.end_date > NOW())`

	var (
		q      string
		countQ string
		args   []interface{}
	)

	if category != "" {
		catWhere := baseWhere + " AND b.category=$1"
		q = fmt.Sprintf(`
			SELECT o.id, o.business_id, o.title, o.description, o.offer_type,
			       o.target_visits, o.target_points, o.reward_description, o.reward_id,
			       o.points_per_visit, o.is_active, o.start_date, o.end_date,
			       o.max_participants, o.current_participants, o.image_url, o.created_by,
			       o.created_at, o.updated_at, o.deleted_at,
			       b.id, b.name, b.category, b.logo_url
			FROM offers o JOIN businesses b ON b.id=o.business_id
			WHERE %s ORDER BY o.created_at DESC LIMIT $2 OFFSET $3`, catWhere)
		countQ = fmt.Sprintf(`SELECT COUNT(*) FROM offers o JOIN businesses b ON b.id=o.business_id WHERE %s`, catWhere)
		args = []interface{}{category, perPage, offset}
	} else {
		q = fmt.Sprintf(`
			SELECT o.id, o.business_id, o.title, o.description, o.offer_type,
			       o.target_visits, o.target_points, o.reward_description, o.reward_id,
			       o.points_per_visit, o.is_active, o.start_date, o.end_date,
			       o.max_participants, o.current_participants, o.image_url, o.created_by,
			       o.created_at, o.updated_at, o.deleted_at,
			       b.id, b.name, b.category, b.logo_url
			FROM offers o JOIN businesses b ON b.id=o.business_id
			WHERE %s ORDER BY o.created_at DESC LIMIT $1 OFFSET $2`, baseWhere)
		countQ = fmt.Sprintf(`SELECT COUNT(*) FROM offers o JOIN businesses b ON b.id=o.business_id WHERE %s`, baseWhere)
		args = []interface{}{perPage, offset}
	}

	var total int
	if category != "" {
		if err := r.querier(ctx).QueryRow(ctx, countQ, category).Scan(&total); err != nil {
			return nil, 0, fmt.Errorf("count active offers: %w", err)
		}
	} else {
		if err := r.querier(ctx).QueryRow(ctx, countQ).Scan(&total); err != nil {
			return nil, 0, fmt.Errorf("count active offers: %w", err)
		}
	}

	rows, err := r.querier(ctx).Query(ctx, q, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list active offers: %w", err)
	}
	defer rows.Close()

	var out []*models.OfferWithBusiness
	for rows.Next() {
		owb := &models.OfferWithBusiness{}
		if err := rows.Scan(
			&owb.ID, &owb.BusinessID, &owb.Title, &owb.Description, &owb.OfferType,
			&owb.TargetVisits, &owb.TargetPoints, &owb.RewardDescription, &owb.RewardID,
			&owb.PointsPerVisit, &owb.IsActive, &owb.StartDate, &owb.EndDate,
			&owb.MaxParticipants, &owb.CurrentParticipants, &owb.ImageURL, &owb.CreatedBy,
			&owb.CreatedAt, &owb.UpdatedAt, &owb.DeletedAt,
			&owb.Business.ID, &owb.Business.Name, &owb.Business.Category, &owb.Business.LogoURL,
		); err != nil {
			return nil, 0, fmt.Errorf("scan active offer: %w", err)
		}
		out = append(out, owb)
	}
	if out == nil {
		out = []*models.OfferWithBusiness{}
	}
	return out, total, rows.Err()
}

// Update writes mutable fields back to the database.
func (r *postgresOfferRepository) Update(ctx context.Context, o *models.Offer) error {
	const q = `
		UPDATE offers SET
		  title=$2, description=$3, reward_description=$4, points_per_visit=$5,
		  is_active=$6, end_date=$7, max_participants=$8, image_url=$9
		WHERE id=$1 AND deleted_at IS NULL
		RETURNING updated_at`
	err := r.querier(ctx).QueryRow(ctx, q,
		o.ID, o.Title, o.Description, o.RewardDescription, o.PointsPerVisit,
		o.IsActive, o.EndDate, o.MaxParticipants, o.ImageURL,
	).Scan(&o.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrOfferNotFound
	}
	return err
}

// SoftDelete marks an offer as deleted.
func (r *postgresOfferRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	const q = `UPDATE offers SET deleted_at=NOW(), is_active=false WHERE id=$1 AND deleted_at IS NULL`
	tag, err := r.querier(ctx).Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("soft delete offer: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrOfferNotFound
	}
	return nil
}

// IncrementParticipants increments current_participants and auto-disables when capacity is reached.
func (r *postgresOfferRepository) IncrementParticipants(ctx context.Context, offerID uuid.UUID) error {
	const q = `
		UPDATE offers
		SET current_participants = current_participants + 1,
		    is_active = CASE
		        WHEN max_participants IS NOT NULL
		             AND (current_participants + 1) >= max_participants THEN false
		        ELSE is_active
		    END
		WHERE id=$1 AND deleted_at IS NULL`
	_, err := r.querier(ctx).Exec(ctx, q, offerID)
	return err
}

// ── Scan helpers ──────────────────────────────────────────────────────────────

func scanOfferRows(rows pgx.Rows) ([]*models.Offer, error) {
	var out []*models.Offer
	for rows.Next() {
		o := &models.Offer{}
		if err := rows.Scan(
			&o.ID, &o.BusinessID, &o.Title, &o.Description, &o.OfferType,
			&o.TargetVisits, &o.TargetPoints, &o.RewardDescription, &o.RewardID,
			&o.PointsPerVisit, &o.IsActive, &o.StartDate, &o.EndDate,
			&o.MaxParticipants, &o.CurrentParticipants,
			&o.ImageURL, &o.CreatedBy, &o.CreatedAt, &o.UpdatedAt, &o.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan offer row: %w", err)
		}
		out = append(out, o)
	}
	if out == nil {
		out = []*models.Offer{}
	}
	return out, rows.Err()
}
