// Package service implements all authentication business logic.
// This layer sits between the HTTP handlers and the repository.
// It enforces security policies, validates business rules, and orchestrates
// data operations. No SQL lives here — all DB access goes through the repository interface.
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/maimelali/auth-service/internal/models"
	"github.com/maimelali/auth-service/internal/repository"
	"github.com/maimelali/auth-service/internal/utils"
)

// AuthService handles all authentication business logic.
// It validates credentials, manages JWT tokens, enforces password policies,
// and implements refresh-token rotation.
type AuthService struct {
	repo    repository.AuthRepository
	jwt     *utils.JWTManager
	logger  *slog.Logger
}

// NewAuthService constructs an AuthService with its dependencies injected.
// All dependencies are required — the constructor panics on nil input to
// surface misconfiguration immediately at startup.
func NewAuthService(
	repo repository.AuthRepository,
	jwt *utils.JWTManager,
	logger *slog.Logger,
) *AuthService {
	if repo == nil {
		panic("service: NewAuthService: repo is nil")
	}
	if jwt == nil {
		panic("service: NewAuthService: jwt manager is nil")
	}
	if logger == nil {
		panic("service: NewAuthService: logger is nil")
	}
	return &AuthService{repo: repo, jwt: jwt, logger: logger}
}

// Register creates a new user account with the given role.
// It enforces:
//   - Email uniqueness
//   - Phone format (Indonesian: +62...)
//   - Password strength policy
//   - Role must be guide or business_owner (not admin)
//
// Returns the new user's profile and initial tokens on success.
func (s *AuthService) Register(ctx context.Context, req *models.RegisterRequest) (*models.LoginResponse, error) {
	// Normalise inputs
	req.Email = utils.NormaliseEmail(req.Email)
	req.Phone = utils.NormalisePhone(req.Phone)
	req.FullName = utils.SanitiseString(req.FullName)

	// Validate phone format
	if err := utils.ValidateIndonesianPhone(req.Phone); err != nil {
		return nil, &ServiceError{Code: models.ErrCodeValidation, Message: err.Error()}
	}

	// Validate password strength beyond basic length check
	if err := utils.ValidatePasswordStrength(req.Password); err != nil {
		return nil, &ServiceError{Code: models.ErrCodeWeakPassword, Message: err.Error()}
	}

	// Validate role
	if !utils.IsValidRole(req.Role) {
		return nil, &ServiceError{
			Code:    models.ErrCodeValidation,
			Message: "role harus 'guide' atau 'business_owner'",
		}
	}

	// Check email uniqueness
	existing, err := s.repo.FindUserByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, repository.ErrUserNotFound) {
		return nil, fmt.Errorf("service: register check email: %w", err)
	}
	if existing != nil {
		return nil, &ServiceError{
			Code:    models.ErrCodeEmailTaken,
			Message: "Email sudah terdaftar. Silakan gunakan email lain atau login.",
		}
	}

	// Hash password
	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("service: register hash password: %w", err)
	}

	// Build user entity
	now := time.Now().UTC()
	user := &models.User{
		ID:           uuid.New(),
		Email:        req.Email,
		PasswordHash: hash,
		FullName:     req.FullName,
		Phone:        req.Phone,
		IsVerified:   false,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	// Persist user
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("service: register create user: %w", err)
	}

	// Assign role
	if err := s.repo.AssignRole(ctx, user.ID, req.Role); err != nil {
		// Non-fatal for the user but we must log it
		s.logger.ErrorContext(ctx, "service: register assign role failed",
			slog.String("user_id", user.ID.String()),
			slog.String("role", req.Role),
			slog.String("error", err.Error()),
		)
	}

	s.logger.InfoContext(ctx, "user registered",
		slog.String("user_id", user.ID.String()),
		slog.String("email", user.Email),
		slog.String("role", req.Role),
	)

	// Issue tokens immediately so the user is logged in after registration
	return s.issueTokens(ctx, user, nil, nil)
}

