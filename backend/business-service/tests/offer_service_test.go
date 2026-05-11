// Package tests — unit tests for OfferService.
package tests

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/maimelali/business-service/internal/models"
	"github.com/maimelali/business-service/internal/repository"
	"github.com/maimelali/business-service/internal/service"
)

// TestCreateOffer_Success verifies a valid offer creation returns the populated offer.
func TestCreateOffer_Success(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	offerRepo := new(MockOfferRepository)
	ownerID := uuid.New()
	b := makeBusiness(ownerID)

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)
	offerRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Offer")).Return(nil)

	svc := newOfferSvc(offerRepo, bizRepo)
	target := 10
	start := time.Now()
	end := start.Add(30 * 24 * time.Hour)
	req := &models.CreateOfferRequest{
		Title:             "Bawa 10 Tamu, Dapat Voucher!",
		OfferType:         "visits",
		TargetVisits:      &target,
		RewardDescription: "Voucher makan Rp 150.000",
		StartDate:         start,
		EndDate:           &end,
	}
	o, err := svc.CreateOffer(context.Background(), b.ID, req, ownerID)

	require.NoError(t, err)
	assert.Equal(t, b.ID, o.BusinessID)
	assert.Equal(t, models.OfferTypeVisits, o.OfferType)
	assert.True(t, o.IsActive)
	bizRepo.AssertExpectations(t)
	offerRepo.AssertExpectations(t)
}

// TestCreateOffer_InvalidDateRange verifies that end_date before start_date is rejected.
func TestCreateOffer_InvalidDateRange(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	offerRepo := new(MockOfferRepository)
	ownerID := uuid.New()
	b := makeBusiness(ownerID)

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)

	svc := newOfferSvc(offerRepo, bizRepo)
	start := time.Now()
	end := start.Add(-time.Hour) // end before start
	target := 5
	req := &models.CreateOfferRequest{
		Title:             "Test Offer",
		OfferType:         "visits",
		TargetVisits:      &target,
		RewardDescription: "Test reward",
		StartDate:         start,
		EndDate:           &end,
	}
	_, err := svc.CreateOffer(context.Background(), b.ID, req, ownerID)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeInvalidDateRange, se.Code)
}

// TestCreateOffer_NotOwner verifies that a non-owner cannot create offers.
func TestCreateOffer_NotOwner(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	offerRepo := new(MockOfferRepository)
	ownerID := uuid.New()
	caller := uuid.New()
	b := makeBusiness(ownerID)

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)

	svc := newOfferSvc(offerRepo, bizRepo)
	target := 5
	req := &models.CreateOfferRequest{
		Title:             "Test",
		OfferType:         "visits",
		TargetVisits:      &target,
		RewardDescription: "Test",
		StartDate:         time.Now(),
	}
	_, err := svc.CreateOffer(context.Background(), b.ID, req, caller)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeNotBusinessOwner, se.Code)
}

// TestGetActiveOffers_Success verifies the active offer list with embedded business info.
func TestGetActiveOffers_Success(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	offerRepo := new(MockOfferRepository)
	end := time.Now().Add(20 * 24 * time.Hour)
	offers := []*models.OfferWithBusiness{
		{
			Offer: models.Offer{
				ID:       uuid.New(),
				IsActive: true,
				EndDate:  &end,
			},
			Business: models.BusinessSummary{Name: "Spa Seminyak", Category: models.CategorySpa},
		},
	}

	offerRepo.On("ListActive", mock.Anything, "", 1, 10).Return(offers, 1, nil)

	svc := newOfferSvc(offerRepo, bizRepo)
	resp, err := svc.GetActiveOffers(context.Background(), "", 1, 10)

	require.NoError(t, err)
	assert.Len(t, resp.Offers, 1)
	assert.NotNil(t, resp.Offers[0].DaysRemaining)
	assert.GreaterOrEqual(t, *resp.Offers[0].DaysRemaining, 0)
	offerRepo.AssertExpectations(t)
}

