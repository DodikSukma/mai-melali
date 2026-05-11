// Package service — offer/campaign business logic for the MaiMelali Business Service.
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/maimelali/business-service/internal/models"
	"github.com/maimelali/business-service/internal/repository"
	"github.com/maimelali/business-service/internal/utils"
)

// OfferService orchestrates offer and campaign domain operations.
type OfferService struct {
	repo         repository.OfferRepository
	businessRepo repository.BusinessRepository
	logger       *slog.Logger
}

// NewOfferService constructs an OfferService with its repositories injected.
func NewOfferService(repo repository.OfferRepository, businessRepo repository.BusinessRepository, logger *slog.Logger) *OfferService {
	return &OfferService{repo: repo, businessRepo: businessRepo, logger: logger}
}

// CreateOffer posts a new promotional campaign for a business.
// Business ownership, date range, and offer-type consistency are all validated.
func (s *OfferService) CreateOffer(ctx context.Context, businessID uuid.UUID, req *models.CreateOfferRequest, callerID uuid.UUID) (*models.Offer, error) {
	b, err := s.businessRepo.GetByID(ctx, businessID)
	if errors.Is(err, repository.ErrBusinessNotFound) {
		return nil, newServiceErr(models.ErrCodeBusinessNotFound, "Usaha tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("create offer: get business: %w", err)
	}
	if b.OwnerID != callerID {
		return nil, newServiceErr(models.ErrCodeNotBusinessOwner, "Kamu bukan pemilik usaha ini.")
	}
	if !utils.IsValidOfferType(req.OfferType) {
		return nil, newServiceErr(models.ErrCodeInvalidOfferType,
			"Tipe offer tidak valid. Pilihan: visits, points, both.")
	}
	if req.EndDate != nil && !req.EndDate.After(req.StartDate) {
		return nil, newServiceErr(models.ErrCodeInvalidDateRange, "end_date harus setelah start_date.")
	}

	offerType := models.OfferType(req.OfferType)
	// Validate that required targets are present
	if (offerType == models.OfferTypeVisits || offerType == models.OfferTypeBoth) && req.TargetVisits == nil {
		return nil, newServiceErr(models.ErrCodeMissingTarget, "target_visits wajib diisi untuk offer tipe visits/both.")
	}
	if (offerType == models.OfferTypePoints || offerType == models.OfferTypeBoth) && req.TargetPoints == nil {
		return nil, newServiceErr(models.ErrCodeMissingTarget, "target_points wajib diisi untuk offer tipe points/both.")
	}

	o := &models.Offer{
		ID:                  uuid.New(),
		BusinessID:          businessID,
		Title:               utils.SanitiseString(req.Title),
		Description:         utils.SanitiseString(req.Description),
		OfferType:           offerType,
		TargetVisits:        req.TargetVisits,
		TargetPoints:        req.TargetPoints,
		RewardDescription:   utils.SanitiseString(req.RewardDescription),
		RewardID:            req.RewardID,
		PointsPerVisit:      utils.DefaultInt(req.PointsPerVisit, 100),
		IsActive:            true,
		StartDate:           req.StartDate,
		EndDate:             req.EndDate,
		MaxParticipants:     req.MaxParticipants,
		CurrentParticipants: 0,
		ImageURL:            req.ImageURL,
		CreatedBy:           callerID,
	}

	if err := s.repo.Create(ctx, o); err != nil {
		return nil, fmt.Errorf("create offer: %w", err)
	}
	s.logger.InfoContext(ctx, "offer created",
		slog.String("offer_id", o.ID.String()),
		slog.String("business_id", businessID.String()),
		slog.String("type", string(offerType)),
	)
	return o, nil
}

// GetOffersByBusiness returns paginated offers for a business (visible to all authenticated users).
func (s *OfferService) GetOffersByBusiness(ctx context.Context, businessID uuid.UUID, page, perPage int) (*models.SimpleOfferListResponse, error) {
	page, perPage = clampPagination(page, perPage)
	offers, total, err := s.repo.ListByBusiness(ctx, businessID, page, perPage)
	if err != nil {
		return nil, fmt.Errorf("list offers by business: %w", err)
	}
	return &models.SimpleOfferListResponse{
		Offers:     offers,
		Pagination: buildPagination(page, perPage, total),
	}, nil
}

// GetActiveOffers returns all active offers for guide browsing.
// Results include embedded business info and days_remaining calculation.
// Optionally filtered by business category.
func (s *OfferService) GetActiveOffers(ctx context.Context, category string, page, perPage int) (*models.OfferListResponse, error) {
	if category != "" && !utils.IsValidCategory(category) {
		return nil, newServiceErr(models.ErrCodeValidation, "Kategori tidak valid.")
	}
	page, perPage = clampPagination(page, perPage)
	offers, total, err := s.repo.ListActive(ctx, category, page, perPage)
	if err != nil {
		return nil, fmt.Errorf("get active offers: %w", err)
	}

	// Compute days_remaining for each offer
	now := time.Now()
	for _, o := range offers {
		if o.EndDate != nil {
			days := int(o.EndDate.Sub(now).Hours() / 24)
			if days < 0 {
				days = 0
			}
			o.DaysRemaining = &days
		}
	}

	return &models.OfferListResponse{
		Offers:     offers,
		Pagination: buildPagination(page, perPage, total),
	}, nil
}

// GetOfferByID returns the detail of a single offer.
func (s *OfferService) GetOfferByID(ctx context.Context, id uuid.UUID) (*models.Offer, error) {
	o, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, repository.ErrOfferNotFound) {
		return nil, newServiceErr(models.ErrCodeOfferNotFound, "Offer tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("get offer: %w", err)
	}
	return o, nil
}

// UpdateOffer applies partial updates to an offer owned by the caller's business.
func (s *OfferService) UpdateOffer(ctx context.Context, businessID, offerID uuid.UUID, req *models.UpdateOfferRequest, callerID uuid.UUID) (*models.Offer, error) {
	b, err := s.businessRepo.GetByID(ctx, businessID)
	if errors.Is(err, repository.ErrBusinessNotFound) {
		return nil, newServiceErr(models.ErrCodeBusinessNotFound, "Usaha tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("update offer: get business: %w", err)
	}
	if b.OwnerID != callerID {
		return nil, newServiceErr(models.ErrCodeNotBusinessOwner, "Kamu bukan pemilik usaha ini.")
	}

	o, err := s.repo.GetByID(ctx, offerID)
	if errors.Is(err, repository.ErrOfferNotFound) {
		return nil, newServiceErr(models.ErrCodeOfferNotFound, "Offer tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("update offer: get offer: %w", err)
	}
	if o.BusinessID != businessID {
		return nil, newServiceErr(models.ErrCodeOfferNotFound, "Offer tidak ditemukan di usaha ini.")
	}

	if req.Title != nil {
		o.Title = utils.SanitiseString(*req.Title)
	}
	if req.Description != nil {
		o.Description = utils.SanitiseString(*req.Description)
	}
	if req.RewardDescription != nil {
		o.RewardDescription = utils.SanitiseString(*req.RewardDescription)
	}
	if req.PointsPerVisit != nil {
		o.PointsPerVisit = *req.PointsPerVisit
	}
	if req.IsActive != nil {
		o.IsActive = *req.IsActive
	}
	if req.EndDate != nil {
		o.EndDate = req.EndDate
	}
	if req.MaxParticipants != nil {
		o.MaxParticipants = req.MaxParticipants
	}
	if req.ImageURL != nil {
		o.ImageURL = req.ImageURL
	}

	if err := s.repo.Update(ctx, o); err != nil {
		return nil, fmt.Errorf("update offer: %w", err)
	}
	return o, nil
}

// DeleteOffer soft-deletes an offer owned by the caller's business.
func (s *OfferService) DeleteOffer(ctx context.Context, businessID, offerID uuid.UUID, callerID uuid.UUID) error {
	b, err := s.businessRepo.GetByID(ctx, businessID)
	if errors.Is(err, repository.ErrBusinessNotFound) {
		return newServiceErr(models.ErrCodeBusinessNotFound, "Usaha tidak ditemukan.")
	}
	if err != nil {
		return fmt.Errorf("delete offer: get business: %w", err)
	}
	if b.OwnerID != callerID {
		return newServiceErr(models.ErrCodeNotBusinessOwner, "Kamu bukan pemilik usaha ini.")
	}
	if err := s.repo.SoftDelete(ctx, offerID); err != nil {
		if errors.Is(err, repository.ErrOfferNotFound) {
			return newServiceErr(models.ErrCodeOfferNotFound, "Offer tidak ditemukan.")
		}
		return fmt.Errorf("delete offer: %w", err)
	}
	s.logger.InfoContext(ctx, "offer deleted",
		slog.String("offer_id", offerID.String()),
		slog.String("business_id", businessID.String()),
	)
	return nil
}