// Login authenticates a user by email and password.
// Returns access token (15 min), refresh token (7 days), and user profile.
// Returns a service error if credentials are invalid or the account is inactive.
func (s *AuthService) Login(ctx context.Context, req *models.LoginRequest, ipAddress, userAgent string) (*models.LoginResponse, error) {
	req.Email = utils.NormaliseEmail(req.Email)

	// Fetch user
	user, err := s.repo.FindUserByEmail(ctx, req.Email)
	if errors.Is(err, repository.ErrUserNotFound) {
		// Use the same generic message for both not-found and wrong-password
		// to prevent email enumeration attacks.
		return nil, &ServiceError{
			Code:    models.ErrCodeInvalidCredentials,
			Message: "Email atau password salah.",
		}
	}
	if err != nil {
		return nil, fmt.Errorf("service: login find user: %w", err)
	}

	// Check account status
	if !user.IsActive {
		return nil, &ServiceError{
			Code:    models.ErrCodeInactiveAccount,
			Message: "Akun kamu tidak aktif. Hubungi support@maimelali.com untuk bantuan.",
		}
	}

	// Verify password
	if err := utils.CheckPassword(req.Password, user.PasswordHash); errors.Is(err, utils.ErrPasswordMismatch) {
		return nil, &ServiceError{
			Code:    models.ErrCodeInvalidCredentials,
			Message: "Email atau password salah.",
		}
	} else if err != nil {
		return nil, fmt.Errorf("service: login check password: %w", err)
	}

	// Update last login timestamp (non-fatal if it fails)
	if err := s.repo.UpdateLastLogin(ctx, user.ID); err != nil {
		s.logger.WarnContext(ctx, "service: login update last_login_at failed",
			slog.String("user_id", user.ID.String()),
			slog.String("error", err.Error()),
		)
	}

	s.logger.InfoContext(ctx, "user logged in",
		slog.String("user_id", user.ID.String()),
		slog.String("email", user.Email),
		slog.String("ip", ipAddress),
	)

	return s.issueTokens(ctx, user, &ipAddress, &userAgent)
}

// RefreshToken validates a refresh token and issues a new access + refresh token pair.
// The old refresh token is revoked immediately (token rotation).
// If the token is expired or revoked, an error is returned.
func (s *AuthService) RefreshToken(ctx context.Context, rawRefreshToken, ipAddress, userAgent string) (*models.LoginResponse, error) {
	tokenHash := utils.HashToken(rawRefreshToken)

	// Look up the token in the DB
	stored, err := s.repo.FindRefreshToken(ctx, tokenHash)
	if errors.Is(err, repository.ErrTokenNotFound) {
		return nil, &ServiceError{
			Code:    models.ErrCodeTokenInvalid,
			Message: "Refresh token tidak valid atau sudah kedaluwarsa. Silakan login kembali.",
		}
	}
	if err != nil {
		return nil, fmt.Errorf("service: refresh find token: %w", err)
	}

	// Revoke the old token immediately (rotation — one-time use)
	if err := s.repo.RevokeRefreshToken(ctx, tokenHash); err != nil {
		s.logger.WarnContext(ctx, "service: refresh revoke old token failed",
			slog.String("token_hash", tokenHash[:8]+"..."),
			slog.String("error", err.Error()),
		)
	}

	// Load the user
	user, err := s.repo.FindUserByID(ctx, stored.UserID)
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, &ServiceError{
			Code:    models.ErrCodeUserNotFound,
			Message: "Akun tidak ditemukan.",
		}
	}
	if err != nil {
		return nil, fmt.Errorf("service: refresh find user: %w", err)
	}

	if !user.IsActive {
		return nil, &ServiceError{
			Code:    models.ErrCodeInactiveAccount,
			Message: "Akun tidak aktif. Hubungi support@maimelali.com.",
		}
	}

	return s.issueTokens(ctx, user, &ipAddress, &userAgent)
}

// Logout revokes the given refresh token, ending that session.
// The access token will expire naturally — it is not denylist-tracked.
func (s *AuthService) Logout(ctx context.Context, rawRefreshToken string) error {
	tokenHash := utils.HashToken(rawRefreshToken)
	if err := s.repo.RevokeRefreshToken(ctx, tokenHash); err != nil {
		return fmt.Errorf("service: logout revoke token: %w", err)
	}
	return nil
}

// GetProfile retrieves the current user's profile including their assigned roles.
func (s *AuthService) GetProfile(ctx context.Context, userID uuid.UUID) (*models.UserProfile, error) {
	user, err := s.repo.FindUserByID(ctx, userID)
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, &ServiceError{
			Code:    models.ErrCodeUserNotFound,
			Message: "Pengguna tidak ditemukan.",
		}
	}
	if err != nil {
		return nil, fmt.Errorf("service: get profile: %w", err)
	}

	roles, err := s.repo.GetUserRoles(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("service: get profile roles: %w", err)
	}

	profile := user.ToProfile(roles)
	return &profile, nil
}

