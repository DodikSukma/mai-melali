// Package utils — JWT validation helpers for the Point Service.
// The Point Service validates but never issues tokens; all tokens are
// signed by the Auth Service using the same shared HS256 secret.
package utils

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JWTClaims matches the exact payload shape produced by the Auth Service.
// Field names must match auth-service's JWTClaims struct.
type JWTClaims struct {
	UserID string   `json:"uid"`
	Email  string   `json:"email"`
	Roles  []string `json:"roles"`
	jwt.RegisteredClaims
}

// JWTManager validates access tokens issued by the Auth Service.
// Construct once at startup and inject as a dependency.
type JWTManager struct {
	secret       []byte
	accessExpiry time.Duration
}

// NewJWTManager creates a JWTManager with the provided shared secret.
// secret must be identical to the Auth Service's JWT_SECRET.
func NewJWTManager(secret string, accessExpiry time.Duration) *JWTManager {
	return &JWTManager{
		secret:       []byte(secret),
		accessExpiry: accessExpiry,
	}
}

// ValidateAccessToken parses and validates a signed JWT access token.
// Returns the claims on success, or a sentinel error on failure.
func (m *JWTManager) ValidateAccessToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&JWTClaims{},
		func(t *jwt.Token) (interface{}, error) {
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

// UserIDFromClaims parses the subject UUID from the claims subject field.
func UserIDFromClaims(claims *JWTClaims) (uuid.UUID, error) {
	return uuid.Parse(claims.UserID)
}

// HasRole returns true if the claims contain the specified role.
func HasRole(claims *JWTClaims, role string) bool {
	for _, r := range claims.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// Sentinel errors — callers use errors.Is() to check.
var (
	ErrTokenExpired = errors.New("token has expired")
	ErrTokenInvalid = errors.New("token is invalid")
)
