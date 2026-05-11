// Package service — all business logic for the MaiMelali Business Service.
// No HTTP knowledge lives here; the service only works with domain models,
// repository interfaces, and typed sentinel errors.
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/maimelali/business-service/internal/models"
	"github.com/maimelali/business-service/internal/repository"
	"github.com/maimelali/business-service/internal/utils"
)

// ── ServiceError ──────────────────────────────────────────────────────────────

// ServiceError is a domain-level error with a machine-readable code.
type ServiceError struct {
	Code    string
	Message string
}

// Error implements the error interface.
func (e *ServiceError) Error() string { return e.Message }

// IsServiceError unwraps err into *ServiceError if possible.
func IsServiceError(err error) (*ServiceError, bool) {
	var se *ServiceError
	if errors.As(err, &se) {
		return se, true
	}
	return nil, false
}

// newServiceErr constructs a ServiceError as an error value.
func newServiceErr(code, message string) error {
	return &ServiceError{Code: code, Message: message}
}

// ── BusinessService ───────────────────────────────────────────────────────────

// BusinessService orchestrates all business and guide-link domain operations.
type BusinessService struct {
	repo   repository.BusinessRepository
	logger *slog.Logger
}

// NewBusinessService constructs a BusinessService with its repository injected.
func NewBusinessService(repo repository.BusinessRepository, logger *slog.Logger) *BusinessService {
	return &BusinessService{repo: repo, logger: logger}
}

// CreateBusiness registers a new business for the authenticated owner.
func (s *BusinessService) CreateBusiness(ctx context.Context, req *models.CreateBusinessRequest, ownerID uuid.UUID) (*models.Business, error) {
	if !utils.IsValidCategory(req.Category) {
		return nil, newServiceErr(models.ErrCodeValidation,
			fmt.Sprintf("Kategori tidak valid. Pilihan: spa, restaurant, activity, souvenir, transport, other."))
	}

	b := &models.Business{
		ID:          uuid.New(),
		OwnerID:     ownerID,
		Name:        utils.SanitiseString(req.Name),
		Description: utils.SanitiseString(req.Description),
		Category:    models.BusinessCategory(req.Category),
		Address:     utils.SanitiseString(req.Address),
		City:        utils.SanitiseString(req.City),
		Phone:       utils.SanitiseString(req.Phone),
		Email:       utils.SanitiseString(req.Email),
		IsActive:    true,
		IsVerified:  false,
	}
	if req.Website != "" {
		w := utils.SanitiseString(req.Website)
		b.Website = &w
	}
	if req.LogoURL != "" {
		l := utils.SanitiseString(req.LogoURL)
		b.LogoURL = &l
	}

	if err := s.repo.Create(ctx, b); err != nil {
		return nil, fmt.Errorf("create business: %w", err)
	}
	s.logger.InfoContext(ctx, "business created",
		slog.String("business_id", b.ID.String()),
		slog.String("owner_id", ownerID.String()),
		slog.String("name", b.Name),
	)
	return b, nil
}

// GetBusinesses returns a paginated list of active businesses, optionally filtered by category.
func (s *BusinessService) GetBusinesses(ctx context.Context, category string, page, perPage int) (*models.BusinessListResponse, error) {
	page, perPage = clampPagination(page, perPage)
	if category != "" && !utils.IsValidCategory(category) {
		return nil, newServiceErr(models.ErrCodeValidation, "Kategori tidak valid.")
	}
	businesses, total, err := s.repo.List(ctx, category, page, perPage)
	if err != nil {
		return nil, fmt.Errorf("list businesses: %w", err)
	}
	return &models.BusinessListResponse{
		Businesses: businesses,
		Pagination: buildPagination(page, perPage, total),
	}, nil
}

// GetBusinessByID returns the detail of a single business.
func (s *BusinessService) GetBusinessByID(ctx context.Context, id uuid.UUID) (*models.Business, error) {
	b, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, repository.ErrBusinessNotFound) {
		return nil, newServiceErr(models.ErrCodeBusinessNotFound, "Usaha tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("get business: %w", err)
	}
	return b, nil
}

// GetMyBusinesses returns the authenticated owner's businesses.
func (s *BusinessService) GetMyBusinesses(ctx context.Context, ownerID uuid.UUID, page, perPage int) (*models.BusinessListResponse, error) {
	page, perPage = clampPagination(page, perPage)
	businesses, total, err := s.repo.GetByOwnerID(ctx, ownerID, page, perPage)
	if err != nil {
		return nil, fmt.Errorf("get my businesses: %w", err)
	}
	return &models.BusinessListResponse{
		Businesses: businesses,
		Pagination: buildPagination(page, perPage, total),
	}, nil
}

