// Package models — standard API response envelope for the Point Service.
// Response shape is identical to the Auth Service so the frontend can
// use the same parsing logic for all MaiMelali microservices.
package models

import "time"

// APIResponse is the standard success response envelope.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Meta    Meta        `json:"meta"`
}

// APIError is the standard error response envelope.
type APIError struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Error   ErrorDetail `json:"error"`
	Meta    Meta        `json:"meta"`
}

// ErrorDetail carries machine-readable error information.
type ErrorDetail struct {
	Code    string       `json:"code"`
	Details []FieldError `json:"details"`
}

// FieldError describes a single validation failure on a request field.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Meta carries response metadata attached to every response.
type Meta struct {
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
}

// PaginationMeta is embedded in list responses.
type PaginationMeta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// ── Error codes ───────────────────────────────────────────────────────────────

const (
	// Auth / access
	ErrCodeUnauthorised = "UNAUTHORISED"
	ErrCodeForbidden    = "FORBIDDEN"
	ErrCodeTokenExpired = "TOKEN_EXPIRED"
	ErrCodeTokenInvalid = "TOKEN_INVALID"
	ErrCodeValidation   = "VALIDATION_ERROR"
	ErrCodeRateLimit    = "RATE_LIMIT_EXCEEDED"
	ErrCodeInternalServer = "INTERNAL_SERVER_ERROR"
	ErrCodeNotFound     = "NOT_FOUND"

	// Point domain
	ErrCodeInsufficientBalance = "INSUFFICIENT_BALANCE"
	ErrCodeInsufficientVisits  = "INSUFFICIENT_VISITS"
	ErrCodeRuleNotFound        = "RULE_NOT_FOUND"
	ErrCodeRedemptionNotFound  = "REDEMPTION_NOT_FOUND"
	ErrCodeRedemptionClosed    = "REDEMPTION_ALREADY_CLOSED"
	ErrCodeSelfEarn            = "SELF_EARN_NOT_ALLOWED"
	ErrCodePointsPositive      = "POINTS_MUST_BE_POSITIVE"
)

// ── Constructors ──────────────────────────────────────────────────────────────

// NewSuccess builds a standard success response with the given message and data payload.
func NewSuccess(message string, data interface{}) APIResponse {
	return APIResponse{Success: true, Message: message, Data: data, Meta: newMeta()}
}

// NewError builds a standard error response.
func NewError(message, code string) APIError {
	return APIError{
		Success: false,
		Message: message,
		Error:   ErrorDetail{Code: code, Details: []FieldError{}},
		Meta:    newMeta(),
	}
}

// NewValidationError builds an error response with per-field validation details.
func NewValidationError(fields []FieldError) APIError {
	return APIError{
		Success: false,
		Message: "Input tidak valid. Periksa kembali data yang kamu masukkan.",
		Error:   ErrorDetail{Code: ErrCodeValidation, Details: fields},
		Meta:    newMeta(),
	}
}

func newMeta() Meta {
	return Meta{Timestamp: time.Now().UTC(), Version: "v1"}
}
