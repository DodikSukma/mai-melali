// Package models — domain types for the reward catalogue.
package models

import (
	"time"

	"github.com/google/uuid"
)

// Reward is a redeemable item offered by a business in exchange for points.
type Reward struct {
	ID             uuid.UUID  `json:"id"              db:"id"`
	BusinessID     uuid.UUID  `json:"business_id"     db:"business_id"`
	Name           string     `json:"name"            db:"name"`
	Description    string     `json:"description"     db:"description"`
	PointsRequired int        `json:"points_required" db:"points_required"`
	Stock          *int       `json:"stock"           db:"stock"`     // nil = unlimited
	IsActive       bool       `json:"is_active"       db:"is_active"`
	ValidUntil     *time.Time `json:"valid_until"     db:"valid_until"` // nil = no expiry
	ImageURL       *string    `json:"image_url"       db:"image_url"`
	CreatedBy      uuid.UUID  `json:"created_by"      db:"created_by"`
	CreatedAt      time.Time  `json:"created_at"      db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"      db:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// ── Request types ─────────────────────────────────────────────────────────────

// CreateRewardRequest is the payload for POST /businesses/:id/rewards.
type CreateRewardRequest struct {
	Name           string     `json:"name"            binding:"required,min=2,max=255"`
	Description    string     `json:"description"     binding:"max=2000"`
	PointsRequired int        `json:"points_required" binding:"required,min=1"`
	Stock          *int       `json:"stock"`
	ValidUntil     *time.Time `json:"valid_until"`
	ImageURL       *string    `json:"image_url"       binding:"omitempty,max=500"`
}

// UpdateRewardRequest is the payload for PUT /businesses/:id/rewards/:reward_id.
type UpdateRewardRequest struct {
	Name           *string    `json:"name"            binding:"omitempty,min=2,max=255"`
	Description    *string    `json:"description"     binding:"omitempty,max=2000"`
	PointsRequired *int       `json:"points_required" binding:"omitempty,min=1"`
	Stock          *int       `json:"stock"`
	IsActive       *bool      `json:"is_active"`
	ValidUntil     *time.Time `json:"valid_until"`
	ImageURL       *string    `json:"image_url"       binding:"omitempty,max=500"`
}

// ── Response types ────────────────────────────────────────────────────────────

// RewardListResponse is the paginated result for reward listing.
type RewardListResponse struct {
	Rewards    []*Reward      `json:"rewards"`
	Pagination PaginationMeta `json:"pagination"`
}
