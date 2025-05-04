package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/dtos"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type userFollowRepository struct {
	db *gorm.DB
}

func NewUserFollowRepository(db *gorm.DB) repositories.UserFollowRepository {
	return &userFollowRepository{
		db: db,
	}
}

func (r *userFollowRepository) CreateUserFollow(userFollow *models.UserFollow) (*models.UserFollow, error) {
	logger := logging.GetLogger()
	logger.Debug("userFollowRepository.CreateUserFollow called", zap.Any("userFollow", userFollow))
	result := r.db.Create(userFollow)
	if result.Error != nil {
		logger.Error("userFollowRepository.CreateUserFollow failed", zap.Error(result.Error))
		return nil, result.Error
	}
	logger.Debug("userFollowRepository.CreateUserFollow succeeded", zap.Any("createdUserFollow", userFollow))
	return userFollow, nil
}

func (r *userFollowRepository) DeleteUserFollow(id string) error {
	logger := logging.GetLogger()
	logger.Debug("userFollowRepository.DeleteUserFollow called", zap.String("id", id))
	result := r.db.Delete(&models.UserFollow{}, "id = ?", id)
	if result.Error != nil {
		logger.Error("userFollowRepository.DeleteUserFollow failed", zap.Error(result.Error))
		return result.Error
	}
	logger.Debug("userFollowRepository.DeleteUserFollow succeeded", zap.Int64("rowsAffected", result.RowsAffected))
	return nil
}

func (r *userFollowRepository) FindUserFollowById(id string) (*models.UserFollow, error) {
	var userFollow *models.UserFollow
	result := r.db.Where("id = ?", id).First(&userFollow)
	if result.Error != nil {
		return nil, result.Error
	}
	return userFollow, nil
}

func (r *userFollowRepository) GetFollowers(userId string) ([]*models.UserFollow, error) {
	var follows []*models.UserFollow
	result := r.db.Where("user_id = ?", userId).Find(&follows)
	if result.Error != nil {
		return nil, result.Error
	}
	return follows, nil
}

func (r *userFollowRepository) GetFollowing(followerId string) ([]*models.UserFollow, error) {
	var follows []*models.UserFollow
	result := r.db.Where("follower_id = ?", followerId).Find(&follows)
	if result.Error != nil {
		return nil, result.Error
	}
	return follows, nil
}

func (r *userFollowRepository) GetAllUserFollows() ([]*models.UserFollow, error) {
	var follows []*models.UserFollow
	result := r.db.Find(&follows)
	if result.Error != nil {
		return nil, result.Error
	}
	return follows, nil
}

func (r *userFollowRepository) GetTopUsersByFollowerCount(limit int) ([]dtos.UserWithFollowerCount, error) {
	logger := logging.GetLogger()
	var results []dtos.UserWithFollowerCount

	err := r.db.
		Table("users").
		Select("users.*, COUNT(user_follows.follower_id) as follower_count").
		Joins("LEFT JOIN user_follows ON users.id = user_follows.user_id").
		Group("users.id").
		Order("follower_count DESC").
		Limit(limit).
		Scan(&results).Error

	if err != nil {
		logger.Error("Error in GetTopUsersByFollowerCount", zap.Error(err))
		return nil, err
	}

	return results, nil
}

func (r *userFollowRepository) GetFollowerCount(userID uuid.UUID) (int64, error) {
	logger := logging.GetLogger()
	var count int64
	result := r.db.Model(&models.UserFollow{}).Where("user_id = ?", userID).Count(&count)
	if result.Error != nil {
		logger.Error("userFollowRepository.GetFollowerCount failed", zap.String("userID", userID.String()), zap.Error(result.Error))
		return 0, result.Error
	}
	logger.Debug("userFollowRepository.GetFollowerCount succeeded", zap.String("userID", userID.String()), zap.Int64("count", count))
	return count, nil
}

func (r *userFollowRepository) GetFollowingCount(userID uuid.UUID) (int64, error) {
	logger := logging.GetLogger()
	var count int64
	result := r.db.Model(&models.UserFollow{}).Where("follower_id = ?", userID).Count(&count)
	if result.Error != nil {
		logger.Error("userFollowRepository.GetFollowingCount failed", zap.String("userID", userID.String()), zap.Error(result.Error))
		return 0, result.Error
	}
	logger.Debug("userFollowRepository.GetFollowingCount succeeded", zap.String("userID", userID.String()), zap.Int64("count", count))
	return count, nil
}

// IsFollowing checks if followerID is following userID
func (r *userFollowRepository) IsFollowing(followerID, userID uuid.UUID) (bool, error) {
	logger := logging.GetLogger()
	var count int64
	result := r.db.Model(&models.UserFollow{}).Where("follower_id = ? AND user_id = ?", followerID, userID).Count(&count)
	if result.Error != nil {
		logger.Error("userFollowRepository.IsFollowing failed", zap.String("followerID", followerID.String()), zap.String("userID", userID.String()), zap.Error(result.Error))
		return false, result.Error
	}
	logger.Debug("userFollowRepository.IsFollowing check", zap.String("followerID", followerID.String()), zap.String("userID", userID.String()), zap.Bool("isFollowing", count > 0))
	return count > 0, nil
}

func (r *userFollowRepository) FindUserFollowByUsers(followerID, followingID string) (*models.UserFollow, error) {
	logger := logging.GetLogger()
	var userFollow models.UserFollow
	result := r.db.Where("follower_id = ? AND user_id = ?", followerID, followingID).First(&userFollow)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			logger.Debug("userFollowRepository.FindUserFollowByUsers: Record not found", zap.String("followerID", followerID), zap.String("followingID", followingID))
		} else {
			logger.Error("userFollowRepository.FindUserFollowByUsers failed", zap.String("followerID", followerID), zap.String("followingID", followingID), zap.Error(result.Error))
		}
		return nil, result.Error 
	}
	logger.Debug("userFollowRepository.FindUserFollowByUsers succeeded", zap.String("followerID", followerID), zap.String("followingID", followingID), zap.Any("userFollow", userFollow))
	return &userFollow, nil
}
