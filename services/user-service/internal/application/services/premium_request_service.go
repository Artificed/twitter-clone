package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type premiumRequestService struct {
	premiumRequestRepo repositories.PremiumRequestRepository
	userRepo           repositories.UserRepository
	logger             *zap.Logger
}

func NewPremiumRequestService(premiumRequestRepo repositories.PremiumRequestRepository, userRepo repositories.UserRepository) services.PremiumRequestService {
	return &premiumRequestService{
		premiumRequestRepo: premiumRequestRepo,
		userRepo:           userRepo,
		logger:             logging.GetLogger().Named("PremiumRequestService"),
	}
}

func (s *premiumRequestService) CreatePremiumRequest(ctx context.Context, userID uuid.UUID, identityCardNumber int, reason, faceImageURL string) (*models.PremiumRequest, error) {
	s.logger.Debug("Creating premium request service call", zap.String("userID", userID.String()))

	if reason == "" {
		return nil, errors.New("reason cannot be empty")
	}
	if faceImageURL == "" {
		return nil, errors.New("face image URL cannot be empty")
	}
	if identityCardNumber == 0 {
		return nil, errors.New("identity card number is invalid")
	}

	existingRequests, err := s.premiumRequestRepo.FindPremiumRequestsByUserID(userID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		s.logger.Error("Failed to check existing premium requests for user", zap.String("userID", userID.String()), zap.Error(err))
		return nil, fmt.Errorf("failed to check existing requests: %w", err)
	}
	for _, req := range existingRequests {
		if req.Status == models.PremiumRequestStatusPending || req.Status == models.PremiumRequestStatusApproved {
			s.logger.Warn("User already has a pending or approved premium request", zap.String("userID", userID.String()), zap.String("existingRequestID", req.ID.String()), zap.String("existingRequestStatus", string(req.Status)))
			return nil, fmt.Errorf("user already has a %s premium request", req.Status)
		}
	}

	premiumRequest := &models.PremiumRequest{
		UserID:             userID,
		IdentityCardNumber: identityCardNumber,
		Reason:             reason,
		FaceImageURL:       faceImageURL,
	}

	createdRequest, err := s.premiumRequestRepo.CreatePremiumRequest(premiumRequest)
	if err != nil {
		s.logger.Error("Failed to create premium request in repository", zap.Error(err))
		return nil, err
	}

	s.logger.Info("Premium request created successfully by service", zap.String("premiumRequestID", createdRequest.ID.String()))
	return createdRequest, nil
}

func (s *premiumRequestService) GetPremiumRequestByID(ctx context.Context, id uuid.UUID) (*models.PremiumRequest, error) {
	s.logger.Debug("Getting premium request by ID service call", zap.String("premiumRequestID", id.String()))
	return s.premiumRequestRepo.FindPremiumRequestByID(id)
}

func (s *premiumRequestService) GetPremiumRequestsByUserID(ctx context.Context, userID uuid.UUID) ([]*models.PremiumRequest, error) {
	s.logger.Debug("Getting premium requests by UserID service call", zap.String("userID", userID.String()))
	return s.premiumRequestRepo.FindPremiumRequestsByUserID(userID)
}

func (s *premiumRequestService) GetPremiumRequestsByStatus(ctx context.Context, status models.PremiumRequestStatus) ([]*models.PremiumRequest, error) {
	s.logger.Debug("Getting premium requests by status service call", zap.String("status", string(status)))
	return s.premiumRequestRepo.FindPremiumRequestsByStatus(status)
}

