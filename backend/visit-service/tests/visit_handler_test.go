// Package tests — HTTP handler tests for visit endpoints.
package tests

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/maimelali/visit-service/internal/models"
	"github.com/maimelali/visit-service/internal/service"
)

// TestHealthCheck verifies the health endpoint returns 200 without a token.
func TestHealthCheck(t *testing.T) {
	r := setupRouter(new(MockQRRepository), new(MockVisitRepository), new(MockBusinessClient), new(MockPointClient))
	w := doRequest(r, http.MethodGet, "/api/v1/health", "", nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
}

// TestScanQR_Handler_Success verifies a guide can scan a QR code and get a visit recorded.
func TestScanQR_Handler_Success(t *testing.T) {
	qrRepo      := new(MockQRRepository)
	visitRepo   := new(MockVisitRepository)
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

	r     := setupRouter(qrRepo, visitRepo, bizClient, pointClient)
	token := makeToken(guideID, []string{"guide"})
	body  := map[string]interface{}{"qr_code": qr.Code}
	w     := doRequest(r, http.MethodPost, "/api/v1/visits/scan", token, body)

	require.Equal(t, http.StatusCreated, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
	assert.Equal(t, "Kunjungan berhasil dicatat!", resp.Message)
	visitRepo.AssertExpectations(t)
	pointClient.AssertExpectations(t)
}

// TestScanQR_Handler_BusinessOwner_Returns403 verifies business owners cannot scan QRs.
func TestScanQR_Handler_BusinessOwner_Returns403(t *testing.T) {
	r     := setupRouter(new(MockQRRepository), new(MockVisitRepository), new(MockBusinessClient), new(MockPointClient))
	token := makeToken(uuid.New(), []string{"business_owner"})
	body  := map[string]interface{}{"qr_code": "mai-test123456"}
	w     := doRequest(r, http.MethodPost, "/api/v1/visits/scan", token, body)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// TestScanQR_Handler_MissingBody_Returns422 verifies missing qr_code field is rejected.
func TestScanQR_Handler_MissingBody_Returns422(t *testing.T) {
	r     := setupRouter(new(MockQRRepository), new(MockVisitRepository), new(MockBusinessClient), new(MockPointClient))
	token := makeToken(uuid.New(), []string{"guide"})
	w     := doRequest(r, http.MethodPost, "/api/v1/visits/scan", token, map[string]interface{}{})

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

// TestScanQR_Handler_DuplicateScan_Returns422 verifies duplicate scans within cooldown are rejected.
func TestScanQR_Handler_DuplicateScan_Returns422(t *testing.T) {
	qrRepo      := new(MockQRRepository)
	visitRepo   := new(MockVisitRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	guideID := uuid.New()
	bizID   := uuid.New()
	qr      := makeActiveQR(bizID)

	qrRepo.On("GetByCode", mock.Anything, qr.Code).Return(qr, nil)
	visitRepo.On("IsGuideActive", mock.Anything, guideID, bizID).Return(true, nil)
	visitRepo.On("HasRecentScan", mock.Anything, guideID, qr.ID, time.Hour).Return(true, nil)

	r     := setupRouter(qrRepo, visitRepo, bizClient, pointClient)
	token := makeToken(guideID, []string{"guide"})
	body  := map[string]interface{}{"qr_code": qr.Code}
	w     := doRequest(r, http.MethodPost, "/api/v1/visits/scan", token, body)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	resp := decodeError(w)
	assert.Equal(t, models.ErrCodeDuplicateScan, resp.Error.Code)
}

// TestGetGuideVisits_Handler_Success verifies guide can list their visits.
func TestGetGuideVisits_Handler_Success(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
	pointClient := new(MockPointClient)

	guideID := uuid.New()
	visitRepo.On("ListByGuide", mock.Anything, guideID, 1, 10).Return([]*models.Visit{}, 0, nil)

	r     := setupRouter(new(MockQRRepository), visitRepo, new(MockBusinessClient), pointClient)
	token := makeToken(guideID, []string{"guide"})
	w     := doRequest(r, http.MethodGet, "/api/v1/visits", token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	visitRepo.AssertExpectations(t)
}

// TestConfirmVisit_Handler_Success verifies a business owner can confirm a visit.
func TestConfirmVisit_Handler_Success(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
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

	r     := setupRouter(new(MockQRRepository), visitRepo, bizClient, pointClient)
	token := makeToken(ownerID, []string{"business_owner"})
	w     := doRequest(r, http.MethodPut, fmt.Sprintf("/api/v1/visits/%s/confirm", visitID), token, nil)

	require.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
}

// TestRejectVisit_Handler_NotOwner_Returns403 verifies non-owners cannot reject visits.
func TestRejectVisit_Handler_NotOwner_Returns403(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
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

	r     := setupRouter(new(MockQRRepository), visitRepo, bizClient, pointClient)
	token := makeToken(callerID, []string{"business_owner"})
	w     := doRequest(r, http.MethodPut, fmt.Sprintf("/api/v1/visits/%s/reject", visitID), token, nil)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// TestGetGuideStats_Handler_Success verifies guide stats endpoint returns 200.
func TestGetGuideStats_Handler_Success(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
	pointClient := new(MockPointClient)

	guideID := uuid.New()
	stats := &models.GuideStatsResponse{
		TotalVisits:   10,
		TopBusinesses: []models.TopBusiness{},
	}
	visitRepo.On("GetGuideStats", mock.Anything, guideID).Return(stats, nil)

	r     := setupRouter(new(MockQRRepository), visitRepo, new(MockBusinessClient), pointClient)
	token := makeToken(guideID, []string{"guide"})
	w     := doRequest(r, http.MethodGet, "/api/v1/visits/stats", token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
}

// TestGetBusinessVisits_Handler_NotOwner_Returns403 verifies ownership enforcement on business visit list.
func TestGetBusinessVisits_Handler_NotOwner_Returns403(t *testing.T) {
	visitRepo   := new(MockVisitRepository)
	bizClient   := new(MockBusinessClient)
	pointClient := new(MockPointClient)

	callerID := uuid.New()
	bizID    := uuid.New()

	bizClient.On("IsBusinessOwner", mock.Anything, bizID, callerID).Return(false, nil)

	r     := setupRouter(new(MockQRRepository), visitRepo, bizClient, pointClient)
	token := makeToken(callerID, []string{"business_owner"})
	w     := doRequest(r, http.MethodGet, fmt.Sprintf("/api/v1/visits/business/%s", bizID), token, nil)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// TestScanQR_Handler_PointServiceDown_VisitStillRecorded verifies visit is recorded even when Point Service is down.
func TestScanQR_Handler_PointServiceDown_VisitStillRecorded(t *testing.T) {
	qrRepo      := new(MockQRRepository)
	visitRepo   := new(MockVisitRepository)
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
	// Point Service is down — returns error.
	pointClient.On("EarnPoints", mock.Anything, mock.AnythingOfType("service.EarnPointsRequest")).
		Return(0, service.ErrBusinessNotFound)

	r     := setupRouter(qrRepo, visitRepo, bizClient, pointClient)
	token := makeToken(guideID, []string{"guide"})
	body  := map[string]interface{}{"qr_code": qr.Code}
	w     := doRequest(r, http.MethodPost, "/api/v1/visits/scan", token, body)

	// Visit must still be 201 despite Point Service failure.
	require.Equal(t, http.StatusCreated, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
}
