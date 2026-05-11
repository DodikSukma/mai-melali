// Package tests — unit tests for the Point Service layer using a mock repository.
package tests

import (
	"context"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/maimelali/point-service/internal/models"
	"github.com/maimelali/point-service/internal/repository"
	"github.com/maimelali/point-service/internal/service"
)

// ── Mock ──────────────────────────────────────────────────────────────────────

// MockPointRepository is a testify mock of the PointRepository interface.
type MockPointRepository struct {
	mock.Mock
}

func (m *MockPointRepository) RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	// Execute the function with context so inner mock calls fire
	if err := fn(ctx); err != nil {
		return err
	}
	args := m.Called(ctx, fn)
	return args.Error(0)
}

func (m *MockPointRepository) LockGuideBalance(ctx context.Context, guideID uuid.UUID) error {
	return m.Called(ctx, guideID).Error(0)
}

func (m *MockPointRepository) CreateRule(ctx context.Context, rule *models.PointRule) error {
	return m.Called(ctx, rule).Error(0)
}

func (m *MockPointRepository) GetRulesByBusiness(ctx context.Context, businessID uuid.UUID) ([]*models.PointRule, error) {
	args := m.Called(ctx, businessID)
	return args.Get(0).([]*models.PointRule), args.Error(1)
}

func (m *MockPointRepository) GetActiveRuleByBusiness(ctx context.Context, businessID uuid.UUID) (*models.PointRule, error) {
	args := m.Called(ctx, businessID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PointRule), args.Error(1)
}

func (m *MockPointRepository) UpdateRule(ctx context.Context, rule *models.PointRule) error {
	return m.Called(ctx, rule).Error(0)
}

func (m *MockPointRepository) InsertTransaction(ctx context.Context, t *models.PointTransaction) error {
	return m.Called(ctx, t).Error(0)
}

