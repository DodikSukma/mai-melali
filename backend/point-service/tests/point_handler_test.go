// Package tests — integration-style HTTP handler tests for the Point Service.
// Each test spins up a real Gin engine with the full middleware stack and a
// mock repository injected via the service, so the entire request→response
// pipeline is exercised without touching a real database.
package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/maimelali/point-service/internal/handler"
	"github.com/maimelali/point-service/internal/middleware"
	"github.com/maimelali/point-service/internal/models"
	"github.com/maimelali/point-service/internal/repository"
	"github.com/maimelali/point-service/internal/service"
	"github.com/maimelali/point-service/internal/utils"
)

// ── Test helpers ──────────────────────────────────────────────────────────────

const testJWTSecret = "test-secret-key-for-handler-tests"

// makeToken generates a signed HS256 JWT carrying the given userID and roles.
func makeToken(userID uuid.UUID, roles []string) string {
	claims := utils.JWTClaims{
		UserID: userID.String(),
		Email:  "test@example.com",
		Roles:  roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(testJWTSecret))
	return signed
}

// makeExpiredToken generates a JWT that is already expired.
func makeExpiredToken(userID uuid.UUID) string {
	claims := utils.JWTClaims{
		UserID: userID.String(),
		Email:  "test@example.com",
		Roles:  []string{"guide"},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(testJWTSecret))
	return signed
}

// setupRouter builds a Gin engine wired with the same middleware and route
// configuration as cmd/main.go, backed by the provided mock repository.
func setupRouter(repo *MockPointRepository) *gin.Engine {
	gin.SetMode(gin.TestMode)

	logger := slog.Default()
	jwtManager := utils.NewJWTManager(testJWTSecret, time.Hour)
	svc := service.NewPointService(repo, logger)
	h := handler.NewPointHandler(svc, logger)

	r := gin.New()
	r.Use(gin.Recovery())

	auth := middleware.AuthMiddleware(jwtManager)
	requireGuide := middleware.RequireRole("guide")
	requireBusiness := middleware.RequireRole("business_owner")

	r.GET("/api/v1/health", h.HealthCheck)

	v1 := r.Group("/api/v1/points", auth)
	{
		guide := v1.Group("", requireGuide)
		{
			guide.GET("/balance", h.GetBalance)
			guide.GET("/balance/:business_id", h.GetBalanceByBusiness)
			guide.GET("/transactions", h.GetTransactions)
			guide.GET("/transactions/:business_id", h.GetTransactionsByBusiness)
			guide.POST("/redeem", h.RedeemPoints)
			guide.GET("/redemptions", h.GetRedemptions)
		}

		business := v1.Group("", requireBusiness)
		{
			business.POST("/earn", h.EarnPoints)
			business.POST("/rules", h.CreateRule)
			business.PUT("/rules/:id", h.UpdateRule)
			business.GET("/redemptions/incoming", h.GetIncomingRedemptions)
			business.PUT("/redemptions/:id/approve", h.ApproveRedemption)
			business.PUT("/redemptions/:id/reject", h.RejectRedemption)
		}

		v1.GET("/rules/:business_id", h.GetRules)
	}
	return r
}

