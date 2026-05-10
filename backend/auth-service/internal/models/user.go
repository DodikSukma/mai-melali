// Package models defines the core domain structs and request/response types
// shared across the handler, service, and repository layers.
package models

import (
	"time"

	"github.com/google/uuid"
)

// Role constants define the three valid platform roles.
// These values must match the name column in the roles table.
const (
	RoleGuide         = "guide"
	RoleBusinessOwner = "business_owner"
	RoleAdmin         = "admin"
)

// ValidRoles is the set of roles a user may self-assign at registration.
// Admin role can only be assigned by existing admins.
var ValidRoles = map[string]bool{
	RoleGuide:         true,
	RoleBusinessOwner: true,
}

// User represents a platform user as stored in the database.
// The PasswordHash field is NEVER serialised to JSON — the json:"-" tag
// ensures it is excluded from all API responses.
type User struct {
	ID           uuid.UUID  `db:"id"            json:"id"`
	Email        string     `db:"email"         json:"email"`
	PasswordHash string     `db:"password_hash" json:"-"` // never expose
	FullName     string     `db:"full_name"     json:"full_name"`
	Phone        string     `db:"phone"         json:"phone"`
	AvatarURL    *string    `db:"avatar_url"    json:"avatar_url,omitempty"`
	IsVerified   bool       `db:"is_verified"   json:"is_verified"`
	IsActive     bool       `db:"is_active"     json:"is_active"`
	LastLoginAt  *time.Time `db:"last_login_at" json:"last_login_at,omitempty"`
	CreatedAt    time.Time  `db:"created_at"    json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at"    json:"updated_at"`
	DeletedAt    *time.Time `db:"deleted_at"    json:"-"` // soft delete — not in response
}

// UserProfile is the safe, public-facing view of a User.
// Returned in auth responses — only non-sensitive fields included.
type UserProfile struct {
	ID          uuid.UUID  `json:"id"`
	Email       string     `json:"email"`
	FullName    string     `json:"full_name"`
	Phone       string     `json:"phone"`
	AvatarURL   *string    `json:"avatar_url,omitempty"`
	IsVerified  bool       `json:"is_verified"`
	IsActive    bool       `json:"is_active"`
	Roles       []string   `json:"roles"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// ToProfile converts a User to its safe UserProfile representation.
// roles must be fetched separately from user_roles and passed in.
func (u *User) ToProfile(roles []string) UserProfile {
	return UserProfile{
		ID:          u.ID,
		Email:       u.Email,
		FullName:    u.FullName,
		Phone:       u.Phone,
		AvatarURL:   u.AvatarURL,
		IsVerified:  u.IsVerified,
		IsActive:    u.IsActive,
		Roles:       roles,
		LastLoginAt: u.LastLoginAt,
		CreatedAt:   u.CreatedAt,
	}
}

// RefreshToken represents a hashed refresh token session stored in the DB.
// The raw token is NEVER persisted — only its SHA-256 hex hash.
type RefreshToken struct {
	ID        uuid.UUID  `db:"id"`
	UserID    uuid.UUID  `db:"user_id"`
	TokenHash string     `db:"token_hash"` // SHA-256 hex of raw token
	ExpiresAt time.Time  `db:"expires_at"`
	IsRevoked bool       `db:"is_revoked"`
	RevokedAt *time.Time `db:"revoked_at"`
	IPAddress *string    `db:"ip_address"`
	UserAgent *string    `db:"user_agent"`
	CreatedAt time.Time  `db:"created_at"`
}

// RegisterRequest is the validated input for the register endpoint.
type RegisterRequest struct {
	FullName string `json:"full_name" binding:"required,min=2,max=255"`
	Email    string `json:"email"     binding:"required,email"`
	Password string `json:"password"  binding:"required,min=8"`
	Phone    string `json:"phone"     binding:"required"`
	Role     string `json:"role"      binding:"required,oneof=guide business_owner"`
}

// LoginRequest is the validated input for the login endpoint.
type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// RefreshRequest is the input for the token refresh endpoint.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// UpdateProfileRequest carries the allowed fields for profile updates.
// All fields are optional — only non-zero values are applied.
type UpdateProfileRequest struct {
	FullName  string `json:"full_name"  binding:"omitempty,min=2,max=255"`
	Phone     string `json:"phone"      binding:"omitempty"`
	AvatarURL string `json:"avatar_url" binding:"omitempty,url"`
}

// ChangePasswordRequest is the input for the change-password endpoint.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password"     binding:"required,min=8"`
}

// LoginResponse contains the tokens and user profile returned after login/refresh.
type LoginResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	TokenType    string      `json:"token_type"`  // always "Bearer"
	ExpiresIn    int         `json:"expires_in"`  // seconds until access token expires
	User         UserProfile `json:"user"`
}
