package repositories

import (
	"errors"
	"fmt"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories" 
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type blockRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewBlockRepository(db *gorm.DB) repositories.BlockRepository {
	return &blockRepository{db: db, logger: logging.GetLogger()}
}

func (r *blockRepository) BlockUser(blockerID, blockedUserID uuid.UUID) (*models.Block, error) {
	block := models.Block{
		BlockerID:     blockerID,
		BlockedUserID: blockedUserID,
	}
	result := r.db.FirstOrCreate(&block, models.Block{BlockerID: blockerID, BlockedUserID: blockedUserID})
	if result.Error != nil {
		r.logger.Error("Failed to block user",
			zap.String("blockerID", blockerID.String()),
			zap.String("blockedUserID", blockedUserID.String()),
			zap.Error(result.Error),
		)
		return nil, fmt.Errorf("failed to block user: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		r.logger.Info("User already blocked",
			zap.String("blockerID", blockerID.String()),
			zap.String("blockedUserID", blockedUserID.String()),
		)
		return &block, errors.New("user already blocked")
	}
	r.logger.Info("User blocked successfully",
		zap.String("blockerID", blockerID.String()),
		zap.String("blockedUserID", blockedUserID.String()),
	)
	return &block, nil
}

func (r *blockRepository) UnblockUser(blockerID, blockedUserID uuid.UUID) error {
	result := r.db.Where("blocker_id = ? AND blocked_user_id = ?", blockerID, blockedUserID).Delete(&models.Block{})
	if result.Error != nil {
		r.logger.Error("Failed to unblock user",
			zap.String("blockerID", blockerID.String()),
			zap.String("blockedUserID", blockedUserID.String()),
			zap.Error(result.Error),
		)
		return fmt.Errorf("failed to unblock user: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		r.logger.Warn("Attempted to unblock a user that was not blocked",
			zap.String("blockerID", blockerID.String()),
			zap.String("blockedUserID", blockedUserID.String()),
		)
		return errors.New("user not found in block list or already unblocked")
	}
	r.logger.Info("User unblocked successfully",
		zap.String("blockerID", blockerID.String()),
		zap.String("blockedUserID", blockedUserID.String()),
	)
	return nil
}

func (r *blockRepository) IsBlocking(blockerID, blockedUserID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.Model(&models.Block{}).Where("blocker_id = ? AND blocked_user_id = ?", blockerID, blockedUserID).Count(&count).Error
	if err != nil {
		r.logger.Error("Failed to check block status",
			zap.String("blockerID", blockerID.String()),
			zap.String("blockedUserID", blockedUserID.String()),
			zap.Error(err),
		)
		return false, fmt.Errorf("failed to check block status: %w", err)
	}
	isBlocking := count > 0
	r.logger.Debug("IsBlocking check",
		zap.String("blockerID", blockerID.String()),
		zap.String("blockedUserID", blockedUserID.String()),
		zap.Bool("isBlocking", isBlocking),
	)
	return isBlocking, nil
}

func (r *blockRepository) GetBlockedUserIDs(blockerID uuid.UUID) ([]uuid.UUID, error) {
	var blockedIDs []uuid.UUID
	err := r.db.Model(&models.Block{}).
		Where("blocker_id = ?", blockerID).
		Pluck("blocked_user_id", &blockedIDs).Error
	if err != nil {
		r.logger.Error("Failed to get blocked user IDs",
			zap.String("blockerID", blockerID.String()),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get blocked user IDs: %w", err)
	}
	r.logger.Info("Retrieved blocked user IDs successfully",
		zap.String("blockerID", blockerID.String()),
		zap.Int("count", len(blockedIDs)),
	)
	return blockedIDs, nil
}

func (r *blockRepository) GetBlockerIDs(blockedUserID uuid.UUID) ([]uuid.UUID, error) {
	var blockerIDs []uuid.UUID
	err := r.db.Model(&models.Block{}).
		Where("blocked_user_id = ?", blockedUserID).
		Pluck("blocker_id", &blockerIDs).Error
	if err != nil {
		r.logger.Error("Failed to get blocker IDs",
			zap.String("blockedUserID", blockedUserID.String()),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get blocker IDs: %w", err)
	}
	r.logger.Info("Retrieved blocker IDs successfully",
		zap.String("blockedUserID", blockedUserID.String()),
		zap.Int("count", len(blockerIDs)),
	)
	return blockerIDs, nil
}
