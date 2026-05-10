// Package tests — integration tests for HTTP handlers using net/http/httptest.
// These tests exercise the full handler → service → mock-repo call chain.
package tests

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/maimelali/auth-service/internal/handler"
	"github.com/maimelali/auth-service/internal/middleware"
	"github.com/maimelali/auth-service/internal/models"
	"github.com/maimelali/auth-service/internal/repository"
	"github.com/maimelali/auth-service/internal/service"
	"github.com/maimelali/auth-service/internal/utils"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// newTestRouter builds a Gin router wired with a mock repository for handler tests.
func newTestRouter(t *testing.T) (*gin.Engine, *MockAuthRepository) {
	t.Helper()
	mockRepo := new(MockAuthRepository)
	jwtManager := utils.NewJWTManager("test-secret-key-min-32-chars-long-ok", 15*time.Minute, 7*24*time.Hour)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	svc := service.NewAuthService(mockRepo, jwtManager, logger)
	h := handler.NewAuthHandler(svc, logger)

	router := gin.New()
	router.Use(gin.Recovery())

	v1 := router.Group("/api/v1/auth")
	v1.POST("/register", h.Register)
	v1.POST("/login", h.Login)
	v1.POST("/logout", h.Logout)
	v1.POST("/refresh", h.RefreshToken)

	protected := v1.Group("", middleware.AuthMiddleware(jwtManager))
	protected.GET("/me", h.GetMe)
	protected.PUT("/me", h.UpdateMe)
	protected.POST("/change-password", h.ChangePassword)

	router.GET("/api/v1/health", h.HealthCheck)

	return router, mockRepo
}

// postJSON performs a POST request with a JSON body and returns the recorder.
func postJSON(t *testing.T, router *gin.Engine, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	return rr
}

// getWithAuth performs a GET request with a Bearer token.
func getWithAuth(t *testing.T, router *gin.Engine, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, path, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	return rr
}

// parseResponse unmarshals the response body into a map.
func parseResponse(t *testing.T, rr *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var result map[string]interface{}
	err := json.Unmarshal(rr.Body.Bytes(), &result)
	require.NoError(t, err)
	return result
}

// ── Health check ──────────────────────────────────────────────────────────

func TestHealthCheck(t *testing.T) {
	router, _ := newTestRouter(t)
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	resp := parseResponse(t, rr)
	assert.Equal(t, true, resp["success"])
}

// ── Register ──────────────────────────────────────────────────────────────

func TestHandler_Register_Success(t *testing.T) {
	router, mockRepo := newTestRouter(t)
	ctx := mock.Anything

	mockRepo.On("FindUserByEmail", ctx, "wayan@test.com").Return(nil, repository.ErrUserNotFound)
	mockRepo.On("CreateUser", ctx, mock.Anything).Return(nil)
	mockRepo.On("AssignRole", ctx, mock.Anything, models.RoleGuide).Return(nil)
	mockRepo.On("GetUserRoles", ctx, mock.Anything).Return([]string{models.RoleGuide}, nil)
	mockRepo.On("SaveRefreshToken", ctx, mock.Anything).Return(nil)

	rr := postJSON(t, router, "/api/v1/auth/register", map[string]string{
		"full_name": "Wayan Surya",
		"email":     "wayan@test.com",
		"password":  "Password1!",
		"phone":     "+6281234567890",
		"role":      "guide",
	})

	assert.Equal(t, http.StatusCreated, rr.Code)
	resp := parseResponse(t, rr)
	assert.Equal(t, true, resp["success"])
	data := resp["data"].(map[string]interface{})
	assert.NotEmpty(t, data["access_token"])
	assert.NotEmpty(t, data["refresh_token"])
}

func TestHandler_Register_MissingFields(t *testing.T) {
	router, _ := newTestRouter(t)

	// Missing required fields
	rr := postJSON(t, router, "/api/v1/auth/register", map[string]string{
		"email": "incomplete@test.com",
	})

	assert.Equal(t, http.StatusUnprocessableEntity, rr.Code)
	resp := parseResponse(t, rr)
	assert.Equal(t, false, resp["success"])
}

