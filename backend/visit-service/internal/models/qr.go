// Package models defines domain types for QR codes in the Visit Service.
package models

import (
	"time"

	"github.com/google/uuid"
)

// QRCode represents a scannable QR code belonging to a business.
type QRCode struct {
	ID          uuid.UUID  `json:"id"`
	BusinessID  uuid.UUID  `json:"business_id"`
	Code        string     `json:"code"`
	QRImageURL  *string    `json:"qr_image_url,omitempty"`
	IsActive    bool       `json:"is_active"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	ScanCount   int        `json:"scan_count"`
	CreatedBy   uuid.UUID  `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// GenerateQRRequest is the request body for generating a new QR code.
type GenerateQRRequest struct {
	ExpiresAt *time.Time `json:"expires_at"` // optional; nil = never expires
}

// GenerateQRResponse is the data payload returned after QR generation.
type GenerateQRResponse struct {
	QRID          uuid.UUID  `json:"qr_id"`
	BusinessID    uuid.UUID  `json:"business_id"`
	Code          string     `json:"code"`
	QRImageBase64 string     `json:"qr_image_base64"`
	ExpiresAt     *time.Time `json:"expires_at"`
	IsActive      bool       `json:"is_active"`
}

// ValidateQRResponse is returned when a guide previews a QR before scanning.
type ValidateQRResponse struct {
	Valid      bool             `json:"valid"`
	Code       string           `json:"code"`
	Business   BusinessSummary  `json:"business"`
	ExpiresAt  *time.Time       `json:"expires_at,omitempty"`
	ScanCount  int              `json:"scan_count"`
}

// BusinessSummary is a lightweight business snapshot embedded in QR/visit responses.
type BusinessSummary struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Category string    `json:"category"`
	City     string    `json:"city"`
}
