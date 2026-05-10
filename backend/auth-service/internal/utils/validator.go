// Package utils — input validation helpers beyond what gin's binding tags provide.
package utils

import (
	"errors"
	"regexp"
	"strings"
)

// indonesianPhoneRegex validates Indonesian mobile numbers.
// Accepted format: +62 followed by 8–13 digits (e.g. +6281234567890).
var indonesianPhoneRegex = regexp.MustCompile(`^\+62[0-9]{8,13}$`)

// ValidateIndonesianPhone checks that the phone number matches the
// Indonesian mobile format (+62xxxxxxxxxx).
func ValidateIndonesianPhone(phone string) error {
	if !indonesianPhoneRegex.MatchString(phone) {
		return errors.New("nomor HP harus format Indonesia: +628xxxxxxxxxx")
	}
	return nil
}

// NormaliseEmail lowercases and trims whitespace from an email address.
// Call this before storing or comparing email addresses to avoid case-sensitivity bugs.
func NormaliseEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// NormalisePhone trims whitespace and normalises a phone number.
func NormalisePhone(phone string) string {
	return strings.TrimSpace(phone)
}

// validSelfAssignableRoles is the set of roles a user may choose at registration.
// Admin role can only be granted by an existing admin, never self-assigned.
var validSelfAssignableRoles = map[string]bool{
	"guide":          true,
	"business_owner": true,
}

// IsValidRole returns true if the given role string is one of the
// self-assignable roles (guide or business_owner).
func IsValidRole(role string) bool {
	return validSelfAssignableRoles[role]
}

// SanitiseString trims leading/trailing whitespace from user-provided strings.
// Use on all free-text input before storing or processing.
func SanitiseString(s string) string {
	return strings.TrimSpace(s)
}