// TestGetActiveOffers_WithFilter verifies filtering by category is passed through.
func TestGetActiveOffers_WithFilter(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	offerRepo := new(MockOfferRepository)

	offerRepo.On("ListActive", mock.Anything, "spa", 1, 10).Return([]*models.OfferWithBusiness{}, 0, nil)

	svc := newOfferSvc(offerRepo, bizRepo)
	resp, err := svc.GetActiveOffers(context.Background(), "spa", 1, 10)

	require.NoError(t, err)
	assert.Empty(t, resp.Offers)
	offerRepo.AssertExpectations(t)
}

// TestGetActiveOffers_InvalidCategory verifies invalid category filter is rejected.
func TestGetActiveOffers_InvalidCategory(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	offerRepo := new(MockOfferRepository)
	svc := newOfferSvc(offerRepo, bizRepo)

	_, err := svc.GetActiveOffers(context.Background(), "invalid_cat", 1, 10)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeValidation, se.Code)
}

// TestUpdateOffer_Success verifies a partial update is persisted.
func TestUpdateOffer_Success(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	offerRepo := new(MockOfferRepository)
	ownerID := uuid.New()
	b := makeBusiness(ownerID)
	o := &models.Offer{
		ID:           uuid.New(),
		BusinessID:   b.ID,
		Title:        "Old Title",
		IsActive:     true,
		OfferType:    models.OfferTypeVisits,
		PointsPerVisit: 100,
	}

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)
	offerRepo.On("GetByID", mock.Anything, o.ID).Return(o, nil)
	offerRepo.On("Update", mock.Anything, mock.AnythingOfType("*models.Offer")).Return(nil)

	svc := newOfferSvc(offerRepo, bizRepo)
	newTitle := "New Title"
	req := &models.UpdateOfferRequest{Title: &newTitle}
	updated, err := svc.UpdateOffer(context.Background(), b.ID, o.ID, req, ownerID)

	require.NoError(t, err)
	assert.Equal(t, "New Title", updated.Title)
	bizRepo.AssertExpectations(t)
	offerRepo.AssertExpectations(t)
}

// TestDeleteOffer_NotOwner verifies that a non-owner cannot delete offers.
func TestDeleteOffer_NotOwner(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	offerRepo := new(MockOfferRepository)
	ownerID := uuid.New()
	caller := uuid.New()
	b := makeBusiness(ownerID)

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)

	svc := newOfferSvc(offerRepo, bizRepo)
	err := svc.DeleteOffer(context.Background(), b.ID, uuid.New(), caller)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeNotBusinessOwner, se.Code)
}

// TestCreateOffer_MissingTargetForVisits verifies that visits type without target_visits is rejected.
func TestCreateOffer_MissingTargetForVisits(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	offerRepo := new(MockOfferRepository)
	ownerID := uuid.New()
	b := makeBusiness(ownerID)

	bizRepo.On("GetByID", mock.Anything, b.ID).Return(b, nil)

	svc := newOfferSvc(offerRepo, bizRepo)
	req := &models.CreateOfferRequest{
		Title:             "Test",
		OfferType:         "visits",
		TargetVisits:      nil, // missing!
		RewardDescription: "Test reward",
		StartDate:         time.Now(),
	}
	_, err := svc.CreateOffer(context.Background(), b.ID, req, ownerID)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeMissingTarget, se.Code)
}

// TestGetOfferByID_NotFound verifies the correct error for a missing offer.
func TestGetOfferByID_NotFound(t *testing.T) {
	bizRepo := new(MockBusinessRepository)
	offerRepo := new(MockOfferRepository)
	offerRepo.On("GetByID", mock.Anything, mock.Anything).Return(nil, repository.ErrOfferNotFound)

	svc := newOfferSvc(offerRepo, bizRepo)
	_, err := svc.GetOfferByID(context.Background(), uuid.New())

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeOfferNotFound, se.Code)
}
