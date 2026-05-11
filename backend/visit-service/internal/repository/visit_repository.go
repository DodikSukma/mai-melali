// Package repository provides PostgreSQL-backed data access for visits.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/maimelali/visit-service/internal/models"
)

// ErrVisitNotFound is returned when a visit record does not exist or is soft-deleted.
var ErrVisitNotFound = errors.New("visit not found")

// VisitRepository defines the data access contract for visits.
type VisitRepository interface {
	// Create inserts a new visit record.
	Create(ctx context.Context, v *models.Visit) error
	// GetByID retrieves a visit by primary key.
	GetByID(ctx context.Context, id uuid.UUID) (*models.Visit, error)
	// HasRecentScan returns true if guide scanned the same QR within the given duration.
	HasRecentScan(ctx context.Context, guideID, qrCodeID uuid.UUID, within time.Duration) (bool, error)
	// IsGuideActive returns true if guide has an active link to the business.
	IsGuideActive(ctx context.Context, guideID, businessID uuid.UUID) (bool, error)
	// ListByGuide returns paginated visits for a guide.
	ListByGuide(ctx context.Context, guideID uuid.UUID, page, perPage int) ([]*models.Visit, int, error)
	// ListByBusiness returns paginated visits for a business.
	ListByBusiness(ctx context.Context, businessID uuid.UUID, page, perPage int) ([]*models.Visit, int, error)
	// UpdateStatus sets the visit status and records who confirmed/rejected and when.
	UpdateStatus(ctx context.Context, id uuid.UUID, status models.VisitStatus, confirmedBy uuid.UUID) error
	// GetGuideStats returns aggregated visit statistics for a guide.
	GetGuideStats(ctx context.Context, guideID uuid.UUID) (*models.GuideStatsResponse, error)
	// GetBusinessStats returns aggregated visit statistics for a business.
	GetBusinessStats(ctx context.Context, businessID uuid.UUID) (*models.BusinessStatsResponse, error)
	// IncrementGuideTotalVisits increments total_visits in guide_business_links.
	IncrementGuideTotalVisits(ctx context.Context, guideID, businessID uuid.UUID) error
}

// postgresVisitRepository is the PostgreSQL implementation of VisitRepository.
type postgresVisitRepository struct {
	pool *pgxpool.Pool
}

// NewVisitRepository constructs a postgresVisitRepository.
func NewVisitRepository(pool *pgxpool.Pool) VisitRepository {
	return &postgresVisitRepository{pool: pool}
}

// Create inserts a new visits row and populates the auto-generated fields.
func (r *postgresVisitRepository) Create(ctx context.Context, v *models.Visit) error {
	const q = `
		INSERT INTO visits
			(id, guide_id, business_id, qr_code_id, offer_id,
			 points_earned, visit_date, notes, status, ip_address, device_info,
			 created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,NOW(),$7,$8,$9,$10,NOW(),NOW())
		RETURNING visit_date, created_at, updated_at
	`
	row := r.pool.QueryRow(ctx, q,
		v.ID, v.GuideID, v.BusinessID, v.QRCodeID, v.OfferID,
		v.PointsEarned, v.Notes, v.Status, v.IPAddress, v.DeviceInfo,
	)
	return row.Scan(&v.VisitDate, &v.CreatedAt, &v.UpdatedAt)
}

// GetByID retrieves a single visit by primary key.
func (r *postgresVisitRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Visit, error) {
	const q = `
		SELECT id, guide_id, business_id, qr_code_id, offer_id,
		       points_earned, visit_date, notes, status,
		       confirmed_by, confirmed_at, ip_address, device_info,
		       created_at, updated_at
		FROM visits
		WHERE id = $1 AND deleted_at IS NULL
	`
	return r.scanVisit(r.pool.QueryRow(ctx, q, id))
}

// HasRecentScan checks for a duplicate scan within the given time window.
func (r *postgresVisitRepository) HasRecentScan(ctx context.Context, guideID, qrCodeID uuid.UUID, within time.Duration) (bool, error) {
	const q = `
		SELECT EXISTS (
			SELECT 1 FROM visits
			WHERE guide_id = $1
			  AND qr_code_id = $2
			  AND visit_date > NOW() - $3::interval
			  AND deleted_at IS NULL
		)
	`
	var exists bool
	err := r.pool.QueryRow(ctx, q, guideID, qrCodeID, within.String()).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("VisitRepository.HasRecentScan: %w", err)
	}
	return exists, nil
}

