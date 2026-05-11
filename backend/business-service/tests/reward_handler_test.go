// Package tests — HTTP handler tests for reward endpoints.
package tests

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/maimelali/business-service/internal/models"
)

// TestGetRewards_Handler_Success verifies any authenticated user can list rewards.
func TestGetRewards_Handler_Success(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	rewardRepo := new(MockRewardRepository)
	businessID := uuid.New()

	rewardRepo.On("ListByBusiness", mock.Anything, businessID, 1, 10).
		Return([]*models.Reward{}, 0, nil)

	r := setupRouter(bizRepo, rewardRepo, new(MockOfferRepository))
	token := makeToken(uuid.New(), []string{"guide"})
	w := doRequest(r, http.MethodGet, fmt.Sprintf("/api/v1/businesses/%s/rewards", businessID), token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
	rewardRepo.AssertExpectations(t)
}

// TestCreateReward_Handler_GuideRole_Returns403 verifies guides cannot create rewards.
func TestCreateReward_Handler_GuideRole_Returns403(t *testing.T) {
	r := setupRouter(new(MockBusinessRepository), new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(uuid.New(), []string{"guide"})
	body := map[string]interface{}{"name": "Voucher", "points_required": 100}
	w := doRequest(r, http.MethodPost,
		fmt.Sprintf("/api/v1/businesses/%s/rewards", uuid.New()), token, body)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// TestCreateReward_Handler_Success verifies a business owner can create a reward.
func TestCreateReward_Handler_Success(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	rewardRepo := new(MockRewardRepository)
	ownerID := uuid.New()
	b := makeBusiness(ownerID)

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)
	rewardRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Reward")).Return(nil)

	r := setupRouter(bizRepo, rewardRepo, new(MockOfferRepository))
	token := makeToken(ownerID, []string{"business_owner"})
	body := map[string]interface{}{
		"name":            "Voucher Makan Rp 150.000",
		"points_required": 500,
		"description":     "Voucher makan untuk guide setia",
	}
	w := doRequest(r, http.MethodPost, fmt.Sprintf("/api/v1/businesses/%s/rewards", b.ID), token, body)

	require.Equal(t, http.StatusCreated, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
	bizRepo.AssertExpectations(t)
	rewardRepo.AssertExpectations(t)
}

// TestCreateReward_Handler_MissingPoints_Returns422 verifies validation error.
func TestCreateReward_Handler_MissingPoints_Returns422(t *testing.T) {
	r := setupRouter(new(MockBusinessRepository), new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(uuid.New(), []string{"business_owner"})
	body := map[string]interface{}{"name": "Voucher"} // missing points_required
	w := doRequest(r, http.MethodPost,
		fmt.Sprintf("/api/v1/businesses/%s/rewards", uuid.New()), token, body)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

// TestDeleteReward_Handler_Success verifies a business owner can delete a reward.
func TestDeleteReward_Handler_Success(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	rewardRepo := new(MockRewardRepository)
	ownerID := uuid.New()
	b := makeBusiness(ownerID)
	rewardID := uuid.New()

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)
	rewardRepo.On("SoftDelete", mock.Anything, rewardID).Return(nil)

	r := setupRouter(bizRepo, rewardRepo, new(MockOfferRepository))
	token := makeToken(ownerID, []string{"business_owner"})
	w := doRequest(r, http.MethodDelete,
		fmt.Sprintf("/api/v1/businesses/%s/rewards/%s", b.ID, rewardID), token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	bizRepo.AssertExpectations(t)
	rewardRepo.AssertExpectations(t)
}
