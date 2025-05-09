package repositories

import (
	"context"
	"errors" // Import errors package
	"fmt"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/dtos"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	domainRepos "github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories" // Alias domain repositories
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

// Ensure NewUserRepository returns the interface type from the domain layer
func NewUserRepository(db *gorm.DB) domainRepos.UserRepository {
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

// GetUsersSummary fetches basic info for multiple users by their IDs.
func (r *userRepository) GetUsersSummary(ctx context.Context, userIDs []string) ([]*dtos.UserSummary, error) {
	logger := logging.GetLogger()
	var summaries []*dtos.UserSummary

	if len(userIDs) == 0 {
		return summaries, nil // Return empty slice if no IDs provided
	}

	// Select only the required fields from the User model
	// Use Model(&models.User{}) to specify the table
	result := r.db.WithContext(ctx).Model(&models.User{}).
		Select("id, name, username, email, profile_image as profile_image_url, is_verified").
		Where("id IN ?", userIDs).
		Find(&summaries) // Scan directly into the UserSummary slice

	if result.Error != nil {
		logger.Error("Failed to get user summaries from DB", zap.Error(result.Error), zap.Strings("userIDs", userIDs))
		return nil, fmt.Errorf("failed to retrieve user summaries: %w", result.Error)
	}

	logger.Debug("Successfully retrieved user summaries", zap.Int("count", len(summaries)), zap.Strings("userIDs", userIDs))
	return summaries, nil
}

// CheckUsersBlocked checks the block status between two users.
func (r *userRepository) CheckUsersBlocked(ctx context.Context, userID_a, userID_b string) (aBlocksB bool, bBlocksA bool, err error) {
	logger := logging.GetLogger()
	var blockAtoB models.Block
	var blockBtoA models.Block

	// Check if A blocks B
	errA := r.db.WithContext(ctx).
		Where("blocker_id = ? AND blocked_user_id = ?", userID_a, userID_b).
		First(&blockAtoB).Error

	if errA != nil && !errors.Is(errA, gorm.ErrRecordNotFound) {
		logger.Error("Error checking block status (A->B)", zap.Error(errA), zap.String("blocker", userID_a), zap.String("blocked", userID_b))
		return false, false, fmt.Errorf("failed to check block status A->B: %w", errA)
	}
	aBlocksB = errA == nil // Found a record means A blocks B

	// Check if B blocks A
	errB := r.db.WithContext(ctx).
		Where("blocker_id = ? AND blocked_user_id = ?", userID_b, userID_a).
		First(&blockBtoA).Error

	if errB != nil && !errors.Is(errB, gorm.ErrRecordNotFound) {
		logger.Error("Error checking block status (B->A)", zap.Error(errB), zap.String("blocker", userID_b), zap.String("blocked", userID_a))
		return aBlocksB, false, fmt.Errorf("failed to check block status B->A: %w", errB) // Return partial result if first check succeeded
	}
	bBlocksA = errB == nil // Found a record means B blocks A

	logger.Debug("Checked block status", zap.String("userA", userID_a), zap.String("userB", userID_b), zap.Bool("aBlocksB", aBlocksB), zap.Bool("bBlocksA", bBlocksA))
	return aBlocksB, bBlocksA, nil
}

// UpdatePassword updates a user's password hash based on their email.
func (r *userRepository) UpdatePassword(ctx context.Context, email string, newPasswordHash string) error {
	logger := logging.GetLogger()
	logger.Debug("userRepository.UpdatePassword called", zap.String("email", email))

	// Find the user by email first to get their ID and ensure they exist.
	var user models.User
	findResult := r.db.WithContext(ctx).Where("email = ?", email).First(&user)
	if findResult.Error != nil {
		if errors.Is(findResult.Error, gorm.ErrRecordNotFound) {
			logger.Warn("userRepository.UpdatePassword: user not found with this email", zap.String("email", email))
			return gorm.ErrRecordNotFound // Or a custom error
		}
		logger.Error("userRepository.UpdatePassword failed to find user by email", zap.Error(findResult.Error), zap.String("email", email))
		return findResult.Error
	}

	// Now update the password using the user's ID.
	result := r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", user.ID).Update("password_hash", newPasswordHash)
	if result.Error != nil {
		logger.Error("userRepository.UpdatePassword failed to update database", zap.Error(result.Error), zap.String("userID", user.ID.String()))
		return result.Error
	}

	if result.RowsAffected == 0 {
		// This case should ideally not be reached if the user was found above, but as a safeguard:
		logger.Warn("userRepository.UpdatePassword: user not found during update or password unchanged", zap.String("userID", user.ID.String()))
		return gorm.ErrRecordNotFound
	}

	logger.Debug("userRepository.UpdatePassword succeeded", zap.String("userID", user.ID.String()), zap.String("email", email))
	return nil
}

// GetUserDetails retrieves all users with their details.
// This method is added to satisfy the UserRepository interface. It calls GetAllUserDetails.
func (r *userRepository) GetUserDetails(ctx context.Context) ([]*dtos.UserDetails, error) {
	return r.GetAllUserDetails(ctx)
}

// GetAllUserDetails retrieves all users with their details.
func (r *userRepository) GetAllUserDetails(ctx context.Context) ([]*dtos.UserDetails, error) {
	logger := logging.GetLogger()
	var userDetails []*dtos.UserDetails

	// Select all necessary fields from the User model and scan into UserDetails DTO
	// Ensure your dtos.UserDetails struct matches the fields being selected.
	result := r.db.WithContext(ctx).Model(&models.User{}).
		Select("id, name, username, email, profile_image as profile_image_url, is_verified, is_banned, subscribed_to_newsletter").
		Find(&userDetails)

	if result.Error != nil {
		logger.Error("Failed to retrieve all user details", zap.Error(result.Error))
		return nil, fmt.Errorf("failed to retrieve all user details: %w", result.Error)
	}

	logger.Debug("Successfully retrieved all user details", zap.Int("count", len(userDetails)))
	return userDetails, nil
}

// UpdateUserBanStatus updates the IsBanned status of a user.
func (r *userRepository) UpdateUserBanStatus(ctx context.Context, userID uuid.UUID, isBanned bool) error {
	logger := logging.GetLogger()
	logger.Debug("userRepository.UpdateUserBanStatus called", zap.String("userID", userID.String()), zap.Bool("isBanned", isBanned))

	result := r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", userID).Update("is_banned", isBanned)
	if result.Error != nil {
		logger.Error("Failed to update user ban status", zap.String("userID", userID.String()), zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		logger.Warn("No user found with ID to update ban status", zap.String("userID", userID.String()))
		return gorm.ErrRecordNotFound // Or a custom error
	}

	logger.Debug("userRepository.UpdateUserBanStatus succeeded", zap.String("userID", userID.String()))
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
