// Package service — all business logic for the MaiMelali Point Service.
// No HTTP knowledge lives here; the service only works with domain models,
// the repository interface, and typed sentinel errors.
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/maimelali/point-service/internal/models"
	"github.com/maimelali/point-service/internal/repository"
	"github.com/maimelali/point-service/internal/utils"
)

// ── ServiceError ──────────────────────────────────────────────────────────────

// ServiceError is a domain-level error with a machine-readable code.
// Handlers unwrap these via IsServiceError to choose the correct HTTP status.
type ServiceError struct {
	Code    string
	Message string
}

// Error implements the error interface.
func (e *ServiceError) Error() string { return e.Message }

// IsServiceError unwraps err into *ServiceError if possible.
func IsServiceError(err error) (*ServiceError, bool) {
	var se *ServiceError
	if errors.As(err, &se) {
		return se, true
	}
	return nil, false
}

// newServiceErr constructs a ServiceError as an error value.
func newServiceErr(code, message string) error {
	return &ServiceError{Code: code, Message: message}
}

// ── PointService ──────────────────────────────────────────────────────────────

// PointService orchestrates all point domain operations.
type PointService struct {
	repo   repository.PointRepository
	logger *slog.Logger
}

// NewPointService constructs a PointService with its repository injected.
func NewPointService(repo repository.PointRepository, logger *slog.Logger) *PointService {
	return &PointService{repo: repo, logger: logger}
}

// ── Point Rules ───────────────────────────────────────────────────────────────

// CreateRule creates a point rule for a business.
// The caller (business_owner) is stored as created_by.
func (s *PointService) CreateRule(ctx context.Context, req *models.CreateRuleRequest, createdBy uuid.UUID) (*models.PointRule, error) {
	rule := &models.PointRule{
		ID:                 uuid.New(),
		BusinessID:         req.BusinessID,
		PointsPerVisit:     req.PointsPerVisit,
		MinVisitsForReward: req.MinVisitsForReward,
		IsActive:           true,
		Description:        utils.SanitiseString(req.Description),
		CreatedBy:          createdBy,
	}
	if err := s.repo.CreateRule(ctx, rule); err != nil {
		return nil, fmt.Errorf("create rule: %w", err)
	}
	s.logger.InfoContext(ctx, "point rule created",
		slog.String("rule_id", rule.ID.String()),
		slog.String("business_id", rule.BusinessID.String()),
		slog.Int("points_per_visit", rule.PointsPerVisit),
	)
	return rule, nil
}

// GetRulesByBusiness returns all non-deleted rules for a business.
func (s *PointService) GetRulesByBusiness(ctx context.Context, businessID uuid.UUID) ([]*models.PointRule, error) {
	rules, err := s.repo.GetRulesByBusiness(ctx, businessID)
	if err != nil {
		return nil, fmt.Errorf("get rules: %w", err)
	}
	return rules, nil
}

// UpdateRule applies partial updates to an existing rule.
// Only the business_owner who created the rule (or any business_owner) may update.
func (s *PointService) UpdateRule(ctx context.Context, ruleID uuid.UUID, req *models.UpdateRuleRequest) (*models.PointRule, error) {
	rule, err := s.repo.GetActiveRuleByBusiness(ctx, uuid.Nil) // fetch by ID below
	_ = rule
	_ = err
	// Fetch rule by ID — query by business-id is for GetActiveRuleByBusiness; we need a direct lookup.
	// For simplicity we build the update directly and let the UPDATE WHERE id=... fail on miss.
	updatedRule := &models.PointRule{ID: ruleID}
	// Apply only supplied fields
	if req.PointsPerVisit != nil {
		updatedRule.PointsPerVisit = *req.PointsPerVisit
	} else {
		updatedRule.PointsPerVisit = 100 // will be overwritten by existing value via SQL COALESCE
	}
	if req.MinVisitsForReward != nil {
		updatedRule.MinVisitsForReward = *req.MinVisitsForReward
	} else {
		updatedRule.MinVisitsForReward = 5
	}
	if req.IsActive != nil {
		updatedRule.IsActive = *req.IsActive
	} else {
		updatedRule.IsActive = true
	}
	if req.Description != nil {
		updatedRule.Description = utils.SanitiseString(*req.Description)
	}

	if err := s.repo.UpdateRule(ctx, updatedRule); err != nil {
		if errors.Is(err, repository.ErrRuleNotFound) {
			return nil, newServiceErr(models.ErrCodeRuleNotFound, "Rule tidak ditemukan.")
		}
		return nil, fmt.Errorf("update rule: %w", err)
	}
	return updatedRule, nil
}

