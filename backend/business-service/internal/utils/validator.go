// Package utils — validation helpers and pure utility functions for the Business Service.
package utils

import "strings"

// ValidBusinessCategories is the set of allowed business category strings.
var ValidBusinessCategories = map[string]bool{
	"spa": true, "restaurant": true, "activity": true,
	"souvenir": true, "transport": true, "other": true,
}

// ValidOfferTypes is the set of allowed offer type strings.
var ValidOfferTypes = map[string]bool{
	"visits": true, "points": true, "both": true,
}

// ValidLinkStatuses is the set of allowed guide-business link status strings.
var ValidLinkStatuses = map[string]bool{
	"pending": true, "active": true, "inactive": true,
}

// IsValidCategory returns true if s is a recognised business category.
func IsValidCategory(s string) bool {
	return ValidBusinessCategories[strings.ToLower(s)]
}

// IsValidOfferType returns true if s is a recognised offer type.
func IsValidOfferType(s string) bool {
	return ValidOfferTypes[strings.ToLower(s)]
}

// IsValidLinkStatus returns true if s is a recognised guide-business link status.
func IsValidLinkStatus(s string) bool {
	return ValidLinkStatuses[strings.ToLower(s)]
}

// SanitiseString trims leading/trailing whitespace from a string.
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

// DefaultInt returns val if it is > 0, otherwise returns defaultVal.
func DefaultInt(val, defaultVal int) int {
	if val > 0 {
		return val
	}
	return defaultVal
}
