// Package tests — shared mock implementations for the Business Service test suite.
// All mocks use testify/mock and implement the repository interfaces exactly,
// enabling service-layer unit tests without a real database.
package tests

import (
	"context"
	"log/slog"

	"github.com/stretchr/testify/mock"
	"github.com/google/uuid"

	"github.com/maimelali/business-service/internal/models"
	"github.com/maimelali/business-service/internal/repository"
	"github.com/maimelali/business-service/internal/service"
)

// ── MockBusinessRepository ────────────────────────────────────────────────────

// MockBusinessRepository is a testify mock of the BusinessRepository interface.
type MockBusinessRepository struct {
	mock.Mock
}

func (m *MockBusinessRepository) RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if err := fn(ctx); err != nil {
		return err
	}
	return m.Called(ctx, fn).Error(0)
}

func (m *MockBusinessRepository) Create(ctx context.Context, b *models.Business) error {
	return m.Called(ctx, b).Error(0)
}

func (m *MockBusinessRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Business, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Business), args.Error(1)
}

func (m *MockBusinessRepository) GetByOwnerID(ctx context.Context, ownerID uuid.UUID, page, perPage int) ([]*models.Business, int, error) {
	args := m.Called(ctx, ownerID, page, perPage)
	return args.Get(0).([]*models.Business), args.Int(1), args.Error(2)
}

func (m *MockBusinessRepository) List(ctx context.Context, category string, page, perPage int) ([]*models.Business, int, error) {
	args := m.Called(ctx, category, page, perPage)
	return args.Get(0).([]*models.Business), args.Int(1), args.Error(2)
}

func (m *MockBusinessRepository) Update(ctx context.Context, b *models.Business) error {
	return m.Called(ctx, b).Error(0)
}

func (m *MockBusinessRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}

func (m *MockBusinessRepository) CreateLink(ctx context.Context, link *models.GuideBusiness) error {
	return m.Called(ctx, link).Error(0)
}

func (m *MockBusinessRepository) GetLink(ctx context.Context, guideID, businessID uuid.UUID) (*models.GuideBusiness, error) {
	args := m.Called(ctx, guideID, businessID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.GuideBusiness), args.Error(1)
}

func (m *MockBusinessRepository) GetLinkByID(ctx context.Context, id uuid.UUID) (*models.GuideBusiness, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.GuideBusiness), args.Error(1)
}

func (m *MockBusinessRepository) UpdateLinkStatus(ctx context.Context, id uuid.UUID, status models.LinkStatus, joinedAt *int64) error {
	return m.Called(ctx, id, status, joinedAt).Error(0)
}

func (m *MockBusinessRepository) ListGuidesByBusiness(ctx context.Context, businessID uuid.UUID, page, perPage int) ([]*models.GuideBusiness, int, error) {
	args := m.Called(ctx, businessID, page, perPage)
	return args.Get(0).([]*models.GuideBusiness), args.Int(1), args.Error(2)
}

func (m *MockBusinessRepository) ListBusinessesByGuide(ctx context.Context, guideID uuid.UUID, page, perPage int) ([]*models.GuideBusiness, int, error) {
	args := m.Called(ctx, guideID, page, perPage)
	return args.Get(0).([]*models.GuideBusiness), args.Int(1), args.Error(2)
}

// ── MockRewardRepository ──────────────────────────────────────────────────────

// MockRewardRepository is a testify mock of the RewardRepository interface.
type MockRewardRepository struct {
	mock.Mock
}

func (m *MockRewardRepository) Create(ctx context.Context, r *models.Reward) error {
	return m.Called(ctx, r).Error(0)
}

func (m *MockRewardRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Reward, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Reward), args.Error(1)
}

func (m *MockRewardRepository) ListByBusiness(ctx context.Context, businessID uuid.UUID, page, perPage int) ([]*models.Reward, int, error) {
	args := m.Called(ctx, businessID, page, perPage)
	return args.Get(0).([]*models.Reward), args.Int(1), args.Error(2)
}

func (m *MockRewardRepository) Update(ctx context.Context, r *models.Reward) error {
	return m.Called(ctx, r).Error(0)
}

func (m *MockRewardRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}

// ── MockOfferRepository ───────────────────────────────────────────────────────

// MockOfferRepository is a testify mock of the OfferRepository interface.
type MockOfferRepository struct {
	mock.Mock
}

func (m *MockOfferRepository) Create(ctx context.Context, o *models.Offer) error {
	return m.Called(ctx, o).Error(0)
}

func (m *MockOfferRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Offer, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Offer), args.Error(1)
}

func (m *MockOfferRepository) ListByBusiness(ctx context.Context, businessID uuid.UUID, page, perPage int) ([]*models.Offer, int, error) {
	args := m.Called(ctx, businessID, page, perPage)
	return args.Get(0).([]*models.Offer), args.Int(1), args.Error(2)
}

func (m *MockOfferRepository) ListActive(ctx context.Context, category string, page, perPage int) ([]*models.OfferWithBusiness, int, error) {
	args := m.Called(ctx, category, page, perPage)
	return args.Get(0).([]*models.OfferWithBusiness), args.Int(1), args.Error(2)
}

func (m *MockOfferRepository) Update(ctx context.Context, o *models.Offer) error {
	return m.Called(ctx, o).Error(0)
}

func (m *MockOfferRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}

func (m *MockOfferRepository) IncrementParticipants(ctx context.Context, offerID uuid.UUID) error {
	return m.Called(ctx, offerID).Error(0)
}

// ── Service constructors ──────────────────────────────────────────────────────

func newBusinessSvc(repo *MockBusinessRepository) *service.BusinessService {
	return service.NewBusinessService(repo, slog.Default())
}

func newRewardSvc(repo *MockRewardRepository, bizRepo *MockBusinessRepository) *service.RewardService {
	return service.NewRewardService(repo, bizRepo, slog.Default())
}

func newOfferSvc(repo *MockOfferRepository, bizRepo *MockBusinessRepository) *service.OfferService {
	return service.NewOfferService(repo, bizRepo, slog.Default())
}

// ── Shared fixtures ───────────────────────────────────────────────────────────

func makeBusiness(ownerID uuid.UUID) *models.Business {
	return &models.Business{
		ID:       uuid.New(),
		OwnerID:  ownerID,
		Name:     "Spa Seminyak Bali",
		Category: models.CategorySpa,
		IsActive: true,
	}
}

// Ensure mock types satisfy repository interfaces at compile time.
var _ repository.BusinessRepository = (*MockBusinessRepository)(nil)
var _ repository.RewardRepository = (*MockRewardRepository)(nil)
var _ repository.OfferRepository = (*MockOfferRepository)(nil)
