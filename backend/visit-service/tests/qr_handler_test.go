// Package tests — HTTP handler tests for QR code endpoints.
package tests

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/maimelali/visit-service/internal/models"
	"github.com/maimelali/visit-service/internal/repository"
)

// TestGenerateQR_Handler_Success verifies a business_owner can generate a QR code.
func TestGenerateQR_Handler_Success(t *testing.T) {
	qrRepo      := new(MockQRRepository)
	visitRepo   := new(MockVisitRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	ownerID := uuid.New()
	bizID   := uuid.New()

	bizClient.On("IsBusinessOwner", mock.Anything, bizID, ownerID).Return(true, nil)
	qrRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.QRCode")).Return(nil)

	r     := setupRouter(qrRepo, visitRepo, bizClient, pointClient)
	token := makeToken(ownerID, []string{"business_owner"})
	w     := doRequest(r, http.MethodPost, fmt.Sprintf("/api/v1/qr/generate/%s", bizID), token, nil)

	require.Equal(t, http.StatusCreated, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
	qrRepo.AssertExpectations(t)
}

// TestGenerateQR_Handler_GuideRole_Returns403 verifies guides cannot generate QR codes.
func TestGenerateQR_Handler_GuideRole_Returns403(t *testing.T) {
	r     := setupRouter(new(MockQRRepository), new(MockVisitRepository), new(MockBusinessClient), new(MockPointClient))
	token := makeToken(uuid.New(), []string{"guide"})
	w     := doRequest(r, http.MethodPost, fmt.Sprintf("/api/v1/qr/generate/%s", uuid.New()), token, nil)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// TestGenerateQR_Handler_NoToken_Returns401 verifies unauthenticated requests are rejected.
func TestGenerateQR_Handler_NoToken_Returns401(t *testing.T) {
	r := setupRouter(new(MockQRRepository), new(MockVisitRepository), new(MockBusinessClient), new(MockPointClient))
	w := doRequest(r, http.MethodPost, fmt.Sprintf("/api/v1/qr/generate/%s", uuid.New()), "", nil)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// TestValidateQR_Handler_Success verifies a guide can validate a QR code.
func TestValidateQR_Handler_Success(t *testing.T) {
	qrRepo      := new(MockQRRepository)
	visitRepo   := new(MockVisitRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	bizID := uuid.New()
	qr    := makeActiveQR(bizID)
	biz   := makeBizSummary(bizID)

	qrRepo.On("GetByCode", mock.Anything, qr.Code).Return(qr, nil)
	bizClient.On("GetBusiness", mock.Anything, bizID).Return(biz, nil)

	r     := setupRouter(qrRepo, visitRepo, bizClient, pointClient)
	token := makeToken(uuid.New(), []string{"guide"})
	w     := doRequest(r, http.MethodGet, fmt.Sprintf("/api/v1/qr/scan/%s", qr.Code), token, nil)

	require.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
	qrRepo.AssertExpectations(t)
}

// TestValidateQR_Handler_NotFound returns 404 for a missing QR code.
func TestValidateQR_Handler_NotFound(t *testing.T) {
	qrRepo      := new(MockQRRepository)
	visitRepo   := new(MockVisitRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	qrRepo.On("GetByCode", mock.Anything, "mai-notfound000").Return(nil, repository.ErrQRNotFound)

	r     := setupRouter(qrRepo, visitRepo, bizClient, pointClient)
	token := makeToken(uuid.New(), []string{"guide"})
	w     := doRequest(r, http.MethodGet, "/api/v1/qr/scan/mai-notfound000", token, nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
	resp := decodeError(w)
	assert.Equal(t, models.ErrCodeQRNotFound, resp.Error.Code)
}

// TestDeactivateQR_Handler_Success verifies an owner can deactivate a QR code.
func TestDeactivateQR_Handler_Success(t *testing.T) {
	qrRepo      := new(MockQRRepository)
	visitRepo   := new(MockVisitRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	ownerID := uuid.New()
	bizID   := uuid.New()
	qr      := makeActiveQR(bizID)

	qrRepo.On("GetByID", mock.Anything, qr.ID).Return(qr, nil)
	bizClient.On("IsBusinessOwner", mock.Anything, bizID, ownerID).Return(true, nil)
	qrRepo.On("Deactivate", mock.Anything, qr.ID).Return(nil)

	r     := setupRouter(qrRepo, visitRepo, bizClient, pointClient)
	token := makeToken(ownerID, []string{"business_owner"})
	w     := doRequest(r, http.MethodPut, fmt.Sprintf("/api/v1/qr/%s/deactivate", qr.ID), token, nil)

	require.Equal(t, http.StatusOK, w.Code)
	qrRepo.AssertExpectations(t)
}

// TestExpiredToken_Returns401 verifies that expired JWTs are rejected.
func TestExpiredToken_Returns401(t *testing.T) {
	r     := setupRouter(new(MockQRRepository), new(MockVisitRepository), new(MockBusinessClient), new(MockPointClient))
	token := makeExpiredToken(uuid.New())
	w     := doRequest(r, http.MethodGet, fmt.Sprintf("/api/v1/qr/%s", uuid.New()), token, nil)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
