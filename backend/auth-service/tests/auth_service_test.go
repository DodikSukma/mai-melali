// Package tests contains unit and integration tests for the auth service.
// Service tests use a mock repository so no real database is required.
package tests

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/maimelali/auth-service/internal/models"
	"github.com/maimelali/auth-service/internal/repository"
	"github.com/maimelali/auth-service/internal/service"
	"github.com/maimelali/auth-service/internal/utils"
)

// ── Mock repository ────────────────────────────────────────────────────────

// MockAuthRepository is a testify-based mock of the AuthRepository interface.
type MockAuthRepository struct {
	mock.Mock
}

func (m *MockAuthRepository) CreateUser(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockAuthRepository) FindUserByEmail(ctx context.Context, email string) (*models.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockAuthRepository) FindUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockAuthRepository) UpdateUser(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockAuthRepository) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *MockAuthRepository) AssignRole(ctx context.Context, userID uuid.UUID, roleName string) error {
	args := m.Called(ctx, userID, roleName)
	return args.Error(0)
}

func (m *MockAuthRepository) GetUserRoles(ctx context.Context, userID uuid.UUID) ([]string, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockAuthRepository) SaveRefreshToken(ctx context.Context, token *models.RefreshToken) error {
	args := m.Called(ctx, token)
	return args.Error(0)
}

func (m *MockAuthRepository) FindRefreshToken(ctx context.Context, tokenHash string) (*models.RefreshToken, error) {
	args := m.Called(ctx, tokenHash)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.RefreshToken), args.Error(1)
}

func (m *MockAuthRepository) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	args := m.Called(ctx, tokenHash)
	return args.Error(0)
}

func (m *MockAuthRepository) RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *MockAuthRepository) CleanExpiredTokens(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

// ── Test helpers ───────────────────────────────────────────────────────────

// newTestService constructs an AuthService backed by a mock repository.
func newTestService(t *testing.T) (*service.AuthService, *MockAuthRepository) {
	t.Helper()
	mockRepo := new(MockAuthRepository)
	jwtManager := utils.NewJWTManager("test-secret-key-min-32-chars-long-ok", 15*time.Minute, 7*24*time.Hour)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	svc := service.NewAuthService(mockRepo, jwtManager, logger)
	return svc, mockRepo
}

// hashedPassword returns a bcrypt hash of "Password1!" for test fixtures.
func hashedPassword(t *testing.T) string {
	t.Helper()
	h, err := utils.HashPassword("Password1!")
	require.NoError(t, err)
	return h
}

// activeUser returns a valid test User fixture.
func activeUser(t *testing.T) *models.User {
	t.Helper()
	return &models.User{
		ID:           uuid.New(),
		Email:        "wayan@test.com",
		PasswordHash: hashedPassword(t),
		FullName:     "Wayan Surya",
		Phone:        "+6281234567890",
		IsVerified:   true,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

// ── Register tests ─────────────────────────────────────────────────────────

func TestRegister_Success(t *testing.T) {
	svc, mockRepo := newTestService(t)
	ctx := context.Background()
	userID := uuid.New()

	req := &models.RegisterRequest{
		FullName: "Wayan Surya",
		Email:    "wayan@test.com",
		Password: "Password1!",
		Phone:    "+6281234567890",
		Role:     models.RoleGuide,
	}

	mockRepo.On("FindUserByEmail", ctx, "wayan@test.com").Return(nil, repository.ErrUserNotFound)
	mockRepo.On("CreateUser", ctx, mock.AnythingOfType("*models.User")).
		Run(func(args mock.Arguments) {
			u := args.Get(1).(*models.User)
			u.ID = userID // simulate DB returning the ID
		}).
		Return(nil)
	mockRepo.On("AssignRole", ctx, mock.AnythingOfType("uuid.UUID"), models.RoleGuide).Return(nil)
	mockRepo.On("GetUserRoles", ctx, mock.AnythingOfType("uuid.UUID")).Return([]string{models.RoleGuide}, nil)
	mockRepo.On("SaveRefreshToken", ctx, mock.AnythingOfType("*models.RefreshToken")).Return(nil)

	resp, err := svc.Register(ctx, req)

	require.NoError(t, err)
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
	assert.Equal(t, "Bearer", resp.TokenType)
	assert.Equal(t, "wayan@test.com", resp.User.Email)
	assert.Contains(t, resp.User.Roles, models.RoleGuide)
	mockRepo.AssertExpectations(t)
}

func TestRegister_DuplicateEmail(t *testing.T) {
	svc, mockRepo := newTestService(t)
	ctx := context.Background()

	req := &models.RegisterRequest{
		FullName: "Wayan Surya",
		Email:    "existing@test.com",
		Password: "Password1!",
		Phone:    "+6281234567890",
		Role:     models.RoleGuide,
	}

	existingUser := activeUser(t)
	existingUser.Email = "existing@test.com"
	mockRepo.On("FindUserByEmail", ctx, "existing@test.com").Return(existingUser, nil)

	resp, err := svc.Register(ctx, req)

	assert.Nil(t, resp)
	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeEmailTaken, se.Code)
	mockRepo.AssertExpectations(t)
}

func TestRegister_WeakPassword(t *testing.T) {
	svc, mockRepo := newTestService(t)
	ctx := context.Background()

	tests := []struct {
		name     string
		password string
	}{
		{"too short", "Abc1!"},
		{"no uppercase", "password1!"},
		{"no digit", "Password!"},
		{"no special", "Password1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &models.RegisterRequest{
				FullName: "Test",
				Email:    "test@test.com",
				Password: tt.password,
				Phone:    "+6281234567890",
				Role:     models.RoleGuide,
			}
			// FindUserByEmail is called before password check
			mockRepo.On("FindUserByEmail", ctx, "test@test.com").Return(nil, repository.ErrUserNotFound).Maybe()

			resp, err := svc.Register(ctx, req)
			assert.Nil(t, resp)
			require.Error(t, err)
			se, ok := service.IsServiceError(err)
			require.True(t, ok)
			assert.Equal(t, models.ErrCodeWeakPassword, se.Code)
		})
	}
}