func TestHandler_Register_DuplicateEmail(t *testing.T) {
	router, mockRepo := newTestRouter(t)
	existing := activeUser(t)

	mockRepo.On("FindUserByEmail", mock.Anything, "wayan@test.com").Return(existing, nil)

	rr := postJSON(t, router, "/api/v1/auth/register", map[string]string{
		"full_name": "Wayan Surya",
		"email":     "wayan@test.com",
		"password":  "Password1!",
		"phone":     "+6281234567890",
		"role":      "guide",
	})

	assert.Equal(t, http.StatusUnprocessableEntity, rr.Code)
	resp := parseResponse(t, rr)
	assert.Equal(t, false, resp["success"])
}

// ── Login ─────────────────────────────────────────────────────────────────

func TestHandler_Login_Success(t *testing.T) {
	router, mockRepo := newTestRouter(t)
	user := activeUser(t)

	mockRepo.On("FindUserByEmail", mock.Anything, user.Email).Return(user, nil)
	mockRepo.On("UpdateLastLogin", mock.Anything, user.ID).Return(nil)
	mockRepo.On("GetUserRoles", mock.Anything, user.ID).Return([]string{models.RoleGuide}, nil)
	mockRepo.On("SaveRefreshToken", mock.Anything, mock.Anything).Return(nil)

	rr := postJSON(t, router, "/api/v1/auth/login", map[string]string{
		"email":    user.Email,
		"password": "Password1!",
	})

	assert.Equal(t, http.StatusOK, rr.Code)
	resp := parseResponse(t, rr)
	assert.Equal(t, true, resp["success"])
	data := resp["data"].(map[string]interface{})
	assert.NotEmpty(t, data["access_token"])
}

func TestHandler_Login_WrongPassword(t *testing.T) {
	router, mockRepo := newTestRouter(t)
	user := activeUser(t)

	mockRepo.On("FindUserByEmail", mock.Anything, user.Email).Return(user, nil)

	rr := postJSON(t, router, "/api/v1/auth/login", map[string]string{
		"email":    user.Email,
		"password": "WrongPassword1!",
	})

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	resp := parseResponse(t, rr)
	assert.Equal(t, false, resp["success"])
}

func TestHandler_Login_MissingBody(t *testing.T) {
	router, _ := newTestRouter(t)

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

// ── Protected routes ──────────────────────────────────────────────────────

func TestHandler_GetMe_MissingAuthHeader(t *testing.T) {
	router, _ := newTestRouter(t)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

func TestHandler_GetMe_ExpiredToken(t *testing.T) {
	router, _ := newTestRouter(t)

	// Build a manager with 0 expiry to get an already-expired token
	expiredManager := utils.NewJWTManager("test-secret-key-min-32-chars-long-ok", -time.Second, time.Hour)
	expiredToken, err := expiredManager.GenerateAccessToken(uuid.New(), "test@test.com", []string{"guide"})
	require.NoError(t, err)

	rr := getWithAuth(t, router, "/api/v1/auth/me", expiredToken)
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	resp := parseResponse(t, rr)
	assert.Equal(t, false, resp["success"])
}

func TestHandler_GetMe_ValidToken(t *testing.T) {
	router, mockRepo := newTestRouter(t)
	user := activeUser(t)

	// Issue a real valid token
	jwtManager := utils.NewJWTManager("test-secret-key-min-32-chars-long-ok", 15*time.Minute, 7*24*time.Hour)
	token, err := jwtManager.GenerateAccessToken(user.ID, user.Email, []string{models.RoleGuide})
	require.NoError(t, err)

	mockRepo.On("FindUserByID", mock.Anything, user.ID).Return(user, nil)
	mockRepo.On("GetUserRoles", mock.Anything, user.ID).Return([]string{models.RoleGuide}, nil)

	rr := getWithAuth(t, router, "/api/v1/auth/me", token)
	assert.Equal(t, http.StatusOK, rr.Code)
	resp := parseResponse(t, rr)
	assert.Equal(t, true, resp["success"])
}

func TestHandler_GetMe_InvalidTokenFormat(t *testing.T) {
	router, _ := newTestRouter(t)

	// Test malformed auth header
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "NotBearer token")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}
