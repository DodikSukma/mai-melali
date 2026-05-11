// Package tests — unit tests for RewardService.
package tests

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/maimelali/business-service/internal/models"
	"github.com/maimelali/business-service/internal/repository"
	"github.com/maimelali/business-service/internal/service"
)

// TestCreateReward_Success verifies a valid request creates and returns a reward.
func TestCreateReward_Success(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	rewardRepo := new(MockRewardRepository)
	ownerID := uuid.New()
	b := makeBusiness(ownerID)

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)
	rewardRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Reward")).Return(nil)

	svc := newRewardSvc(rewardRepo, bizRepo)
	req := &models.CreateRewardRequest{
		Name:           "Voucher Makan Rp 150.000",
		PointsRequired: 500,
	}
	rw, err := svc.CreateReward(context.Background(), b.ID, req, ownerID)

	require.NoError(t, err)
	assert.Equal(t, b.ID, rw.BusinessID)
	assert.Equal(t, 500, rw.PointsRequired)
	assert.True(t, rw.IsActive)
	bizRepo.AssertExpectations(t)
	rewardRepo.AssertExpectations(t)
}

// TestCreateReward_NotOwner verifies that a non-owner cannot create rewards.
func TestCreateReward_NotOwner(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	rewardRepo := new(MockRewardRepository)
	ownerID := uuid.New()
	caller := uuid.New() // different from owner
	b := makeBusiness(ownerID)

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)

	svc := newRewardSvc(rewardRepo, bizRepo)
	req := &models.CreateRewardRequest{Name: "Test", PointsRequired: 100}
	_, err := svc.CreateReward(context.Background(), b.ID, req, caller)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeNotBusinessOwner, se.Code)
}

// TestGetRewards_Success verifies paginated reward list is returned.
func TestGetRewards_Success(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	rewardRepo := new(MockRewardRepository)
	businessID := uuid.New()
	rewards := []*models.Reward{
		{ID: uuid.New(), BusinessID: businessID, PointsRequired: 200},
	}

	rewardRepo.On("ListByBusiness", mock.Anything, businessID, 1, 10).Return(rewards, 1, nil)

	svc := newRewardSvc(rewardRepo, bizRepo)
	resp, err := svc.GetRewardsByBusiness(context.Background(), businessID, 1, 10)

	require.NoError(t, err)
	assert.Len(t, resp.Rewards, 1)
	assert.Equal(t, 1, resp.Pagination.Total)
	rewardRepo.AssertExpectations(t)
}

// TestUpdateReward_Success verifies partial update is applied correctly.
func TestUpdateReward_Success(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	rewardRepo := new(MockRewardRepository)
	ownerID := uuid.New()
	b := makeBusiness(ownerID)
	rw := &models.Reward{ID: uuid.New(), BusinessID: b.ID, Name: "Old Name", PointsRequired: 100, IsActive: true}

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)
	rewardRepo.On("GetByID", mock.Anything, rw.ID).Return(rw, nil)
	rewardRepo.On("Update", mock.Anything, mock.AnythingOfType("*models.Reward")).Return(nil)

	svc := newRewardSvc(rewardRepo, bizRepo)
	newName := "New Name"
	req := &models.UpdateRewardRequest{Name: &newName}
	updated, err := svc.UpdateReward(context.Background(), b.ID, rw.ID, req, ownerID)

	require.NoError(t, err)
	assert.Equal(t, "New Name", updated.Name)
	bizRepo.AssertExpectations(t)
	rewardRepo.AssertExpectations(t)
}

// TestDeleteReward_NotOwner verifies that a non-owner cannot delete rewards.
func TestDeleteReward_NotOwner(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	rewardRepo := new(MockRewardRepository)
	ownerID := uuid.New()
	caller := uuid.New()
	b := makeBusiness(ownerID)

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)

	svc := newRewardSvc(rewardRepo, bizRepo)
	err := svc.DeleteReward(context.Background(), b.ID, uuid.New(), caller)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeNotBusinessOwner, se.Code)
}

// TestDeleteReward_Success verifies a valid delete request succeeds.
func TestDeleteReward_Success(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	rewardRepo := new(MockRewardRepository)
	ownerID := uuid.New()
	b := makeBusiness(ownerID)
	rewardID := uuid.New()

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)
	rewardRepo.On("SoftDelete", mock.Anything, rewardID).Return(nil)

	svc := newRewardSvc(rewardRepo, bizRepo)
	err := svc.DeleteReward(context.Background(), b.ID, rewardID, ownerID)

	require.NoError(t, err)
	bizRepo.AssertExpectations(t)
	rewardRepo.AssertExpectations(t)
}

// TestDeleteReward_RewardNotFound verifies correct error when reward doesn't exist.
func TestDeleteReward_RewardNotFound(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	rewardRepo := new(MockRewardRepository)
	ownerID := uuid.New()
	b := makeBusiness(ownerID)
	rewardID := uuid.New()

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)
	rewardRepo.On("SoftDelete", mock.Anything, rewardID).Return(repository.ErrRewardNotFound)

	svc := newRewardSvc(rewardRepo, bizRepo)
	err := svc.DeleteReward(context.Background(), b.ID, rewardID, ownerID)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeRewardNotFound, se.Code)
}
