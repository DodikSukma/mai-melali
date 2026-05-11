// Package service — reward business logic for the MaiMelali Business Service.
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

// RewardService orchestrates reward catalogue operations.
type RewardService struct {
	repo         repository.RewardRepository
	businessRepo repository.BusinessRepository
	logger       *slog.Logger
}

// NewRewardService constructs a RewardService with its repositories injected.
func NewRewardService(repo repository.RewardRepository, businessRepo repository.BusinessRepository, logger *slog.Logger) *RewardService {
	return &RewardService{repo: repo, businessRepo: businessRepo, logger: logger}
}

// CreateReward adds a new reward to a business's catalogue.
// Only the business owner may add rewards.
func (s *RewardService) CreateReward(ctx context.Context, businessID uuid.UUID, req *models.CreateRewardRequest, callerID uuid.UUID) (*models.Reward, error) {
	b, err := s.businessRepo.GetByID(ctx, businessID)
	if errors.Is(err, repository.ErrBusinessNotFound) {
		return nil, newServiceErr(models.ErrCodeBusinessNotFound, "Usaha tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("create reward: get business: %w", err)
	}
	if b.OwnerID != callerID {
		return nil, newServiceErr(models.ErrCodeNotBusinessOwner, "Kamu bukan pemilik usaha ini.")
	}

	rw := &models.Reward{
		ID:             uuid.New(),
		BusinessID:     businessID,
		Name:           utils.SanitiseString(req.Name),
		Description:    utils.SanitiseString(req.Description),
		PointsRequired: req.PointsRequired,
		Stock:          req.Stock,
		IsActive:       true,
		ValidUntil:     req.ValidUntil,
		ImageURL:       req.ImageURL,
		CreatedBy:      callerID,
	}

	if err := s.repo.Create(ctx, rw); err != nil {
		return nil, fmt.Errorf("create reward: %w", err)
	}
	s.logger.InfoContext(ctx, "reward created",
		slog.String("reward_id", rw.ID.String()),
		slog.String("business_id", businessID.String()),
		slog.Int("points_required", rw.PointsRequired),
	)
	return rw, nil
}

// GetRewardsByBusiness returns paginated rewards for a business (visible to all authenticated users).
func (s *RewardService) GetRewardsByBusiness(ctx context.Context, businessID uuid.UUID, page, perPage int) (*models.RewardListResponse, error) {
	page, perPage = clampPagination(page, perPage)
	rewards, total, err := s.repo.ListByBusiness(ctx, businessID, page, perPage)
	if err != nil {
		return nil, fmt.Errorf("list rewards: %w", err)
	}
	return &models.RewardListResponse{
		Rewards:    rewards,
		Pagination: buildPagination(page, perPage, total),
	}, nil
}

// UpdateReward applies partial updates to a reward.
// Only the business owner may update.
func (s *RewardService) UpdateReward(ctx context.Context, businessID, rewardID uuid.UUID, req *models.UpdateRewardRequest, callerID uuid.UUID) (*models.Reward, error) {
	b, err := s.businessRepo.GetByID(ctx, businessID)
	if errors.Is(err, repository.ErrBusinessNotFound) {
		return nil, newServiceErr(models.ErrCodeBusinessNotFound, "Usaha tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("update reward: get business: %w", err)
	}
	if b.OwnerID != callerID {
		return nil, newServiceErr(models.ErrCodeNotBusinessOwner, "Kamu bukan pemilik usaha ini.")
	}

	rw, err := s.repo.GetByID(ctx, rewardID)
	if errors.Is(err, repository.ErrRewardNotFound) {
		return nil, newServiceErr(models.ErrCodeRewardNotFound, "Reward tidak ditemukan.")
	}
	if err != nil {
		return nil, fmt.Errorf("update reward: get reward: %w", err)
	}
	if rw.BusinessID != businessID {
		return nil, newServiceErr(models.ErrCodeRewardNotFound, "Reward tidak ditemukan di usaha ini.")
	}

	if req.Name != nil {
		rw.Name = utils.SanitiseString(*req.Name)
	}
	if req.Description != nil {
		rw.Description = utils.SanitiseString(*req.Description)
	}
	if req.PointsRequired != nil {
		rw.PointsRequired = *req.PointsRequired
	}
	if req.Stock != nil {
		rw.Stock = req.Stock
	}
	if req.IsActive != nil {
		rw.IsActive = *req.IsActive
	}
	if req.ValidUntil != nil {
		rw.ValidUntil = req.ValidUntil
	}
	if req.ImageURL != nil {
		rw.ImageURL = req.ImageURL
	}

	if err := s.repo.Update(ctx, rw); err != nil {
		return nil, fmt.Errorf("update reward: %w", err)
	}
	return rw, nil
}

// DeleteReward soft-deletes a reward owned by the caller's business.
func (s *RewardService) DeleteReward(ctx context.Context, businessID, rewardID uuid.UUID, callerID uuid.UUID) error {
	b, err := s.businessRepo.GetByID(ctx, businessID)
	if errors.Is(err, repository.ErrBusinessNotFound) {
		return newServiceErr(models.ErrCodeBusinessNotFound, "Usaha tidak ditemukan.")
	}
	if err != nil {
		return fmt.Errorf("delete reward: get business: %w", err)
	}
	if b.OwnerID != callerID {
		return newServiceErr(models.ErrCodeNotBusinessOwner, "Kamu bukan pemilik usaha ini.")
	}

	if err := s.repo.SoftDelete(ctx, rewardID); err != nil {
		if errors.Is(err, repository.ErrRewardNotFound) {
			return newServiceErr(models.ErrCodeRewardNotFound, "Reward tidak ditemukan.")
		}
		return fmt.Errorf("delete reward: %w", err)
	}
	s.logger.InfoContext(ctx, "reward deleted",
		slog.String("reward_id", rewardID.String()),
		slog.String("business_id", businessID.String()),
	)
	return nil
}
