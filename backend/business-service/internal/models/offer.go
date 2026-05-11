// Package models — domain types for offers and promotional campaigns.
package models

import (
	"time"

	"github.com/google/uuid"
)

// OfferType classifies the target metric for an offer.
type OfferType string

const (
	OfferTypeVisits OfferType = "visits" // guide must bring N guests
	OfferTypePoints OfferType = "points" // guide must accumulate N points
	OfferTypeBoth   OfferType = "both"   // guide must satisfy both visit and point targets
)

// Offer is a promotional campaign posted by a business owner to attract guides.
// Guides earn rewards by meeting the campaign's target criteria.
type Offer struct {
	ID                  uuid.UUID  `json:"id"                   db:"id"`
	BusinessID          uuid.UUID  `json:"business_id"          db:"business_id"`
	Title               string     `json:"title"                db:"title"`
	Description         string     `json:"description"          db:"description"`
	OfferType           OfferType  `json:"offer_type"           db:"offer_type"`
	TargetVisits        *int       `json:"target_visits"        db:"target_visits"`
	TargetPoints        *int       `json:"target_points"        db:"target_points"`
	RewardDescription   string     `json:"reward_description"   db:"reward_description"`
	RewardID            *uuid.UUID `json:"reward_id"            db:"reward_id"`
	PointsPerVisit      int        `json:"points_per_visit"     db:"points_per_visit"`
	IsActive            bool       `json:"is_active"            db:"is_active"`
	StartDate           time.Time  `json:"start_date"           db:"start_date"`
	EndDate             *time.Time `json:"end_date"             db:"end_date"`
	MaxParticipants     *int       `json:"max_participants"     db:"max_participants"`
	CurrentParticipants int        `json:"current_participants" db:"current_participants"`
	ImageURL            *string    `json:"image_url"            db:"image_url"`
	CreatedBy           uuid.UUID  `json:"created_by"           db:"created_by"`
	CreatedAt           time.Time  `json:"created_at"           db:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"           db:"updated_at"`
	DeletedAt           *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// OfferWithBusiness embeds a slim business summary alongside an offer.
// Used in the guide-facing browse endpoint.
type OfferWithBusiness struct {
	Offer
	Business BusinessSummary `json:"business"`
	DaysRemaining *int       `json:"days_remaining"` // nil if no end_date
}

// BusinessSummary is a slim projection of Business used in offer list responses.
type BusinessSummary struct {
	ID       uuid.UUID        `json:"id"`
	Name     string           `json:"name"`
	Category BusinessCategory `json:"category"`
	LogoURL  *string          `json:"logo_url"`
}

// ── Request types ─────────────────────────────────────────────────────────────

// CreateOfferRequest is the payload for POST /businesses/:id/offers.
type CreateOfferRequest struct {
	Title             string     `json:"title"              binding:"required,min=2,max=255"`
	Description       string     `json:"description"        binding:"max=2000"`
	OfferType         string     `json:"offer_type"         binding:"required"`
	TargetVisits      *int       `json:"target_visits"      binding:"omitempty,min=1"`
	TargetPoints      *int       `json:"target_points"      binding:"omitempty,min=1"`
	RewardDescription string     `json:"reward_description" binding:"required,min=2,max=1000"`
	RewardID          *uuid.UUID `json:"reward_id"`
	PointsPerVisit    int        `json:"points_per_visit"   binding:"min=0"`
	StartDate         time.Time  `json:"start_date"         binding:"required"`
	EndDate           *time.Time `json:"end_date"`
	MaxParticipants   *int       `json:"max_participants"   binding:"omitempty,min=1"`
	ImageURL          *string    `json:"image_url"          binding:"omitempty,max=500"`
}

// UpdateOfferRequest is the payload for PUT /businesses/:id/offers/:offer_id.
type UpdateOfferRequest struct {
	Title             *string    `json:"title"              binding:"omitempty,min=2,max=255"`
	Description       *string    `json:"description"        binding:"omitempty,max=2000"`
	RewardDescription *string    `json:"reward_description" binding:"omitempty,min=2,max=1000"`
	PointsPerVisit    *int       `json:"points_per_visit"   binding:"omitempty,min=0"`
	IsActive          *bool      `json:"is_active"`
	EndDate           *time.Time `json:"end_date"`
	MaxParticipants   *int       `json:"max_participants"   binding:"omitempty,min=1"`
	ImageURL          *string    `json:"image_url"          binding:"omitempty,max=500"`
}

// ── Response types ────────────────────────────────────────────────────────────

// OfferListResponse is the paginated result for offer browsing.
type OfferListResponse struct {
	Offers     []*OfferWithBusiness `json:"offers"`
	Pagination PaginationMeta       `json:"pagination"`
}

// SimpleOfferListResponse is the paginated result for business-scoped offer listing.
type SimpleOfferListResponse struct {
	Offers     []*Offer       `json:"offers"`
	Pagination PaginationMeta `json:"pagination"`
}
