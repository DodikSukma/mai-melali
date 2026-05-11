// Package tests — unit tests for QRService business logic.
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

func newQRService(qrRepo *MockQRRepository, bizClient *MockBusinessClient) *service.QRService {
	return service.NewQRService(qrRepo, bizClient, testQRBaseURL, slog.Default())
}

// TestGenerateQR_Success verifies happy-path QR generation by a business owner.
func TestGenerateQR_Success(t *testing.T) {
	qrRepo    := new(MockQRRepository)
	bizClient := new(MockBusinessClient)
	ownerID   := uuid.New()
	bizID     := uuid.New()

	bizClient.On("IsBusinessOwner", mock.Anything, bizID, ownerID).Return(true, nil)
	qrRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.QRCode")).Return(nil)

	svc    := newQRService(qrRepo, bizClient)
	result, err := svc.GenerateQR(context.Background(), bizID, ownerID, nil)

	require.NoError(t, err)
	assert.NotEmpty(t, result.Code)
	assert.True(t, result.IsActive)
	assert.Contains(t, result.QRImageBase64, "data:image/png;base64,")
	bizClient.AssertExpectations(t)
	qrRepo.AssertExpectations(t)
}

// TestGenerateQR_NotOwner verifies that non-owners receive ErrCodeQRNotOwner.
func TestGenerateQR_NotOwner(t *testing.T) {
	qrRepo    := new(MockQRRepository)
	bizClient := new(MockBusinessClient)
	callerID  := uuid.New()
	bizID     := uuid.New()

	bizClient.On("IsBusinessOwner", mock.Anything, bizID, callerID).Return(false, nil)

	svc := newQRService(qrRepo, bizClient)
	_, err := svc.GenerateQR(context.Background(), bizID, callerID, nil)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeQRNotOwner, se.Code)
}

// TestValidateQR_Success verifies that a valid, active, non-expired QR returns business info.
func TestValidateQR_Success(t *testing.T) {
	qrRepo    := new(MockQRRepository)
	bizClient := new(MockBusinessClient)
	bizID     := uuid.New()
	qr        := makeActiveQR(bizID)
	biz       := makeBizSummary(bizID)

	qrRepo.On("GetByCode", mock.Anything, qr.Code).Return(qr, nil)
	bizClient.On("GetBusiness", mock.Anything, bizID).Return(biz, nil)

	svc    := newQRService(qrRepo, bizClient)
	result, err := svc.ValidateQR(context.Background(), qr.Code)

	require.NoError(t, err)
	assert.True(t, result.Valid)
	assert.Equal(t, qr.Code, result.Code)
	assert.Equal(t, biz.Name, result.Business.Name)
}

// TestValidateQR_Expired verifies that an expired QR returns ErrCodeQRExpired.
func TestValidateQR_Expired(t *testing.T) {
	qrRepo    := new(MockQRRepository)
	bizClient := new(MockBusinessClient)
	bizID     := uuid.New()
	qr        := makeActiveQR(bizID)
	past      := time.Now().Add(-time.Hour)
	qr.ExpiresAt = &past

	qrRepo.On("GetByCode", mock.Anything, qr.Code).Return(qr, nil)

	svc := newQRService(qrRepo, bizClient)
	_, err := svc.ValidateQR(context.Background(), qr.Code)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeQRExpired, se.Code)
}

// TestValidateQR_Inactive verifies that an inactive QR returns ErrCodeQRInactive.
func TestValidateQR_Inactive(t *testing.T) {
	qrRepo    := new(MockQRRepository)
	bizClient := new(MockBusinessClient)
	bizID     := uuid.New()
	qr        := makeActiveQR(bizID)
	qr.IsActive = false

	qrRepo.On("GetByCode", mock.Anything, qr.Code).Return(qr, nil)

	svc := newQRService(qrRepo, bizClient)
	_, err := svc.ValidateQR(context.Background(), qr.Code)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeQRInactive, se.Code)
}

// TestDeactivateQR_Success verifies that an owner can deactivate their QR code.
func TestDeactivateQR_Success(t *testing.T) {
	qrRepo    := new(MockQRRepository)
	bizClient := new(MockBusinessClient)
	ownerID   := uuid.New()
	bizID     := uuid.New()
	qr        := makeActiveQR(bizID)

	qrRepo.On("GetByID", mock.Anything, qr.ID).Return(qr, nil)
	bizClient.On("IsBusinessOwner", mock.Anything, bizID, ownerID).Return(true, nil)
	qrRepo.On("Deactivate", mock.Anything, qr.ID).Return(nil)

	svc := newQRService(qrRepo, bizClient)
	err := svc.DeactivateQR(context.Background(), qr.ID, ownerID)

	require.NoError(t, err)
	qrRepo.AssertExpectations(t)
}

// TestDeactivateQR_NotOwner verifies that a non-owner cannot deactivate a QR.
func TestDeactivateQR_NotOwner(t *testing.T) {
	qrRepo    := new(MockQRRepository)
	bizClient := new(MockBusinessClient)
	callerID  := uuid.New()
	bizID     := uuid.New()
	qr        := makeActiveQR(bizID)

	qrRepo.On("GetByID", mock.Anything, qr.ID).Return(qr, nil)
	bizClient.On("IsBusinessOwner", mock.Anything, bizID, callerID).Return(false, nil)

	svc := newQRService(qrRepo, bizClient)
	err := svc.DeactivateQR(context.Background(), qr.ID, callerID)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeQRNotOwner, se.Code)
}

// TestValidateQR_NotFound verifies that a missing code returns ErrCodeQRNotFound.
func TestValidateQR_NotFound(t *testing.T) {
	qrRepo    := new(MockQRRepository)
	bizClient := new(MockBusinessClient)

	qrRepo.On("GetByCode", mock.Anything, "mai-doesnotexist").Return(nil, repository.ErrQRNotFound)

	svc := newQRService(qrRepo, bizClient)
	_, err := svc.ValidateQR(context.Background(), "mai-doesnotexist")

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeQRNotFound, se.Code)
}
