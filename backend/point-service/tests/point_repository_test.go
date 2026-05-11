// Package tests — integration tests for the PostgreSQL repository layer.
// These tests require a live database connection and are skipped automatically
// when the TEST_DB_DSN environment variable is not set.
//
// To run locally:
//
//	TEST_DB_DSN="postgres://maimelali:password@localhost:5432/maimelali_dev" \
//	  go test ./tests/ -run TestRepository -v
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

	"github.com/maimelali/point-service/internal/models"
	"github.com/maimelali/point-service/internal/repository"
)

// ── Helpers ───────────────────────────────────────────────────────────────────

// openTestDB connects to the database specified by TEST_DB_DSN.
// The calling test is skipped if the variable is absent.
func openTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("TEST_DB_DSN not set — skipping repository integration tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err, "failed to connect to test database")
	require.NoError(t, pool.Ping(ctx), "database ping failed")

	t.Cleanup(pool.Close)
	return pool
}

// newRepo creates a PointRepository backed by the test pool.
func newRepo(t *testing.T) repository.PointRepository {
	t.Helper()
	return repository.NewPostgresRepository(openTestDB(t))
}

// ── TestCreateTransaction_Success ─────────────────────────────────────────────

// TestCreateTransaction_Success inserts an earn transaction and verifies the
// row is readable immediately after insertion.
func TestCreateTransaction_Success(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	guideID := uuid.New()
	businessID := uuid.New()
	callerID := uuid.New()

	tx := &models.PointTransaction{
		ID:              uuid.New(),
		GuideID:         guideID,
		BusinessID:      businessID,
		TransactionType: models.TransactionTypeEarn,
		Points:          250,
		BalanceAfter:    250,
		Description:     "Kunjungan uji coba",
		CreatedBy:       callerID,
	}

	err := repo.InsertTransaction(ctx, tx)
	require.NoError(t, err)

	// Verify via GetTotalBalance — should equal our balance_after
	balance, err := repo.GetTotalBalance(ctx, guideID)
	require.NoError(t, err)
	assert.Equal(t, int64(250), balance)
}

// ── TestGetBalanceByGuide_Success ─────────────────────────────────────────────

// TestGetBalanceByGuide_Success inserts two transactions for the same guide
// and verifies that GetTotalBalance returns the balance_after of the latest one.
func TestGetBalanceByGuide_Success(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	guideID := uuid.New()
	businessID := uuid.New()
	callerID := uuid.New()

	tx1 := &models.PointTransaction{
		ID:              uuid.New(),
		GuideID:         guideID,
		BusinessID:      businessID,
		TransactionType: models.TransactionTypeEarn,
		Points:          100,
		BalanceAfter:    100,
		Description:     "Kunjungan pertama",
		CreatedBy:       callerID,
	}
	tx2 := &models.PointTransaction{
		ID:              uuid.New(),
		GuideID:         guideID,
		BusinessID:      businessID,
		TransactionType: models.TransactionTypeEarn,
		Points:          200,
		BalanceAfter:    300,
		Description:     "Kunjungan kedua",
		CreatedBy:       callerID,
	}

	require.NoError(t, repo.InsertTransaction(ctx, tx1))
	require.NoError(t, repo.InsertTransaction(ctx, tx2))

	balance, err := repo.GetTotalBalance(ctx, guideID)
	require.NoError(t, err)
	// GetTotalBalance reads balance_after from the most recent transaction
	assert.Equal(t, int64(300), balance)
}

// ── TestGetTransactionHistory_Success ─────────────────────────────────────────

// TestGetTransactionHistory_Success verifies that ListTransactions returns rows
// for the correct guide and respects the pagination limit.
func TestGetTransactionHistory_Success(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	guideID := uuid.New()
	businessID := uuid.New()
	callerID := uuid.New()

	// Insert 3 transactions
	for i := range 3 {
		pts := (i + 1) * 50
		tx := &models.PointTransaction{
			ID:              uuid.New(),
			GuideID:         guideID,
			BusinessID:      businessID,
			TransactionType: models.TransactionTypeEarn,
			Points:          pts,
			BalanceAfter:    int64(pts),
			Description:     "Test transaksi",
			CreatedBy:       callerID,
		}
		require.NoError(t, repo.InsertTransaction(ctx, tx))
	}

	txs, total, err := repo.ListTransactions(ctx, guideID, nil, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, 3, total)
	assert.Len(t, txs, 3)
	// All rows belong to the correct guide
	for _, row := range txs {
		assert.Equal(t, guideID, row.GuideID)
	}
}