// UpdateProfile applies allowed profile field changes for the given user.
// Only non-empty fields in the request are applied.
func (s *AuthService) UpdateProfile(ctx context.Context, userID uuid.UUID, req *models.UpdateProfileRequest) (*models.UserProfile, error) {
	user, err := s.repo.FindUserByID(ctx, userID)
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, &ServiceError{
			Code:    models.ErrCodeUserNotFound,
			Message: "Pengguna tidak ditemukan.",
		}
	}
	if err != nil {
		return nil, fmt.Errorf("service: update profile find user: %w", err)
	}

	// Apply only the fields that were provided
	if req.FullName != "" {
		user.FullName = utils.SanitiseString(req.FullName)
	}
	if req.Phone != "" {
		phone := utils.NormalisePhone(req.Phone)
		if err := utils.ValidateIndonesianPhone(phone); err != nil {
			return nil, &ServiceError{Code: models.ErrCodeValidation, Message: err.Error()}
		}
		user.Phone = phone
	}
	if req.AvatarURL != "" {
		url := req.AvatarURL
		user.AvatarURL = &url
	}

	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("service: update profile save: %w", err)
	}

	roles, err := s.repo.GetUserRoles(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("service: update profile roles: %w", err)
	}

	profile := user.ToProfile(roles)
	return &profile, nil
}

// ChangePassword verifies the current password then replaces it with a new one.
// After a successful password change, all existing refresh tokens are revoked
// to force re-authentication on all devices.
func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, req *models.ChangePasswordRequest) error {
	user, err := s.repo.FindUserByID(ctx, userID)
	if errors.Is(err, repository.ErrUserNotFound) {
		return &ServiceError{Code: models.ErrCodeUserNotFound, Message: "Pengguna tidak ditemukan."}
	}
	if err != nil {
		return fmt.Errorf("service: change password find user: %w", err)
	}

	// Verify current password
	if err := utils.CheckPassword(req.CurrentPassword, user.PasswordHash); errors.Is(err, utils.ErrPasswordMismatch) {
		return &ServiceError{
			Code:    models.ErrCodeInvalidCredentials,
			Message: "Password saat ini salah.",
		}
	} else if err != nil {
		return fmt.Errorf("service: change password verify: %w", err)
	}

	// Enforce strength policy on new password
	if err := utils.ValidatePasswordStrength(req.NewPassword); err != nil {
		return &ServiceError{Code: models.ErrCodeWeakPassword, Message: err.Error()}
	}

	// Hash new password
	newHash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("service: change password hash: %w", err)
	}
	user.PasswordHash = newHash

	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return fmt.Errorf("service: change password update: %w", err)
	}

	// Revoke all sessions — force re-login on all devices
	if err := s.repo.RevokeAllUserTokens(ctx, userID); err != nil {
		s.logger.WarnContext(ctx, "service: change password revoke tokens failed",
			slog.String("user_id", userID.String()),
			slog.String("error", err.Error()),
		)
	}

	s.logger.InfoContext(ctx, "user changed password",
		slog.String("user_id", userID.String()),
	)
	return nil
}

// ── Private helpers ────────────────────────────────────────────────────────

// issueTokens generates and persists a fresh access + refresh token pair.
// ipAddress and userAgent are optional (may be nil) — they are stored for
// audit purposes only and never used in validation.
func (s *AuthService) issueTokens(
	ctx context.Context,
	user *models.User,
	ipAddress, userAgent *string,
) (*models.LoginResponse, error) {
	roles, err := s.repo.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("service: issue tokens get roles: %w", err)
	}

	// Generate access token
	accessToken, err := s.jwt.GenerateAccessToken(user.ID, user.Email, roles)
	if err != nil {
		return nil, fmt.Errorf("service: issue tokens generate access: %w", err)
	}

	// Generate refresh token (raw UUID string) and compute its hash
	rawRefresh, expiresAt := s.jwt.GenerateRefreshToken()
	tokenHash := utils.HashToken(rawRefresh)

	// Persist only the hash
	refreshRecord := &models.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		IsRevoked: false,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.repo.SaveRefreshToken(ctx, refreshRecord); err != nil {
		return nil, fmt.Errorf("service: issue tokens save refresh: %w", err)
	}

	profile := user.ToProfile(roles)
	return &models.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		TokenType:    "Bearer",
		ExpiresIn:    s.jwt.AccessExpirySeconds(),
		User:         profile,
	}, nil
}

// ── Service-level error type ───────────────────────────────────────────────

// ServiceError represents a predictable business-logic error with a
// machine-readable code for the API response and a human-readable message.
type ServiceError struct {
	Code    string
	Message string
}

// Error implements the error interface.
func (e *ServiceError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// IsServiceError returns true if err is a *ServiceError.
// Handlers use this to distinguish business errors from unexpected internal errors.
func IsServiceError(err error) (*ServiceError, bool) {
	var se *ServiceError
	ok := errors.As(err, &se)
	return se, ok
}
