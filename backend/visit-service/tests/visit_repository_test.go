// Package tests — integration tests for the PostgreSQL repository layer.
// These tests require a live database connection and are skipped automatically
// when the TEST_DB_DSN environment variable is not set.
//
// To run:
//
//	TEST_DB_DSN="postgres://postgres:postgres@localhost:5432/maimelali_dev" \
//	  go test ./tests/ -run TestVisitRepo -v
package tests

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/maimelali/visit-service/internal/models"
	"github.com/maimelali/visit-service/internal/repository"
)

// openTestDB connects using TEST_DB_DSN or skips the test.
func openTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("TEST_DB_DSN not set — skipping repository integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	require.NoError(t, pool.Ping(ctx))
	t.Cleanup(pool.Close)
	return pool
}

// seedQRCode inserts a test QR code and returns it; the caller is responsible for cleanup.
func seedQRCode(t *testing.T, pool *pgxpool.Pool, businessID uuid.UUID) *models.QRCode {
	t.Helper()
	qrRepo := repository.NewQRRepository(pool)
	qr := &models.QRCode{
		ID:         uuid.New(),
		BusinessID: businessID,
		Code:       "mai-" + uuid.New().String()[:12],
		IsActive:   true,
		ScanCount:  0,
		CreatedBy:  uuid.New(),
	}
	require.NoError(t, qrRepo.Create(context.Background(), qr))
	return qr
}

// TestVisitRepo_CreateAndGetQR verifies QR create → GetByCode round-trip.
func TestVisitRepo_CreateAndGetQR(t *testing.T) {
	pool   := openTestDB(t)
	qrRepo := repository.NewQRRepository(pool)
	ctx    := context.Background()

	bizID := uuid.New()
	qr := &models.QRCode{
		ID:         uuid.New(),
		BusinessID: bizID,
		Code:       "mai-testRoundTrip",
		IsActive:   true,
		ScanCount:  0,
		CreatedBy:  uuid.New(),
	}
	require.NoError(t, qrRepo.Create(ctx, qr))

	fetched, err := qrRepo.GetByCode(ctx, qr.Code)
	require.NoError(t, err)
	assert.Equal(t, qr.ID, fetched.ID)
	assert.Equal(t, qr.Code, fetched.Code)
	assert.True(t, fetched.IsActive)
}

// TestVisitRepo_GetByCode_NotFound verifies ErrQRNotFound for a missing code.
func TestVisitRepo_GetByCode_NotFound(t *testing.T) {
	pool   := openTestDB(t)
	qrRepo := repository.NewQRRepository(pool)

	_, err := qrRepo.GetByCode(context.Background(), "mai-doesnotexist00")
	assert.ErrorIs(t, err, repository.ErrQRNotFound)
}

// TestVisitRepo_IncrementScanCount verifies scan_count increments correctly.
func TestVisitRepo_IncrementScanCount(t *testing.T) {
	pool   := openTestDB(t)
	qrRepo := repository.NewQRRepository(pool)
	ctx    := context.Background()

	qr := seedQRCode(t, pool, uuid.New())
	require.NoError(t, qrRepo.IncrementScanCount(ctx, qr.ID))

	fetched, err := qrRepo.GetByID(ctx, qr.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, fetched.ScanCount)
}

// TestVisitRepo_Deactivate verifies QR deactivation.
func TestVisitRepo_Deactivate(t *testing.T) {
	pool   := openTestDB(t)
	qrRepo := repository.NewQRRepository(pool)
	ctx    := context.Background()

	qr := seedQRCode(t, pool, uuid.New())
	require.NoError(t, qrRepo.Deactivate(ctx, qr.ID))

	fetched, err := qrRepo.GetByID(ctx, qr.ID)
	require.NoError(t, err)
	assert.False(t, fetched.IsActive)
}

// TestVisitRepo_HasRecentScan verifies duplicate scan detection via the repository.
func TestVisitRepo_HasRecentScan(t *testing.T) {
	pool      := openTestDB(t)
	qrRepo    := repository.NewQRRepository(pool)
	visitRepo := repository.NewVisitRepository(pool)
	ctx       := context.Background()

	bizID   := uuid.New()
	guideID := uuid.New()
	qr      := seedQRCode(t, pool, bizID)

	ip := "127.0.0.1"
	di := "TestAgent"
	v := &models.Visit{
		ID:           uuid.New(),
		GuideID:      guideID,
		BusinessID:   bizID,
		QRCodeID:     qr.ID,
		PointsEarned: 100,
		Status:       models.VisitStatusConfirmed,
		IPAddress:    &ip,
		DeviceInfo:   &di,
	}
	require.NoError(t, visitRepo.Create(ctx, v))

	// Should find a recent scan.
	dup, err := visitRepo.HasRecentScan(ctx, guideID, qr.ID, time.Hour)
	require.NoError(t, err)
	assert.True(t, dup)

	// A different guide should not be flagged.
	dup2, err := visitRepo.HasRecentScan(ctx, uuid.New(), qr.ID, time.Hour)
	require.NoError(t, err)
	assert.False(t, dup2)

	_ = qrRepo
}
