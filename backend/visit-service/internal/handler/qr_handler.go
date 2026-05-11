// Package handler provides Gin HTTP handlers for QR code endpoints.
package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maimelali/visit-service/internal/middleware"
	"github.com/maimelali/visit-service/internal/models"
	"github.com/maimelali/visit-service/internal/service"
)

// QRHandler holds dependencies for QR code HTTP handlers.
type QRHandler struct {
	svc    *service.QRService
	logger *slog.Logger
}

// NewQRHandler constructs a QRHandler.
func NewQRHandler(svc *service.QRService, logger *slog.Logger) *QRHandler {
	return &QRHandler{svc: svc, logger: logger}
}

// GenerateQR handles POST /api/v1/qr/generate/:business_id.
// Generates a new QR code for a business. Requires role: business_owner.
func (h *QRHandler) GenerateQR(c *gin.Context) {
	businessID, err := parseUUID(c.Param("business_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Error: models.ErrorBody{Code: models.ErrCodeValidation, Message: "business_id tidak valid"},
		})
		return
	}

	var req models.GenerateQRRequest
	if err := c.ShouldBindJSON(&req); err != nil && err.Error() != "EOF" {
		c.JSON(http.StatusUnprocessableEntity, models.APIError{
			Error: models.ErrorBody{Code: models.ErrCodeValidation, Message: "Request tidak valid"},
		})
		return
	}

	claims := middleware.MustClaims(c)
	callerID, _ := uuid.Parse(claims.UserID)

	result, svcErr := h.svc.GenerateQR(c.Request.Context(), businessID, callerID, req.ExpiresAt)
	if svcErr != nil {
		if se, ok := service.IsServiceError(svcErr); ok {
			c.JSON(serviceErrorToStatus(se.Code), models.APIError{
				Error: models.ErrorBody{Code: se.Code, Message: se.Message},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.APIError{
			Error: models.ErrorBody{Code: models.ErrCodeInternal, Message: "Terjadi kesalahan server"},
		})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "QR Code berhasil dibuat",
		Data:    result,
	})
}

// GetQRsByBusiness handles GET /api/v1/qr/:business_id.
// Returns all QR codes for a business. Requires role: business_owner.
func (h *QRHandler) GetQRsByBusiness(c *gin.Context) {
	businessID, err := parseUUID(c.Param("business_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Error: models.ErrorBody{Code: models.ErrCodeValidation, Message: "business_id tidak valid"},
		})
		return
	}

	claims := middleware.MustClaims(c)
	callerID, _ := uuid.Parse(claims.UserID)

	list, svcErr := h.svc.GetQRsByBusiness(c.Request.Context(), businessID, callerID)
	if svcErr != nil {
		if se, ok := service.IsServiceError(svcErr); ok {
			c.JSON(serviceErrorToStatus(se.Code), models.APIError{
				Error: models.ErrorBody{Code: se.Code, Message: se.Message},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.APIError{
			Error: models.ErrorBody{Code: models.ErrCodeInternal, Message: "Terjadi kesalahan server"},
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Daftar QR code",
		Data:    list,
	})
}

// DeactivateQR handles PUT /api/v1/qr/:qr_id/deactivate.
// Deactivates a QR code. Requires role: business_owner.
func (h *QRHandler) DeactivateQR(c *gin.Context) {
	qrID, err := parseUUID(c.Param("qr_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Error: models.ErrorBody{Code: models.ErrCodeValidation, Message: "qr_id tidak valid"},
		})
		return
	}

	claims := middleware.MustClaims(c)
	callerID, _ := uuid.Parse(claims.UserID)

	if svcErr := h.svc.DeactivateQR(c.Request.Context(), qrID, callerID); svcErr != nil {
		if se, ok := service.IsServiceError(svcErr); ok {
			c.JSON(serviceErrorToStatus(se.Code), models.APIError{
				Error: models.ErrorBody{Code: se.Code, Message: se.Message},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.APIError{
			Error: models.ErrorBody{Code: models.ErrCodeInternal, Message: "Terjadi kesalahan server"},
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "QR Code berhasil dinonaktifkan",
		Data:    gin.H{"message": "QR Code berhasil dinonaktifkan"},
	})
}

// ValidateQR handles GET /api/v1/qr/scan/:code.
// Validates a QR code and returns business info. Requires role: guide.
func (h *QRHandler) ValidateQR(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, models.APIError{
			Error: models.ErrorBody{Code: models.ErrCodeValidation, Message: "QR code tidak boleh kosong"},
		})
		return
	}

	result, svcErr := h.svc.ValidateQR(c.Request.Context(), code)
	if svcErr != nil {
		if se, ok := service.IsServiceError(svcErr); ok {
			c.JSON(serviceErrorToStatus(se.Code), models.APIError{
				Error: models.ErrorBody{Code: se.Code, Message: se.Message},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.APIError{
			Error: models.ErrorBody{Code: models.ErrCodeInternal, Message: "Terjadi kesalahan server"},
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "QR code valid",
		Data:    result,
	})
}

// parseUUID parses a UUID string and returns an error if invalid.
func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

// serviceErrorToStatus maps a ServiceError code to an HTTP status code.
func serviceErrorToStatus(code string) int {
	switch code {
	case models.ErrCodeForbidden, models.ErrCodeQRNotOwner, models.ErrCodeVisitNotOwner:
		return http.StatusForbidden
	case models.ErrCodeQRNotFound, models.ErrCodeVisitNotFound:
		return http.StatusNotFound
	case models.ErrCodeQRInactive, models.ErrCodeQRExpired,
		models.ErrCodeDuplicateScan, models.ErrCodeGuideNotRegistered,
		models.ErrCodeVisitAlreadyClosed, models.ErrCodeValidation:
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}