// UpdateBusiness applies partial updates to a business.
// Only the authenticated owner may update their own business.
func (s *BusinessService) UpdateBusiness(ctx context.Context, id uuid.UUID, req *models.UpdateBusinessRequest, callerID uuid.UUID) (*models.Business, error) {
	b, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, repository.ErrBusinessNotFound) {
		return nil, newServiceErr(models.ErrCodeBusinessNotFound, "Usaha tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("get business for update: %w", err)
	}
	if b.OwnerID != callerID {
		return nil, newServiceErr(models.ErrCodeNotBusinessOwner, "Kamu bukan pemilik usaha ini.")
	}

	// Apply only supplied fields
	if req.Name != nil {
		b.Name = utils.SanitiseString(*req.Name)
	}
	if req.Description != nil {
		b.Description = utils.SanitiseString(*req.Description)
	}
	if req.Category != nil {
		if !utils.IsValidCategory(*req.Category) {
			return nil, newServiceErr(models.ErrCodeValidation, "Kategori tidak valid.")
		}
		b.Category = models.BusinessCategory(*req.Category)
	}
	if req.Address != nil {
		b.Address = utils.SanitiseString(*req.Address)
	}
	if req.City != nil {
		b.City = utils.SanitiseString(*req.City)
	}
	if req.Phone != nil {
		b.Phone = utils.SanitiseString(*req.Phone)
	}
	if req.Email != nil {
		b.Email = utils.SanitiseString(*req.Email)
	}
	if req.Website != nil {
		w := utils.SanitiseString(*req.Website)
		b.Website = &w
	}
	if req.LogoURL != nil {
		l := utils.SanitiseString(*req.LogoURL)
		b.LogoURL = &l
	}
	if req.IsActive != nil {
		b.IsActive = *req.IsActive
	}

	if err := s.repo.Update(ctx, b); err != nil {
		return nil, fmt.Errorf("update business: %w", err)
	}
	return b, nil
}

// DeleteBusiness soft-deletes a business owned by the caller.
func (s *BusinessService) DeleteBusiness(ctx context.Context, id uuid.UUID, callerID uuid.UUID) error {
	b, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, repository.ErrBusinessNotFound) {
		return newServiceErr(models.ErrCodeBusinessNotFound, "Usaha tidak ditemukan.")
	}
	if err != nil {
		return fmt.Errorf("get business for delete: %w", err)
	}
	if b.OwnerID != callerID {
		return newServiceErr(models.ErrCodeNotBusinessOwner, "Kamu bukan pemilik usaha ini.")
	}
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return fmt.Errorf("delete business: %w", err)
	}
	s.logger.InfoContext(ctx, "business deleted",
		slog.String("business_id", id.String()),
		slog.String("caller_id", callerID.String()),
	)
	return nil
}

