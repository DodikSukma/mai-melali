// Package tests — integration tests for the PostgreSQL repository layer.
// These tests require a live database connection and are skipped automatically
// when the TEST_DB_DSN environment variable is not set.
//
// To run:
//
//	TEST_DB_DSN="postgres://postgres:postgres@localhost:5432/maimelali_dev" \
//	  go test ./tests/ -run TestBizRepo -v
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

	"github.com/maimelali/business-service/internal/models"
	"github.com/maimelali/business-service/internal/repository"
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

// TestBizRepo_CreateAndGetBusiness verifies Create → GetByID round-trip.
func TestBizRepo_CreateAndGetBusiness(t *testing.T) {
	pool := openTestDB(t)
	repo := repository.NewBusinessRepository(pool)
	ctx := context.Background()

	b := &models.Business{
		ID:       uuid.New(),
		OwnerID:  uuid.New(),
		Name:     "Test Spa",
		Category: models.CategorySpa,
		Address:  "Jl. Test No. 1",
		City:     "Denpasar",
		Phone:    "+62123456789",
		Email:    "test@spa.com",
		IsActive: true,
	}
	require.NoError(t, repo.Create(ctx, b))

	fetched, err := repo.GetByID(ctx, b.ID)
	require.NoError(t, err)
	assert.Equal(t, b.ID, fetched.ID)
	assert.Equal(t, b.Name, fetched.Name)
	assert.Equal(t, models.CategorySpa, fetched.Category)
}

// TestBizRepo_GetByID_NotFound verifies ErrBusinessNotFound is returned for missing rows.
func TestBizRepo_GetByID_NotFound(t *testing.T) {
	pool := openTestDB(t)
	repo := repository.NewBusinessRepository(pool)

	_, err := repo.GetByID(context.Background(), uuid.New())
	assert.ErrorIs(t, err, repository.ErrBusinessNotFound)
}

// TestBizRepo_SoftDelete verifies soft-delete hides the row from subsequent queries.
func TestBizRepo_SoftDelete(t *testing.T) {
	pool := openTestDB(t)
	repo := repository.NewBusinessRepository(pool)
	ctx := context.Background()

	b := &models.Business{
		ID: uuid.New(), OwnerID: uuid.New(),
		Name: "Delete Test", Category: models.CategoryOther,
		Address: "Jl. Delete", City: "Bali",
		Phone: "+62000", Email: "del@test.com", IsActive: true,
	}
	require.NoError(t, repo.Create(ctx, b))
	require.NoError(t, repo.SoftDelete(ctx, b.ID))

	_, err := repo.GetByID(ctx, b.ID)
	assert.ErrorIs(t, err, repository.ErrBusinessNotFound)
}

// TestBizRepo_CreateAndGetLink verifies guide-business link creation and retrieval.
func TestBizRepo_CreateAndGetLink(t *testing.T) {
	pool := openTestDB(t)
	repo := repository.NewBusinessRepository(pool)
	ctx := context.Background()

	// Create a business first (FK requirement)
	b := &models.Business{
		ID: uuid.New(), OwnerID: uuid.New(),
		Name: "Link Test Spa", Category: models.CategorySpa,
		Address: "Jl. Link", City: "Bali",
		Phone: "+62111", Email: "link@spa.com", IsActive: true,
	}
	require.NoError(t, repo.Create(ctx, b))

	guideID := uuid.New()
	link := &models.GuideBusiness{
		ID:         uuid.New(),
		GuideID:    guideID,
		BusinessID: b.ID,
		Status:     models.LinkStatusPending,
	}
	require.NoError(t, repo.CreateLink(ctx, link))

	fetched, err := repo.GetLink(ctx, guideID, b.ID)
	require.NoError(t, err)
	assert.Equal(t, models.LinkStatusPending, fetched.Status)
	assert.Equal(t, guideID, fetched.GuideID)
}

// TestBizRepo_List verifies paginated business listing with category filter.
func TestBizRepo_List(t *testing.T) {
	pool := openTestDB(t)
	repo := repository.NewBusinessRepository(pool)
	ctx := context.Background()

	b := &models.Business{
		ID: uuid.New(), OwnerID: uuid.New(),
		Name: "Filter Test Restaurant", Category: models.CategoryRestaurant,
		Address: "Jl. Filter", City: "Ubud",
		Phone: "+62222", Email: "filter@restaurant.com", IsActive: true,
	}
	require.NoError(t, repo.Create(ctx, b))

	results, total, err := repo.List(ctx, "restaurant", 1, 50)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, total, 1)
	found := false
	for _, r := range results {
		if r.ID == b.ID {
			found = true
			break
		}
	}
	assert.True(t, found, "newly created restaurant should appear in filtered list")
}
