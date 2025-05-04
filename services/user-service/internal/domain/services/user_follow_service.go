package services

import (
	"context"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/dtos"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
)

type UserFollowService interface {
	CreateUserFollow(userId, followerId string) (*models.UserFollow, error)
	DeleteUserFollow(id string) error
	IsFollowing(ctx context.Context, followerID, followingID string) (bool, error)
	ToggleFollow(ctx context.Context, followerID, followingID string) (bool, error)
	GetFollowers(userId string) ([]*models.UserFollow, error)
	GetFollowing(followerId string) ([]*models.UserFollow, error)
	GetAllUserFollows() ([]*models.UserFollow, error)
	GetTopUsersByFollowerCount(limit int) ([]*dtos.UserFollowDto, error)
}
