// Package models — domain types for the MaiMelali Point Service.
package models

import (
	"time"

	"github.com/google/uuid"
)

// ── Domain types ──────────────────────────────────────────────────────────────

// PointRule defines how many points a guide earns per visit at a specific business.
type PointRule struct {
	ID                 uuid.UUID  `json:"id"                   db:"id"`
	BusinessID         uuid.UUID  `json:"business_id"          db:"business_id"`
	PointsPerVisit     int        `json:"points_per_visit"     db:"points_per_visit"`
	MinVisitsForReward int        `json:"min_visits_for_reward" db:"min_visits_for_reward"`
	IsActive           bool       `json:"is_active"            db:"is_active"`
	Description        string     `json:"description"          db:"description"`
	CreatedBy          uuid.UUID  `json:"created_by"           db:"created_by"`
	CreatedAt          time.Time  `json:"created_at"           db:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"           db:"updated_at"`
	DeletedAt          *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// TransactionType classifies a point movement.
type TransactionType string

const (
	TransactionTypeEarn       TransactionType = "earn"
	TransactionTypeRedeem     TransactionType = "redeem"
	TransactionTypeAdjustment TransactionType = "adjustment"
)

// PointTransaction is an immutable record of a single point movement.
// balance_after captures the guide's total balance snapshot after this row,
// enabling O(1) balance reads.
type PointTransaction struct {
	ID              uuid.UUID       `json:"id"               db:"id"`
	GuideID         uuid.UUID       `json:"guide_id"         db:"guide_id"`
	BusinessID      uuid.UUID       `json:"business_id"      db:"business_id"`
	VisitID         *uuid.UUID      `json:"visit_id"         db:"visit_id"`
	TransactionType TransactionType `json:"transaction_type" db:"transaction_type"`
	Points          int             `json:"points"           db:"points"`          // positive = credit, negative = debit
	BalanceAfter    int64           `json:"balance_after"    db:"balance_after"`   // guide total balance snapshot
	Description     string          `json:"description"      db:"description"`
	ReferenceID     *uuid.UUID      `json:"reference_id"     db:"reference_id"`
	CreatedBy       uuid.UUID       `json:"created_by"       db:"created_by"`
	CreatedAt       time.Time       `json:"created_at"       db:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"       db:"updated_at"`
	DeletedAt       *time.Time      `json:"deleted_at,omitempty" db:"deleted_at"`
}

// RedemptionStatus is the lifecycle state of a redemption request.
type RedemptionStatus string

const (
	RedemptionStatusPending   RedemptionStatus = "pending"
	RedemptionStatusApproved  RedemptionStatus = "approved"
	RedemptionStatusRejected  RedemptionStatus = "rejected"
	RedemptionStatusCompleted RedemptionStatus = "completed"
)

// Redemption is a guide's request to exchange points for a reward.
// Points are deducted immediately on creation; rejection triggers an adjustment transaction.
type Redemption struct {
	ID          uuid.UUID        `json:"id"           db:"id"`
	GuideID     uuid.UUID        `json:"guide_id"     db:"guide_id"`
	BusinessID  uuid.UUID        `json:"business_id"  db:"business_id"`
	RewardID    *uuid.UUID       `json:"reward_id"    db:"reward_id"`
	PointsUsed  int              `json:"points_used"  db:"points_used"`
	Status      RedemptionStatus `json:"status"       db:"status"`
	Notes       *string          `json:"notes"        db:"notes"`
	RequestedAt time.Time        `json:"requested_at" db:"requested_at"`
	ProcessedAt *time.Time       `json:"processed_at" db:"processed_at"`
	ProcessedBy *uuid.UUID       `json:"processed_by" db:"processed_by"`
	CreatedAt   time.Time        `json:"created_at"   db:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"   db:"updated_at"`
	DeletedAt   *time.Time       `json:"deleted_at,omitempty" db:"deleted_at"`
}

// ── Request types ─────────────────────────────────────────────────────────────

// CreateRuleRequest is the payload for POST /points/rules.
type CreateRuleRequest struct {
	BusinessID         uuid.UUID `json:"business_id"          binding:"required"`
	PointsPerVisit     int       `json:"points_per_visit"     binding:"required,min=1"`
	MinVisitsForReward int       `json:"min_visits_for_reward" binding:"required,min=1"`
	Description        string    `json:"description"          binding:"max=500"`
}

// UpdateRuleRequest is the payload for PUT /points/rules/:id.
type UpdateRuleRequest struct {
	PointsPerVisit     *int    `json:"points_per_visit"      binding:"omitempty,min=1"`
	MinVisitsForReward *int    `json:"min_visits_for_reward" binding:"omitempty,min=1"`
	IsActive           *bool   `json:"is_active"`
	Description        *string `json:"description"           binding:"omitempty,max=500"`
}

// EarnPointsRequest is the payload for POST /points/earn (called by business_owner).
type EarnPointsRequest struct {
	GuideID     uuid.UUID  `json:"guide_id"    binding:"required"`
	BusinessID  uuid.UUID  `json:"business_id" binding:"required"`
	Points      int        `json:"points"      binding:"required,min=1"`
	VisitID     *uuid.UUID `json:"visit_id"`
	Description string     `json:"description" binding:"required,min=1,max=500"`
}

// RedeemRequest is the payload for POST /points/redeem (called by guide).
type RedeemRequest struct {
	BusinessID uuid.UUID  `json:"business_id" binding:"required"`
	PointsUsed int        `json:"points_used" binding:"required,min=1"`
	RewardID   *uuid.UUID `json:"reward_id"`
	Notes      string     `json:"notes"       binding:"max=500"`
}

// ProcessRedemptionRequest is the payload for approve/reject endpoints.
type ProcessRedemptionRequest struct {
	Notes string `json:"notes" binding:"max=500"`
}

// ── Response types ────────────────────────────────────────────────────────────

// BalanceByBusiness is one entry in the per-business breakdown.
type BalanceByBusiness struct {
	BusinessID   uuid.UUID `json:"business_id"`
	BusinessName string    `json:"business_name"` // populated via AUTH_SERVICE_URL in a future sprint
	Points       int64     `json:"points"`
	TotalVisits  int       `json:"total_visits"`
}

// BalanceResponse is the data payload for GET /points/balance.
type BalanceResponse struct {
	GuideID          uuid.UUID           `json:"guide_id"`
	TotalPoints      int64               `json:"total_points"`
	PointsByBusiness []*BalanceByBusiness `json:"points_by_business"`
}

// EarnResponse is returned after a successful earn operation.
type EarnResponse struct {
	Transaction *PointTransaction `json:"transaction"`
	NewBalance  int64             `json:"new_balance"`
}

// TransactionListResponse is the paginated result for history endpoints.
type TransactionListResponse struct {
	Transactions []*PointTransaction `json:"transactions"`
	Pagination   PaginationMeta      `json:"pagination"`
}

// RedemptionListResponse is the paginated result for redemption list endpoints.
type RedemptionListResponse struct {
	Redemptions []*Redemption  `json:"redemptions"`
	Pagination  PaginationMeta `json:"pagination"`
}
