package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/dtos"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/google/uuid"
)

type UserFollowRepository interface {
	CreateUserFollow(userFollow *models.UserFollow) (*models.UserFollow, error)
	DeleteUserFollow(id string) error
	FindUserFollowById(id string) (*models.UserFollow, error)
	FindUserFollowByUsers(followerID, followingID string) (*models.UserFollow, error)
	GetFollowers(userId string) ([]*models.UserFollow, error)
	GetFollowing(followerId string) ([]*models.UserFollow, error)
	GetFollowerCount(userID uuid.UUID) (int64, error)
	GetFollowingCount(userID uuid.UUID) (int64, error)
	IsFollowing(followerID, userID uuid.UUID) (bool, error)
	GetTopUsersByFollowerCount(limit int) ([]dtos.UserWithFollowerCount, error)
	GetAllUserFollows() ([]*models.UserFollow, error)
}
