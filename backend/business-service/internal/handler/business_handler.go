// Package handler — thin HTTP layer for the Business Service.
// Handlers parse and validate HTTP input, call the service, and return responses.
// Zero business logic lives here.
package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/maimelali/business-service/internal/middleware"
	"github.com/maimelali/business-service/internal/models"
	"github.com/maimelali/business-service/internal/service"
	"github.com/maimelali/business-service/internal/utils"
)

// BusinessHandler holds service dependencies for all business HTTP handlers.
type BusinessHandler struct {
	svc    *service.BusinessService
	logger *slog.Logger
}

// NewBusinessHandler constructs a BusinessHandler with its service injected.
func NewBusinessHandler(svc *service.BusinessService, logger *slog.Logger) *BusinessHandler {
	return &BusinessHandler{svc: svc, logger: logger}
}

// ── Health ────────────────────────────────────────────────────────────────────

// HealthCheck handles GET /api/v1/health
func (h *BusinessHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, models.NewSuccess("Business service berjalan normal.", gin.H{
		"service": "maimelali-business",
		"status":  "ok",
	}))
}

// ── Business CRUD ─────────────────────────────────────────────────────────────

// CreateBusiness handles POST /api/v1/businesses
func (h *BusinessHandler) CreateBusiness(c *gin.Context) {
	ownerID := middleware.GetUserIDFromContext(c)

	var req models.CreateBusinessRequest
	if !bindJSON(c, &req) {
		return
	}

	b, err := h.svc.CreateBusiness(c.Request.Context(), &req, ownerID)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusCreated, models.NewSuccess("Usaha berhasil didaftarkan.", b))
}

// GetBusinesses handles GET /api/v1/businesses
func (h *BusinessHandler) GetBusinesses(c *gin.Context) {
	category := strings.ToLower(c.DefaultQuery("category", ""))
	page, perPage := parsePagination(c)

	resp, err := h.svc.GetBusinesses(c.Request.Context(), category, page, perPage)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil daftar usaha.", resp))
}

// GetBusinessByID handles GET /api/v1/businesses/:id
func (h *BusinessHandler) GetBusinessByID(c *gin.Context) {
	id, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}

	b, err := h.svc.GetBusinessByID(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil detail usaha.", b))
}

// GetMyBusinesses handles GET /api/v1/businesses/my
func (h *BusinessHandler) GetMyBusinesses(c *gin.Context) {
	ownerID := middleware.GetUserIDFromContext(c)
	page, perPage := parsePagination(c)

	resp, err := h.svc.GetMyBusinesses(c.Request.Context(), ownerID, page, perPage)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil usaha milikmu.", resp))
}

// UpdateBusiness handles PUT /api/v1/businesses/:id
func (h *BusinessHandler) UpdateBusiness(c *gin.Context) {
	callerID := middleware.GetUserIDFromContext(c)
	id, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}

	var req models.UpdateBusinessRequest
	if !bindJSON(c, &req) {
		return
	}

	b, err := h.svc.UpdateBusiness(c.Request.Context(), id, &req, callerID)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Usaha berhasil diperbarui.", b))
}

// DeleteBusiness handles DELETE /api/v1/businesses/:id
func (h *BusinessHandler) DeleteBusiness(c *gin.Context) {
	callerID := middleware.GetUserIDFromContext(c)
	id, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}

	if err := h.svc.DeleteBusiness(c.Request.Context(), id, callerID); err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Usaha berhasil dinonaktifkan.", nil))
}

// ── Guide management ──────────────────────────────────────────────────────────

// InviteGuide handles POST /api/v1/businesses/:id/invite
func (h *BusinessHandler) InviteGuide(c *gin.Context) {
	callerID := middleware.GetUserIDFromContext(c)
	businessID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}

	var req models.InviteGuideRequest
	if !bindJSON(c, &req) {
		return
	}

	link, err := h.svc.InviteGuide(c.Request.Context(), businessID, req.GuideID, callerID)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusCreated, models.NewSuccess("Guide berhasil diundang. Menunggu konfirmasi.", link))
}

// GetGuides handles GET /api/v1/businesses/:id/guides
func (h *BusinessHandler) GetGuides(c *gin.Context) {
	callerID := middleware.GetUserIDFromContext(c)
	businessID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}
	page, perPage := parsePagination(c)

	resp, err := h.svc.ListGuidesByBusiness(c.Request.Context(), businessID, callerID, page, perPage)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil daftar guide.", resp))
}

