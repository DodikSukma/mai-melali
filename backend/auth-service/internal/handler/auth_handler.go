// Package handler contains the HTTP request handlers for the auth service.
// Handlers are thin: they parse and validate HTTP input, call the service layer,
// then format and return the response. No business logic lives here.
package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/maimelali/auth-service/internal/middleware"
	"github.com/maimelali/auth-service/internal/models"
	"github.com/maimelali/auth-service/internal/service"
)

// AuthHandler holds the service dependency for all auth HTTP handlers.
type AuthHandler struct {
	svc    *service.AuthService
	logger *slog.Logger
}

// NewAuthHandler constructs an AuthHandler with its service injected.
func NewAuthHandler(svc *service.AuthService, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{svc: svc, logger: logger}
}

// Register handles POST /api/v1/auth/register
// Creates a new user account and returns auth tokens.
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if !h.bindJSON(c, &req) {
		return
	}

	resp, err := h.svc.Register(c.Request.Context(), &req)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccess("Registrasi berhasil! Selamat datang di MaiMelali.", resp))
}

// Login handles POST /api/v1/auth/login
// Authenticates credentials and returns JWT access + refresh tokens.
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if !h.bindJSON(c, &req) {
		return
	}

	ipAddress := c.ClientIP()
	userAgent := c.Request.UserAgent()

	resp, err := h.svc.Login(c.Request.Context(), &req, ipAddress, userAgent)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.NewSuccess("Login berhasil.", resp))
}

// Logout handles POST /api/v1/auth/logout
// Revokes the provided refresh token, ending the session.
func (h *AuthHandler) Logout(c *gin.Context) {
	var req models.RefreshRequest
	if !h.bindJSON(c, &req) {
		return
	}

	if err := h.svc.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.NewSuccess("Logout berhasil.", nil))
}

// RefreshToken handles POST /api/v1/auth/refresh
// Issues a new access + refresh token pair, revoking the old refresh token.
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req models.RefreshRequest
	if !h.bindJSON(c, &req) {
		return
	}

	ipAddress := c.ClientIP()
	userAgent := c.Request.UserAgent()

	resp, err := h.svc.RefreshToken(c.Request.Context(), req.RefreshToken, ipAddress, userAgent)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.NewSuccess("Token berhasil diperbarui.", resp))
}

// GetMe handles GET /api/v1/auth/me (protected)
// Returns the authenticated user's profile.
func (h *AuthHandler) GetMe(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)

	profile, err := h.svc.GetProfile(c.Request.Context(), userID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.NewSuccess("Profil berhasil diambil.", profile))
}

// UpdateMe handles PUT /api/v1/auth/me (protected)
// Updates the authenticated user's profile fields.
func (h *AuthHandler) UpdateMe(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)

	var req models.UpdateProfileRequest
	if !h.bindJSON(c, &req) {
		return
	}

	profile, err := h.svc.UpdateProfile(c.Request.Context(), userID, &req)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.NewSuccess("Profil berhasil diperbarui.", profile))
}

// ChangePassword handles POST /api/v1/auth/change-password (protected)
// Verifies the current password and sets a new one, then revokes all sessions.
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)

	var req models.ChangePasswordRequest
	if !h.bindJSON(c, &req) {
		return
	}

	if err := h.svc.ChangePassword(c.Request.Context(), userID, &req); err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.NewSuccess(
		"Password berhasil diubah. Silakan login kembali di semua perangkat.",
		nil,
	))
}

// HealthCheck handles GET /api/v1/health
// Returns service status and version. Does not require authentication.
func (h *AuthHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, models.NewSuccess("Auth service berjalan normal.", gin.H{
		"service": "maimelali-auth",
		"status":  "ok",
	}))
}

// ── Private helpers ────────────────────────────────────────────────────────

// bindJSON deserialises the request body into dst and handles validation errors.
// Returns false and writes the error response if binding fails; true on success.
func (h *AuthHandler) bindJSON(c *gin.Context, dst interface{}) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		fields := parseValidationErrors(err)
		if len(fields) > 0 {
			c.JSON(http.StatusUnprocessableEntity, models.NewValidationError(fields))
		} else {
			c.JSON(http.StatusBadRequest, models.NewError(
				"Format request tidak valid. Pastikan Content-Type: application/json.",
				models.ErrCodeValidation,
			))
		}
		return false
	}
	return true
}

// handleServiceError maps service layer errors to appropriate HTTP status codes
// and standard error response envelopes.
func (h *AuthHandler) handleServiceError(c *gin.Context, err error) {
	if se, ok := service.IsServiceError(err); ok {
		status := serviceErrorToHTTPStatus(se.Code)
		c.JSON(status, models.NewError(se.Message, se.Code))
		return
	}

	// Unexpected internal error — log it but don't expose internals
	h.logger.ErrorContext(c.Request.Context(), "internal server error",
		slog.String("error", err.Error()),
		slog.String("path", c.Request.URL.Path),
	)
	c.JSON(http.StatusInternalServerError, models.NewError(
		"Terjadi kesalahan internal. Tim kami sudah diberitahu. Coba lagi dalam beberapa saat.",
		models.ErrCodeInternalServer,
	))
}

// serviceErrorToHTTPStatus maps error codes to HTTP status integers.
func serviceErrorToHTTPStatus(code string) int {
	switch code {
	case models.ErrCodeInvalidCredentials,
		models.ErrCodeTokenExpired,
		models.ErrCodeTokenInvalid,
		models.ErrCodeTokenRevoked,
		models.ErrCodeUnauthorised:
		return http.StatusUnauthorized
	case models.ErrCodeForbidden:
		return http.StatusForbidden
	case models.ErrCodeUserNotFound:
		return http.StatusNotFound
	case models.ErrCodeEmailTaken,
		models.ErrCodePhoneTaken,
		models.ErrCodeWeakPassword,
		models.ErrCodeValidation:
		return http.StatusUnprocessableEntity
	case models.ErrCodeInactiveAccount:
		return http.StatusForbidden
	case models.ErrCodeRateLimit:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}

// parseValidationErrors converts gin/validator binding errors into FieldError slices.
// Returns a populated slice for field-level validation failures,
// or nil for JSON syntax errors (handled as generic 400 by the caller).
func parseValidationErrors(err error) []models.FieldError {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return nil
	}
	fields := make([]models.FieldError, 0, len(ve))
	for _, fe := range ve {
		fields = append(fields, models.FieldError{
			Field:   strings.ToLower(fe.Field()),
			Message: validationMessage(fe.Tag(), fe.Param()),
		})
	}
	return fields
}

// validationMessage returns a human-readable Bahasa Indonesia message for a validator tag.
func validationMessage(tag, param string) string {
	switch tag {
	case "required":
		return "field ini wajib diisi"
	case "email":
		return "format email tidak valid"
	case "min":
		return "terlalu pendek (minimum " + param + " karakter)"
	case "max":
		return "terlalu panjang (maksimum " + param + " karakter)"
	case "oneof":
		return "nilai harus salah satu dari: " + strings.ReplaceAll(param, " ", ", ")
	case "url":
		return "format URL tidak valid"
	default:
		return "nilai tidak valid"
	}
}
