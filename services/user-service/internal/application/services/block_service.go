package services

import (
	"context"
	"errors"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type blockService struct {
	blockRepo repositories.BlockRepository
	logger    *zap.Logger
}

func NewBlockService(blockRepo repositories.BlockRepository) services.BlockService {
	return &blockService{
		blockRepo: blockRepo,
		logger:    logging.GetLogger().Named("BlockService"),
	}
}

func (s *blockService) BlockUser(ctx context.Context, blockerID, blockedUserID uuid.UUID) (*models.Block, error) {
	block, err := s.blockRepo.BlockUser(blockerID, blockedUserID)
	if err != nil {
		if errors.Is(err, errors.New("user already blocked")) {
			return block, err
		}
		s.logger.Error("Failed to block user in service", zap.Error(err))
		return nil, err
	}
	return block, nil
}

func (s *blockService) UnblockUser(ctx context.Context, blockerID, blockedUserID uuid.UUID) error {
	err := s.blockRepo.UnblockUser(blockerID, blockedUserID)
	if err != nil {
		if errors.Is(err, errors.New("user not found in block list or already unblocked")) {
			// Handle not blocked scenario if needed
			return err // Propagate the specific error
		}
		s.logger.Error("Failed to unblock user in service", zap.Error(err))
		return err
	}
	return nil
}

func (s *blockService) ToggleBlock(ctx context.Context, blockerID, blockedUserID uuid.UUID) (bool, error) {
	isBlocking, err := s.blockRepo.IsBlocking(blockerID, blockedUserID)
	if err != nil {
		s.logger.Error("Failed to check block status for toggle", zap.Error(err))
		return false, err
	}

	if isBlocking {
		err = s.UnblockUser(ctx, blockerID, blockedUserID)
		if err != nil {
			if errors.Is(err, errors.New("user not found in block list or already unblocked")) {
				s.logger.Warn("Tried to unblock but was not blocked during toggle", zap.String("blockerID", blockerID.String()), zap.String("blockedUserID", blockedUserID.String()))
				return false, err
			}
			return false, err 
		}
		return false, nil // Successfully unblocked
	} else {
		_, err = s.BlockUser(ctx, blockerID, blockedUserID)
		if err != nil {
			// Check if the error is the specific 'already blocked' error
			if errors.Is(err, errors.New("user already blocked")) {
				s.logger.Warn("Tried to block but was already blocked during toggle", zap.String("blockerID", blockerID.String()), zap.String("blockedUserID", blockedUserID.String()))
				// Decide how to handle this inconsistency. Maybe re-check and return current state?
				// For now, assume it's now blocked.
				return true, nil // Return true as the state is now blocked
			}
			return false, err // Return false as the state is unknown due to error
		}
		return true, nil // Successfully blocked
	}
}

func (s *blockService) IsBlocking(ctx context.Context, blockerID, blockedUserID uuid.UUID) (bool, error) {
	return s.blockRepo.IsBlocking(blockerID, blockedUserID)
}

func (s *blockService) GetBlockedUserIDs(ctx context.Context, blockerID uuid.UUID) ([]uuid.UUID, error) {
	return s.blockRepo.GetBlockedUserIDs(blockerID)
}

func (s *blockService) GetBlockerIDs(ctx context.Context, blockedUserID uuid.UUID) ([]uuid.UUID, error) {
	return s.blockRepo.GetBlockerIDs(blockedUserID)
}
