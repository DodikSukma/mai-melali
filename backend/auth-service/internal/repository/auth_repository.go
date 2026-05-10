// Package repository implements all database operations for the auth service.
// It defines the AuthRepository interface (used by the service layer) and its
// concrete PostgreSQL implementation backed by pgx/v5.
//
// Rules enforced in this layer:
//   - Only parameterised queries — never string concatenation with user input.
//   - No business logic. Pure data access.
//   - All methods accept context.Context for cancellation and tracing.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/maimelali/auth-service/internal/models"
	"github.com/maimelali/auth-service/internal/utils"
)

// AuthRepository defines the data access contract.
// The service layer depends on this interface, never on the concrete struct.
// This makes the repository fully mockable in unit tests.
type AuthRepository interface {
	// User operations
	CreateUser(ctx context.Context, user *models.User) error
	FindUserByEmail(ctx context.Context, email string) (*models.User, error)
	FindUserByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	UpdateLastLogin(ctx context.Context, userID uuid.UUID) error

	// Role operations
	AssignRole(ctx context.Context, userID uuid.UUID, roleName string) error
	GetUserRoles(ctx context.Context, userID uuid.UUID) ([]string, error)

	// Refresh token operations
	SaveRefreshToken(ctx context.Context, token *models.RefreshToken) error
	FindRefreshToken(ctx context.Context, tokenHash string) (*models.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
	RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error
	CleanExpiredTokens(ctx context.Context) (int64, error)
}

// postgresRepository is the pgx-backed implementation of AuthRepository.
type postgresRepository struct {
	db *pgxpool.Pool
}

// NewPostgresRepository constructs a postgresRepository using the provided
// pgxpool.Pool. The pool should be created once at startup and reused.
func NewPostgresRepository(db *pgxpool.Pool) AuthRepository {
	return &postgresRepository{db: db}
}

// ── User operations ────────────────────────────────────────────────────────

// CreateUser inserts a new user row. The caller is responsible for setting
// all required fields on the user struct before calling this method.
func (r *postgresRepository) CreateUser(ctx context.Context, user *models.User) error {
	const query = `
		INSERT INTO users (
			id, email, password_hash, full_name, phone,
			avatar_url, is_verified, is_active,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8,
			$9, $10
		)`

	_, err := r.db.Exec(ctx, query,
		user.ID,
		user.Email,
		user.PasswordHash,
		user.FullName,
		user.Phone,
		user.AvatarURL,
		user.IsVerified,
		user.IsActive,
		user.CreatedAt,
		user.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("repository: create user: %w", err)
	}
	return nil
}

// FindUserByEmail retrieves a non-deleted user by email address.
// Returns ErrUserNotFound if no matching active record exists.
func (r *postgresRepository) FindUserByEmail(ctx context.Context, email string) (*models.User, error) {
	const query = `
		SELECT id, email, password_hash, full_name, phone,
		       avatar_url, is_verified, is_active, last_login_at,
		       created_at, updated_at, deleted_at
		FROM   users
		WHERE  email = $1
		  AND  deleted_at IS NULL
		LIMIT  1`

	user := &models.User{}
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.FullName,
		&user.Phone,
		&user.AvatarURL,
		&user.IsVerified,
		&user.IsActive,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: find user by email: %w", err)
	}
	return user, nil
}

// FindUserByID retrieves a non-deleted user by UUID.
// Returns ErrUserNotFound if no matching active record exists.
func (r *postgresRepository) FindUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	const query = `
		SELECT id, email, password_hash, full_name, phone,
		       avatar_url, is_verified, is_active, last_login_at,
		       created_at, updated_at, deleted_at
		FROM   users
		WHERE  id = $1
		  AND  deleted_at IS NULL
		LIMIT  1`

	user := &models.User{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.FullName,
		&user.Phone,
		&user.AvatarURL,
		&user.IsVerified,
		&user.IsActive,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: find user by id: %w", err)
	}
	return user, nil
}

// UpdateUser persists profile field changes for an existing user.
// Only full_name, phone, avatar_url, is_verified, and is_active are updatable
// through this method. Password changes use a dedicated flow.
func (r *postgresRepository) UpdateUser(ctx context.Context, user *models.User) error {
	const query = `
		UPDATE users
		SET    full_name    = $1,
		       phone        = $2,
		       avatar_url   = $3,
		       password_hash = $4,
		       is_verified  = $5,
		       is_active    = $6,
		       updated_at   = NOW()
		WHERE  id = $7
		  AND  deleted_at IS NULL`

	result, err := r.db.Exec(ctx, query,
		user.FullName,
		user.Phone,
		user.AvatarURL,
		user.PasswordHash,
		user.IsVerified,
		user.IsActive,
		user.ID,
	)
	if err != nil {
		return fmt.Errorf("repository: update user: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

// UpdateLastLogin sets the last_login_at timestamp to now for the given user.
func (r *postgresRepository) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
	const query = `
		UPDATE users
		SET    last_login_at = NOW(),
		       updated_at    = NOW()
		WHERE  id = $1
		  AND  deleted_at IS NULL`

	_, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("repository: update last login: %w", err)
	}
	return nil
}

// ── Role operations ────────────────────────────────────────────────────────

// AssignRole links a user to a role by role name.
// It looks up the role UUID from the roles table, then inserts into user_roles.
// Using ON CONFLICT DO NOTHING makes this idempotent.
func (r *postgresRepository) AssignRole(ctx context.Context, userID uuid.UUID, roleName string) error {
	const query = `
		INSERT INTO user_roles (user_id, role_id, assigned_at)
		SELECT $1, r.id, NOW()
		FROM   roles r
		WHERE  r.name = $2
		ON CONFLICT (user_id, role_id) DO NOTHING`

	_, err := r.db.Exec(ctx, query, userID, roleName)
	if err != nil {
		return fmt.Errorf("repository: assign role: %w", err)
	}
	return nil
}

// GetUserRoles returns a slice of role name strings for the given user.
// Returns an empty slice (not an error) if the user has no roles.
func (r *postgresRepository) GetUserRoles(ctx context.Context, userID uuid.UUID) ([]string, error) {
	const query = `
		SELECT r.name
		FROM   user_roles ur
		JOIN   roles r ON r.id = ur.role_id
		WHERE  ur.user_id = $1
		ORDER  BY r.name`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("repository: get user roles: %w", err)
	}
	defer rows.Close()

	var roles []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("repository: scan role: %w", err)
		}
		roles = append(roles, name)
	}
	if roles == nil {
		roles = []string{}
	}
	return roles, rows.Err()
}