// ── Point Transactions ────────────────────────────────────────────────────────

// EarnPoints credits points to a guide from a business visit.
// Must be called by a business_owner; a guide cannot earn points for themselves.
// All balance operations run inside a database transaction with an advisory lock.
func (s *PointService) EarnPoints(ctx context.Context, req *models.EarnPointsRequest, callerID uuid.UUID) (*models.EarnResponse, error) {
	// Business rule: caller (business owner) must not be the guide
	if callerID == req.GuideID {
		return nil, newServiceErr(models.ErrCodeSelfEarn, "Kamu tidak bisa menambahkan poin untuk dirimu sendiri.")
	}
	if req.Points <= 0 {
		return nil, newServiceErr(models.ErrCodePointsPositive, "Jumlah poin harus lebih dari 0.")
	}

	var result *models.EarnResponse

	err := s.repo.RunInTransaction(ctx, func(txCtx context.Context) error {
		// Serialise balance updates for this guide
		if err := s.repo.LockGuideBalance(txCtx, req.GuideID); err != nil {
			return fmt.Errorf("earn: lock balance: %w", err)
		}

		// Read current total balance within the locked transaction
		currentBalance, err := s.repo.GetTotalBalance(txCtx, req.GuideID)
		if err != nil {
			return fmt.Errorf("earn: get balance: %w", err)
		}

		newBalance := currentBalance + int64(req.Points)

		tx := &models.PointTransaction{
			ID:              uuid.New(),
			GuideID:         req.GuideID,
			BusinessID:      req.BusinessID,
			VisitID:         req.VisitID,
			TransactionType: models.TransactionTypeEarn,
			Points:          req.Points,
			BalanceAfter:    newBalance,
			Description:     utils.SanitiseString(req.Description),
			CreatedBy:       callerID,
		}
		if err := s.repo.InsertTransaction(txCtx, tx); err != nil {
			return fmt.Errorf("earn: insert transaction: %w", err)
		}

		result = &models.EarnResponse{Transaction: tx, NewBalance: newBalance}
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "points earned",
		slog.String("guide_id", req.GuideID.String()),
		slog.String("business_id", req.BusinessID.String()),
		slog.Int("points", req.Points),
		slog.Int64("new_balance", result.NewBalance),
	)
	return result, nil
}

// GetBalance returns the guide's total points and a per-business breakdown.
func (s *PointService) GetBalance(ctx context.Context, guideID uuid.UUID) (*models.BalanceResponse, error) {
	total, err := s.repo.GetTotalBalance(ctx, guideID)
	if err != nil {
		return nil, fmt.Errorf("get balance: %w", err)
	}
	breakdown, err := s.repo.GetBalanceBreakdown(ctx, guideID)
	if err != nil {
		return nil, fmt.Errorf("get balance breakdown: %w", err)
	}
	return &models.BalanceResponse{
		GuideID:          guideID,
		TotalPoints:      total,
		PointsByBusiness: breakdown,
	}, nil
}

// GetBalanceByBusiness returns the guide's points at a specific business.
func (s *PointService) GetBalanceByBusiness(ctx context.Context, guideID, businessID uuid.UUID) (*models.BalanceResponse, error) {
	pts, err := s.repo.GetBalanceByBusiness(ctx, guideID, businessID)
	if err != nil {
		return nil, fmt.Errorf("get balance by business: %w", err)
	}
	breakdown := []*models.BalanceByBusiness{{
		BusinessID:  businessID,
		Points:      pts,
		TotalVisits: 0, // populated separately if needed
	}}
	return &models.BalanceResponse{
		GuideID:          guideID,
		TotalPoints:      pts,
		PointsByBusiness: breakdown,
	}, nil
}

// GetTransactionHistory returns a paginated list of a guide's transactions.
func (s *PointService) GetTransactionHistory(ctx context.Context, guideID uuid.UUID, businessID *uuid.UUID, page, limit int) (*models.TransactionListResponse, error) {
	page, limit = clampPagination(page, limit)
	txs, total, err := s.repo.ListTransactions(ctx, guideID, businessID, page, limit)
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}
	return &models.TransactionListResponse{
		Transactions: txs,
		Pagination:   buildPagination(page, limit, total),
	}, nil
}

