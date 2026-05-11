// Package models defines shared response types and error codes for the Visit Service.
package models

// APIResponse is the standard success envelope returned by all endpoints.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

// APIError is the standard error envelope returned on failures.
type APIError struct {
	Success bool      `json:"success"`
	Error   ErrorBody `json:"error"`
}

// ErrorBody carries the machine-readable code and human-readable message.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// PaginationMeta is embedded in list responses.
type PaginationMeta struct {
	Page    int `json:"page"`
	PerPage int `json:"per_page"`
	Total   int `json:"total"`
}

// Error code constants used across all Visit Service responses.
const (
	ErrCodeUnauthorized       = "UNAUTHORIZED"
	ErrCodeForbidden          = "FORBIDDEN"
	ErrCodeValidation         = "VALIDATION_ERROR"
	ErrCodeInternal           = "INTERNAL_ERROR"
	ErrCodeQRNotFound         = "QR_NOT_FOUND"
	ErrCodeQRInactive         = "QR_INACTIVE"
	ErrCodeQRExpired          = "QR_EXPIRED"
	ErrCodeQRNotOwner         = "QR_NOT_OWNER"
	ErrCodeDuplicateScan      = "DUPLICATE_SCAN"
	ErrCodeGuideNotRegistered = "GUIDE_NOT_REGISTERED"
	ErrCodeVisitNotFound      = "VISIT_NOT_FOUND"
	ErrCodeVisitNotOwner      = "VISIT_NOT_OWNER"
	ErrCodeVisitAlreadyClosed = "VISIT_ALREADY_CLOSED"
	ErrCodePointServiceDown   = "POINT_SERVICE_UNAVAILABLE"
)
