// Package utils provides shared utility functions for the auth service:
// JWT token operations, password hashing, and input validation helpers.
package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JWTClaims extends the standard JWT registered claims with platform-specific
// fields embedded directly in the token payload.
type JWTClaims struct {
	UserID string   `json:"uid"`
	Email  string   `json:"email"`
	Roles  []string `json:"roles"`
	jwt.RegisteredClaims
}

// JWTManager handles token generation and validation.
// Construct it once at startup and inject it as a dependency.
type JWTManager struct {
	secret        []byte
	accessExpiry  time.Duration
	refreshExpiry time.Duration
}

// NewJWTManager creates a JWTManager with the provided secret and expiry durations.
// secret must be at least 32 bytes.
func NewJWTManager(secret string, accessExpiry, refreshExpiry time.Duration) *JWTManager {
	return &JWTManager{
		secret:        []byte(secret),
		accessExpiry:  accessExpiry,
		refreshExpiry: refreshExpiry,
	}
}

// GenerateAccessToken creates a signed HS256 JWT access token for the given user.
// The token encodes userID, email, and roles and expires after the configured duration.
func (m *JWTManager) GenerateAccessToken(userID uuid.UUID, email string, roles []string) (string, error) {
	now := time.Now()
	claims := JWTClaims{
		UserID: userID.String(),
		Email:  email,
		Roles:  roles,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.accessExpiry)),
			Issuer:    "maimelali-auth",
			ID:        uuid.New().String(), // jti — unique per token
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("jwt: sign access token: %w", err)
	}
	return signed, nil
}

// GenerateRefreshToken creates a cryptographically random refresh token string
// (a new UUID v4). The raw token is returned to the caller; only its hash
// should be persisted via HashToken.
// expiresAt returns the absolute expiry time to store in the database.
func (m *JWTManager) GenerateRefreshToken() (rawToken string, expiresAt time.Time) {
	rawToken = uuid.New().String()
	expiresAt = time.Now().Add(m.refreshExpiry)
	return rawToken, expiresAt
}

// HashToken computes the SHA-256 hex digest of a raw token string.
// Store this hash in the database instead of the raw token.
func HashToken(rawToken string) string {
	h := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(h[:])
}

// ValidateAccessToken parses and validates a signed JWT access token.
// Returns the claims on success, or a descriptive error on failure.
func (m *JWTManager) ValidateAccessToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&JWTClaims{},
		func(t *jwt.Token) (interface{}, error) {
			// Reject tokens signed with an unexpected algorithm.
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("jwt: unexpected signing method: %v", t.Header["alg"])
			}
			return m.secret, nil
		},
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrTokenInvalid
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, ErrTokenInvalid
	}
	return claims, nil
}

// AccessExpirySeconds returns the access token expiry duration in seconds,
// suitable for the expires_in field of login/refresh responses.
func (m *JWTManager) AccessExpirySeconds() int {
	return int(m.accessExpiry.Seconds())
}

// Sentinel errors for JWT validation. Callers should use errors.Is() to check.
var (
	ErrTokenExpired = errors.New("token has expired")
	ErrTokenInvalid = errors.New("token is invalid")
)
