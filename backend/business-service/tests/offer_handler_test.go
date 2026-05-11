// Package tests — HTTP handler tests for offer endpoints.
package tests

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/maimelali/business-service/internal/models"
	"github.com/maimelali/business-service/internal/repository"
)

// TestGetActiveOffers_Handler_Success verifies guide can browse all active offers.
func TestGetActiveOffers_Handler_Success(t *testing.T) {
	offerRepo := new(MockOfferRepository)
	offerRepo.On("ListActive", mock.Anything, "", 1, 10).
		Return([]*models.OfferWithBusiness{}, 0, nil)

	r := setupRouter(new(MockBusinessRepository), new(MockRewardRepository), offerRepo)
	token := makeToken(uuid.New(), []string{"guide"})
	w := doRequest(r, http.MethodGet, "/api/v1/offers", token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
	offerRepo.AssertExpectations(t)
}

// TestGetActiveOffers_BusinessOwner_Returns403 verifies business owners cannot browse guide offers.
func TestGetActiveOffers_BusinessOwner_Returns403(t *testing.T) {
	r := setupRouter(new(MockBusinessRepository), new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(uuid.New(), []string{"business_owner"})
	w := doRequest(r, http.MethodGet, "/api/v1/offers", token, nil)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// TestGetOfferByID_Handler_NotFound returns 404 for missing offer.
func TestGetOfferByID_Handler_NotFound(t *testing.T) {
	offerRepo := new(MockOfferRepository)
	offerRepo.On("GetByID", mock.Anything, mock.Anything).
		Return(nil, repository.ErrOfferNotFound)

	r := setupRouter(new(MockBusinessRepository), new(MockRewardRepository), offerRepo)
	token := makeToken(uuid.New(), []string{"guide"})
	w := doRequest(r, http.MethodGet,
		fmt.Sprintf("/api/v1/offers/%s", uuid.New()), token, nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
	resp := decodeError(w)
	assert.Equal(t, models.ErrCodeOfferNotFound, resp.Error.Code)
}

// TestCreateOffer_Handler_Guide_Returns403 verifies guides cannot create offers.
func TestCreateOffer_Handler_Guide_Returns403(t *testing.T) {
	r := setupRouter(new(MockBusinessRepository), new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(uuid.New(), []string{"guide"})
	body := map[string]interface{}{"title": "Test"}
	w := doRequest(r, http.MethodPost,
		fmt.Sprintf("/api/v1/businesses/%s/offers", uuid.New()), token, body)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// TestCreateOffer_Handler_Success verifies a business owner can create an offer.
func TestCreateOffer_Handler_Success(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	offerRepo := new(MockOfferRepository)
	ownerID := uuid.New()
	b := makeBusiness(ownerID)

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)
	offerRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Offer")).Return(nil)

	r := setupRouter(bizRepo, new(MockRewardRepository), offerRepo)
	token := makeToken(ownerID, []string{"business_owner"})
	target := 10
	end := time.Now().Add(30 * 24 * time.Hour)
	body := map[string]interface{}{
		"title":              "Bawa 10 Tamu, Dapat Voucher!",
		"offer_type":         "visits",
		"target_visits":      target,
		"reward_description": "Voucher makan Rp 150.000",
		"start_date":         time.Now(),
		"end_date":           end,
	}
	w := doRequest(r, http.MethodPost,
		fmt.Sprintf("/api/v1/businesses/%s/offers", b.ID), token, body)

	require.Equal(t, http.StatusCreated, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
	bizRepo.AssertExpectations(t)
	offerRepo.AssertExpectations(t)
}

// TestCreateOffer_Handler_InvalidDateRange_Returns422 verifies date validation.
func TestCreateOffer_Handler_InvalidDateRange_Returns422(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	ownerID := uuid.New()
	b := makeBusiness(ownerID)
	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)

	r := setupRouter(bizRepo, new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(ownerID, []string{"business_owner"})
	start := time.Now()
	end := start.Add(-time.Hour) // invalid: end before start
	target := 5
	body := map[string]interface{}{
		"title":              "Test Offer",
		"offer_type":         "visits",
		"target_visits":      target,
		"reward_description": "Test reward",
		"start_date":         start,
		"end_date":           end,
	}
	w := doRequest(r, http.MethodPost,
		fmt.Sprintf("/api/v1/businesses/%s/offers", b.ID), token, body)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	resp := decodeError(w)
	assert.Equal(t, models.ErrCodeInvalidDateRange, resp.Error.Code)
}

// TestDeleteOffer_Handler_NotOwner_Returns403 verifies ownership enforcement.
func TestDeleteOffer_Handler_NotOwner_Returns403(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	ownerID := uuid.New()
	caller := uuid.New()
	b := makeBusiness(ownerID)
	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)

	r := setupRouter(bizRepo, new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(caller, []string{"business_owner"})
	w := doRequest(r, http.MethodDelete,
		fmt.Sprintf("/api/v1/businesses/%s/offers/%s", b.ID, uuid.New()), token, nil)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// TestGetOffersByBusiness_Handler_Success verifies business-scoped offer listing.
func TestGetOffersByBusiness_Handler_Success(t *testing.T) {
	offerRepo := new(MockOfferRepository)
	businessID := uuid.New()
	offerRepo.On("ListByBusiness", mock.Anything, businessID, 1, 10).
		Return([]*models.Offer{}, 0, nil)

	r := setupRouter(new(MockBusinessRepository), new(MockRewardRepository), offerRepo)
	token := makeToken(uuid.New(), []string{"guide"})
	w := doRequest(r, http.MethodGet,
		fmt.Sprintf("/api/v1/businesses/%s/offers", businessID), token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	offerRepo.AssertExpectations(t)
}

// TestGetActiveOffers_WithCategoryFilter verifies category query param is forwarded.
func TestGetActiveOffers_WithCategoryFilter(t *testing.T) {
	offerRepo := new(MockOfferRepository)
	offerRepo.On("ListActive", mock.Anything, "spa", 1, 10).
		Return([]*models.OfferWithBusiness{}, 0, nil)

	r := setupRouter(new(MockBusinessRepository), new(MockRewardRepository), offerRepo)
	token := makeToken(uuid.New(), []string{"guide"})
	w := doRequest(r, http.MethodGet, "/api/v1/offers?category=spa", token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	offerRepo.AssertExpectations(t)
}
