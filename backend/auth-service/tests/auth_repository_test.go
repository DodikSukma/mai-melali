// Package tests — repository layer tests.
// These tests require a live PostgreSQL instance. Run them with:
//   TEST_DB_DSN="postgres://postgres:postgres@localhost:5432/maimelali_test?sslmode=disable" go test ./tests/...
//
// Tests are skipped automatically when TEST_DB_DSN is not set,
// so the CI pipeline is not broken without a DB.
package tests

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/maimelali/auth-service/internal/models"
	"github.com/maimelali/auth-service/internal/repository"
	"github.com/maimelali/auth-service/internal/utils"
)

// getTestRepo returns a real postgresRepository connected to the test database.
// Skips the test if TEST_DB_DSN is not set in the environment.
func getTestRepo(t *testing.T) repository.AuthRepository {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("TEST_DB_DSN not set — skipping repository integration tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := repository.NewPostgresPool(ctx, dsn, 5, 2)
	require.NoError(t, err, "failed to connect to test database")

	t.Cleanup(func() { pool.Close() })
	return repository.NewPostgresRepository(pool)
}

// newTestUser creates a unique user fixture for each test run.
func newTestUser(t *testing.T) *models.User {
	t.Helper()
	hash, err := utils.HashPassword("Password1!")
	require.NoError(t, err)

	return &models.User{
		ID:           uuid.New(),
		Email:        "repo-test-" + uuid.New().String()[:8] + "@test.com",
		PasswordHash: hash,
		FullName:     "Repo Test User",
		Phone:        "+6281234567890",
		IsVerified:   false,
		IsActive:     true,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
}

// ── User tests ─────────────────────────────────────────────────────────────

func TestRepository_CreateUser_Success(t *testing.T) {
	repo := getTestRepo(t)
	ctx := context.Background()
	user := newTestUser(t)

	err := repo.CreateUser(ctx, user)
	require.NoError(t, err)

	// Verify we can find the user back
	found, err := repo.FindUserByEmail(ctx, user.Email)
	require.NoError(t, err)
	assert.Equal(t, user.ID, found.ID)
	assert.Equal(t, user.Email, found.Email)
	assert.Equal(t, user.FullName, found.FullName)
}

func TestRepository_FindUserByEmail_Success(t *testing.T) {
	repo := getTestRepo(t)
	ctx := context.Background()
	user := newTestUser(t)

	require.NoError(t, repo.CreateUser(ctx, user))

	found, err := repo.FindUserByEmail(ctx, user.Email)
	require.NoError(t, err)
	assert.Equal(t, user.ID, found.ID)
	assert.Equal(t, user.Email, found.Email)
	assert.Equal(t, user.PasswordHash, found.PasswordHash)
}

func TestRepository_FindUserByEmail_NotFound(t *testing.T) {
	repo := getTestRepo(t)
	ctx := context.Background()

	found, err := repo.FindUserByEmail(ctx, "does-not-exist-"+uuid.New().String()+"@test.com")
	assert.Nil(t, found)
	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}

func TestRepository_FindUserByID_Success(t *testing.T) {
	repo := getTestRepo(t)
	ctx := context.Background()
	user := newTestUser(t)

	require.NoError(t, repo.CreateUser(ctx, user))

	found, err := repo.FindUserByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, user.ID, found.ID)
}

func TestRepository_FindUserByID_NotFound(t *testing.T) {
	repo := getTestRepo(t)
	ctx := context.Background()

	found, err := repo.FindUserByID(ctx, uuid.New())
	assert.Nil(t, found)
	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}

func TestRepository_UpdateUser_Success(t *testing.T) {
	repo := getTestRepo(t)
	ctx := context.Background()
	user := newTestUser(t)

	require.NoError(t, repo.CreateUser(ctx, user))

	user.FullName = "Updated Name"
	err := repo.UpdateUser(ctx, user)
	require.NoError(t, err)

	found, err := repo.FindUserByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated Name", found.FullName)
}

// ── Role tests ─────────────────────────────────────────────────────────────

func TestRepository_AssignRole_Success(t *testing.T) {
	repo := getTestRepo(t)
	ctx := context.Background()
	user := newTestUser(t)

	require.NoError(t, repo.CreateUser(ctx, user))
	require.NoError(t, repo.AssignRole(ctx, user.ID, models.RoleGuide))

	roles, err := repo.GetUserRoles(ctx, user.ID)
	require.NoError(t, err)
	assert.Contains(t, roles, models.RoleGuide)
}

func TestRepository_AssignRole_Idempotent(t *testing.T) {
	repo := getTestRepo(t)
	ctx := context.Background()
	user := newTestUser(t)

	require.NoError(t, repo.CreateUser(ctx, user))

	// Assigning the same role twice should not return an error
	require.NoError(t, repo.AssignRole(ctx, user.ID, models.RoleGuide))
	require.NoError(t, repo.AssignRole(ctx, user.ID, models.RoleGuide))

	roles, err := repo.GetUserRoles(ctx, user.ID)
	require.NoError(t, err)
	count := 0
	for _, r := range roles {
		if r == models.RoleGuide {
			count++
		}
	}
	assert.Equal(t, 1, count, "role should appear exactly once even after duplicate assignment")
}

// ── Refresh token tests ────────────────────────────────────────────────────

func TestRepository_SaveRefreshToken_Success(t *testing.T) {
	repo := getTestRepo(t)
	ctx := context.Background()
	user := newTestUser(t)

	require.NoError(t, repo.CreateUser(ctx, user))

	rawToken := uuid.New().String()
	tokenHash := utils.HashToken(rawToken)
	token := &models.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		IsRevoked: false,
		CreatedAt: time.Now().UTC(),
	}

	require.NoError(t, repo.SaveRefreshToken(ctx, token))

	found, err := repo.FindRefreshToken(ctx, tokenHash)
	require.NoError(t, err)
	assert.Equal(t, token.ID, found.ID)
	assert.Equal(t, tokenHash, found.TokenHash)
	assert.False(t, found.IsRevoked)
}

func TestRepository_RevokeRefreshToken_Success(t *testing.T) {
	repo := getTestRepo(t)
	ctx := context.Background()
	user := newTestUser(t)

	require.NoError(t, repo.CreateUser(ctx, user))

	rawToken := uuid.New().String()
	tokenHash := utils.HashToken(rawToken)
	token := &models.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		IsRevoked: false,
		CreatedAt: time.Now().UTC(),
	}
	require.NoError(t, repo.SaveRefreshToken(ctx, token))

	// Revoke it
	require.NoError(t, repo.RevokeRefreshToken(ctx, tokenHash))

	// Should no longer be findable
	found, err := repo.FindRefreshToken(ctx, tokenHash)
	assert.Nil(t, found)
	assert.ErrorIs(t, err, repository.ErrTokenNotFound)
}

func TestRepository_CleanExpiredTokens(t *testing.T) {
	repo := getTestRepo(t)
	ctx := context.Background()
	user := newTestUser(t)

	require.NoError(t, repo.CreateUser(ctx, user))

	// Insert an already-expired token (expires 60 days in the past)
	expiredHash := utils.HashToken(uuid.New().String())
	expiredToken := &models.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: expiredHash,
		ExpiresAt: time.Now().Add(-60 * 24 * time.Hour), // 60 days ago
		IsRevoked: false,
		CreatedAt: time.Now().UTC(),
	}
	require.NoError(t, repo.SaveRefreshToken(ctx, expiredToken))

	deleted, err := repo.CleanExpiredTokens(ctx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, deleted, int64(1))
}