func (m *MockPointRepository) GetTotalBalance(ctx context.Context, guideID uuid.UUID) (int64, error) {
	args := m.Called(ctx, guideID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockPointRepository) GetBalanceByBusiness(ctx context.Context, guideID, businessID uuid.UUID) (int64, error) {
	args := m.Called(ctx, guideID, businessID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockPointRepository) GetBalanceBreakdown(ctx context.Context, guideID uuid.UUID) ([]*models.BalanceByBusiness, error) {
	args := m.Called(ctx, guideID)
	return args.Get(0).([]*models.BalanceByBusiness), args.Error(1)
}

func (m *MockPointRepository) ListTransactions(ctx context.Context, guideID uuid.UUID, businessID *uuid.UUID, page, limit int) ([]*models.PointTransaction, int, error) {
	args := m.Called(ctx, guideID, businessID, page, limit)
	return args.Get(0).([]*models.PointTransaction), args.Int(1), args.Error(2)
}

func (m *MockPointRepository) CreateRedemption(ctx context.Context, r *models.Redemption) error {
	return m.Called(ctx, r).Error(0)
}

func (m *MockPointRepository) GetRedemptionByID(ctx context.Context, id uuid.UUID) (*models.Redemption, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Redemption), args.Error(1)
}

func (m *MockPointRepository) ListRedemptionsByGuide(ctx context.Context, guideID uuid.UUID, page, limit int) ([]*models.Redemption, int, error) {
	args := m.Called(ctx, guideID, page, limit)
	return args.Get(0).([]*models.Redemption), args.Int(1), args.Error(2)
}

func (m *MockPointRepository) ListRedemptionsByBusiness(ctx context.Context, businessID uuid.UUID, status string, page, limit int) ([]*models.Redemption, int, error) {
	args := m.Called(ctx, businessID, status, page, limit)
	return args.Get(0).([]*models.Redemption), args.Int(1), args.Error(2)
}

func (m *MockPointRepository) UpdateRedemptionStatus(ctx context.Context, id uuid.UUID, status, notes string, processedBy uuid.UUID) error {
	return m.Called(ctx, id, status, notes, processedBy).Error(0)
}

// newTestService creates a PointService backed by the mock repo.
func newTestService(repo *MockPointRepository) *service.PointService {
	return service.NewPointService(repo, slog.Default())
}

// ── Tests ─────────────────────────────────────────────────────────────────────

func TestGetBalance_Success(t *testing.T) {
	repo := new(MockPointRepository)
	guideID := uuid.New()

	repo.On("GetTotalBalance", mock.Anything, guideID).Return(int64(1200), nil)
	repo.On("GetBalanceBreakdown", mock.Anything, guideID).Return([]*models.BalanceByBusiness{
		{BusinessID: uuid.New(), Points: 1200, TotalVisits: 8},
	}, nil)

	svc := newTestService(repo)
	resp, err := svc.GetBalance(context.Background(), guideID)

	require.NoError(t, err)
	assert.Equal(t, int64(1200), resp.TotalPoints)
	assert.Len(t, resp.PointsByBusiness, 1)
	repo.AssertExpectations(t)
}

func TestGetBalance_GuideNotFound_ReturnsZero(t *testing.T) {
	repo := new(MockPointRepository)
	guideID := uuid.New()

	repo.On("GetTotalBalance", mock.Anything, guideID).Return(int64(0), nil)
	repo.On("GetBalanceBreakdown", mock.Anything, guideID).Return([]*models.BalanceByBusiness{}, nil)

	svc := newTestService(repo)
	resp, err := svc.GetBalance(context.Background(), guideID)

	require.NoError(t, err)
	assert.Equal(t, int64(0), resp.TotalPoints)
	assert.Empty(t, resp.PointsByBusiness)
}

func TestEarnPoints_Success(t *testing.T) {
	repo := new(MockPointRepository)
	guideID := uuid.New()
	businessID := uuid.New()
	callerID := uuid.New() // business owner — different from guide

	repo.On("LockGuideBalance", mock.Anything, guideID).Return(nil)
	repo.On("GetTotalBalance", mock.Anything, guideID).Return(int64(500), nil)
	repo.On("InsertTransaction", mock.Anything, mock.AnythingOfType("*models.PointTransaction")).Return(nil)
	// RunInTransaction executes fn and then checks mock
	repo.On("RunInTransaction", mock.Anything, mock.Anything).Return(nil)

	svc := newTestService(repo)
	req := &models.EarnPointsRequest{
		GuideID:     guideID,
		BusinessID:  businessID,
		Points:      100,
		Description: "Kunjungan tamu - 10 Mei 2026",
	}
	resp, err := svc.EarnPoints(context.Background(), req, callerID)

	require.NoError(t, err)
	assert.Equal(t, int64(600), resp.NewBalance)
	assert.Equal(t, models.TransactionTypeEarn, resp.Transaction.TransactionType)
	assert.Equal(t, 100, resp.Transaction.Points)
}

func TestEarnPoints_InvalidGuide_SelfEarn(t *testing.T) {
	repo := new(MockPointRepository)
	guideID := uuid.New()

	svc := newTestService(repo)
	req := &models.EarnPointsRequest{
		GuideID:     guideID,
		BusinessID:  uuid.New(),
		Points:      100,
		Description: "Test",
	}
	// callerID == guideID → self-earn
	_, err := svc.EarnPoints(context.Background(), req, guideID)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeSelfEarn, se.Code)
}

func TestEarnPoints_ZeroPoints_Rejected(t *testing.T) {
	repo := new(MockPointRepository)
	svc := newTestService(repo)

	req := &models.EarnPointsRequest{
		GuideID:     uuid.New(),
		BusinessID:  uuid.New(),
		Points:      0,
		Description: "Test",
	}
	_, err := svc.EarnPoints(context.Background(), req, uuid.New())

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodePointsPositive, se.Code)
}

func TestRedeemPoints_Success(t *testing.T) {
	repo := new(MockPointRepository)
	guideID := uuid.New()
	businessID := uuid.New()

	repo.On("LockGuideBalance", mock.Anything, guideID).Return(nil)
	repo.On("GetBalanceByBusiness", mock.Anything, guideID, businessID).Return(int64(800), nil)
	repo.On("GetTotalBalance", mock.Anything, guideID).Return(int64(1000), nil)
	repo.On("CreateRedemption", mock.Anything, mock.AnythingOfType("*models.Redemption")).Return(nil)
	repo.On("InsertTransaction", mock.Anything, mock.AnythingOfType("*models.PointTransaction")).Return(nil)
	repo.On("RunInTransaction", mock.Anything, mock.Anything).Return(nil)

	svc := newTestService(repo)
	req := &models.RedeemRequest{
		BusinessID: businessID,
		PointsUsed: 500,
		Notes:      "Tukar dengan voucher makan",
	}
	red, err := svc.RedeemPoints(context.Background(), guideID, req)

	require.NoError(t, err)
	assert.Equal(t, models.RedemptionStatusPending, red.Status)
	assert.Equal(t, 500, red.PointsUsed)
}