// IsGuideActive checks whether guide_business_links has an active row for the pair.
func (r *postgresVisitRepository) IsGuideActive(ctx context.Context, guideID, businessID uuid.UUID) (bool, error) {
	const q = `
		SELECT EXISTS (
			SELECT 1 FROM guide_business_links
			WHERE guide_id = $1 AND business_id = $2 AND status = 'active' AND deleted_at IS NULL
		)
	`
	var active bool
	err := r.pool.QueryRow(ctx, q, guideID, businessID).Scan(&active)
	if err != nil {
		return false, fmt.Errorf("VisitRepository.IsGuideActive: %w", err)
	}
	return active, nil
}

// ListByGuide returns paginated visits for a guide, newest first.
func (r *postgresVisitRepository) ListByGuide(ctx context.Context, guideID uuid.UUID, page, perPage int) ([]*models.Visit, int, error) {
	offset := (page - 1) * perPage
	const countQ = `SELECT COUNT(*) FROM visits WHERE guide_id=$1 AND deleted_at IS NULL`
	var total int
	if err := r.pool.QueryRow(ctx, countQ, guideID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("VisitRepository.ListByGuide count: %w", err)
	}

	const q = `
		SELECT id, guide_id, business_id, qr_code_id, offer_id,
		       points_earned, visit_date, notes, status,
		       confirmed_by, confirmed_at, ip_address, device_info,
		       created_at, updated_at
		FROM visits
		WHERE guide_id = $1 AND deleted_at IS NULL
		ORDER BY visit_date DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.pool.Query(ctx, q, guideID, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("VisitRepository.ListByGuide: %w", err)
	}
	defer rows.Close()
	return r.scanVisits(rows, total)
}

// ListByBusiness returns paginated visits for a business, newest first.
func (r *postgresVisitRepository) ListByBusiness(ctx context.Context, businessID uuid.UUID, page, perPage int) ([]*models.Visit, int, error) {
	offset := (page - 1) * perPage
	const countQ = `SELECT COUNT(*) FROM visits WHERE business_id=$1 AND deleted_at IS NULL`
	var total int
	if err := r.pool.QueryRow(ctx, countQ, businessID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("VisitRepository.ListByBusiness count: %w", err)
	}

	const q = `
		SELECT id, guide_id, business_id, qr_code_id, offer_id,
		       points_earned, visit_date, notes, status,
		       confirmed_by, confirmed_at, ip_address, device_info,
		       created_at, updated_at
		FROM visits
		WHERE business_id = $1 AND deleted_at IS NULL
		ORDER BY visit_date DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.pool.Query(ctx, q, businessID, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("VisitRepository.ListByBusiness: %w", err)
	}
	defer rows.Close()
	return r.scanVisits(rows, total)
}