// UpdateGuideStatus handles PUT /api/v1/businesses/:id/guides/:guide_id
func (h *BusinessHandler) UpdateGuideStatus(c *gin.Context) {
	callerID := middleware.GetUserIDFromContext(c)
	businessID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}
	guideID, err := parseUUID(c.Param("guide_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID guide tidak valid.", models.ErrCodeValidation))
		return
	}

	var req models.UpdateLinkStatusRequest
	if !bindJSON(c, &req) {
		return
	}
	if !utils.IsValidLinkStatus(req.Status) {
		c.JSON(http.StatusUnprocessableEntity, models.NewError(
			"Status tidak valid. Gunakan: pending, active, inactive.",
			models.ErrCodeValidation,
		))
		return
	}

	link, err := h.svc.UpdateGuideStatus(c.Request.Context(), businessID, guideID, models.LinkStatus(req.Status), callerID)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Status guide berhasil diperbarui.", link))
}

// GetMyBusinessesGuide handles GET /api/v1/guides/my-businesses
func (h *BusinessHandler) GetMyBusinessesGuide(c *gin.Context) {
	guideID := middleware.GetUserIDFromContext(c)
	page, perPage := parsePagination(c)

	resp, err := h.svc.ListMyBusinesses(c.Request.Context(), guideID, page, perPage)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil daftar usaha yang kamu ikuti.", resp))
}

// JoinBusiness handles POST /api/v1/guides/join/:business_id
func (h *BusinessHandler) JoinBusiness(c *gin.Context) {
	guideID := middleware.GetUserIDFromContext(c)
	businessID, err := parseUUID(c.Param("business_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}

	link, err := h.svc.JoinBusiness(c.Request.Context(), businessID, guideID)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusCreated, models.NewSuccess("Permintaan bergabung berhasil dikirim. Menunggu persetujuan pemilik usaha.", link))
}

// ── Private helpers ────────────────────────────────────────────────────────────

// bindJSON deserialises the request body and handles validation errors uniformly.
func bindJSON(c *gin.Context, dst interface{}) bool {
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

// handleServiceError maps service-layer errors to HTTP status codes.
func handleServiceError(c *gin.Context, err error, logger *slog.Logger) {
	if se, ok := service.IsServiceError(err); ok {
		c.JSON(serviceErrorToStatus(se.Code), models.NewError(se.Message, se.Code))
		return
	}
	logger.ErrorContext(c.Request.Context(), "internal server error",
		slog.String("error", err.Error()),
		slog.String("path", c.Request.URL.Path),
	)
	c.JSON(http.StatusInternalServerError, models.NewError(
		"Terjadi kesalahan internal. Tim kami sudah diberitahu.",
		models.ErrCodeInternalServer,
	))
}

// serviceErrorToStatus maps business-service error codes to HTTP status integers.
func serviceErrorToStatus(code string) int {
	switch code {
	case models.ErrCodeUnauthorised, models.ErrCodeTokenExpired, models.ErrCodeTokenInvalid:
		return http.StatusUnauthorized
	case models.ErrCodeForbidden, models.ErrCodeNotBusinessOwner:
		return http.StatusForbidden
	case models.ErrCodeBusinessNotFound, models.ErrCodeRewardNotFound,
		models.ErrCodeOfferNotFound, models.ErrCodeLinkNotFound, models.ErrCodeNotFound:
		return http.StatusNotFound
	case models.ErrCodeGuideAlreadyLinked, models.ErrCodeSelfInvite,
		models.ErrCodeAlreadyPending, models.ErrCodeInvalidDateRange,
		models.ErrCodeOfferFull, models.ErrCodeInvalidOfferType,
		models.ErrCodeMissingTarget, models.ErrCodeValidation:
		return http.StatusUnprocessableEntity
	case models.ErrCodeRateLimit:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}

// parseValidationErrors converts gin/validator binding errors into FieldError slices.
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

func validationMessage(tag, param string) string {
	switch tag {
	case "required":
		return "field ini wajib diisi"
	case "min":
		return "nilai terlalu kecil (minimum " + param + ")"
	case "max":
		return "nilai terlalu panjang (maksimum " + param + " karakter)"
	case "email":
		return "harus berupa alamat email yang valid"
	case "uuid4":
		return "harus berupa UUID v4 yang valid"
	default:
		return "nilai tidak valid"
	}
}

func parsePagination(c *gin.Context) (page, perPage int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ = strconv.Atoi(c.DefaultQuery("per_page", "10"))
	return utils.Clamp(page, 1, 10000), utils.Clamp(perPage, 1, 100)
}

func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}
