// Package utils — input validation helpers for the Point Service.
package utils

import (
	"fmt"
	"strings"
)

// ValidTransactionTypes is the set of valid transaction type strings.
var ValidTransactionTypes = map[string]bool{
	"earn":       true,
	"redeem":     true,
	"adjustment": true,
}

// ValidRedemptionStatuses is the set of valid redemption status strings.
var ValidRedemptionStatuses = map[string]bool{
	"pending":   true,
	"approved":  true,
	"rejected":  true,
	"completed": true,
}

// IsValidTransactionType returns true if t is a known transaction type.
func IsValidTransactionType(t string) bool {
	return ValidTransactionTypes[strings.ToLower(t)]
}

// IsValidRedemptionStatus returns true if s is a known redemption status.
func IsValidRedemptionStatus(s string) bool {
	return ValidRedemptionStatuses[strings.ToLower(s)]
}

// ValidatePositiveInt returns an error if n is not > 0.
func ValidatePositiveInt(field string, n int) error {
	if n <= 0 {
		return fmt.Errorf("%s harus lebih dari 0", field)
	}
	return nil
}

// SanitiseString trims leading/trailing whitespace from user-provided text.
func SanitiseString(s string) string {
	return strings.TrimSpace(s)
}

// Clamp returns n clamped to [min, max].
func Clamp(n, min, max int) int {
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}
