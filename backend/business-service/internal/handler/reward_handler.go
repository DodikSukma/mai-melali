// Package handler — reward HTTP handlers for the Business Service.
package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maimelali/business-service/internal/middleware"
	"github.com/maimelali/business-service/internal/models"
	"github.com/maimelali/business-service/internal/service"
)

// RewardHandler holds service dependencies for all reward HTTP handlers.
type RewardHandler struct {
	svc    *service.RewardService
	logger *slog.Logger
}

// NewRewardHandler constructs a RewardHandler with its service injected.
func NewRewardHandler(svc *service.RewardService, logger *slog.Logger) *RewardHandler {
	return &RewardHandler{svc: svc, logger: logger}
}

// CreateReward handles POST /api/v1/businesses/:id/rewards
func (h *RewardHandler) CreateReward(c *gin.Context) {
	callerID := middleware.GetUserIDFromContext(c)
	businessID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}

	var req models.CreateRewardRequest
	if !bindJSON(c, &req) {
		return
	}

	rw, err := h.svc.CreateReward(c.Request.Context(), businessID, &req, callerID)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusCreated, models.NewSuccess("Reward berhasil dibuat.", rw))
}

// GetRewards handles GET /api/v1/businesses/:id/rewards
func (h *RewardHandler) GetRewards(c *gin.Context) {
	businessID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}
	page, perPage := parsePagination(c)

	resp, err := h.svc.GetRewardsByBusiness(c.Request.Context(), businessID, page, perPage)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil daftar reward.", resp))
}

// UpdateReward handles PUT /api/v1/businesses/:id/rewards/:reward_id
func (h *RewardHandler) UpdateReward(c *gin.Context) {
	callerID := middleware.GetUserIDFromContext(c)
	businessID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}
	rewardID, err := uuid.Parse(c.Param("reward_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID reward tidak valid.", models.ErrCodeValidation))
		return
	}

	var req models.UpdateRewardRequest
	if !bindJSON(c, &req) {
		return
	}

	rw, err := h.svc.UpdateReward(c.Request.Context(), businessID, rewardID, &req, callerID)
	if err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Reward berhasil diperbarui.", rw))
}

// DeleteReward handles DELETE /api/v1/businesses/:id/rewards/:reward_id
func (h *RewardHandler) DeleteReward(c *gin.Context) {
	callerID := middleware.GetUserIDFromContext(c)
	businessID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID usaha tidak valid.", models.ErrCodeValidation))
		return
	}
	rewardID, err := uuid.Parse(c.Param("reward_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID reward tidak valid.", models.ErrCodeValidation))
		return
	}

	if err := h.svc.DeleteReward(c.Request.Context(), businessID, rewardID, callerID); err != nil {
		handleServiceError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Reward berhasil dihapus.", nil))
}