func TestRedeemPoints_InsufficientBalance(t *testing.T) {
	repo := new(MockPointRepository)
	guideID := uuid.New()
	businessID := uuid.New()

	repo.On("LockGuideBalance", mock.Anything, guideID).Return(nil)
	repo.On("GetBalanceByBusiness", mock.Anything, guideID, businessID).Return(int64(200), nil)
	repo.On("RunInTransaction", mock.Anything, mock.Anything).Return(nil)

	svc := newTestService(repo)
	req := &models.RedeemRequest{
		BusinessID: businessID,
		PointsUsed: 500, // more than 200 available
	}
	_, err := svc.RedeemPoints(context.Background(), guideID, req)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeInsufficientBalance, se.Code)
}

func TestRedeemPoints_ZeroPoints(t *testing.T) {
	repo := new(MockPointRepository)
	svc := newTestService(repo)

	req := &models.RedeemRequest{BusinessID: uuid.New(), PointsUsed: 0}
	_, err := svc.RedeemPoints(context.Background(), uuid.New(), req)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodePointsPositive, se.Code)
}

func TestApproveRedemption_Success(t *testing.T) {
	repo := new(MockPointRepository)
	redemptionID := uuid.New()
	processedBy := uuid.New()

	red := &models.Redemption{
		ID:         redemptionID,
		GuideID:    uuid.New(),
		BusinessID: uuid.New(),
		PointsUsed: 300,
		Status:     models.RedemptionStatusPending,
	}
	repo.On("GetRedemptionByID", mock.Anything, redemptionID).Return(red, nil)
	repo.On("UpdateRedemptionStatus", mock.Anything, redemptionID,
		string(models.RedemptionStatusApproved), "", processedBy).Return(nil)

	svc := newTestService(repo)
	result, err := svc.ApproveRedemption(context.Background(), redemptionID, processedBy, "")

	require.NoError(t, err)
	assert.Equal(t, models.RedemptionStatusApproved, result.Status)
	assert.Equal(t, &processedBy, result.ProcessedBy)
	repo.AssertExpectations(t)
}

func TestApproveRedemption_NotFound(t *testing.T) {
	repo := new(MockPointRepository)
	repo.On("GetRedemptionByID", mock.Anything, mock.Anything).Return(nil, repository.ErrRedemptionNotFound)

	svc := newTestService(repo)
	_, err := svc.ApproveRedemption(context.Background(), uuid.New(), uuid.New(), "")

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeRedemptionNotFound, se.Code)
}

func TestRejectRedemption_Success_PointsRefunded(t *testing.T) {
	repo := new(MockPointRepository)
	redemptionID := uuid.New()
	processedBy := uuid.New()
	guideID := uuid.New()
	businessID := uuid.New()

	red := &models.Redemption{
		ID:         redemptionID,
		GuideID:    guideID,
		BusinessID: businessID,
		PointsUsed: 300,
		Status:     models.RedemptionStatusPending,
	}
	repo.On("GetRedemptionByID", mock.Anything, redemptionID).Return(red, nil)
	repo.On("LockGuideBalance", mock.Anything, guideID).Return(nil)
	repo.On("UpdateRedemptionStatus", mock.Anything, redemptionID,
		string(models.RedemptionStatusRejected), "Stok habis", processedBy).Return(nil)
	repo.On("GetTotalBalance", mock.Anything, guideID).Return(int64(700), nil)
	// Refund transaction: points = +300, balance_after = 1000
	repo.On("InsertTransaction", mock.Anything, mock.MatchedBy(func(t *models.PointTransaction) bool {
		return t.Points == 300 && t.TransactionType == models.TransactionTypeAdjustment
	})).Return(nil)
	repo.On("RunInTransaction", mock.Anything, mock.Anything).Return(nil)

	svc := newTestService(repo)
	result, err := svc.RejectRedemption(context.Background(), redemptionID, processedBy, "Stok habis")

	require.NoError(t, err)
	assert.Equal(t, models.RedemptionStatusRejected, result.Status)
	repo.AssertExpectations(t)
}
