// Package service contains business logic for visit recording and statistics.
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/maimelali/visit-service/internal/models"
	"github.com/maimelali/visit-service/internal/repository"
	"github.com/maimelali/visit-service/internal/utils"
)

// duplicateScanWindow is the cooldown period that prevents the same guide
// from scanning the same QR code twice.
const duplicateScanWindow = time.Hour

// PointClient is the interface used to call the Point Service.
type PointClient interface {
	// EarnPoints credits the guide with the given number of points.
	// Returns (newBalance, error). If the Point Service is unavailable,
	// the error is logged but the visit is still recorded.
	EarnPoints(ctx context.Context, req EarnPointsRequest) (int, error)
}

// EarnPointsRequest is the payload sent to the Point Service earn endpoint.
type EarnPointsRequest struct {
	GuideID     string `json:"guide_id"`
	BusinessID  string `json:"business_id"`
	Points      int    `json:"points"`
	VisitID     string `json:"visit_id"`
	Description string `json:"description"`
}

// ServiceError carries a machine-readable code and a human-readable message.
type ServiceError struct {
	Code    string
	Message string
}

func (e *ServiceError) Error() string { return e.Message }

// newServiceErr constructs a ServiceError.
func newServiceErr(code, message string) *ServiceError {
	return &ServiceError{Code: code, Message: message}
}

// IsServiceError returns true if err wraps a ServiceError.
func IsServiceError(err error) (*ServiceError, bool) {
	var se *ServiceError
	ok := errors.As(err, &se)
	return se, ok
}

// VisitService handles visit recording, confirmation, and statistics.
type VisitService struct {
	visitRepo   repository.VisitRepository
	qrRepo      repository.QRRepository
	bizClient   BusinessClient
	pointClient PointClient
	logger      *slog.Logger
}

// NewVisitService constructs a VisitService.
func NewVisitService(
	visitRepo repository.VisitRepository,
	qrRepo repository.QRRepository,
	bizClient BusinessClient,
	pointClient PointClient,
	logger *slog.Logger,
) *VisitService {
	return &VisitService{
		visitRepo:   visitRepo,
		qrRepo:      qrRepo,
		bizClient:   bizClient,
		pointClient: pointClient,
		logger:      logger,
	}
}