// InviteGuide creates a pending guide-business link initiated by the owner.
func (s *BusinessService) InviteGuide(ctx context.Context, businessID, guideID, callerID uuid.UUID) (*models.GuideBusiness, error) {
	b, err := s.repo.GetByID(ctx, businessID)
	if errors.Is(err, repository.ErrBusinessNotFound) {
		return nil, newServiceErr(models.ErrCodeBusinessNotFound, "Usaha tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("invite: get business: %w", err)
	}
	if b.OwnerID != callerID {
		return nil, newServiceErr(models.ErrCodeNotBusinessOwner, "Kamu bukan pemilik usaha ini.")
	}
	if guideID == callerID {
		return nil, newServiceErr(models.ErrCodeSelfInvite, "Kamu tidak bisa mengundang dirimu sendiri.")
	}

	// Reject if any non-deleted link already exists
	existing, err := s.repo.GetLink(ctx, guideID, businessID)
	if err != nil && !errors.Is(err, repository.ErrLinkNotFound) {
		return nil, fmt.Errorf("invite: check link: %w", err)
	}
	if existing != nil {
		return nil, newServiceErr(models.ErrCodeGuideAlreadyLinked,
			"Guide sudah terdaftar atau sedang dalam proses pendaftaran di usaha ini.")
	}

	link := &models.GuideBusiness{
		ID:         uuid.New(),
		GuideID:    guideID,
		BusinessID: businessID,
		Status:     models.LinkStatusPending,
		InvitedBy:  &callerID,
	}
	if err := s.repo.CreateLink(ctx, link); err != nil {
		return nil, fmt.Errorf("invite: create link: %w", err)
	}
	s.logger.InfoContext(ctx, "guide invited",
		slog.String("guide_id", guideID.String()),
		slog.String("business_id", businessID.String()),
		slog.String("invited_by", callerID.String()),
	)
	return link, nil
}

// JoinBusiness creates a pending guide-business link initiated by the guide.
func (s *BusinessService) JoinBusiness(ctx context.Context, businessID, guideID uuid.UUID) (*models.GuideBusiness, error) {
	_, err := s.repo.GetByID(ctx, businessID)
	if errors.Is(err, repository.ErrBusinessNotFound) {
		return nil, newServiceErr(models.ErrCodeBusinessNotFound, "Usaha tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("join: get business: %w", err)
	}

	existing, err := s.repo.GetLink(ctx, guideID, businessID)
	if err != nil && !errors.Is(err, repository.ErrLinkNotFound) {
		return nil, fmt.Errorf("join: check link: %w", err)
	}
	if existing != nil {
		return nil, newServiceErr(models.ErrCodeAlreadyPending,
			"Kamu sudah terdaftar atau sedang menunggu persetujuan di usaha ini.")
	}

	link := &models.GuideBusiness{
		ID:         uuid.New(),
		GuideID:    guideID,
		BusinessID: businessID,
		Status:     models.LinkStatusPending,
	}
	if err := s.repo.CreateLink(ctx, link); err != nil {
		return nil, fmt.Errorf("join: create link: %w", err)
	}
	s.logger.InfoContext(ctx, "guide join request",
		slog.String("guide_id", guideID.String()),
		slog.String("business_id", businessID.String()),
	)
	return link, nil
}

// UpdateGuideStatus changes the status of a guide-business link.
// Only the business owner may approve or deactivate.
func (s *BusinessService) UpdateGuideStatus(ctx context.Context, businessID, guideID uuid.UUID, status models.LinkStatus, callerID uuid.UUID) (*models.GuideBusiness, error) {
	b, err := s.repo.GetByID(ctx, businessID)
	if errors.Is(err, repository.ErrBusinessNotFound) {
		return nil, newServiceErr(models.ErrCodeBusinessNotFound, "Usaha tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("update guide status: get business: %w", err)
	}
	if b.OwnerID != callerID {
		return nil, newServiceErr(models.ErrCodeNotBusinessOwner, "Kamu bukan pemilik usaha ini.")
	}

	link, err := s.repo.GetLink(ctx, guideID, businessID)
	if errors.Is(err, repository.ErrLinkNotFound) {
		return nil, newServiceErr(models.ErrCodeLinkNotFound, "Hubungan guide dan usaha tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("update guide status: get link: %w", err)
	}

	var joinedAtUnix *int64
	if status == models.LinkStatusActive && link.JoinedAt == nil {
		now := int64(1)
		joinedAtUnix = &now
	}

	if err := s.repo.UpdateLinkStatus(ctx, link.ID, status, joinedAtUnix); err != nil {
		return nil, fmt.Errorf("update link status: %w", err)
	}
	link.Status = status
	return link, nil
}

// ListGuidesByBusiness returns paginated guides linked to a business.
func (s *BusinessService) ListGuidesByBusiness(ctx context.Context, businessID, callerID uuid.UUID, page, perPage int) (*models.GuideListResponse, error) {
	b, err := s.repo.GetByID(ctx, businessID)
	if errors.Is(err, repository.ErrBusinessNotFound) {
		return nil, newServiceErr(models.ErrCodeBusinessNotFound, "Usaha tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("list guides: get business: %w", err)
	}
	if b.OwnerID != callerID {
		return nil, newServiceErr(models.ErrCodeNotBusinessOwner, "Kamu bukan pemilik usaha ini.")
	}
	page, perPage = clampPagination(page, perPage)
	guides, total, err := s.repo.ListGuidesByBusiness(ctx, businessID, page, perPage)
	if err != nil {
		return nil, fmt.Errorf("list guides: %w", err)
	}
	return &models.GuideListResponse{
		Guides:     guides,
		Pagination: buildPagination(page, perPage, total),
	}, nil
}

// ListMyBusinesses returns paginated businesses the guide is linked to.
func (s *BusinessService) ListMyBusinesses(ctx context.Context, guideID uuid.UUID, page, perPage int) (*models.GuideListResponse, error) {
	page, perPage = clampPagination(page, perPage)
	links, total, err := s.repo.ListBusinessesByGuide(ctx, guideID, page, perPage)
	if err != nil {
		return nil, fmt.Errorf("list my businesses: %w", err)
	}
	return &models.GuideListResponse{
		Guides:     links,
		Pagination: buildPagination(page, perPage, total),
	}, nil
}

// ── Pagination helpers ────────────────────────────────────────────────────────

func clampPagination(page, perPage int) (int, int) {
	return utils.Clamp(page, 1, 10000), utils.Clamp(perPage, 1, 100)
}

func buildPagination(page, perPage, total int) models.PaginationMeta {
	return models.PaginationMeta{Page: page, PerPage: perPage, Total: total}
}
