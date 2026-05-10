// Package models — standard API response envelope.
// ALL endpoints must return responses wrapped in these structs.
// This ensures a consistent shape that frontend and API consumers can rely on.
package models

import (
	"time"
)

// APIResponse is the standard success response envelope.
// Every successful API call wraps its payload in this struct.
//
// Example JSON:
//
//	{
//	  "success": true,
//	  "message": "Login berhasil",
//	  "data": { ... },
//	  "meta": { "timestamp": "...", "version": "v1" }
//	}
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Meta    Meta        `json:"meta"`
}

// APIError is the standard error response envelope.
// Returned for all 4xx and 5xx responses.
//
// Example JSON:
//
//	{
//	  "success": false,
//	  "message": "Email atau password salah",
//	  "error": { "code": "INVALID_CREDENTIALS", "details": [] },
//	  "meta": { "timestamp": "...", "version": "v1" }
//	}
type APIError struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Error   ErrorDetail `json:"error"`
	Meta    Meta        `json:"meta"`
}

// ErrorDetail carries machine-readable error information.
type ErrorDetail struct {
	Code    string        `json:"code"`
	Details []FieldError  `json:"details"` // populated for validation errors
}

// FieldError describes a single validation failure on a specific field.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Meta carries response metadata attached to every response.
type Meta struct {
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
}

// Application-level error codes — use these constants instead of inline strings.
const (
	ErrCodeInvalidCredentials = "INVALID_CREDENTIALS"
	ErrCodeUserNotFound       = "USER_NOT_FOUND"
	ErrCodeEmailTaken         = "EMAIL_ALREADY_EXISTS"
	ErrCodePhoneTaken         = "PHONE_ALREADY_EXISTS"
	ErrCodeTokenExpired       = "TOKEN_EXPIRED"
	ErrCodeTokenInvalid       = "TOKEN_INVALID"
	ErrCodeTokenRevoked       = "TOKEN_REVOKED"
	ErrCodeUnauthorised       = "UNAUTHORISED"
	ErrCodeForbidden          = "FORBIDDEN"
	ErrCodeValidation         = "VALIDATION_ERROR"
	ErrCodeRateLimit          = "RATE_LIMIT_EXCEEDED"
	ErrCodeInactiveAccount    = "ACCOUNT_INACTIVE"
	ErrCodeInternalServer     = "INTERNAL_SERVER_ERROR"
	ErrCodeWeakPassword       = "PASSWORD_TOO_WEAK"
)

// NewSuccess builds a standard success response with the given message and data payload.
func NewSuccess(message string, data interface{}) APIResponse {
	return APIResponse{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    newMeta(),
	}
}

// NewError builds a standard error response.
func NewError(message, code string) APIError {
	return APIError{
		Success: false,
		Message: message,
		Error: ErrorDetail{
			Code:    code,
			Details: []FieldError{},
		},
		Meta: newMeta(),
	}
}

// NewValidationError builds an error response with per-field validation details.
func NewValidationError(fields []FieldError) APIError {
	return APIError{
		Success: false,
		Message: "Input tidak valid. Periksa kembali data yang kamu masukkan.",
		Error: ErrorDetail{
			Code:    ErrCodeValidation,
			Details: fields,
		},
		Meta: newMeta(),
	}
}

// newMeta constructs the Meta struct with the current timestamp and API version.
func newMeta() Meta {
	return Meta{
		Timestamp: time.Now().UTC(),
		Version:   "v1",
	}
}
