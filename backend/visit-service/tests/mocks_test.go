// Package tests provides shared test infrastructure for the Visit Service.
package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/maimelali/visit-service/internal/handler"
	"github.com/maimelali/visit-service/internal/middleware"
	"github.com/maimelali/visit-service/internal/models"
	"github.com/maimelali/visit-service/internal/repository"
	"github.com/maimelali/visit-service/internal/service"
	"github.com/maimelali/visit-service/internal/utils"
)

const testJWTSecret = "test-secret-key-for-visit-tests-32ch"
const testQRBaseURL = "https://maimelali.com/scan"

// ── Compile-time interface checks ────────────────────────────────────────────

var _ repository.QRRepository    = (*MockQRRepository)(nil)
var _ repository.VisitRepository = (*MockVisitRepository)(nil)
var _ service.BusinessClient     = (*MockBusinessClient)(nil)
var _ service.PointClient        = (*MockPointClient)(nil)

// ── MockQRRepository ─────────────────────────────────────────────────────────

// MockQRRepository is a testify mock for repository.QRRepository.
type MockQRRepository struct{ mock.Mock }

func (m *MockQRRepository) Create(ctx context.Context, qr *models.QRCode) error {
	return m.Called(ctx, qr).Error(0)
}
func (m *MockQRRepository) GetByCode(ctx context.Context, code string) (*models.QRCode, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.QRCode), args.Error(1)
}
func (m *MockQRRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.QRCode, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.QRCode), args.Error(1)
}
func (m *MockQRRepository) ListByBusiness(ctx context.Context, businessID uuid.UUID) ([]*models.QRCode, error) {
	args := m.Called(ctx, businessID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.QRCode), args.Error(1)
}
func (m *MockQRRepository) Deactivate(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}
func (m *MockQRRepository) IncrementScanCount(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}

// ── MockVisitRepository ──────────────────────────────────────────────────────

// MockVisitRepository is a testify mock for repository.VisitRepository.
type MockVisitRepository struct{ mock.Mock }

func (m *MockVisitRepository) Create(ctx context.Context, v *models.Visit) error {
	return m.Called(ctx, v).Error(0)
}
func (m *MockVisitRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Visit, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Visit), args.Error(1)
}
func (m *MockVisitRepository) HasRecentScan(ctx context.Context, guideID, qrID uuid.UUID, within time.Duration) (bool, error) {
	args := m.Called(ctx, guideID, qrID, within)
	return args.Bool(0), args.Error(1)
}
func (m *MockVisitRepository) IsGuideActive(ctx context.Context, guideID, businessID uuid.UUID) (bool, error) {
	args := m.Called(ctx, guideID, businessID)
	return args.Bool(0), args.Error(1)
}
func (m *MockVisitRepository) ListByGuide(ctx context.Context, guideID uuid.UUID, page, perPage int) ([]*models.Visit, int, error) {
	args := m.Called(ctx, guideID, page, perPage)
	if args.Get(0) == nil {
		return nil, args.Int(1), args.Error(2)
	}
	return args.Get(0).([]*models.Visit), args.Int(1), args.Error(2)
}
func (m *MockVisitRepository) ListByBusiness(ctx context.Context, businessID uuid.UUID, page, perPage int) ([]*models.Visit, int, error) {
	args := m.Called(ctx, businessID, page, perPage)
	if args.Get(0) == nil {
		return nil, args.Int(1), args.Error(2)
	}
	return args.Get(0).([]*models.Visit), args.Int(1), args.Error(2)
}
func (m *MockVisitRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.VisitStatus, confirmedBy uuid.UUID) error {
	return m.Called(ctx, id, status, confirmedBy).Error(0)
}
func (m *MockVisitRepository) GetGuideStats(ctx context.Context, guideID uuid.UUID) (*models.GuideStatsResponse, error) {
	args := m.Called(ctx, guideID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.GuideStatsResponse), args.Error(1)
}
func (m *MockVisitRepository) GetBusinessStats(ctx context.Context, businessID uuid.UUID) (*models.BusinessStatsResponse, error) {
	args := m.Called(ctx, businessID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.BusinessStatsResponse), args.Error(1)
}
func (m *MockVisitRepository) IncrementGuideTotalVisits(ctx context.Context, guideID, businessID uuid.UUID) error {
	return m.Called(ctx, guideID, businessID).Error(0)
}

// ── MockBusinessClient ───────────────────────────────────────────────────────

// MockBusinessClient is a testify mock for service.BusinessClient.
type MockBusinessClient struct{ mock.Mock }

