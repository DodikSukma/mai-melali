// Package models defines domain types for visits in the Visit Service.
package models

import (
	"time"

	"github.com/google/uuid"
)

// VisitStatus represents the lifecycle state of a visit record.
type VisitStatus string

const (
	// VisitStatusPending means the visit is recorded but not yet confirmed.
	VisitStatusPending VisitStatus = "pending"
	// VisitStatusConfirmed means the visit has been confirmed (auto or manual).
	VisitStatusConfirmed VisitStatus = "confirmed"
	// VisitStatusRejected means the visit was rejected by the business owner.
	VisitStatusRejected VisitStatus = "rejected"
)

// Visit represents a single recorded visit from a QR scan.
type Visit struct {
	ID          uuid.UUID   `json:"id"`
	GuideID     uuid.UUID   `json:"guide_id"`
	BusinessID  uuid.UUID   `json:"business_id"`
	QRCodeID    uuid.UUID   `json:"qr_code_id"`
	OfferID     *uuid.UUID  `json:"offer_id,omitempty"`
	PointsEarned int        `json:"points_earned"`
	VisitDate   time.Time   `json:"visit_date"`
	Notes       *string     `json:"notes,omitempty"`
	Status      VisitStatus `json:"status"`
	ConfirmedBy *uuid.UUID  `json:"confirmed_by,omitempty"`
	ConfirmedAt *time.Time  `json:"confirmed_at,omitempty"`
	IPAddress   *string     `json:"ip_address,omitempty"`
	DeviceInfo  *string     `json:"device_info,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// ScanRequest is the body sent by a guide when scanning a QR code.
type ScanRequest struct {
	QRCode  string     `json:"qr_code"  binding:"required"`
	OfferID *uuid.UUID `json:"offer_id"`
	Notes   *string    `json:"notes"`
}

// ScanResponse is the data returned after a successful scan.
type ScanResponse struct {
	VisitID      uuid.UUID       `json:"visit_id"`
	Business     BusinessSummary `json:"business"`
	PointsEarned int             `json:"points_earned"`
	TotalPoints  int             `json:"total_points"`
	VisitDate    time.Time       `json:"visit_date"`
	Status       VisitStatus     `json:"status"`
	Message      string          `json:"message"`
}

// VisitListResponse is a single row returned in paginated visit lists.
type VisitListResponse struct {
	ID           uuid.UUID       `json:"id"`
	Business     BusinessSummary `json:"business"`
	PointsEarned int             `json:"points_earned"`
	VisitDate    time.Time       `json:"visit_date"`
	Status       VisitStatus     `json:"status"`
	Notes        *string         `json:"notes,omitempty"`
}

// ConfirmRejectRequest is sent when a business owner confirms or rejects a visit.
type ConfirmRejectRequest struct {
	Notes *string `json:"notes"`
}

// TopBusiness is one row in the guide stats top-businesses list.
type TopBusiness struct {
	BusinessID   uuid.UUID `json:"business_id"`
	BusinessName string    `json:"business_name"`
	VisitCount   int       `json:"visit_count"`
	PointsEarned int       `json:"points_earned"`
}

// GuideStatsResponse is returned by GET /visits/stats.
type GuideStatsResponse struct {
	TotalVisits       int           `json:"total_visits"`
	TotalPointsEarned int           `json:"total_points_earned"`
	VisitsThisMonth   int           `json:"visits_this_month"`
	PointsThisMonth   int           `json:"points_this_month"`
	TopBusinesses     []TopBusiness `json:"top_businesses"`
}

// BusinessStatsResponse is returned by GET /visits/stats/:business_id.
type BusinessStatsResponse struct {
	BusinessID        uuid.UUID    `json:"business_id"`
	TotalVisits       int          `json:"total_visits"`
	VisitsThisMonth   int          `json:"visits_this_month"`
	TotalPointsGiven  int          `json:"total_points_given"`
	UniqueGuides      int          `json:"unique_guides"`
	TopGuides         []TopGuide   `json:"top_guides"`
}

// TopGuide is one row in the business stats top-guides list.
type TopGuide struct {
	GuideID     uuid.UUID `json:"guide_id"`
	VisitCount  int       `json:"visit_count"`
	PointsEarned int      `json:"points_earned"`
}
