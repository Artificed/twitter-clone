package repositories

import (
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/dtos"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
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
	log.Printf("[DEBUG] userFollowRepository.CreateUserFollow: input: %+v", userFollow)
	result := r.db.Create(userFollow)
	if result.Error != nil {
		log.Printf("[DEBUG] userFollowRepository.CreateUserFollow: error: %v", result.Error)
		return nil, result.Error
	}
	log.Printf("[DEBUG] userFollowRepository.CreateUserFollow: created: %+v", userFollow)
	return userFollow, nil
}

func (r *userFollowRepository) DeleteUserFollow(id string) error {
	result := r.db.Delete(&models.UserFollow{}, "id = ?", id)
	if result.Error != nil {
		log.Printf("[DEBUG] userFollowRepository.DeleteUserFollow: error: %v", result.Error)
		return result.Error
	}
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
		log.Printf("Error in GetTopUsersByFollowerCount: %v", err)
		return nil, err
	}

	return results, nil
}