// doRequest fires an HTTP request against the router and returns the recorder.
func doRequest(r *gin.Engine, method, path, token string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// decodeSuccess unmarshals the response body as APIResponse.
func decodeSuccess(t *testing.T, w *httptest.ResponseRecorder) models.APIResponse {
	t.Helper()
	var resp models.APIResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	return resp
}

// decodeError unmarshals the response body as APIError.
func decodeError(t *testing.T, w *httptest.ResponseRecorder) models.APIError {
	t.Helper()
	var resp models.APIError
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	return resp
}

// ── Health ────────────────────────────────────────────────────────────────────

func TestHealthCheck(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	w := doRequest(r, http.MethodGet, "/api/v1/health", "", nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(t, w)
	assert.True(t, resp.Success)
}

// ── Auth middleware ───────────────────────────────────────────────────────────

func TestGetBalance_NoToken_Returns401(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	w := doRequest(r, http.MethodGet, "/api/v1/points/balance", "", nil)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	resp := decodeError(t, w)
	assert.False(t, resp.Success)
}

func TestGetBalance_ExpiredToken_Returns401(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	token := makeExpiredToken(uuid.New())
	w := doRequest(r, http.MethodGet, "/api/v1/points/balance", token, nil)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	resp := decodeError(t, w)
	assert.Equal(t, models.ErrCodeTokenExpired, resp.Error.Code)
}

func TestGetBalance_InvalidToken_Returns401(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	w := doRequest(r, http.MethodGet, "/api/v1/points/balance", "not-a-jwt", nil)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// ── Role-based access ─────────────────────────────────────────────────────────

func TestGetBalance_BusinessOwner_Returns403(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	token := makeToken(uuid.New(), []string{"business_owner"})
	w := doRequest(r, http.MethodGet, "/api/v1/points/balance", token, nil)

	assert.Equal(t, http.StatusForbidden, w.Code)
	resp := decodeError(t, w)
	assert.Equal(t, models.ErrCodeForbidden, resp.Error.Code)
}

func TestEarnPoints_Guide_Returns403(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	token := makeToken(uuid.New(), []string{"guide"})

	body := map[string]interface{}{
		"guide_id":    uuid.New().String(),
		"business_id": uuid.New().String(),
		"points":      100,
		"description": "Test kunjungan",
	}
	w := doRequest(r, http.MethodPost, "/api/v1/points/earn", token, body)

	assert.Equal(t, http.StatusForbidden, w.Code)
	resp := decodeError(t, w)
	assert.Equal(t, models.ErrCodeForbidden, resp.Error.Code)
}

func TestRedeemPoints_BusinessOwner_Returns403(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	token := makeToken(uuid.New(), []string{"business_owner"})

	body := map[string]interface{}{
		"business_id": uuid.New().String(),
		"points_used": 100,
	}
	w := doRequest(r, http.MethodPost, "/api/v1/points/redeem", token, body)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestGetRules_AnyAuthRole_Returns200(t *testing.T) {
	repo := new(MockPointRepository)
	businessID := uuid.New()
	repo.On("GetRulesByBusiness", mock.Anything, businessID).Return([]*models.PointRule{}, nil)

	r := setupRouter(repo)

	for _, role := range []string{"guide", "business_owner"} {
		token := makeToken(uuid.New(), []string{role})
		w := doRequest(r, http.MethodGet, fmt.Sprintf("/api/v1/points/rules/%s", businessID), token, nil)
		assert.Equal(t, http.StatusOK, w.Code, "role=%s should be able to GET rules", role)
	}
	repo.AssertExpectations(t)
}

// ── GET /balance ──────────────────────────────────────────────────────────────

func TestGetBalance_Handler_Success(t *testing.T) {
	repo := new(MockPointRepository)
	guideID := uuid.New()

	repo.On("GetTotalBalance", mock.Anything, guideID).Return(int64(750), nil)
	repo.On("GetBalanceBreakdown", mock.Anything, guideID).Return([]*models.BalanceByBusiness{
		{BusinessID: uuid.New(), Points: 750, TotalVisits: 5},
	}, nil)

	r := setupRouter(repo)
	token := makeToken(guideID, []string{"guide"})
	w := doRequest(r, http.MethodGet, "/api/v1/points/balance", token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(t, w)
	assert.True(t, resp.Success)
	repo.AssertExpectations(t)
}

// ── GET /balance/:business_id ─────────────────────────────────────────────────

func TestGetBalanceByBusiness_Handler_InvalidUUID(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	token := makeToken(uuid.New(), []string{"guide"})
	w := doRequest(r, http.MethodGet, "/api/v1/points/balance/not-a-uuid", token, nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetBalanceByBusiness_Handler_Success(t *testing.T) {
	repo := new(MockPointRepository)
	guideID := uuid.New()
	businessID := uuid.New()

	repo.On("GetBalanceByBusiness", mock.Anything, guideID, businessID).Return(int64(300), nil)

	r := setupRouter(repo)
	token := makeToken(guideID, []string{"guide"})
	w := doRequest(r, http.MethodGet, fmt.Sprintf("/api/v1/points/balance/%s", businessID), token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(t, w)
	assert.True(t, resp.Success)
	repo.AssertExpectations(t)
}

// ── GET /transactions ─────────────────────────────────────────────────────────

func TestGetTransactions_Handler_Success(t *testing.T) {
	repo := new(MockPointRepository)
	guideID := uuid.New()

	repo.On("ListTransactions", mock.Anything, guideID, (*uuid.UUID)(nil), 1, 20).
		Return([]*models.PointTransaction{}, 0, nil)

	r := setupRouter(repo)
	token := makeToken(guideID, []string{"guide"})
	w := doRequest(r, http.MethodGet, "/api/v1/points/transactions", token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(t, w)
	assert.True(t, resp.Success)
	repo.AssertExpectations(t)
}

func TestGetTransactionsByBusiness_Handler_InvalidUUID(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	token := makeToken(uuid.New(), []string{"guide"})
	w := doRequest(r, http.MethodGet, "/api/v1/points/transactions/bad-uuid", token, nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetTransactionsByBusiness_Handler_Success(t *testing.T) {
	repo := new(MockPointRepository)
	guideID := uuid.New()
	businessID := uuid.New()

	repo.On("ListTransactions", mock.Anything, guideID, &businessID, 1, 20).
		Return([]*models.PointTransaction{}, 0, nil)

	r := setupRouter(repo)
	token := makeToken(guideID, []string{"guide"})
	w := doRequest(r, http.MethodGet,
		fmt.Sprintf("/api/v1/points/transactions/%s", businessID), token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
}

// ── POST /earn ────────────────────────────────────────────────────────────────

func TestEarnPoints_Handler_Success(t *testing.T) {
	repo := new(MockPointRepository)
	callerID := uuid.New()
	guideID := uuid.New()
	businessID := uuid.New()

	repo.On("LockGuideBalance", mock.Anything, guideID).Return(nil)
	repo.On("GetTotalBalance", mock.Anything, guideID).Return(int64(0), nil)
	repo.On("InsertTransaction", mock.Anything, mock.AnythingOfType("*models.PointTransaction")).Return(nil)
	repo.On("RunInTransaction", mock.Anything, mock.Anything).Return(nil)

	r := setupRouter(repo)
	token := makeToken(callerID, []string{"business_owner"})
	body := map[string]interface{}{
		"guide_id":    guideID.String(),
		"business_id": businessID.String(),
		"points":      200,
		"description": "Kunjungan tamu — 10 Mei 2026",
	}
	w := doRequest(r, http.MethodPost, "/api/v1/points/earn", token, body)

	assert.Equal(t, http.StatusCreated, w.Code)
	resp := decodeSuccess(t, w)
	assert.True(t, resp.Success)
}

func TestEarnPoints_Handler_MissingFields_Returns422(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	token := makeToken(uuid.New(), []string{"business_owner"})
	// Missing required guide_id, business_id, and description
	body := map[string]interface{}{"points": 100}
	w := doRequest(r, http.MethodPost, "/api/v1/points/earn", token, body)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestEarnPoints_Handler_SelfEarn_Returns422(t *testing.T) {
	callerID := uuid.New() // caller == guide → self-earn rejected

	r := setupRouter(new(MockPointRepository))
	token := makeToken(callerID, []string{"business_owner"})
	body := map[string]interface{}{
		"guide_id":    callerID.String(),
		"business_id": uuid.New().String(),
		"points":      100,
		"description": "Test self-earn",
	}
	w := doRequest(r, http.MethodPost, "/api/v1/points/earn", token, body)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	resp := decodeError(t, w)
	assert.Equal(t, models.ErrCodeSelfEarn, resp.Error.Code)
}

// ── POST /redeem ──────────────────────────────────────────────────────────────

func TestRedeemPoints_Handler_InsufficientBalance_Returns422(t *testing.T) {
	repo := new(MockPointRepository)
	guideID := uuid.New()
	businessID := uuid.New()

	repo.On("LockGuideBalance", mock.Anything, guideID).Return(nil)
	repo.On("GetBalanceByBusiness", mock.Anything, guideID, businessID).Return(int64(50), nil)
	repo.On("RunInTransaction", mock.Anything, mock.Anything).Return(nil)

	r := setupRouter(repo)
	token := makeToken(guideID, []string{"guide"})
	body := map[string]interface{}{
		"business_id": businessID.String(),
		"points_used": 500, // more than the 50 available
	}
	w := doRequest(r, http.MethodPost, "/api/v1/points/redeem", token, body)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	resp := decodeError(t, w)
	assert.Equal(t, models.ErrCodeInsufficientBalance, resp.Error.Code)
}

func TestRedeemPoints_Handler_ZeroPoints_Returns422(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	token := makeToken(uuid.New(), []string{"guide"})
	body := map[string]interface{}{
		"business_id": uuid.New().String(),
		"points_used": 0, // min=1 → validation error
	}
	w := doRequest(r, http.MethodPost, "/api/v1/points/redeem", token, body)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestRedeemPoints_Handler_Success(t *testing.T) {
	repo := new(MockPointRepository)
	guideID := uuid.New()
	businessID := uuid.New()

	repo.On("LockGuideBalance", mock.Anything, guideID).Return(nil)
	repo.On("GetBalanceByBusiness", mock.Anything, guideID, businessID).Return(int64(1000), nil)
	repo.On("GetTotalBalance", mock.Anything, guideID).Return(int64(1200), nil)
	repo.On("CreateRedemption", mock.Anything, mock.AnythingOfType("*models.Redemption")).Return(nil)
	repo.On("InsertTransaction", mock.Anything, mock.AnythingOfType("*models.PointTransaction")).Return(nil)
	repo.On("RunInTransaction", mock.Anything, mock.Anything).Return(nil)

	r := setupRouter(repo)
	token := makeToken(guideID, []string{"guide"})
	body := map[string]interface{}{
		"business_id": businessID.String(),
		"points_used": 300,
		"notes":       "Tukar dengan voucher makan",
	}
	w := doRequest(r, http.MethodPost, "/api/v1/points/redeem", token, body)

	assert.Equal(t, http.StatusCreated, w.Code)
	resp := decodeSuccess(t, w)
	assert.True(t, resp.Success)
}

// ── POST /rules ───────────────────────────────────────────────────────────────

func TestCreateRule_Handler_Success(t *testing.T) {
	repo := new(MockPointRepository)
	callerID := uuid.New()

	repo.On("CreateRule", mock.Anything, mock.AnythingOfType("*models.PointRule")).Return(nil)

	r := setupRouter(repo)
	token := makeToken(callerID, []string{"business_owner"})
	body := map[string]interface{}{
		"business_id":           uuid.New().String(),
		"points_per_visit":      150,
		"min_visits_for_reward": 3,
		"description":           "Program loyalitas premium",
	}
	w := doRequest(r, http.MethodPost, "/api/v1/points/rules", token, body)

	assert.Equal(t, http.StatusCreated, w.Code)
	resp := decodeSuccess(t, w)
	assert.True(t, resp.Success)
	repo.AssertExpectations(t)
}

func TestCreateRule_Handler_MissingFields_Returns422(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	token := makeToken(uuid.New(), []string{"business_owner"})
	// Missing required business_id, min_visits_for_reward
	body := map[string]interface{}{"points_per_visit": 100}
	w := doRequest(r, http.MethodPost, "/api/v1/points/rules", token, body)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

// ── GET /redemptions ──────────────────────────────────────────────────────────

func TestGetRedemptions_Handler_Success(t *testing.T) {
	repo := new(MockPointRepository)
	guideID := uuid.New()

	repo.On("ListRedemptionsByGuide", mock.Anything, guideID, 1, 20).
		Return([]*models.Redemption{}, 0, nil)

	r := setupRouter(repo)
	token := makeToken(guideID, []string{"guide"})
	w := doRequest(r, http.MethodGet, "/api/v1/points/redemptions", token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(t, w)
	assert.True(t, resp.Success)
	repo.AssertExpectations(t)
}

// ── GET /redemptions/incoming ─────────────────────────────────────────────────

func TestGetIncomingRedemptions_Handler_MissingBusinessID(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	token := makeToken(uuid.New(), []string{"business_owner"})
	// No business_id query param → 400
	w := doRequest(r, http.MethodGet, "/api/v1/points/redemptions/incoming", token, nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetIncomingRedemptions_Handler_InvalidStatus(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	token := makeToken(uuid.New(), []string{"business_owner"})
	url := fmt.Sprintf("/api/v1/points/redemptions/incoming?business_id=%s&status=invalid", uuid.New())
	w := doRequest(r, http.MethodGet, url, token, nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetIncomingRedemptions_Handler_Success(t *testing.T) {
	repo := new(MockPointRepository)
	businessID := uuid.New()

	repo.On("ListRedemptionsByBusiness", mock.Anything, businessID, "", 1, 20).
		Return([]*models.Redemption{}, 0, nil)

	r := setupRouter(repo)
	token := makeToken(uuid.New(), []string{"business_owner"})
	url := fmt.Sprintf("/api/v1/points/redemptions/incoming?business_id=%s", businessID)
	w := doRequest(r, http.MethodGet, url, token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(t, w)
	assert.True(t, resp.Success)
	repo.AssertExpectations(t)
}

// ── PUT /redemptions/:id/approve ──────────────────────────────────────────────

func TestApproveRedemption_Handler_NotFound(t *testing.T) {
	repo := new(MockPointRepository)
	repo.On("GetRedemptionByID", mock.Anything, mock.Anything).
		Return((*models.Redemption)(nil), repository.ErrRedemptionNotFound)

	r := setupRouter(repo)
	token := makeToken(uuid.New(), []string{"business_owner"})
	url := fmt.Sprintf("/api/v1/points/redemptions/%s/approve", uuid.New())
	w := doRequest(r, http.MethodPut, url, token, nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
	resp := decodeError(t, w)
	assert.Equal(t, models.ErrCodeRedemptionNotFound, resp.Error.Code)
}

func TestApproveRedemption_Handler_Success(t *testing.T) {
	repo := new(MockPointRepository)
	redemptionID := uuid.New()
	processedBy := uuid.New()

	red := &models.Redemption{
		ID:         redemptionID,
		GuideID:    uuid.New(),
		BusinessID: uuid.New(),
		PointsUsed: 200,
		Status:     models.RedemptionStatusPending,
	}
	repo.On("GetRedemptionByID", mock.Anything, redemptionID).Return(red, nil)
	repo.On("UpdateRedemptionStatus", mock.Anything, redemptionID,
		string(models.RedemptionStatusApproved), "", processedBy).Return(nil)

	r := setupRouter(repo)
	token := makeToken(processedBy, []string{"business_owner"})
	url := fmt.Sprintf("/api/v1/points/redemptions/%s/approve", redemptionID)
	w := doRequest(r, http.MethodPut, url, token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(t, w)
	assert.True(t, resp.Success)
	repo.AssertExpectations(t)
}

// ── PUT /redemptions/:id/reject ───────────────────────────────────────────────

func TestRejectRedemption_Handler_AlreadyClosed_Returns422(t *testing.T) {
	repo := new(MockPointRepository)
	redemptionID := uuid.New()

	red := &models.Redemption{
		ID:         redemptionID,
		GuideID:    uuid.New(),
		BusinessID: uuid.New(),
		PointsUsed: 100,
		Status:     models.RedemptionStatusApproved, // already processed
	}
	repo.On("GetRedemptionByID", mock.Anything, redemptionID).Return(red, nil)

	r := setupRouter(repo)
	token := makeToken(uuid.New(), []string{"business_owner"})
	url := fmt.Sprintf("/api/v1/points/redemptions/%s/reject", redemptionID)
	w := doRequest(r, http.MethodPut, url, token, nil)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	resp := decodeError(t, w)
	assert.Equal(t, models.ErrCodeRedemptionClosed, resp.Error.Code)
}

func TestRejectRedemption_Handler_InvalidUUID(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	token := makeToken(uuid.New(), []string{"business_owner"})
	w := doRequest(r, http.MethodPut, "/api/v1/points/redemptions/bad-id/reject", token, nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRejectRedemption_Handler_Success(t *testing.T) {
	repo := new(MockPointRepository)
	redemptionID := uuid.New()
	processedBy := uuid.New()
	guideID := uuid.New()
	businessID := uuid.New()

	red := &models.Redemption{
		ID:         redemptionID,
		GuideID:    guideID,
		BusinessID: businessID,
		PointsUsed: 150,
		Status:     models.RedemptionStatusPending,
	}
	repo.On("GetRedemptionByID", mock.Anything, redemptionID).Return(red, nil)
	repo.On("LockGuideBalance", mock.Anything, guideID).Return(nil)
	repo.On("UpdateRedemptionStatus", mock.Anything, redemptionID,
		string(models.RedemptionStatusRejected), "Stok habis", processedBy).Return(nil)
	repo.On("GetTotalBalance", mock.Anything, guideID).Return(int64(500), nil)
	repo.On("InsertTransaction", mock.Anything, mock.MatchedBy(func(tx *models.PointTransaction) bool {
		return tx.Points == 150 && tx.TransactionType == models.TransactionTypeAdjustment
	})).Return(nil)
	repo.On("RunInTransaction", mock.Anything, mock.Anything).Return(nil)

	r := setupRouter(repo)
	token := makeToken(processedBy, []string{"business_owner"})
	url := fmt.Sprintf("/api/v1/points/redemptions/%s/reject", redemptionID)
	body := map[string]interface{}{"notes": "Stok habis"}
	w := doRequest(r, http.MethodPut, url, token, body)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(t, w)
	assert.True(t, resp.Success)
	repo.AssertExpectations(t)
}

// ── Response format consistency ───────────────────────────────────────────────

func TestResponseFormat_Success_HasRequiredFields(t *testing.T) {
	repo := new(MockPointRepository)
	guideID := uuid.New()

	repo.On("GetTotalBalance", mock.Anything, guideID).Return(int64(0), nil)
	repo.On("GetBalanceBreakdown", mock.Anything, guideID).Return([]*models.BalanceByBusiness{}, nil)

	r := setupRouter(repo)
	token := makeToken(guideID, []string{"guide"})
	w := doRequest(r, http.MethodGet, "/api/v1/points/balance", token, nil)

	require.Equal(t, http.StatusOK, w.Code)

	var raw map[string]interface{}
	require.NoError(t, json.NewDecoder(w.Body).Decode(&raw))

	assert.Contains(t, raw, "success")
	assert.Contains(t, raw, "message")
	assert.Contains(t, raw, "data")
	assert.Contains(t, raw, "meta")

	meta, ok := raw["meta"].(map[string]interface{})
	require.True(t, ok)
	assert.Contains(t, meta, "timestamp")
	assert.Equal(t, "v1", meta["version"])
}

func TestResponseFormat_Error_HasRequiredFields(t *testing.T) {
	r := setupRouter(new(MockPointRepository))
	// No token → 401 error response
	w := doRequest(r, http.MethodGet, "/api/v1/points/balance", "", nil)

	require.Equal(t, http.StatusUnauthorized, w.Code)

	var raw map[string]interface{}
	require.NoError(t, json.NewDecoder(w.Body).Decode(&raw))

	assert.Contains(t, raw, "success")
	assert.Contains(t, raw, "message")
	assert.Contains(t, raw, "error")
	assert.Contains(t, raw, "meta")

	errField, ok := raw["error"].(map[string]interface{})
	require.True(t, ok)
	assert.Contains(t, errField, "code")
	assert.Contains(t, errField, "details")
}
