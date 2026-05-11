// Package handler — thin HTTP layer for the Point Service.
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

	"github.com/maimelali/point-service/internal/middleware"
	"github.com/maimelali/point-service/internal/models"
	"github.com/maimelali/point-service/internal/service"
	"github.com/maimelali/point-service/internal/utils"
)

// PointHandler holds service dependencies for all point HTTP handlers.
type PointHandler struct {
	svc    *service.PointService
	logger *slog.Logger
}

// NewPointHandler constructs a PointHandler with its service injected.
func NewPointHandler(svc *service.PointService, logger *slog.Logger) *PointHandler {
	return &PointHandler{svc: svc, logger: logger}
}

// ── Health ────────────────────────────────────────────────────────────────────

// HealthCheck handles GET /api/v1/health
func (h *PointHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, models.NewSuccess("Point service berjalan normal.", gin.H{
		"service": "maimelali-point",
		"status":  "ok",
	}))
}

// ── Balance ───────────────────────────────────────────────────────────────────

// GetBalance handles GET /api/v1/points/balance
// Returns the authenticated guide's total points and per-business breakdown.
func (h *PointHandler) GetBalance(c *gin.Context) {
	guideID := middleware.GetUserIDFromContext(c)
	resp, err := h.svc.GetBalance(c.Request.Context(), guideID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil saldo poin.", resp))
}

// GetBalanceByBusiness handles GET /api/v1/points/balance/:business_id
// Returns the guide's points at a specific business.
func (h *PointHandler) GetBalanceByBusiness(c *gin.Context) {
	guideID := middleware.GetUserIDFromContext(c)
	businessID, err := parseUUID(c.Param("business_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("business_id tidak valid.", models.ErrCodeValidation))
		return
	}
	resp, err := h.svc.GetBalanceByBusiness(c.Request.Context(), guideID, businessID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil saldo poin di usaha ini.", resp))
}

// ── Transactions ──────────────────────────────────────────────────────────────

// GetTransactions handles GET /api/v1/points/transactions
// Returns the guide's full paginated transaction history.
func (h *PointHandler) GetTransactions(c *gin.Context) {
	guideID := middleware.GetUserIDFromContext(c)
	page, limit := parsePagination(c)

	resp, err := h.svc.GetTransactionHistory(c.Request.Context(), guideID, nil, page, limit)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil riwayat transaksi.", resp))
}

// GetTransactionsByBusiness handles GET /api/v1/points/transactions/:business_id
// Returns the guide's transaction history filtered to a specific business.
func (h *PointHandler) GetTransactionsByBusiness(c *gin.Context) {
	guideID := middleware.GetUserIDFromContext(c)
	businessID, err := parseUUID(c.Param("business_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("business_id tidak valid.", models.ErrCodeValidation))
		return
	}
	page, limit := parsePagination(c)

	resp, err := h.svc.GetTransactionHistory(c.Request.Context(), guideID, &businessID, page, limit)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil riwayat transaksi di usaha ini.", resp))
}

// ── Earn ──────────────────────────────────────────────────────────────────────

// EarnPoints handles POST /api/v1/points/earn
// Business owner credits points to a guide after a confirmed visit.
func (h *PointHandler) EarnPoints(c *gin.Context) {
	callerID := middleware.GetUserIDFromContext(c)

	var req models.EarnPointsRequest
	if !h.bindJSON(c, &req) {
		return
	}

	resp, err := h.svc.EarnPoints(c.Request.Context(), &req, callerID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, models.NewSuccess("Poin berhasil ditambahkan.", resp))
}

// ── Rules ─────────────────────────────────────────────────────────────────────

// GetRules handles GET /api/v1/points/rules/:business_id
// Returns all point rules for a business (accessible to all authenticated users).
func (h *PointHandler) GetRules(c *gin.Context) {
	businessID, err := parseUUID(c.Param("business_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("business_id tidak valid.", models.ErrCodeValidation))
		return
	}
	rules, err := h.svc.GetRulesByBusiness(c.Request.Context(), businessID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil rule poin.", rules))
}

// CreateRule handles POST /api/v1/points/rules
// Business owner creates a new point rule for their business.
func (h *PointHandler) CreateRule(c *gin.Context) {
	callerID := middleware.GetUserIDFromContext(c)

	var req models.CreateRuleRequest
	if !h.bindJSON(c, &req) {
		return
	}

	rule, err := h.svc.CreateRule(c.Request.Context(), &req, callerID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, models.NewSuccess("Rule poin berhasil dibuat.", rule))
}

// UpdateRule handles PUT /api/v1/points/rules/:id
// Business owner updates an existing point rule.
func (h *PointHandler) UpdateRule(c *gin.Context) {
	ruleID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID rule tidak valid.", models.ErrCodeValidation))
		return
	}

	var req models.UpdateRuleRequest
	if !h.bindJSON(c, &req) {
		return
	}

	rule, err := h.svc.UpdateRule(c.Request.Context(), ruleID, &req)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Rule poin berhasil diperbarui.", rule))
}

// ── Redemptions ───────────────────────────────────────────────────────────────

// RedeemPoints handles POST /api/v1/points/redeem
// Guide submits a redemption request; points are deducted immediately.
func (h *PointHandler) RedeemPoints(c *gin.Context) {
	guideID := middleware.GetUserIDFromContext(c)

	var req models.RedeemRequest
	if !h.bindJSON(c, &req) {
		return
	}

	red, err := h.svc.RedeemPoints(c.Request.Context(), guideID, &req)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, models.NewSuccess(
		"Permintaan redeem berhasil dikirim. Menunggu persetujuan pemilik usaha.", red,
	))
}

// GetRedemptions handles GET /api/v1/points/redemptions
// Returns the authenticated guide's own redemption history.
func (h *PointHandler) GetRedemptions(c *gin.Context) {
	guideID := middleware.GetUserIDFromContext(c)
	page, limit := parsePagination(c)

	resp, err := h.svc.GetRedemptions(c.Request.Context(), guideID, page, limit)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil riwayat redemption.", resp))
}

// GetIncomingRedemptions handles GET /api/v1/points/redemptions/incoming
// Returns redemption requests targeted at the authenticated business owner's business.
func (h *PointHandler) GetIncomingRedemptions(c *gin.Context) {
	businessID, err := parseUUID(c.Query("business_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("business_id wajib disertakan sebagai query param.", models.ErrCodeValidation))
		return
	}
	status := c.DefaultQuery("status", "")
	if status != "" && !utils.IsValidRedemptionStatus(status) {
		c.JSON(http.StatusBadRequest, models.NewError("Status tidak valid. Gunakan: pending, approved, rejected, completed.", models.ErrCodeValidation))
		return
	}
	page, limit := parsePagination(c)

	resp, err := h.svc.GetIncomingRedemptions(c.Request.Context(), businessID, status, page, limit)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Berhasil mengambil daftar redemption masuk.", resp))
}

// ApproveRedemption handles PUT /api/v1/points/redemptions/:id/approve
// Business owner approves a pending redemption.
func (h *PointHandler) ApproveRedemption(c *gin.Context) {
	processedBy := middleware.GetUserIDFromContext(c)
	redemptionID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID redemption tidak valid.", models.ErrCodeValidation))
		return
	}

	var req models.ProcessRedemptionRequest
	_ = c.ShouldBindJSON(&req) // notes is optional

	red, err := h.svc.ApproveRedemption(c.Request.Context(), redemptionID, processedBy, req.Notes)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Redemption berhasil disetujui.", red))
}

// RejectRedemption handles PUT /api/v1/points/redemptions/:id/reject
// Business owner rejects a pending redemption; guide's points are refunded.
func (h *PointHandler) RejectRedemption(c *gin.Context) {
	processedBy := middleware.GetUserIDFromContext(c)
	redemptionID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewError("ID redemption tidak valid.", models.ErrCodeValidation))
		return
	}

	var req models.ProcessRedemptionRequest
	_ = c.ShouldBindJSON(&req)

	red, err := h.svc.RejectRedemption(c.Request.Context(), redemptionID, processedBy, req.Notes)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.NewSuccess("Redemption ditolak. Poin guide telah dikembalikan.", red))
}

// ── Private helpers ────────────────────────────────────────────────────────────

// bindJSON deserialises the request body and handles validation errors uniformly.
func (h *PointHandler) bindJSON(c *gin.Context, dst interface{}) bool {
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

// handleServiceError maps service-layer errors to appropriate HTTP status codes.
func (h *PointHandler) handleServiceError(c *gin.Context, err error) {
	if se, ok := service.IsServiceError(err); ok {
		c.JSON(serviceErrorToStatus(se.Code), models.NewError(se.Message, se.Code))
		return
	}
	h.logger.ErrorContext(c.Request.Context(), "internal server error",
		slog.String("error", err.Error()),
		slog.String("path", c.Request.URL.Path),
	)
	c.JSON(http.StatusInternalServerError, models.NewError(
		"Terjadi kesalahan internal. Tim kami sudah diberitahu. Coba lagi dalam beberapa saat.",
		models.ErrCodeInternalServer,
	))
}

// serviceErrorToStatus maps error codes to HTTP status integers.
func serviceErrorToStatus(code string) int {
	switch code {
	case models.ErrCodeUnauthorised, models.ErrCodeTokenExpired, models.ErrCodeTokenInvalid:
		return http.StatusUnauthorized
	case models.ErrCodeForbidden:
		return http.StatusForbidden
	case models.ErrCodeRedemptionNotFound, models.ErrCodeRuleNotFound, models.ErrCodeNotFound:
		return http.StatusNotFound
	case models.ErrCodeInsufficientBalance, models.ErrCodeRedemptionClosed,
		models.ErrCodeSelfEarn, models.ErrCodePointsPositive, models.ErrCodeValidation:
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
	case "uuid4":
		return "harus berupa UUID v4 yang valid"
	default:
		return "nilai tidak valid"
	}
}

func parsePagination(c *gin.Context) (page, limit int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ = strconv.Atoi(c.DefaultQuery("limit", "20"))
	return utils.Clamp(page, 1, 10000), utils.Clamp(limit, 1, 100)
}

func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}
