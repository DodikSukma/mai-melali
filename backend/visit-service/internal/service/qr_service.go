// Package service contains business logic for the Visit Service.
package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/maimelali/visit-service/internal/models"
	"github.com/maimelali/visit-service/internal/repository"
	"github.com/maimelali/visit-service/internal/utils"
)

// QRService handles all QR code business logic.
type QRService struct {
	qrRepo    repository.QRRepository
	bizClient BusinessClient
	qrBaseURL string
	logger    *slog.Logger
}

// BusinessClient is the interface used to fetch business info from Business Service.
type BusinessClient interface {
	// GetBusiness fetches a business summary by ID.
	// Returns ErrBusinessNotFound if the business does not exist.
	GetBusiness(ctx context.Context, businessID uuid.UUID) (*models.BusinessSummary, error)
	// IsBusinessOwner returns true when callerID owns the given business.
	IsBusinessOwner(ctx context.Context, businessID, callerID uuid.UUID) (bool, error)
}

// ErrBusinessNotFound is returned by BusinessClient when the business is missing.
var ErrBusinessNotFound = errors.New("business not found")

// NewQRService constructs a QRService.
func NewQRService(qrRepo repository.QRRepository, bizClient BusinessClient, qrBaseURL string, logger *slog.Logger) *QRService {
	return &QRService{qrRepo: qrRepo, bizClient: bizClient, qrBaseURL: qrBaseURL, logger: logger}
}

// GenerateQR generates a new QR code for a business.
// Returns ServiceError with ErrCodeQRNotOwner if callerID is not the owner.
func (s *QRService) GenerateQR(ctx context.Context, businessID, callerID uuid.UUID, expiresAt *time.Time) (*models.GenerateQRResponse, error) {
	isOwner, err := s.bizClient.IsBusinessOwner(ctx, businessID, callerID)
	if err != nil {
		return nil, newServiceErr(models.ErrCodeInternal, "gagal memverifikasi pemilik bisnis")
	}
	if !isOwner {
		return nil, newServiceErr(models.ErrCodeQRNotOwner, "Anda bukan pemilik bisnis ini")
	}

	code := utils.GenerateUniqueCode()

	b64, err := utils.GenerateQRCode(code, s.qrBaseURL)
	if err != nil {
		s.logger.Error("failed to generate QR image", "error", err)
		return nil, newServiceErr(models.ErrCodeInternal, "gagal membuat gambar QR code")
	}

	qr := &models.QRCode{
		ID:         uuid.New(),
		BusinessID: businessID,
		Code:       code,
		IsActive:   true,
		ExpiresAt:  expiresAt,
		ScanCount:  0,
		CreatedBy:  callerID,
	}

	if err := s.qrRepo.Create(ctx, qr); err != nil {
		s.logger.Error("failed to create QR code", "error", err)
		return nil, newServiceErr(models.ErrCodeInternal, "gagal menyimpan QR code")
	}

	s.logger.Info("QR code generated", "qr_id", qr.ID, "business_id", businessID, "code", code)

	return &models.GenerateQRResponse{
		QRID:          qr.ID,
		BusinessID:    qr.BusinessID,
		Code:          qr.Code,
		QRImageBase64: b64,
		ExpiresAt:     qr.ExpiresAt,
		IsActive:      qr.IsActive,
	}, nil
}

// GetQRsByBusiness returns all QR codes for a business after verifying ownership.
func (s *QRService) GetQRsByBusiness(ctx context.Context, businessID, callerID uuid.UUID) ([]*models.QRCode, error) {
	isOwner, err := s.bizClient.IsBusinessOwner(ctx, businessID, callerID)
	if err != nil {
		return nil, newServiceErr(models.ErrCodeInternal, "gagal memverifikasi pemilik bisnis")
	}
	if !isOwner {
		return nil, newServiceErr(models.ErrCodeQRNotOwner, "Anda bukan pemilik bisnis ini")
	}

	list, err := s.qrRepo.ListByBusiness(ctx, businessID)
	if err != nil {
		return nil, newServiceErr(models.ErrCodeInternal, "gagal mengambil daftar QR code")
	}
	return list, nil
}

// DeactivateQR deactivates a QR code after verifying the caller owns the business it belongs to.
func (s *QRService) DeactivateQR(ctx context.Context, qrID, callerID uuid.UUID) error {
	qr, err := s.qrRepo.GetByID(ctx, qrID)
	if err != nil {
		return newServiceErr(models.ErrCodeQRNotFound, "QR code tidak ditemukan")
	}

	isOwner, err := s.bizClient.IsBusinessOwner(ctx, qr.BusinessID, callerID)
	if err != nil {
		return newServiceErr(models.ErrCodeInternal, "gagal memverifikasi pemilik bisnis")
	}
	if !isOwner {
		return newServiceErr(models.ErrCodeQRNotOwner, "Anda bukan pemilik bisnis ini")
	}

	if err := s.qrRepo.Deactivate(ctx, qrID); err != nil {
		return newServiceErr(models.ErrCodeInternal, "gagal menonaktifkan QR code")
	}

	s.logger.Info("QR code deactivated", "qr_id", qrID)
	return nil
}

// ValidateQR checks whether a QR code is scannable and returns business info.
// It does NOT record a visit — it is used for preview before scanning.
func (s *QRService) ValidateQR(ctx context.Context, code string) (*models.ValidateQRResponse, error) {
	qr, err := s.qrRepo.GetByCode(ctx, code)
	if err != nil {
		return nil, newServiceErr(models.ErrCodeQRNotFound, "QR code tidak ditemukan")
	}

	if !qr.IsActive {
		return nil, newServiceErr(models.ErrCodeQRInactive, "QR code sudah tidak aktif")
	}
	if qr.ExpiresAt != nil && time.Now().After(*qr.ExpiresAt) {
		return nil, newServiceErr(models.ErrCodeQRExpired, "QR code sudah kadaluarsa")
	}

	biz, err := s.bizClient.GetBusiness(ctx, qr.BusinessID)
	if err != nil {
		return nil, newServiceErr(models.ErrCodeInternal, "gagal mengambil info bisnis")
	}

	return &models.ValidateQRResponse{
		Valid:     true,
		Code:      qr.Code,
		Business:  *biz,
		ExpiresAt: qr.ExpiresAt,
		ScanCount: qr.ScanCount,
	}, nil
}