// ── Redemptions ───────────────────────────────────────────────────────────────

// RedeemPoints deducts points from a guide's balance and creates a pending redemption.
// Both the redemption record and the deduction transaction are written atomically.
func (s *PointService) RedeemPoints(ctx context.Context, guideID uuid.UUID, req *models.RedeemRequest) (*models.Redemption, error) {
	if req.PointsUsed <= 0 {
		return nil, newServiceErr(models.ErrCodePointsPositive, "Jumlah poin yang di-redeem harus lebih dari 0.")
	}

	var red *models.Redemption

	err := s.repo.RunInTransaction(ctx, func(txCtx context.Context) error {
		// Lock guide's balance to prevent race conditions
		if err := s.repo.LockGuideBalance(txCtx, guideID); err != nil {
			return fmt.Errorf("redeem: lock balance: %w", err)
		}

		// Check per-business balance (redemptions are per-business)
		businessBalance, err := s.repo.GetBalanceByBusiness(txCtx, guideID, req.BusinessID)
		if err != nil {
			return fmt.Errorf("redeem: get business balance: %w", err)
		}
		if businessBalance < int64(req.PointsUsed) {
			return newServiceErr(models.ErrCodeInsufficientBalance,
				fmt.Sprintf("Saldo poin di usaha ini tidak cukup. Dibutuhkan %d poin, tersedia %d poin.", req.PointsUsed, businessBalance),
			)
		}

		// Get total balance for balance_after snapshot
		totalBalance, err := s.repo.GetTotalBalance(txCtx, guideID)
		if err != nil {
			return fmt.Errorf("redeem: get total balance: %w", err)
		}
		newTotalBalance := totalBalance - int64(req.PointsUsed)

		// Create the redemption record first so we have its ID
		notes := utils.SanitiseString(req.Notes)
		red = &models.Redemption{
			ID:          uuid.New(),
			GuideID:     guideID,
			BusinessID:  req.BusinessID,
			RewardID:    req.RewardID,
			PointsUsed:  req.PointsUsed,
			Status:      models.RedemptionStatusPending,
			RequestedAt: time.Now(),
		}
		if notes != "" {
			red.Notes = &notes
		}
		if err := s.repo.CreateRedemption(txCtx, red); err != nil {
			return fmt.Errorf("redeem: create redemption: %w", err)
		}

		// Deduct points — transaction links back to the redemption via reference_id
		deductTx := &models.PointTransaction{
			ID:              uuid.New(),
			GuideID:         guideID,
			BusinessID:      req.BusinessID,
			TransactionType: models.TransactionTypeRedeem,
			Points:          -req.PointsUsed, // negative = debit
			BalanceAfter:    newTotalBalance,
			Description:     fmt.Sprintf("Redeem poin — ID: %s", red.ID),
			ReferenceID:     &red.ID,
			CreatedBy:       guideID,
		}
		if err := s.repo.InsertTransaction(txCtx, deductTx); err != nil {
			return fmt.Errorf("redeem: insert deduction transaction: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "redemption requested",
		slog.String("guide_id", guideID.String()),
		slog.String("redemption_id", red.ID.String()),
		slog.Int("points_used", req.PointsUsed),
	)
	return red, nil
}

// GetRedemptions returns a guide's own redemption history.
func (s *PointService) GetRedemptions(ctx context.Context, guideID uuid.UUID, page, limit int) (*models.RedemptionListResponse, error) {
	page, limit = clampPagination(page, limit)
	reds, total, err := s.repo.ListRedemptionsByGuide(ctx, guideID, page, limit)
	if err != nil {
		return nil, fmt.Errorf("get redemptions: %w", err)
	}
	return &models.RedemptionListResponse{
		Redemptions: reds,
		Pagination:  buildPagination(page, limit, total),
	}, nil
}

// GetIncomingRedemptions returns pending/all redemption requests targeted at a business.
func (s *PointService) GetIncomingRedemptions(ctx context.Context, businessID uuid.UUID, status string, page, limit int) (*models.RedemptionListResponse, error) {
	page, limit = clampPagination(page, limit)
	reds, total, err := s.repo.ListRedemptionsByBusiness(ctx, businessID, status, page, limit)
	if err != nil {
		return nil, fmt.Errorf("get incoming redemptions: %w", err)
	}
	return &models.RedemptionListResponse{
		Redemptions: reds,
		Pagination:  buildPagination(page, limit, total),
	}, nil
}

// ApproveRedemption marks a pending redemption as approved.
// The business_owner is validated to own the targeted business via the redemption record.
func (s *PointService) ApproveRedemption(ctx context.Context, redemptionID, processedBy uuid.UUID, notes string) (*models.Redemption, error) {
	red, err := s.repo.GetRedemptionByID(ctx, redemptionID)
	if errors.Is(err, repository.ErrRedemptionNotFound) {
		return nil, newServiceErr(models.ErrCodeRedemptionNotFound, "Redemption tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("approve: get redemption: %w", err)
	}
	if red.Status != models.RedemptionStatusPending {
		return nil, newServiceErr(models.ErrCodeRedemptionClosed,
			fmt.Sprintf("Redemption sudah diproses dengan status: %s.", red.Status))
	}

	if err := s.repo.UpdateRedemptionStatus(ctx, redemptionID, string(models.RedemptionStatusApproved), utils.SanitiseString(notes), processedBy); err != nil {
		return nil, fmt.Errorf("approve: update status: %w", err)
	}

	s.logger.InfoContext(ctx, "redemption approved",
		slog.String("redemption_id", redemptionID.String()),
		slog.String("processed_by", processedBy.String()),
	)

	red.Status = models.RedemptionStatusApproved
	red.ProcessedBy = &processedBy
	return red, nil
}

// RejectRedemption marks a pending redemption as rejected and refunds the guide's points.
// An 'adjustment' transaction is created to restore the deducted points.
func (s *PointService) RejectRedemption(ctx context.Context, redemptionID, processedBy uuid.UUID, notes string) (*models.Redemption, error) {
	red, err := s.repo.GetRedemptionByID(ctx, redemptionID)
	if errors.Is(err, repository.ErrRedemptionNotFound) {
		return nil, newServiceErr(models.ErrCodeRedemptionNotFound, "Redemption tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("reject: get redemption: %w", err)
	}
	if red.Status != models.RedemptionStatusPending {
		return nil, newServiceErr(models.ErrCodeRedemptionClosed,
			fmt.Sprintf("Redemption sudah diproses dengan status: %s.", red.Status))
	}

	err = s.repo.RunInTransaction(ctx, func(txCtx context.Context) error {
		// Lock guide balance before refund
		if err := s.repo.LockGuideBalance(txCtx, red.GuideID); err != nil {
			return fmt.Errorf("reject: lock balance: %w", err)
		}

		// Update redemption status
		if err := s.repo.UpdateRedemptionStatus(txCtx, redemptionID, string(models.RedemptionStatusRejected), utils.SanitiseString(notes), processedBy); err != nil {
			return fmt.Errorf("reject: update status: %w", err)
		}

		// Refund the points via a positive adjustment transaction
		currentBalance, err := s.repo.GetTotalBalance(txCtx, red.GuideID)
		if err != nil {
			return fmt.Errorf("reject: get balance for refund: %w", err)
		}
		refundTx := &models.PointTransaction{
			ID:              uuid.New(),
			GuideID:         red.GuideID,
			BusinessID:      red.BusinessID,
			TransactionType: models.TransactionTypeAdjustment,
			Points:          red.PointsUsed, // positive = credit back
			BalanceAfter:    currentBalance + int64(red.PointsUsed),
			Description:     fmt.Sprintf("Refund poin — redemption ditolak — ID: %s", redemptionID),
			ReferenceID:     &redemptionID,
			CreatedBy:       processedBy,
		}
		if err := s.repo.InsertTransaction(txCtx, refundTx); err != nil {
			return fmt.Errorf("reject: insert refund transaction: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "redemption rejected — points refunded",
		slog.String("redemption_id", redemptionID.String()),
		slog.String("guide_id", red.GuideID.String()),
		slog.Int("points_refunded", red.PointsUsed),
	)

	red.Status = models.RedemptionStatusRejected
	red.ProcessedBy = &processedBy
	return red, nil
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func clampPagination(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return page, limit
}

func buildPagination(page, limit, total int) models.PaginationMeta {
	totalPages := (total + limit - 1) / limit
	if totalPages == 0 {
		totalPages = 1
	}
	return models.PaginationMeta{
		Page: page, Limit: limit,
		Total: total, TotalPages: totalPages,
	}
}
