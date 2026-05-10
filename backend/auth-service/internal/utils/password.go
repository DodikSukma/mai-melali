// Package utils — password hashing and strength validation helpers.
package utils

import (
	"errors"
	"fmt"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

// bcryptCost is the work factor for bcrypt. Cost 12 is ~250ms per hash on
// modern hardware — strong enough against brute-force but acceptable for UX.
// Do not lower this value in production.
const bcryptCost = 12

// HashPassword computes a bcrypt hash of the plaintext password.
// Returns the hash string suitable for storage in the database.
func HashPassword(plaintext string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plaintext), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("password: hash: %w", err)
	}
	return string(hash), nil
}

// CheckPassword compares a plaintext password against a stored bcrypt hash.
// Returns nil if the password matches, ErrPasswordMismatch otherwise.
// Other errors indicate an internal bcrypt failure.
func CheckPassword(plaintext, hash string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plaintext))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return ErrPasswordMismatch
	}
	if err != nil {
		return fmt.Errorf("password: compare: %w", err)
	}
	return nil
}

// ValidatePasswordStrength enforces the platform password policy:
//   - Minimum 8 characters
//   - At least one uppercase letter
//   - At least one digit
//   - At least one special character (non-alphanumeric)
//
// Returns a human-readable error message when the policy is not met.
func ValidatePasswordStrength(password string) error {
	if len(password) < 8 {
		return errors.New("password minimal 8 karakter")
	}

	var hasUpper, hasDigit, hasSpecial bool
	for _, ch := range password {
		switch {
		case unicode.IsUpper(ch):
			hasUpper = true
		case unicode.IsDigit(ch):
			hasDigit = true
		case !unicode.IsLetter(ch) && !unicode.IsDigit(ch):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return errors.New("password harus mengandung minimal satu huruf kapital")
	}
	if !hasDigit {
		return errors.New("password harus mengandung minimal satu angka")
	}
	if !hasSpecial {
		return errors.New("password harus mengandung minimal satu karakter spesial (contoh: !, @, #)")
	}

	return nil
}

// ErrPasswordMismatch is returned by CheckPassword when the password is wrong.
var ErrPasswordMismatch = errors.New("password does not match")