// ScanQR records a visit from a guide QR scan and awards points.
// Returns ServiceError for all business-rule violations.
func (s *VisitService) ScanQR(ctx context.Context, guideID uuid.UUID, req *models.ScanRequest, ipAddress, deviceInfo string) (*models.ScanResponse, error) {
	// 1. Look up and validate the QR code.
	qr, err := s.qrRepo.GetByCode(ctx, req.QRCode)
	if err != nil {
		return nil, newServiceErr(models.ErrCodeQRNotFound, "QR code tidak ditemukan")
	}
	if !qr.IsActive {
		return nil, newServiceErr(models.ErrCodeQRInactive, "QR code sudah tidak aktif")
	}
	if qr.ExpiresAt != nil && time.Now().After(*qr.ExpiresAt) {
		return nil, newServiceErr(models.ErrCodeQRExpired, "QR code sudah kadaluarsa")
	}

	// 2. Guide must have an active link to this business.
	active, err := s.visitRepo.IsGuideActive(ctx, guideID, qr.BusinessID)
	if err != nil {
		return nil, newServiceErr(models.ErrCodeInternal, "gagal memverifikasi link guide")
	}
	if !active {
		return nil, newServiceErr(models.ErrCodeGuideNotRegistered, "Anda belum terdaftar sebagai guide di bisnis ini")
	}

	// 3. Duplicate scan prevention: max 1 scan per QR per guide per hour.
	dup, err := s.visitRepo.HasRecentScan(ctx, guideID, qr.ID, duplicateScanWindow)
	if err != nil {
		return nil, newServiceErr(models.ErrCodeInternal, "gagal memeriksa scan sebelumnya")
	}
	if dup {
		return nil, newServiceErr(models.ErrCodeDuplicateScan, "Anda sudah scan QR ini dalam 1 jam terakhir")
	}

	// 4. Fetch business info for the response.
	biz, err := s.bizClient.GetBusiness(ctx, qr.BusinessID)
	if err != nil {
		return nil, newServiceErr(models.ErrCodeInternal, "gagal mengambil info bisnis")
	}

	// 5. Determine points to award (100 per visit by default — business can configure).
	const defaultPoints = 100
	pointsEarned := defaultPoints

	// 6. Build and insert the visit record (auto-confirmed).
	ip := &ipAddress
	di := &deviceInfo
	v := &models.Visit{
		ID:           uuid.New(),
		GuideID:      guideID,
		BusinessID:   qr.BusinessID,
		QRCodeID:     qr.ID,
		OfferID:      req.OfferID,
		PointsEarned: pointsEarned,
		Notes:        req.Notes,
		Status:       models.VisitStatusConfirmed,
		IPAddress:    ip,
		DeviceInfo:   di,
	}
	if err := s.visitRepo.Create(ctx, v); err != nil {
		return nil, newServiceErr(models.ErrCodeInternal, "gagal mencatat kunjungan")
	}

	// 7. Increment QR scan_count and guide total_visits (best-effort).
	if err := s.qrRepo.IncrementScanCount(ctx, qr.ID); err != nil {
		s.logger.Warn("failed to increment scan_count", "qr_id", qr.ID, "error", err)
	}
	if err := s.visitRepo.IncrementGuideTotalVisits(ctx, guideID, qr.BusinessID); err != nil {
		s.logger.Warn("failed to increment guide total_visits", "guide_id", guideID, "error", err)
	}

	// 8. Call Point Service — non-fatal if unavailable.
	totalPoints := 0
	earnReq := EarnPointsRequest{
		GuideID:     guideID.String(),
		BusinessID:  qr.BusinessID.String(),
		Points:      pointsEarned,
		VisitID:     v.ID.String(),
		Description: fmt.Sprintf("Kunjungan ke %s", biz.Name),
	}
	balance, earnErr := s.pointClient.EarnPoints(ctx, earnReq)
	if earnErr != nil {
		s.logger.Error("point service unavailable — visit recorded without points sync",
			"visit_id", v.ID, "error", earnErr)
	} else {
		totalPoints = balance
	}

	s.logger.Info("visit recorded",
		"visit_id", v.ID, "guide_id", guideID,
		"business_id", qr.BusinessID, "points", pointsEarned)

	return &models.ScanResponse{
		VisitID:      v.ID,
		Business:     *biz,
		PointsEarned: pointsEarned,
		TotalPoints:  totalPoints,
		VisitDate:    v.VisitDate,
		Status:       v.Status,
		Message:      fmt.Sprintf("Selamat! Kamu mendapat %d poin dari %s", pointsEarned, biz.Name),
	}, nil
}

// ListGuideVisits returns paginated visits for the authenticated guide.
func (s *VisitService) ListGuideVisits(ctx context.Context, guideID uuid.UUID, page, perPage int) ([]*models.Visit, int, error) {
	page, perPage = clampPagination(page, perPage)
	visits, total, err := s.visitRepo.ListByGuide(ctx, guideID, page, perPage)
	if err != nil {
		return nil, 0, newServiceErr(models.ErrCodeInternal, "gagal mengambil riwayat kunjungan")
	}
	return visits, total, nil
}

// ListBusinessVisits returns paginated visits for a business after ownership check.
func (s *VisitService) ListBusinessVisits(ctx context.Context, businessID, callerID uuid.UUID, page, perPage int) ([]*models.Visit, int, error) {
	isOwner, err := s.bizClient.IsBusinessOwner(ctx, businessID, callerID)
	if err != nil {
		return nil, 0, newServiceErr(models.ErrCodeInternal, "gagal memverifikasi pemilik bisnis")
	}
	if !isOwner {
		return nil, 0, newServiceErr(models.ErrCodeVisitNotOwner, "Anda bukan pemilik bisnis ini")
	}

	page, perPage = clampPagination(page, perPage)
	visits, total, err := s.visitRepo.ListByBusiness(ctx, businessID, page, perPage)
	if err != nil {
		return nil, 0, newServiceErr(models.ErrCodeInternal, "gagal mengambil riwayat kunjungan")
	}
	return visits, total, nil
}