// ── TestCreateRedemption_Success ──────────────────────────────────────────────

// TestCreateRedemption_Success creates a redemption row and reads it back
// using GetRedemptionByID to verify persistence.
func TestCreateRedemption_Success(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	red := &models.Redemption{
		ID:          uuid.New(),
		GuideID:     uuid.New(),
		BusinessID:  uuid.New(),
		PointsUsed:  400,
		Status:      models.RedemptionStatusPending,
		RequestedAt: time.Now(),
	}

	require.NoError(t, repo.CreateRedemption(ctx, red))

	fetched, err := repo.GetRedemptionByID(ctx, red.ID)
	require.NoError(t, err)
	assert.Equal(t, red.ID, fetched.ID)
	assert.Equal(t, red.GuideID, fetched.GuideID)
	assert.Equal(t, red.PointsUsed, fetched.PointsUsed)
	assert.Equal(t, models.RedemptionStatusPending, fetched.Status)
}

// ── TestUpdateRedemptionStatus_Success ────────────────────────────────────────

// TestUpdateRedemptionStatus_Success creates a pending redemption, approves it,
// and verifies the status and processed_by fields are persisted.
func TestUpdateRedemptionStatus_Success(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	processedBy := uuid.New()
	red := &models.Redemption{
		ID:          uuid.New(),
		GuideID:     uuid.New(),
		BusinessID:  uuid.New(),
		PointsUsed:  150,
		Status:      models.RedemptionStatusPending,
		RequestedAt: time.Now(),
	}
	require.NoError(t, repo.CreateRedemption(ctx, red))

	err := repo.UpdateRedemptionStatus(ctx, red.ID, string(models.RedemptionStatusApproved), "Disetujui", processedBy)
	require.NoError(t, err)

	fetched, err := repo.GetRedemptionByID(ctx, red.ID)
	require.NoError(t, err)
	assert.Equal(t, models.RedemptionStatusApproved, fetched.Status)
	require.NotNil(t, fetched.ProcessedBy)
	assert.Equal(t, processedBy, *fetched.ProcessedBy)
}

// ── TestGetRedemptionByID_NotFound ────────────────────────────────────────────

// TestGetRedemptionByID_NotFound verifies that fetching a non-existent ID
// returns ErrRedemptionNotFound so the service can map it to a 404.
func TestGetRedemptionByID_NotFound(t *testing.T) {
	repo := newRepo(t)

	_, err := repo.GetRedemptionByID(context.Background(), uuid.New())
	assert.ErrorIs(t, err, repository.ErrRedemptionNotFound)
}

// ── TestRunInTransaction_Rollback ─────────────────────────────────────────────

// TestRunInTransaction_Rollback verifies that returning an error from the fn
// causes a rollback, leaving no trace of the partial write.
func TestRunInTransaction_Rollback(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	guideID := uuid.New()
	businessID := uuid.New()

	txRow := &models.PointTransaction{
		ID:              uuid.New(),
		GuideID:         guideID,
		BusinessID:      businessID,
		TransactionType: models.TransactionTypeEarn,
		Points:          999,
		BalanceAfter:    999,
		Description:     "Should be rolled back",
		CreatedBy:       uuid.New(),
	}

	rollbackErr := context.DeadlineExceeded // any non-nil error causes rollback

	err := repo.RunInTransaction(ctx, func(txCtx context.Context) error {
		if innerErr := repo.InsertTransaction(txCtx, txRow); innerErr != nil {
			return innerErr
		}
		return rollbackErr
	})
	assert.ErrorIs(t, err, rollbackErr)

	// Balance must be 0 — the insert was rolled back
	balance, err := repo.GetTotalBalance(ctx, guideID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), balance)
}
