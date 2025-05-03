package repositories

import (
	"context"
	"fmt"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repositories.UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) RegisterUser(user *models.User) (*models.User, error) {
	logger := logging.GetLogger()
	logger.Debug("userRepository.RegisterUser called", zap.Any("inputUser", user))
	result := r.db.Create(user)
	if result.Error != nil {
		logger.Error("userRepository.RegisterUser failed", zap.Error(result.Error))
		return nil, result.Error
	}
	logger.Debug("userRepository.RegisterUser succeeded", zap.Any("createdUser", user))
	return user, nil
}

func (r *userRepository) FindUserByUsername(username string) (*models.User, error) {
	var user *models.User

	result := r.db.Where("username = ?", username).First(&user)

	if result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

func (r *userRepository) FindUserById(id string) (*models.User, error) {
	var user *models.User

	result := r.db.Where("id = ?", id).First(&user)

	if result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

func (r *userRepository) FindUserByEmail(email string) (*models.User, error) {
	var user *models.User

	result := r.db.Where("email = ?", email).First(&user)

	if result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

func (r *userRepository) GetAllUsers() ([]*models.User, error) {
	var users []*models.User

	result := r.db.Find(&users)

	if result.Error != nil {
		return nil, result.Error
	}

	return users, nil
}

func (r *userRepository) UpdateUser(user *models.User) (*models.User, error) {
	logger := logging.GetLogger()
	logger.Debug("userRepository.UpdateUser called", zap.Any("inputUser", user))
	result := r.db.Save(user)
	if result.Error != nil {
		logger.Error("userRepository.UpdateUser failed", zap.Error(result.Error))
		return nil, result.Error
	}
	logger.Debug("userRepository.UpdateUser succeeded", zap.Any("updatedUser", user))
	return user, nil
}

// UpdatePinnedItem updates the pinned_thread_id or pinned_reply_id for a specific user.
// If itemID is nil, it clears the corresponding field.
// Allows both a thread and a reply to be pinned simultaneously.
func (r *userRepository) UpdatePinnedItem(ctx context.Context, userID uuid.UUID, itemID *uuid.UUID, isReply bool) error {
	logger := logging.GetLogger()
	var columnToUpdate string

	if isReply {
		columnToUpdate = "pinned_reply_id"
	} else {
		columnToUpdate = "pinned_thread_id"
	}

	// Update the target column (pinned_thread_id or pinned_reply_id)
	// GORM handles setting the value to NULL if itemID is nil.
	// No transaction needed for a single update, but using WithContext.
	result := r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", userID).UpdateColumn(columnToUpdate, itemID)

	if result.Error != nil {
		logger.Error("Failed to update pinned item column",
			zap.String("column", columnToUpdate),
			zap.String("userID", userID.String()),
			zap.Error(result.Error))
		return fmt.Errorf("failed to update %s for user %s: %w", columnToUpdate, userID, result.Error)
	}

	if result.RowsAffected == 0 {
		logger.Warn("User not found when attempting to update pinned item", zap.String("userID", userID.String()))
		// Return specific error or gorm.ErrRecordNotFound if preferred
		return fmt.Errorf("user with ID %s not found for updating %s", userID, columnToUpdate)
	}

	// Removed the logic that cleared the other pinned column.

	logger.Info("Successfully updated pinned item in DB",
		zap.String("userID", userID.String()),
		zap.Stringp("itemID", itemIDToString(itemID)), // Using helper from previous context
		zap.Bool("isReply", isReply),
		zap.String("updatedColumn", columnToUpdate))
	return nil
}

// Helper function to safely convert *uuid.UUID to string for logging
func itemIDToString(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}
