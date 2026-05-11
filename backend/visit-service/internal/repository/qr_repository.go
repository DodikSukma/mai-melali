// Package repository provides PostgreSQL-backed data access for the Visit Service.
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

// ErrQRNotFound is returned when a QR code record does not exist or is soft-deleted.
var ErrQRNotFound = errors.New("QR code not found")

// QRRepository defines the data access contract for qr_codes.
type QRRepository interface {
	// Create inserts a new QR code record.
	Create(ctx context.Context, qr *models.QRCode) error
	// GetByCode retrieves an active QR code by its unique code string.
	GetByCode(ctx context.Context, code string) (*models.QRCode, error)
	// GetByID retrieves a QR code by its primary key.
	GetByID(ctx context.Context, id uuid.UUID) (*models.QRCode, error)
	// ListByBusiness returns all non-deleted QR codes for a business.
	ListByBusiness(ctx context.Context, businessID uuid.UUID) ([]*models.QRCode, error)
	// Deactivate soft-deactivates a QR code (sets is_active = false).
	Deactivate(ctx context.Context, id uuid.UUID) error
	// IncrementScanCount atomically increments scan_count by 1.
	IncrementScanCount(ctx context.Context, id uuid.UUID) error
}

// postgresQRRepository is the PostgreSQL implementation of QRRepository.
type postgresQRRepository struct {
	pool *pgxpool.Pool
}

// NewQRRepository constructs a postgresQRRepository backed by the given pool.
func NewQRRepository(pool *pgxpool.Pool) QRRepository {
	return &postgresQRRepository{pool: pool}
}

// Create inserts a new qr_codes row.
func (r *postgresQRRepository) Create(ctx context.Context, qr *models.QRCode) error {
	const q = `
		INSERT INTO qr_codes
			(id, business_id, code, qr_image_url, is_active, expires_at, scan_count, created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW(),NOW())
	`
	_, err := r.pool.Exec(ctx, q,
		qr.ID, qr.BusinessID, qr.Code, qr.QRImageURL,
		qr.IsActive, qr.ExpiresAt, qr.ScanCount, qr.CreatedBy,
	)
	if err != nil {
		return fmt.Errorf("QRRepository.Create: %w", err)
	}
	return nil
}

// GetByCode retrieves a non-deleted QR code by code string.
func (r *postgresQRRepository) GetByCode(ctx context.Context, code string) (*models.QRCode, error) {
	const q = `
		SELECT id, business_id, code, qr_image_url, is_active, expires_at,
		       scan_count, created_by, created_at, updated_at
		FROM qr_codes
		WHERE code = $1 AND deleted_at IS NULL
	`
	return r.scanQR(r.pool.QueryRow(ctx, q, code))
}

// GetByID retrieves a non-deleted QR code by primary key.
func (r *postgresQRRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.QRCode, error) {
	const q = `
		SELECT id, business_id, code, qr_image_url, is_active, expires_at,
		       scan_count, created_by, created_at, updated_at
		FROM qr_codes
		WHERE id = $1 AND deleted_at IS NULL
	`
	return r.scanQR(r.pool.QueryRow(ctx, q, id))
}

// ListByBusiness returns all non-deleted QR codes for a business, newest first.
func (r *postgresQRRepository) ListByBusiness(ctx context.Context, businessID uuid.UUID) ([]*models.QRCode, error) {
	const q = `
		SELECT id, business_id, code, qr_image_url, is_active, expires_at,
		       scan_count, created_by, created_at, updated_at
		FROM qr_codes
		WHERE business_id = $1 AND deleted_at IS NULL
		ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, q, businessID)
	if err != nil {
		return nil, fmt.Errorf("QRRepository.ListByBusiness: %w", err)
	}
	defer rows.Close()

	var list []*models.QRCode
	for rows.Next() {
		qr, err := r.scanQR(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, qr)
	}
	return list, rows.Err()
}

// Deactivate sets is_active = false for the given QR code.
func (r *postgresQRRepository) Deactivate(ctx context.Context, id uuid.UUID) error {
	const q = `UPDATE qr_codes SET is_active = false WHERE id = $1 AND deleted_at IS NULL`
	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("QRRepository.Deactivate: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrQRNotFound
	}
	return nil
}

// IncrementScanCount atomically increments the scan_count by 1.
func (r *postgresQRRepository) IncrementScanCount(ctx context.Context, id uuid.UUID) error {
	const q = `UPDATE qr_codes SET scan_count = scan_count + 1 WHERE id = $1 AND deleted_at IS NULL`
	_, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("QRRepository.IncrementScanCount: %w", err)
	}
	return nil
}

// scanQR is a helper that scans one row into a QRCode struct.
// It accepts any type with a Scan method (pgx.Row, pgx.Rows).
func (r *postgresQRRepository) scanQR(row interface{ Scan(...interface{}) error }) (*models.QRCode, error) {
	qr := &models.QRCode{}
	var expiresAt *time.Time
	err := row.Scan(
		&qr.ID, &qr.BusinessID, &qr.Code, &qr.QRImageURL,
		&qr.IsActive, &expiresAt, &qr.ScanCount, &qr.CreatedBy,
		&qr.CreatedAt, &qr.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrQRNotFound
		}
		return nil, fmt.Errorf("QRRepository.scan: %w", err)
	}
	qr.ExpiresAt = expiresAt
	return qr, nil
}