// ── Login tests ────────────────────────────────────────────────────────────

func TestLogin_Success(t *testing.T) {
	svc, mockRepo := newTestService(t)
	ctx := context.Background()
	user := activeUser(t)

	req := &models.LoginRequest{Email: user.Email, Password: "Password1!"}

	mockRepo.On("FindUserByEmail", ctx, user.Email).Return(user, nil)
	mockRepo.On("UpdateLastLogin", ctx, user.ID).Return(nil)
	mockRepo.On("GetUserRoles", ctx, user.ID).Return([]string{models.RoleGuide}, nil)
	mockRepo.On("SaveRefreshToken", ctx, mock.AnythingOfType("*models.RefreshToken")).Return(nil)

	resp, err := svc.Login(ctx, req, "127.0.0.1", "TestAgent/1.0")

	require.NoError(t, err)
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
	assert.Equal(t, user.Email, resp.User.Email)
	mockRepo.AssertExpectations(t)
}

func TestLogin_InvalidPassword(t *testing.T) {
	svc, mockRepo := newTestService(t)
	ctx := context.Background()
	user := activeUser(t)

	req := &models.LoginRequest{Email: user.Email, Password: "WrongPassword1!"}
	mockRepo.On("FindUserByEmail", ctx, user.Email).Return(user, nil)

	resp, err := svc.Login(ctx, req, "127.0.0.1", "TestAgent/1.0")

	assert.Nil(t, resp)
	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeInvalidCredentials, se.Code)
	mockRepo.AssertExpectations(t)
}

func TestLogin_UserNotFound(t *testing.T) {
	svc, mockRepo := newTestService(t)
	ctx := context.Background()

	req := &models.LoginRequest{Email: "nobody@test.com", Password: "Password1!"}
	mockRepo.On("FindUserByEmail", ctx, "nobody@test.com").Return(nil, repository.ErrUserNotFound)

	resp, err := svc.Login(ctx, req, "127.0.0.1", "TestAgent/1.0")

	assert.Nil(t, resp)
	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	// Must return the same error as wrong-password to prevent email enumeration
	assert.Equal(t, models.ErrCodeInvalidCredentials, se.Code)
}