// UpdateStatus updates the status, confirmed_by, and confirmed_at of a visit.
func (r *postgresVisitRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.VisitStatus, confirmedBy uuid.UUID) error {
	const q = `
		UPDATE visits
		SET status = $2, confirmed_by = $3, confirmed_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`
	tag, err := r.pool.Exec(ctx, q, id, status, confirmedBy)
	if err != nil {
		return fmt.Errorf("VisitRepository.UpdateStatus: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrVisitNotFound
	}
	return nil
}

// GetGuideStats returns aggregated visit statistics for a guide.
func (r *postgresVisitRepository) GetGuideStats(ctx context.Context, guideID uuid.UUID) (*models.GuideStatsResponse, error) {
	const q = `
		SELECT
			COUNT(*)                                                         AS total_visits,
			COALESCE(SUM(points_earned), 0)                                  AS total_points,
			COUNT(*) FILTER (WHERE visit_date >= date_trunc('month', NOW())) AS visits_month,
			COALESCE(SUM(points_earned) FILTER (WHERE visit_date >= date_trunc('month', NOW())), 0) AS points_month
		FROM visits
		WHERE guide_id = $1 AND status != 'rejected' AND deleted_at IS NULL
	`
	stats := &models.GuideStatsResponse{}
	err := r.pool.QueryRow(ctx, q, guideID).Scan(
		&stats.TotalVisits, &stats.TotalPointsEarned,
		&stats.VisitsThisMonth, &stats.PointsThisMonth,
	)
	if err != nil {
		return nil, fmt.Errorf("VisitRepository.GetGuideStats: %w", err)
	}

	const topQ = `
		SELECT v.business_id,
		       COALESCE(b.name, 'Unknown')         AS business_name,
		       COUNT(*)                             AS visit_count,
		       COALESCE(SUM(v.points_earned), 0)   AS points_earned
		FROM visits v
		LEFT JOIN businesses b ON b.id = v.business_id AND b.deleted_at IS NULL
		WHERE v.guide_id = $1 AND v.status != 'rejected' AND v.deleted_at IS NULL
		GROUP BY v.business_id, b.name
		ORDER BY visit_count DESC
		LIMIT 5
	`
	rows, err := r.pool.Query(ctx, topQ, guideID)
	if err != nil {
		return nil, fmt.Errorf("VisitRepository.GetGuideStats top: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var tb models.TopBusiness
		if err := rows.Scan(&tb.BusinessID, &tb.BusinessName, &tb.VisitCount, &tb.PointsEarned); err != nil {
			return nil, fmt.Errorf("VisitRepository.GetGuideStats scan top: %w", err)
		}
		stats.TopBusinesses = append(stats.TopBusinesses, tb)
	}
	if stats.TopBusinesses == nil {
		stats.TopBusinesses = []models.TopBusiness{}
	}
	return stats, rows.Err()
}

// GetBusinessStats returns aggregated visit statistics for a business.
func (r *postgresVisitRepository) GetBusinessStats(ctx context.Context, businessID uuid.UUID) (*models.BusinessStatsResponse, error) {
	const q = `
		SELECT
			COUNT(*)                                                         AS total_visits,
			COUNT(*) FILTER (WHERE visit_date >= date_trunc('month', NOW())) AS visits_month,
			COALESCE(SUM(points_earned), 0)                                  AS total_points,
			COUNT(DISTINCT guide_id)                                         AS unique_guides
		FROM visits
		WHERE business_id = $1 AND status != 'rejected' AND deleted_at IS NULL
	`
	stats := &models.BusinessStatsResponse{BusinessID: businessID}
	err := r.pool.QueryRow(ctx, q, businessID).Scan(
		&stats.TotalVisits, &stats.VisitsThisMonth,
		&stats.TotalPointsGiven, &stats.UniqueGuides,
	)
	if err != nil {
		return nil, fmt.Errorf("VisitRepository.GetBusinessStats: %w", err)
	}

	const topQ = `
		SELECT guide_id,
		       COUNT(*)                           AS visit_count,
		       COALESCE(SUM(points_earned), 0)    AS points_earned
		FROM visits
		WHERE business_id = $1 AND status != 'rejected' AND deleted_at IS NULL
		GROUP BY guide_id
		ORDER BY visit_count DESC
		LIMIT 5
	`
	rows, err := r.pool.Query(ctx, topQ, businessID)
	if err != nil {
		return nil, fmt.Errorf("VisitRepository.GetBusinessStats top: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var tg models.TopGuide
		if err := rows.Scan(&tg.GuideID, &tg.VisitCount, &tg.PointsEarned); err != nil {
			return nil, fmt.Errorf("VisitRepository.GetBusinessStats scan top: %w", err)
		}
		stats.TopGuides = append(stats.TopGuides, tg)
	}
	if stats.TopGuides == nil {
		stats.TopGuides = []models.TopGuide{}
	}
	return stats, rows.Err()
}

// IncrementGuideTotalVisits increments total_visits in guide_business_links by 1.
func (r *postgresVisitRepository) IncrementGuideTotalVisits(ctx context.Context, guideID, businessID uuid.UUID) error {
	const q = `
		UPDATE guide_business_links
		SET total_visits = total_visits + 1
		WHERE guide_id = $1 AND business_id = $2 AND deleted_at IS NULL
	`
	_, err := r.pool.Exec(ctx, q, guideID, businessID)
	if err != nil {
		return fmt.Errorf("VisitRepository.IncrementGuideTotalVisits: %w", err)
	}
	return nil
}

// scanVisit reads one row into a Visit struct.
func (r *postgresVisitRepository) scanVisit(row interface{ Scan(...interface{}) error }) (*models.Visit, error) {
	v := &models.Visit{}
	err := row.Scan(
		&v.ID, &v.GuideID, &v.BusinessID, &v.QRCodeID, &v.OfferID,
		&v.PointsEarned, &v.VisitDate, &v.Notes, &v.Status,
		&v.ConfirmedBy, &v.ConfirmedAt, &v.IPAddress, &v.DeviceInfo,
		&v.CreatedAt, &v.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVisitNotFound
		}
		return nil, fmt.Errorf("VisitRepository.scan: %w", err)
	}
	return v, nil
}

// scanVisits iterates rows and returns a slice of Visit pointers.
func (r *postgresVisitRepository) scanVisits(rows pgx.Rows, total int) ([]*models.Visit, int, error) {
	var list []*models.Visit
	for rows.Next() {
		v, err := r.scanVisit(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, v)
	}
	if list == nil {
		list = []*models.Visit{}
	}
	return list, total, rows.Err()
}