// ConfirmVisit confirms a pending visit after verifying business ownership.
func (s *VisitService) ConfirmVisit(ctx context.Context, visitID, callerID uuid.UUID) (*models.Visit, error) {
	return s.updateVisitStatus(ctx, visitID, callerID, models.VisitStatusConfirmed)
}

// RejectVisit rejects a pending visit after verifying business ownership.
func (s *VisitService) RejectVisit(ctx context.Context, visitID, callerID uuid.UUID) (*models.Visit, error) {
	return s.updateVisitStatus(ctx, visitID, callerID, models.VisitStatusRejected)
}

// updateVisitStatus is the shared implementation for confirm/reject.
func (s *VisitService) updateVisitStatus(ctx context.Context, visitID, callerID uuid.UUID, status models.VisitStatus) (*models.Visit, error) {
	v, err := s.visitRepo.GetByID(ctx, visitID)
	if err != nil {
		return nil, newServiceErr(models.ErrCodeVisitNotFound, "Kunjungan tidak ditemukan")
	}

	isOwner, err := s.bizClient.IsBusinessOwner(ctx, v.BusinessID, callerID)
	if err != nil {
		return nil, newServiceErr(models.ErrCodeInternal, "gagal memverifikasi pemilik bisnis")
	}
	if !isOwner {
		return nil, newServiceErr(models.ErrCodeVisitNotOwner, "Anda bukan pemilik bisnis ini")
	}

	if v.Status == models.VisitStatusConfirmed || v.Status == models.VisitStatusRejected {
		return nil, newServiceErr(models.ErrCodeVisitAlreadyClosed, "Kunjungan sudah dikonfirmasi atau ditolak")
	}

	if err := s.visitRepo.UpdateStatus(ctx, visitID, status, callerID); err != nil {
		return nil, newServiceErr(models.ErrCodeInternal, "gagal memperbarui status kunjungan")
	}

	v.Status = status
	s.logger.Info("visit status updated", "visit_id", visitID, "status", status, "by", callerID)
	return v, nil
}

// GetGuideStats returns aggregated visit statistics for the authenticated guide.
func (s *VisitService) GetGuideStats(ctx context.Context, guideID uuid.UUID) (*models.GuideStatsResponse, error) {
	stats, err := s.visitRepo.GetGuideStats(ctx, guideID)
	if err != nil {
		return nil, newServiceErr(models.ErrCodeInternal, "gagal mengambil statistik kunjungan")
	}
	return stats, nil
}

// GetBusinessStats returns aggregated visit statistics for a business after ownership check.
func (s *VisitService) GetBusinessStats(ctx context.Context, businessID, callerID uuid.UUID) (*models.BusinessStatsResponse, error) {
	isOwner, err := s.bizClient.IsBusinessOwner(ctx, businessID, callerID)
	if err != nil {
		return nil, newServiceErr(models.ErrCodeInternal, "gagal memverifikasi pemilik bisnis")
	}
	if !isOwner {
		return nil, newServiceErr(models.ErrCodeVisitNotOwner, "Anda bukan pemilik bisnis ini")
	}

	stats, err := s.visitRepo.GetBusinessStats(ctx, businessID)
	if err != nil {
		return nil, newServiceErr(models.ErrCodeInternal, "gagal mengambil statistik bisnis")
	}
	return stats, nil
}

// clampPagination enforces minimum/maximum bounds on page and perPage.
func clampPagination(page, perPage int) (int, int) {
	return utils.DefaultInt(page, 1), utils.Clamp(perPage, 1, 100)
}

// buildPaginationMeta constructs the meta object for list responses.
func buildPaginationMeta(page, perPage, total int) models.PaginationMeta {
	return models.PaginationMeta{Page: page, PerPage: perPage, Total: total}
}