func TestLogin_InactiveAccount(t *testing.T) {
	svc, mockRepo := newTestService(t)
	ctx := context.Background()
	user := activeUser(t)
	user.IsActive = false

	req := &models.LoginRequest{Email: user.Email, Password: "Password1!"}
	mockRepo.On("FindUserByEmail", ctx, user.Email).Return(user, nil)

	resp, err := svc.Login(ctx, req, "127.0.0.1", "TestAgent/1.0")

	assert.Nil(t, resp)
	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeInactiveAccount, se.Code)
}

// ── Refresh token tests ────────────────────────────────────────────────────

func TestRefreshToken_Success(t *testing.T) {
	svc, mockRepo := newTestService(t)
	ctx := context.Background()
	user := activeUser(t)

	rawToken := uuid.New().String()
	tokenHash := utils.HashToken(rawToken)
	storedToken := &models.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		IsRevoked: false,
		CreatedAt: time.Now(),
	}

	mockRepo.On("FindRefreshToken", ctx, tokenHash).Return(storedToken, nil)
	mockRepo.On("RevokeRefreshToken", ctx, tokenHash).Return(nil)
	mockRepo.On("FindUserByID", ctx, user.ID).Return(user, nil)
	mockRepo.On("GetUserRoles", ctx, user.ID).Return([]string{models.RoleGuide}, nil)
	mockRepo.On("SaveRefreshToken", ctx, mock.AnythingOfType("*models.RefreshToken")).Return(nil)

	resp, err := svc.RefreshToken(ctx, rawToken, "127.0.0.1", "TestAgent/1.0")

	require.NoError(t, err)
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
	assert.NotEqual(t, rawToken, resp.RefreshToken, "new refresh token must differ from old")
	mockRepo.AssertExpectations(t)
}

func TestRefreshToken_NotFound(t *testing.T) {
	svc, mockRepo := newTestService(t)
	ctx := context.Background()

	rawToken := uuid.New().String()
	tokenHash := utils.HashToken(rawToken)
	mockRepo.On("FindRefreshToken", ctx, tokenHash).Return(nil, repository.ErrTokenNotFound)

	resp, err := svc.RefreshToken(ctx, rawToken, "127.0.0.1", "TestAgent/1.0")

	assert.Nil(t, resp)
	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeTokenInvalid, se.Code)
}

// ── ChangePassword tests ───────────────────────────────────────────────────

func TestChangePassword_Success(t *testing.T) {
	svc, mockRepo := newTestService(t)
	ctx := context.Background()
	user := activeUser(t)

	req := &models.ChangePasswordRequest{
		CurrentPassword: "Password1!",
		NewPassword:     "NewPassword2@",
	}

	mockRepo.On("FindUserByID", ctx, user.ID).Return(user, nil)
	mockRepo.On("UpdateUser", ctx, mock.AnythingOfType("*models.User")).Return(nil)
	mockRepo.On("RevokeAllUserTokens", ctx, user.ID).Return(nil)

	err := svc.ChangePassword(ctx, user.ID, req)
	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestChangePassword_WrongCurrentPassword(t *testing.T) {
	svc, mockRepo := newTestService(t)
	ctx := context.Background()
	user := activeUser(t)

	req := &models.ChangePasswordRequest{
		CurrentPassword: "WrongPassword1!",
		NewPassword:     "NewPassword2@",
	}

	mockRepo.On("FindUserByID", ctx, user.ID).Return(user, nil)

	err := svc.ChangePassword(ctx, user.ID, req)
	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeInvalidCredentials, se.Code)

	// UpdateUser must NOT be called
	mockRepo.AssertNotCalled(t, "UpdateUser")
}

// Ensure mock satisfies the interface at compile time.
var _ repository.AuthRepository = (*MockAuthRepository)(nil)

// Ensure errors package is used.
var _ = errors.New
