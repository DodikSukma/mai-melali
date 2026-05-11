// Package models — domain types for businesses and guide-business relationships.
package models

import (
	"time"

	"github.com/google/uuid"
)

// BusinessCategory is the set of allowed business categories.
type BusinessCategory string

const (
	CategorySpa       BusinessCategory = "spa"
	CategoryRestaurant BusinessCategory = "restaurant"
	CategoryActivity  BusinessCategory = "activity"
	CategorySouvenir  BusinessCategory = "souvenir"
	CategoryTransport BusinessCategory = "transport"
	CategoryOther     BusinessCategory = "other"
)

// LinkStatus is the lifecycle state of a guide-business relationship.
type LinkStatus string

const (
	LinkStatusPending  LinkStatus = "pending"
	LinkStatusActive   LinkStatus = "active"
	LinkStatusInactive LinkStatus = "inactive"
)

// Business represents a registered business on the MaiMelali platform.
type Business struct {
	ID          uuid.UUID        `json:"id"            db:"id"`
	OwnerID     uuid.UUID        `json:"owner_id"      db:"owner_id"`
	Name        string           `json:"name"          db:"name"`
	Description string           `json:"description"   db:"description"`
	Category    BusinessCategory `json:"category"      db:"category"`
	Address     string           `json:"address"       db:"address"`
	City        string           `json:"city"          db:"city"`
	Phone       string           `json:"phone"         db:"phone"`
	Email       string           `json:"email"         db:"email"`
	Website     *string          `json:"website"       db:"website"`
	LogoURL     *string          `json:"logo_url"      db:"logo_url"`
	IsActive    bool             `json:"is_active"     db:"is_active"`
	IsVerified  bool             `json:"is_verified"   db:"is_verified"`
	TotalGuides int              `json:"total_guides"  db:"total_guides"`
	TotalVisits int              `json:"total_visits"  db:"total_visits"`
	CreatedAt   time.Time        `json:"created_at"    db:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"    db:"updated_at"`
	DeletedAt   *time.Time       `json:"deleted_at,omitempty" db:"deleted_at"`
}

// GuideBusiness link represents the relationship between a guide and a business.
type GuideBusiness struct {
	ID                uuid.UUID  `json:"id"                  db:"id"`
	GuideID           uuid.UUID  `json:"guide_id"            db:"guide_id"`
	BusinessID        uuid.UUID  `json:"business_id"         db:"business_id"`
	Status            LinkStatus `json:"status"              db:"status"`
	InvitedBy         *uuid.UUID `json:"invited_by"          db:"invited_by"`
	JoinedAt          *time.Time `json:"joined_at"           db:"joined_at"`
	TotalVisits       int        `json:"total_visits"        db:"total_visits"`
	TotalPointsEarned int        `json:"total_points_earned" db:"total_points_earned"`
	CreatedAt         time.Time  `json:"created_at"          db:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"          db:"updated_at"`
	DeletedAt         *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// ── Request types ─────────────────────────────────────────────────────────────

// CreateBusinessRequest is the payload for POST /businesses.
type CreateBusinessRequest struct {
	Name        string `json:"name"        binding:"required,min=2,max=255"`
	Description string `json:"description" binding:"max=2000"`
	Category    string `json:"category"    binding:"required"`
	Address     string `json:"address"     binding:"required,min=5,max=1000"`
	City        string `json:"city"        binding:"required,min=2,max=100"`
	Phone       string `json:"phone"       binding:"required,min=5,max=20"`
	Email       string `json:"email"       binding:"required,email"`
	Website     string `json:"website"     binding:"omitempty,max=500"`
	LogoURL     string `json:"logo_url"    binding:"omitempty,max=500"`
}

// UpdateBusinessRequest is the payload for PUT /businesses/:id (all fields optional).
type UpdateBusinessRequest struct {
	Name        *string `json:"name"        binding:"omitempty,min=2,max=255"`
	Description *string `json:"description" binding:"omitempty,max=2000"`
	Category    *string `json:"category"`
	Address     *string `json:"address"     binding:"omitempty,min=5,max=1000"`
	City        *string `json:"city"        binding:"omitempty,min=2,max=100"`
	Phone       *string `json:"phone"       binding:"omitempty,min=5,max=20"`
	Email       *string `json:"email"       binding:"omitempty,email"`
	Website     *string `json:"website"     binding:"omitempty,max=500"`
	LogoURL     *string `json:"logo_url"    binding:"omitempty,max=500"`
	IsActive    *bool   `json:"is_active"`
}

// InviteGuideRequest is the payload for POST /businesses/:id/invite.
type InviteGuideRequest struct {
	GuideID uuid.UUID `json:"guide_id" binding:"required"`
}

// UpdateLinkStatusRequest is the payload for PUT /businesses/:id/guides/:guide_id.
type UpdateLinkStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// JoinBusinessRequest carries optional metadata for a guide self-join.
type JoinBusinessRequest struct {
	Message string `json:"message" binding:"omitempty,max=500"`
}

// ── Response types ────────────────────────────────────────────────────────────

// BusinessListResponse is the paginated result for business listing endpoints.
type BusinessListResponse struct {
	Businesses []*Business    `json:"businesses"`
	Pagination PaginationMeta `json:"pagination"`
}

// GuideListResponse is the paginated result for guide listing within a business.
type GuideListResponse struct {
	Guides     []*GuideBusiness `json:"guides"`
	Pagination PaginationMeta   `json:"pagination"`
}