func (s *premiumRequestService) UpdatePremiumRequestStatus(ctx context.Context, id uuid.UUID, newStatus models.PremiumRequestStatus, adminUserID uuid.UUID) (*models.PremiumRequest, error) {
	s.logger.Debug("Updating premium request status service call",
		zap.String("premiumRequestID", id.String()),
		zap.String("newStatus", string(newStatus)),
		zap.String("adminUserID", adminUserID.String()))

	adminUser, err := s.userRepo.FindUserById(adminUserID.String())
	if err != nil {
		s.logger.Error("Failed to find admin user for status update authorization", zap.String("adminUserID", adminUserID.String()), zap.Error(err))
		return nil, fmt.Errorf("failed to verify admin user: %w", err)
	}
	if !adminUser.IsAdmin {
		s.logger.Warn("User attempting to update premium request status is not an admin", zap.String("adminUserID", adminUserID.String()))
		return nil, errors.New("user not authorized to update premium request status")
	}

	premiumRequest, err := s.premiumRequestRepo.FindPremiumRequestByID(id)
	if err != nil {
		s.logger.Error("Failed to find premium request for status update", zap.String("premiumRequestID", id.String()), zap.Error(err))
		return nil, fmt.Errorf("premium request with ID %s not found: %w", id, err)
	}

	if premiumRequest.Status == models.PremiumRequestStatusApproved && newStatus != models.PremiumRequestStatusApproved {
		userToUpdate, userErr := s.userRepo.FindUserById(premiumRequest.UserID.String())
		if userErr != nil {
			s.logger.Error("Failed to find user for premium status revocation", zap.String("userID", premiumRequest.UserID.String()), zap.Error(userErr))
		} else {
			userToUpdate.IsVerified = false
			_, updateErr := s.userRepo.UpdateUser(userToUpdate)
			if updateErr != nil {
				s.logger.Error("Failed to update user to non-premium after request status change", zap.String("userID", userToUpdate.ID.String()), zap.Error(updateErr))
			}
		}
	}

	var approvedAt *time.Time
	if newStatus == models.PremiumRequestStatusApproved {
		now := time.Now()
		approvedAt = &now
		userToUpdate, userErr := s.userRepo.FindUserById(premiumRequest.UserID.String())
		if userErr != nil {
			s.logger.Error("Failed to find user for premium status update", zap.String("userID", premiumRequest.UserID.String()), zap.Error(userErr))
			return nil, fmt.Errorf("failed to find user %s to grant premium: %w", premiumRequest.UserID, userErr)
		}
		userToUpdate.IsVerified = true
		_, updateErr := s.userRepo.UpdateUser(userToUpdate)
		if updateErr != nil {
			s.logger.Error("Failed to update user to premium", zap.String("userID", userToUpdate.ID.String()), zap.Error(updateErr))
			return nil, fmt.Errorf("failed to grant premium to user %s: %w", userToUpdate.ID, updateErr)
		}
		s.logger.Info("User granted premium status", zap.String("userID", userToUpdate.ID.String()))
	}

	err = s.premiumRequestRepo.UpdatePremiumRequestStatus(id, newStatus, approvedAt)
	if err != nil {
		s.logger.Error("Failed to update premium request status in repository", zap.String("premiumRequestID", id.String()), zap.Error(err))
		return nil, err
	}

	premiumRequest.Status = newStatus
	premiumRequest.ApproveAt = approvedAt
	s.logger.Info("Premium request status updated successfully by service", zap.String("premiumRequestID", id.String()), zap.String("newStatus", string(newStatus)))
	return premiumRequest, nil
}

func (s *premiumRequestService) ApprovePremiumRequest(ctx context.Context, id uuid.UUID, adminUserID uuid.UUID) (*models.PremiumRequest, error) {
	return s.UpdatePremiumRequestStatus(ctx, id, models.PremiumRequestStatusApproved, adminUserID)
}

func (s *premiumRequestService) RejectPremiumRequest(ctx context.Context, id uuid.UUID, adminUserID uuid.UUID) (*models.PremiumRequest, error) {
	return s.UpdatePremiumRequestStatus(ctx, id, models.PremiumRequestStatusRejected, adminUserID)
}

func (s *premiumRequestService) GetAllPremiumRequests(ctx context.Context) ([]*models.PremiumRequest, error) {
	s.logger.Debug("Getting all premium requests service call")
	return s.premiumRequestRepo.GetAllPremiumRequests()
}
