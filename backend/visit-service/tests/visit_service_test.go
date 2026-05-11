// Package tests — unit tests for VisitService business logic.
package tests

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/maimelali/visit-service/internal/models"
	"github.com/maimelali/visit-service/internal/repository"
	"github.com/maimelali/visit-service/internal/service"
)

func newVisitService(visitRepo *MockVisitRepository, qrRepo *MockQRRepository, bizClient *MockBusinessClient, pointClient *MockPointClient) *service.VisitService {
	return service.NewVisitService(visitRepo, qrRepo, bizClient, pointClient, slog.Default())
}

// TestScanQR_Success verifies the happy path: valid QR, active guide, no duplicate scan.
func TestScanQR_Success(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
	qrRepo      := new(MockQRRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	guideID := uuid.New()
	bizID   := uuid.New()
	qr      := makeActiveQR(bizID)
	biz     := makeBizSummary(bizID)

	qrRepo.On("GetByCode", mock.Anything, qr.Code).Return(qr, nil)
	visitRepo.On("IsGuideActive", mock.Anything, guideID, bizID).Return(true, nil)
	visitRepo.On("HasRecentScan", mock.Anything, guideID, qr.ID, time.Hour).Return(false, nil)
	bizClient.On("GetBusiness", mock.Anything, bizID).Return(biz, nil)
	visitRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Visit")).Return(nil)
	qrRepo.On("IncrementScanCount", mock.Anything, qr.ID).Return(nil)
	visitRepo.On("IncrementGuideTotalVisits", mock.Anything, guideID, bizID).Return(nil)
	pointClient.On("EarnPoints", mock.Anything, mock.AnythingOfType("service.EarnPointsRequest")).Return(2550, nil)

	svc := newVisitService(visitRepo, qrRepo, bizClient, pointClient)
	req := &models.ScanRequest{QRCode: qr.Code}
	result, err := svc.ScanQR(context.Background(), guideID, req, "127.0.0.1", "TestAgent/1.0")

	require.NoError(t, err)
	assert.Equal(t, 100, result.PointsEarned)
	assert.Equal(t, 2550, result.TotalPoints)
	assert.Equal(t, models.VisitStatusConfirmed, result.Status)
	assert.Equal(t, biz.Name, result.Business.Name)
	visitRepo.AssertExpectations(t)
	qrRepo.AssertExpectations(t)
	pointClient.AssertExpectations(t)
}

// TestScanQR_InvalidCode verifies that a missing QR code returns ErrCodeQRNotFound.
func TestScanQR_InvalidCode(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
	qrRepo      := new(MockQRRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	qrRepo.On("GetByCode", mock.Anything, "mai-invalid000").Return(nil, repository.ErrQRNotFound)

	svc := newVisitService(visitRepo, qrRepo, bizClient, pointClient)
	req := &models.ScanRequest{QRCode: "mai-invalid000"}
	_, err := svc.ScanQR(context.Background(), uuid.New(), req, "", "")

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeQRNotFound, se.Code)
}

// TestScanQR_ExpiredQR verifies that an expired QR returns ErrCodeQRExpired.
func TestScanQR_ExpiredQR(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
	qrRepo      := new(MockQRRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	bizID := uuid.New()
	qr    := makeActiveQR(bizID)
	past  := time.Now().Add(-time.Hour)
	qr.ExpiresAt = &past

	qrRepo.On("GetByCode", mock.Anything, qr.Code).Return(qr, nil)

	svc := newVisitService(visitRepo, qrRepo, bizClient, pointClient)
	req := &models.ScanRequest{QRCode: qr.Code}
	_, err := svc.ScanQR(context.Background(), uuid.New(), req, "", "")

	require.Error(t, err)
	se, _ := service.IsServiceError(err)
	assert.Equal(t, models.ErrCodeQRExpired, se.Code)
}

// TestScanQR_InactiveQR verifies that an inactive QR returns ErrCodeQRInactive.
func TestScanQR_InactiveQR(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
	qrRepo      := new(MockQRRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	bizID := uuid.New()
	qr    := makeActiveQR(bizID)
	qr.IsActive = false

	qrRepo.On("GetByCode", mock.Anything, qr.Code).Return(qr, nil)

	svc := newVisitService(visitRepo, qrRepo, bizClient, pointClient)
	req := &models.ScanRequest{QRCode: qr.Code}
	_, err := svc.ScanQR(context.Background(), uuid.New(), req, "", "")

	require.Error(t, err)
	se, _ := service.IsServiceError(err)
	assert.Equal(t, models.ErrCodeQRInactive, se.Code)
}

// TestScanQR_DuplicateScan verifies that a second scan within the cooldown window is rejected.
func TestScanQR_DuplicateScan(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
	qrRepo      := new(MockQRRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	guideID := uuid.New()
	bizID   := uuid.New()
	qr      := makeActiveQR(bizID)

	qrRepo.On("GetByCode", mock.Anything, qr.Code).Return(qr, nil)
	visitRepo.On("IsGuideActive", mock.Anything, guideID, bizID).Return(true, nil)
	visitRepo.On("HasRecentScan", mock.Anything, guideID, qr.ID, time.Hour).Return(true, nil)

	svc := newVisitService(visitRepo, qrRepo, bizClient, pointClient)
	req := &models.ScanRequest{QRCode: qr.Code}
	_, err := svc.ScanQR(context.Background(), guideID, req, "", "")

	require.Error(t, err)
	se, _ := service.IsServiceError(err)
	assert.Equal(t, models.ErrCodeDuplicateScan, se.Code)
}

// TestScanQR_GuideNotRegistered verifies that an unregistered guide is rejected.
func TestScanQR_GuideNotRegistered(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
	qrRepo      := new(MockQRRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	guideID := uuid.New()
	bizID   := uuid.New()
	qr      := makeActiveQR(bizID)

	qrRepo.On("GetByCode", mock.Anything, qr.Code).Return(qr, nil)
	visitRepo.On("IsGuideActive", mock.Anything, guideID, bizID).Return(false, nil)

	svc := newVisitService(visitRepo, qrRepo, bizClient, pointClient)
	req := &models.ScanRequest{QRCode: qr.Code}
	_, err := svc.ScanQR(context.Background(), guideID, req, "", "")

	require.Error(t, err)
	se, _ := service.IsServiceError(err)
	assert.Equal(t, models.ErrCodeGuideNotRegistered, se.Code)
}

// TestConfirmVisit_Success verifies an owner can confirm a pending visit.
func TestConfirmVisit_Success(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
	qrRepo      := new(MockQRRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	ownerID := uuid.New()
	bizID   := uuid.New()
	visitID := uuid.New()
	v := &models.Visit{
		ID:         visitID,
		BusinessID: bizID,
		Status:     models.VisitStatusPending,
	}

	visitRepo.On("GetByID", mock.Anything, visitID).Return(v, nil)
	bizClient.On("IsBusinessOwner", mock.Anything, bizID, ownerID).Return(true, nil)
	visitRepo.On("UpdateStatus", mock.Anything, visitID, models.VisitStatusConfirmed, ownerID).Return(nil)

	svc    := newVisitService(visitRepo, qrRepo, bizClient, pointClient)
	result, err := svc.ConfirmVisit(context.Background(), visitID, ownerID)

	require.NoError(t, err)
	assert.Equal(t, models.VisitStatusConfirmed, result.Status)
	visitRepo.AssertExpectations(t)
}

// TestConfirmVisit_NotOwner verifies that a non-owner cannot confirm a visit.
func TestConfirmVisit_NotOwner(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
	qrRepo      := new(MockQRRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	callerID := uuid.New()
	bizID    := uuid.New()
	visitID  := uuid.New()
	v := &models.Visit{
		ID:         visitID,
		BusinessID: bizID,
		Status:     models.VisitStatusPending,
	}

	visitRepo.On("GetByID", mock.Anything, visitID).Return(v, nil)
	bizClient.On("IsBusinessOwner", mock.Anything, bizID, callerID).Return(false, nil)

	svc := newVisitService(visitRepo, qrRepo, bizClient, pointClient)
	_, err := svc.ConfirmVisit(context.Background(), visitID, callerID)

	require.Error(t, err)
	se, _ := service.IsServiceError(err)
	assert.Equal(t, models.ErrCodeVisitNotOwner, se.Code)
}

// TestRejectVisit_Success verifies an owner can reject a pending visit.
func TestRejectVisit_Success(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
	qrRepo      := new(MockQRRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	ownerID := uuid.New()
	bizID   := uuid.New()
	visitID := uuid.New()
	v := &models.Visit{
		ID:         visitID,
		BusinessID: bizID,
		Status:     models.VisitStatusPending,
	}

	visitRepo.On("GetByID", mock.Anything, visitID).Return(v, nil)
	bizClient.On("IsBusinessOwner", mock.Anything, bizID, ownerID).Return(true, nil)
	visitRepo.On("UpdateStatus", mock.Anything, visitID, models.VisitStatusRejected, ownerID).Return(nil)

	svc    := newVisitService(visitRepo, qrRepo, bizClient, pointClient)
	result, err := svc.RejectVisit(context.Background(), visitID, ownerID)

	require.NoError(t, err)
	assert.Equal(t, models.VisitStatusRejected, result.Status)
}

// TestGetVisitStats_Success verifies that guide stats are returned correctly.
func TestGetVisitStats_Success(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
	qrRepo      := new(MockQRRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	guideID := uuid.New()
	expected := &models.GuideStatsResponse{
		TotalVisits:       45,
		TotalPointsEarned: 4500,
		VisitsThisMonth:   12,
		PointsThisMonth:   1200,
		TopBusinesses:     []models.TopBusiness{},
	}

	visitRepo.On("GetGuideStats", mock.Anything, guideID).Return(expected, nil)

	svc    := newVisitService(visitRepo, qrRepo, bizClient, pointClient)
	result, err := svc.GetGuideStats(context.Background(), guideID)

	require.NoError(t, err)
	assert.Equal(t, 45, result.TotalVisits)
	assert.Equal(t, 4500, result.TotalPointsEarned)
	assert.Equal(t, 12, result.VisitsThisMonth)
}