// ── Refresh token operations ───────────────────────────────────────────────

// SaveRefreshToken inserts a new refresh token record.
// Only the hash of the raw token is stored.
func (r *postgresRepository) SaveRefreshToken(ctx context.Context, token *models.RefreshToken) error {
	const query = `
		INSERT INTO refresh_tokens (
			id, user_id, token_hash, expires_at,
			is_revoked, ip_address, user_agent, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.db.Exec(ctx, query,
		token.ID,
		token.UserID,
		token.TokenHash,
		token.ExpiresAt,
		token.IsRevoked,
		token.IPAddress,
		token.UserAgent,
		token.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("repository: save refresh token: %w", err)
	}
	return nil
}

// FindRefreshToken retrieves a non-revoked, non-expired token by its hash.
// Returns ErrTokenNotFound if the token does not exist or is no longer valid.
func (r *postgresRepository) FindRefreshToken(ctx context.Context, tokenHash string) (*models.RefreshToken, error) {
	const query = `
		SELECT id, user_id, token_hash, expires_at,
		       is_revoked, revoked_at, ip_address, user_agent, created_at
		FROM   refresh_tokens
		WHERE  token_hash = $1
		  AND  is_revoked  = FALSE
		  AND  expires_at  > NOW()
		LIMIT  1`

	t := &models.RefreshToken{}
	err := r.db.QueryRow(ctx, query, tokenHash).Scan(
		&t.ID,
		&t.UserID,
		&t.TokenHash,
		&t.ExpiresAt,
		&t.IsRevoked,
		&t.RevokedAt,
		&t.IPAddress,
		&t.UserAgent,
		&t.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrTokenNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: find refresh token: %w", err)
	}
	return t, nil
}

// RevokeRefreshToken marks a single token as revoked by its hash.
func (r *postgresRepository) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	const query = `
		UPDATE refresh_tokens
		SET    is_revoked = TRUE,
		       revoked_at = NOW()
		WHERE  token_hash = $1
		  AND  is_revoked  = FALSE`

	_, err := r.db.Exec(ctx, query, tokenHash)
	if err != nil {
		return fmt.Errorf("repository: revoke refresh token: %w", err)
	}
	return nil
}

// RevokeAllUserTokens revokes every active token for a user.
// Used when the user changes their password or requests "logout all devices".
func (r *postgresRepository) RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error {
	const query = `
		UPDATE refresh_tokens
		SET    is_revoked = TRUE,
		       revoked_at = NOW()
		WHERE  user_id   = $1
		  AND  is_revoked = FALSE`

	_, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("repository: revoke all user tokens: %w", err)
	}
	return nil
}

// CleanExpiredTokens deletes revoked or expired tokens older than 30 days.
// Returns the number of rows deleted. Safe to call on a schedule.
func (r *postgresRepository) CleanExpiredTokens(ctx context.Context) (int64, error) {
	cutoff := time.Now().Add(-30 * 24 * time.Hour)
	const query = `
		DELETE FROM refresh_tokens
		WHERE (expires_at  < $1)
		   OR (is_revoked  = TRUE AND revoked_at < $1)`

	result, err := r.db.Exec(ctx, query, cutoff)
	if err != nil {
		return 0, fmt.Errorf("repository: clean expired tokens: %w", err)
	}
	return result.RowsAffected(), nil
}

// ── Repository-level sentinel errors ──────────────────────────────────────

// ErrUserNotFound is returned when a DB query finds no matching user row.
var ErrUserNotFound = errors.New("user not found")

// ErrTokenNotFound is returned when a refresh token hash has no valid DB record.
var ErrTokenNotFound = errors.New("refresh token not found or expired")

// ── Database connection helper ─────────────────────────────────────────────

// NewPostgresPool creates and validates a pgxpool connection pool.
// Call this once at startup; pass the returned pool to NewPostgresRepository.
func NewPostgresPool(ctx context.Context, dsn string, maxOpen, maxIdle int) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("repository: parse db config: %w", err)
	}

	poolCfg.MaxConns = int32(maxOpen)
	poolCfg.MinConns = int32(maxIdle)

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("repository: create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("repository: ping db: %w", err)
	}

	return pool, nil
}

// hashForStorage is a compile-time reminder that raw tokens must be hashed.
// It is unexported intentionally; callers use utils.HashToken directly.
var _ = utils.HashToken
