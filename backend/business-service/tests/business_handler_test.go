// Package tests — integration-style HTTP handler tests for business endpoints.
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
	"github.com/maimelali/business-service/internal/repository"
)

// TestHealthCheck verifies the unauthenticated health endpoint returns 200.
func TestHealthCheck(t *testing.T) {
	r := setupRouter(new(MockBusinessRepository), new(MockRewardRepository), new(MockOfferRepository))
	w := doRequest(r, http.MethodGet, "/api/v1/health", "", nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
}

// TestGetBusinesses_NoToken_Returns401 verifies auth is enforced on list endpoint.
func TestGetBusinesses_NoToken_Returns401(t *testing.T) {
	r := setupRouter(new(MockBusinessRepository), new(MockRewardRepository), new(MockOfferRepository))
	w := doRequest(r, http.MethodGet, "/api/v1/businesses", "", nil)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// TestGetBusinesses_ExpiredToken_Returns401 verifies expired tokens are rejected.
func TestGetBusinesses_ExpiredToken_Returns401(t *testing.T) {
	r := setupRouter(new(MockBusinessRepository), new(MockRewardRepository), new(MockOfferRepository))
	token := makeExpiredToken(uuid.New())
	w := doRequest(r, http.MethodGet, "/api/v1/businesses", token, nil)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	resp := decodeError(w)
	assert.Equal(t, models.ErrCodeTokenExpired, resp.Error.Code)
}

// TestGetBusinesses_Handler_Success verifies list returns 200 with paginated data.
func TestGetBusinesses_Handler_Success(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	ownerID := uuid.New()
	businesses := []*models.Business{makeBusiness(ownerID)}
	bizRepo.On("List", mock.Anything, "", 1, 10).Return(businesses, 1, nil)

	r := setupRouter(bizRepo, new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(uuid.New(), []string{"guide"})
	w := doRequest(r, http.MethodGet, "/api/v1/businesses", token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
	bizRepo.AssertExpectations(t)
}

// TestGetBusinessByID_InvalidUUID returns 400.
func TestGetBusinessByID_InvalidUUID(t *testing.T) {
	r := setupRouter(new(MockBusinessRepository), new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(uuid.New(), []string{"guide"})
	w := doRequest(r, http.MethodGet, "/api/v1/businesses/not-a-uuid", token, nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestGetBusinessByID_NotFound returns 404.
func TestGetBusinessByID_NotFound(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	bizRepo.On("GetByID", mock.Anything, mock.Anything).Return(nil, repository.ErrBusinessNotFound)

	r := setupRouter(bizRepo, new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(uuid.New(), []string{"guide"})
	w := doRequest(r, http.MethodGet, fmt.Sprintf("/api/v1/businesses/%s", uuid.New()), token, nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
	resp := decodeError(w)
	assert.Equal(t, models.ErrCodeBusinessNotFound, resp.Error.Code)
}

// TestCreateBusiness_GuideRole_Returns403 verifies role enforcement.
func TestCreateBusiness_GuideRole_Returns403(t *testing.T) {
	r := setupRouter(new(MockBusinessRepository), new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(uuid.New(), []string{"guide"})

	body := map[string]interface{}{
		"name": "Spa Test", "category": "spa",
		"address": "Jl. Test No. 1", "city": "Badung",
		"phone": "+62123456789", "email": "spa@test.com",
	}
	w := doRequest(r, http.MethodPost, "/api/v1/businesses", token, body)

	assert.Equal(t, http.StatusForbidden, w.Code)
	resp := decodeError(w)
	assert.Equal(t, models.ErrCodeForbidden, resp.Error.Code)
}

// TestCreateBusiness_Handler_Success verifies business owner can register a business.
func TestCreateBusiness_Handler_Success(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	bizRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Business")).Return(nil)

	r := setupRouter(bizRepo, new(MockRewardRepository), new(MockOfferRepository))
	ownerID := uuid.New()
	token := makeToken(ownerID, []string{"business_owner"})

	body := map[string]interface{}{
		"name":     "Spa Seminyak Bali",
		"category": "spa",
		"address":  "Jl. Seminyak No. 123",
		"city":     "Badung",
		"phone":    "+6281234567890",
		"email":    "spa@seminyak.com",
	}
	w := doRequest(r, http.MethodPost, "/api/v1/businesses", token, body)

	assert.Equal(t, http.StatusCreated, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
	bizRepo.AssertExpectations(t)
}

// TestCreateBusiness_MissingFields_Returns422 verifies validation error response.
func TestCreateBusiness_MissingFields_Returns422(t *testing.T) {
	r := setupRouter(new(MockBusinessRepository), new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(uuid.New(), []string{"business_owner"})
	// Missing required name, category, address, city, phone, email
	body := map[string]interface{}{"description": "test"}
	w := doRequest(r, http.MethodPost, "/api/v1/businesses", token, body)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

// TestDeleteBusiness_NotOwner_Returns403 verifies ownership enforcement.
func TestDeleteBusiness_NotOwner_Returns403(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	ownerID := uuid.New()
	b := makeBusiness(ownerID)
	caller := uuid.New() // not the owner

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)

	r := setupRouter(bizRepo, new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(caller, []string{"business_owner"})
	w := doRequest(r, http.MethodDelete, fmt.Sprintf("/api/v1/businesses/%s", b.ID), token, nil)

	assert.Equal(t, http.StatusForbidden, w.Code)
	resp := decodeError(w)
	assert.Equal(t, models.ErrCodeNotBusinessOwner, resp.Error.Code)
}

// TestInviteGuide_SelfInvite_Returns422 verifies self-invite is rejected.
func TestInviteGuide_SelfInvite_Returns422(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	callerID := uuid.New()
	b := makeBusiness(callerID)

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)

	r := setupRouter(bizRepo, new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(callerID, []string{"business_owner"})
	body := map[string]interface{}{"guide_id": callerID.String()}
	w := doRequest(r, http.MethodPost, fmt.Sprintf("/api/v1/businesses/%s/invite", b.ID), token, body)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	resp := decodeError(w)
	assert.Equal(t, models.ErrCodeSelfInvite, resp.Error.Code)
}

// TestJoinBusiness_GuideSuccess verifies a guide can request to join.
func TestJoinBusiness_GuideSuccess(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	ownerID := uuid.New()
	guideID := uuid.New()
	b := makeBusiness(ownerID)

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)
	bizRepo.On("GetLink", mock.Anything, guideID, b.ID).Return(nil, repository.ErrLinkNotFound)
	bizRepo.On("CreateLink", mock.Anything, mock.AnythingOfType("*models.GuideBusiness")).Return(nil)

	r := setupRouter(bizRepo, new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(guideID, []string{"guide"})
	w := doRequest(r, http.MethodPost, fmt.Sprintf("/api/v1/guides/join/%s", b.ID), token, nil)

	require.Equal(t, http.StatusCreated, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
	bizRepo.AssertExpectations(t)
}

// TestResponseFormat_HasRequiredFields verifies the standard envelope shape.
func TestResponseFormat_HasRequiredFields(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	bizRepo.On("List", mock.Anything, "", 1, 10).Return([]*models.Business{}, 0, nil)

	r := setupRouter(bizRepo, new(MockRewardRepository), new(MockOfferRepository))
	token := makeToken(uuid.New(), []string{"guide"})
	w := doRequest(r, http.MethodGet, "/api/v1/businesses", token, nil)

	require.Equal(t, http.StatusOK, w.Code)
	resp := decodeSuccess(w)
	assert.True(t, resp.Success)
	assert.NotEmpty(t, resp.Message)
	assert.Equal(t, "v1", resp.Meta.Version)
}
