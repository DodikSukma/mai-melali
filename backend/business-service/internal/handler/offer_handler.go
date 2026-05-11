// Package handler — offer HTTP handlers for the Business Service.
package handler

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maimelali/business-service/internal/middleware"
	"github.com/maimelali/business-service/internal/models"
	"github.com/maimelali/business-service/internal/service"
)

// OfferHandler holds service dependencies for all offer HTTP handlers.
type OfferHandler struct {
	svc    *service.OfferService
	logger *slog.Logger
}

// NewOfferHandler constructs an OfferHandler with its service injected.
func NewOfferHandler(svc *service.OfferService, logger *slog.Logger) *OfferHandler {
	return &OfferHandler{svc: svc, logger: logger}
}

// CreateOffer handles POST /api/v1/businesses/:id/offers
func (h *OfferHandler) CreateOffer(c *gin.Context) {
	callerID := middleware.GetUserIDFromContext(c)
	businessID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}

	var req models.CreateOfferRequest
	if !bindJSON(c, &req) {
		return
	}

	o, err := h.svc.CreateOffer(c.Request.Context(), businessID, &req, callerID)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusCreated, models.NewSuccess("Offer berhasil dibuat.", o))
}

// GetOffersByBusiness handles GET /api/v1/businesses/:id/offers
func (h *OfferHandler) GetOffersByBusiness(c *gin.Context) {
	businessID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}
	page, perPage := parsePagination(c)

	resp, err := h.svc.GetOffersByBusiness(c.Request.Context(), businessID, page, perPage)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil daftar offer.", resp))
}

// GetActiveOffers handles GET /api/v1/offers (guide browse)
func (h *OfferHandler) GetActiveOffers(c *gin.Context) {
	category := strings.ToLower(c.DefaultQuery("category", ""))
	page, perPage := parsePagination(c)

	resp, err := h.svc.GetActiveOffers(c.Request.Context(), category, page, perPage)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil daftar offer aktif.", resp))
}

// GetOfferByID handles GET /api/v1/offers/:id
func (h *OfferHandler) GetOfferByID(c *gin.Context) {
	id, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID offer tidak valid.", models.ErrCodeValidation))
		return
	}

	o, err := h.svc.GetOfferByID(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil detail offer.", o))
}

// UpdateOffer handles PUT /api/v1/businesses/:id/offers/:offer_id
func (h *OfferHandler) UpdateOffer(c *gin.Context) {
	callerID := middleware.GetUserIDFromContext(c)
	businessID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}
	offerID, err := uuid.Parse(c.Param("offer_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID offer tidak valid.", models.ErrCodeValidation))
		return
	}

	var req models.UpdateOfferRequest
	if !bindJSON(c, &req) {
		return
	}

	o, err := h.svc.UpdateOffer(c.Request.Context(), businessID, offerID, &req, callerID)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Offer berhasil diperbarui.", o))
}

// DeleteOffer handles DELETE /api/v1/businesses/:id/offers/:offer_id
func (h *OfferHandler) DeleteOffer(c *gin.Context) {
	callerID := middleware.GetUserIDFromContext(c)
	businessID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}
	offerID, err := uuid.Parse(c.Param("offer_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID offer tidak valid.", models.ErrCodeValidation))
		return
	}

	if err := h.svc.DeleteOffer(c.Request.Context(), businessID, offerID, callerID); err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Offer berhasil dihapus.", nil))
}