func (m *MockBusinessClient) GetBusiness(ctx context.Context, businessID uuid.UUID) (*models.BusinessSummary, error) {
	args := m.Called(ctx, businessID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.BusinessSummary), args.Error(1)
}
func (m *MockBusinessClient) IsBusinessOwner(ctx context.Context, businessID, callerID uuid.UUID) (bool, error) {
	args := m.Called(ctx, businessID, callerID)
	return args.Bool(0), args.Error(1)
}

// ── MockPointClient ──────────────────────────────────────────────────────────

// MockPointClient is a testify mock for service.PointClient.
type MockPointClient struct{ mock.Mock }

func (m *MockPointClient) EarnPoints(ctx context.Context, req service.EarnPointsRequest) (int, error) {
	args := m.Called(ctx, req)
	return args.Int(0), args.Error(1)
}

// ── Fixture helpers ──────────────────────────────────────────────────────────

// makeActiveQR builds a valid, active, non-expired QRCode fixture.
func makeActiveQR(businessID uuid.UUID) *models.QRCode {
	return &models.QRCode{
		ID:         uuid.New(),
		BusinessID: businessID,
		Code:       "mai-testCode1234",
		IsActive:   true,
		ExpiresAt:  nil,
		ScanCount:  0,
		CreatedBy:  uuid.New(),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}

// makeBizSummary builds a BusinessSummary fixture.
func makeBizSummary(bizID uuid.UUID) *models.BusinessSummary {
	return &models.BusinessSummary{
		ID:       bizID,
		Name:     "Spa Seminyak Bali",
		Category: "spa",
		City:     "Seminyak",
	}
}

// ── HTTP test helpers ────────────────────────────────────────────────────────

// makeToken generates a signed HS256 JWT for testing.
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
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := tok.SignedString([]byte(testJWTSecret))
	return signed
}

// makeExpiredToken generates an already-expired JWT for testing.
func makeExpiredToken(userID uuid.UUID) string {
	claims := utils.JWTClaims{
		UserID: userID.String(),
		Email:  "test@example.com",
		Roles:  []string{"guide"},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := tok.SignedString([]byte(testJWTSecret))
	return signed
}

// setupRouter builds a test Gin engine wired with mock dependencies.
func setupRouter(qrRepo *MockQRRepository, visitRepo *MockVisitRepository, bizClient *MockBusinessClient, pointClient *MockPointClient) *gin.Engine {
	gin.SetMode(gin.TestMode)
	logger := slog.Default()
	jm := utils.NewJWTManager(testJWTSecret, time.Hour)

	qrSvc    := service.NewQRService(qrRepo, bizClient, testQRBaseURL, logger)
	visitSvc := service.NewVisitService(visitRepo, qrRepo, bizClient, pointClient, logger)

	qrH    := handler.NewQRHandler(qrSvc, logger)
	visitH := handler.NewVisitHandler(visitSvc, logger)

	auth            := middleware.AuthMiddleware(jm)
	requireGuide    := middleware.RequireRole("guide")
	requireBusiness := middleware.RequireRole("business_owner")

	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/api/v1/health", visitH.HealthCheck)

	v1 := r.Group("/api/v1", auth)
	{
		qr := v1.Group("/qr")
		{
			qr.GET("/scan/:code",             requireGuide,    qrH.ValidateQR)
			qr.GET("/:business_id",           requireBusiness, qrH.GetQRsByBusiness)
			qr.POST("/generate/:business_id", requireBusiness, qrH.GenerateQR)
			qr.PUT("/:qr_id/deactivate",      requireBusiness, qrH.DeactivateQR)
		}
		visits := v1.Group("/visits")
		{
			visits.POST("/scan",                 requireGuide,    visitH.ScanQR)
			visits.GET("",                       requireGuide,    visitH.GetGuideVisits)
			visits.GET("/stats",                 requireGuide,    visitH.GetGuideStats)
			visits.GET("/business/:business_id", requireBusiness, visitH.GetBusinessVisits)
			visits.PUT("/:id/confirm",           requireBusiness, visitH.ConfirmVisit)
			visits.PUT("/:id/reject",            requireBusiness, visitH.RejectVisit)
			visits.GET("/stats/:business_id",    requireBusiness, visitH.GetBusinessStats)
		}
	}
	return r
}

// doRequest fires a test HTTP request and returns the recorder.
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

// decodeSuccess unmarshals the response as models.APIResponse.
func decodeSuccess(w *httptest.ResponseRecorder) models.APIResponse {
	var resp models.APIResponse
	_ = json.NewDecoder(w.Body).Decode(&resp)
	return resp
}

// decodeError unmarshals the response as models.APIError.
func decodeError(w *httptest.ResponseRecorder) models.APIError {
	var resp models.APIError
	_ = json.NewDecoder(w.Body).Decode(&resp)
	return resp
}
