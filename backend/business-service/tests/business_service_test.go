// Package tests — unit tests for BusinessService.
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

// TestCreateBusiness_Success verifies that a valid request creates and returns a business.
func TestCreateBusiness_Success(t *testing.T) {
	repo := new(MockBusinessRepository)
	ownerID := uuid.New()

	repo.On("Create", mock.Anything, mock.AnythingOfType("*models.Business")).Return(nil)

	svc := newBusinessSvc(repo)
	req := &models.CreateBusinessRequest{
		Name:     "Spa Seminyak Bali",
		Category: "spa",
		Address:  "Jl. Seminyak No. 123",
		City:     "Badung",
		Phone:    "+6281234567890",
		Email:    "spa@seminyak.com",
	}
	b, err := svc.CreateBusiness(context.Background(), req, ownerID)

	require.NoError(t, err)
	assert.Equal(t, ownerID, b.OwnerID)
	assert.Equal(t, "Spa Seminyak Bali", b.Name)
	assert.True(t, b.IsActive)
	assert.False(t, b.IsVerified)
	repo.AssertExpectations(t)
}

// TestCreateBusiness_InvalidCategory verifies that an unknown category is rejected.
func TestCreateBusiness_InvalidCategory(t *testing.T) {
	repo := new(MockBusinessRepository)
	svc := newBusinessSvc(repo)

	req := &models.CreateBusinessRequest{
		Name:     "Test",
		Category: "invalid_cat",
		Address:  "Jl. Test",
		City:     "Denpasar",
		Phone:    "+62123",
		Email:    "test@test.com",
	}
	_, err := svc.CreateBusiness(context.Background(), req, uuid.New())

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeValidation, se.Code)
}

// TestGetBusinesses_Success verifies list returns paginated results.
func TestGetBusinesses_Success(t *testing.T) {
	repo := new(MockBusinessRepository)
	ownerID := uuid.New()
	businesses := []*models.Business{makeBusiness(ownerID)}

	repo.On("List", mock.Anything, "", 1, 10).Return(businesses, 1, nil)

	svc := newBusinessSvc(repo)
	resp, err := svc.GetBusinesses(context.Background(), "", 1, 10)

	require.NoError(t, err)
	assert.Len(t, resp.Businesses, 1)
	assert.Equal(t, 1, resp.Pagination.Total)
	repo.AssertExpectations(t)
}

// TestGetBusinessDetail_NotFound verifies that a missing business returns the correct error.
func TestGetBusinessDetail_NotFound(t *testing.T) {
	repo := new(MockBusinessRepository)
	repo.On("GetByID", mock.Anything, mock.Anything).Return(nil, repository.ErrBusinessNotFound)

	svc := newBusinessSvc(repo)
	_, err := svc.GetBusinessByID(context.Background(), uuid.New())

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeBusinessNotFound, se.Code)
}

// TestInviteGuide_Success verifies a valid invite creates a pending link.
func TestInviteGuide_Success(t *testing.T) {
	repo := new(MockBusinessRepository)
	ownerID := uuid.New()
	guideID := uuid.New()
	b := makeBusiness(ownerID)

	repo.On("GetByID", mock.Anything, b.ID).Return(b, nil)
	repo.On("GetLink", mock.Anything, guideID, b.ID).Return(nil, repository.ErrLinkNotFound)
	repo.On("CreateLink", mock.Anything, mock.AnythingOfType("*models.GuideBusiness")).Return(nil)

	svc := newBusinessSvc(repo)
	link, err := svc.InviteGuide(context.Background(), b.ID, guideID, ownerID)

	require.NoError(t, err)
	assert.Equal(t, models.LinkStatusPending, link.Status)
	assert.Equal(t, &ownerID, link.InvitedBy)
	repo.AssertExpectations(t)
}

// TestInviteGuide_AlreadyLinked verifies that inviting an already-linked guide is rejected.
func TestInviteGuide_AlreadyLinked(t *testing.T) {
	repo := new(MockBusinessRepository)
	ownerID := uuid.New()
	guideID := uuid.New()
	b := makeBusiness(ownerID)
	existing := &models.GuideBusiness{Status: models.LinkStatusActive}

	repo.On("GetByID", mock.Anything, b.ID).Return(b, nil)
	repo.On("GetLink", mock.Anything, guideID, b.ID).Return(existing, nil)

	svc := newBusinessSvc(repo)
	_, err := svc.InviteGuide(context.Background(), b.ID, guideID, ownerID)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeGuideAlreadyLinked, se.Code)
}

// TestInviteGuide_NotOwner verifies that a non-owner cannot invite guides.
func TestInviteGuide_NotOwner(t *testing.T) {
	repo := new(MockBusinessRepository)
	ownerID := uuid.New()
	otherUser := uuid.New()
	b := makeBusiness(ownerID)

	repo.On("GetByID", mock.Anything, b.ID).Return(b, nil)

	svc := newBusinessSvc(repo)
	_, err := svc.InviteGuide(context.Background(), b.ID, uuid.New(), otherUser)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeNotBusinessOwner, se.Code)
}

// TestJoinBusiness_Success verifies a guide can self-request to join.
func TestJoinBusiness_Success(t *testing.T) {
	repo := new(MockBusinessRepository)
	ownerID := uuid.New()
	guideID := uuid.New()
	b := makeBusiness(ownerID)

	repo.On("GetByID", mock.Anything, b.ID).Return(b, nil)
	repo.On("GetLink", mock.Anything, guideID, b.ID).Return(nil, repository.ErrLinkNotFound)
	repo.On("CreateLink", mock.Anything, mock.AnythingOfType("*models.GuideBusiness")).Return(nil)

	svc := newBusinessSvc(repo)
	link, err := svc.JoinBusiness(context.Background(), b.ID, guideID)

	require.NoError(t, err)
	assert.Equal(t, models.LinkStatusPending, link.Status)
	assert.Nil(t, link.InvitedBy) // self-join has no inviter
	repo.AssertExpectations(t)
}

// TestJoinBusiness_AlreadyPending verifies duplicate join requests are rejected.
func TestJoinBusiness_AlreadyPending(t *testing.T) {
	repo := new(MockBusinessRepository)
	ownerID := uuid.New()
	guideID := uuid.New()
	b := makeBusiness(ownerID)
	existing := &models.GuideBusiness{Status: models.LinkStatusPending}

	repo.On("GetByID", mock.Anything, b.ID).Return(b, nil)
	repo.On("GetLink", mock.Anything, guideID, b.ID).Return(existing, nil)

	svc := newBusinessSvc(repo)
	_, err := svc.JoinBusiness(context.Background(), b.ID, guideID)

	require.Error(t, err)
	se, ok := service.IsServiceError(err)
	require.True(t, ok)
	assert.Equal(t, models.ErrCodeAlreadyPending, se.Code)
}
