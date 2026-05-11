// Package handler provides Gin HTTP handlers for visit endpoints.
package handler

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maimelali/visit-service/internal/middleware"
	"github.com/maimelali/visit-service/internal/models"
	"github.com/maimelali/visit-service/internal/service"
)

// VisitHandler holds dependencies for visit HTTP handlers.
type VisitHandler struct {
	svc    *service.VisitService
	logger *slog.Logger
}

// NewVisitHandler constructs a VisitHandler.
func NewVisitHandler(svc *service.VisitService, logger *slog.Logger) *VisitHandler {
	return &VisitHandler{svc: svc, logger: logger}
}

// HealthCheck handles GET /api/v1/health. No authentication required.
func (h *VisitHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Visit service berjalan normal.",
		Data:    gin.H{"service": "maimelali-visit", "status": "ok"},
		Meta:    gin.H{"timestamp": c.Request.Context().Value("now"), "version": "v1"},
	})
}

// ScanQR handles POST /api/v1/visits/scan.
// Records a visit from a guide QR scan. Requires role: guide.
func (h *VisitHandler) ScanQR(c *gin.Context) {
	var req models.ScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, models.APIError{
			Error: models.ErrorBody{Code: models.ErrCodeValidation, Message: "Request tidak valid: " + err.Error()},
		})
		return
	}

	claims := middleware.MustClaims(c)
	guideID, _ := uuid.Parse(claims.UserID)

	ipAddress := c.ClientIP()
	deviceInfo := c.GetHeader("User-Agent")

	result, svcErr := h.svc.ScanQR(c.Request.Context(), guideID, &req, ipAddress, deviceInfo)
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
		Message: "Kunjungan berhasil dicatat!",
		Data:    result,
	})
}

// GetGuideVisits handles GET /api/v1/visits.
// Returns paginated visit history for the authenticated guide. Requires role: guide.
func (h *VisitHandler) GetGuideVisits(c *gin.Context) {
	claims := middleware.MustClaims(c)
	guideID, _ := uuid.Parse(claims.UserID)
	page, perPage := parsePagination(c)

	visits, total, svcErr := h.svc.ListGuideVisits(c.Request.Context(), guideID, page, perPage)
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
		Message: "Riwayat kunjungan",
		Data:    visits,
		Meta:    models.PaginationMeta{Page: page, PerPage: perPage, Total: total},
	})
}

// GetBusinessVisits handles GET /api/v1/visits/business/:business_id.
// Returns paginated visits for a business. Requires role: business_owner.
func (h *VisitHandler) GetBusinessVisits(c *gin.Context) {
	businessID, err := parseUUID(c.Param("business_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Error: models.ErrorBody{Code: models.ErrCodeValidation, Message: "business_id tidak valid"},
		})
		return
	}

	claims := middleware.MustClaims(c)
	callerID, _ := uuid.Parse(claims.UserID)
	page, perPage := parsePagination(c)

	visits, total, svcErr := h.svc.ListBusinessVisits(c.Request.Context(), businessID, callerID, page, perPage)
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
		Message: "Riwayat kunjungan bisnis",
		Data:    visits,
		Meta:    models.PaginationMeta{Page: page, PerPage: perPage, Total: total},
	})
}

// ConfirmVisit handles PUT /api/v1/visits/:id/confirm.
// Manually confirms a pending visit. Requires role: business_owner.
func (h *VisitHandler) ConfirmVisit(c *gin.Context) {
	visitID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Error: models.ErrorBody{Code: models.ErrCodeValidation, Message: "visit_id tidak valid"},
		})
		return
	}

	claims := middleware.MustClaims(c)
	callerID, _ := uuid.Parse(claims.UserID)

	v, svcErr := h.svc.ConfirmVisit(c.Request.Context(), visitID, callerID)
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
		Message: "Kunjungan berhasil dikonfirmasi",
		Data:    v,
	})
}

// RejectVisit handles PUT /api/v1/visits/:id/reject.
// Rejects a pending visit. Requires role: business_owner.
func (h *VisitHandler) RejectVisit(c *gin.Context) {
	visitID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Error: models.ErrorBody{Code: models.ErrCodeValidation, Message: "visit_id tidak valid"},
		})
		return
	}

	claims := middleware.MustClaims(c)
	callerID, _ := uuid.Parse(claims.UserID)

	v, svcErr := h.svc.RejectVisit(c.Request.Context(), visitID, callerID)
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
		Message: "Kunjungan berhasil ditolak",
		Data:    v,
	})
}

// GetGuideStats handles GET /api/v1/visits/stats.
// Returns aggregated visit statistics for the authenticated guide. Requires role: guide.
func (h *VisitHandler) GetGuideStats(c *gin.Context) {
	claims := middleware.MustClaims(c)
	guideID, _ := uuid.Parse(claims.UserID)

	stats, svcErr := h.svc.GetGuideStats(c.Request.Context(), guideID)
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
		Message: "Statistik kunjungan",
		Data:    stats,
	})
}

// GetBusinessStats handles GET /api/v1/visits/stats/:business_id.
// Returns aggregated visit statistics for a business. Requires role: business_owner.
func (h *VisitHandler) GetBusinessStats(c *gin.Context) {
	businessID, err := parseUUID(c.Param("business_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Error: models.ErrorBody{Code: models.ErrCodeValidation, Message: "business_id tidak valid"},
		})
		return
	}

	claims := middleware.MustClaims(c)
	callerID, _ := uuid.Parse(claims.UserID)

	stats, svcErr := h.svc.GetBusinessStats(c.Request.Context(), businessID, callerID)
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
		Message: "Statistik kunjungan bisnis",
		Data:    stats,
	})
}

// parsePagination extracts page and per_page query params with safe defaults.
func parsePagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "10"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}
	return page, perPage
}
