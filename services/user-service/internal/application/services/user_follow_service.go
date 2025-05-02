package services

import (
	"errors"
	"log"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/dtos"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
)

type userFollowService struct {
	userRepository       repositories.UserRepository
	userFollowRepository repositories.UserFollowRepository
}

func NewUserFollowService(userRepository repositories.UserRepository, userFollowRepository repositories.UserFollowRepository) services.UserFollowService {
	return &userFollowService{
		userRepository:       userRepository,
		userFollowRepository: userFollowRepository,
	}
}

func (s *userFollowService) CreateUserFollow(userId, followerId string) (*models.UserFollow, error) {
	if userId == "" || followerId == "" {
		return nil, errors.New("userId and followerId are required")
	}
	if userId == followerId {
		return nil, errors.New("user cannot follow themselves")
	}

	userFollow := &models.UserFollow{
		UserID:     userId,
		FollowerID: followerId,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	log.Printf("[DEBUG] Creating user follow: %+v", userFollow)
	return s.userFollowRepository.CreateUserFollow(userFollow)
}

func (s *userFollowService) DeleteUserFollow(id string) error {
	if id == "" {
		return errors.New("id is required")
	}
	return s.userFollowRepository.DeleteUserFollow(id)
}

func (s *userFollowService) GetFollowers(userId string) ([]*models.UserFollow, error) {
	if userId == "" {
		return nil, errors.New("userId is required")
	}
	return s.userFollowRepository.GetFollowers(userId)
}

func (s *userFollowService) GetFollowing(followerId string) ([]*models.UserFollow, error) {
	if followerId == "" {
		return nil, errors.New("followerId is required")
	}
	return s.userFollowRepository.GetFollowing(followerId)
}

func (s *userFollowService) GetTopUsersByFollowerCount(limit int) ([]*dtos.UserFollowDto, error) {
	users, err := s.userFollowRepository.GetTopUsersByFollowerCount(limit)

	if err != nil {
		log.Printf("[ERROR] userFollowService.GetTopUsersByFollowerCount: Error from repository: %v", err) // Add log
		return nil, err
	}

	// *** Add log to inspect raw data from repository ***
	log.Printf("[DEBUG] userFollowService.GetTopUsersByFollowerCount: Raw users from repository = %+v", users)

	var dtosList []*dtos.UserFollowDto
	for _, user := range users {
		dto := &dtos.UserFollowDto{
			UserID:          user.ID.String(),
			Name:            user.Name,
			Username:        user.Username,
			ProfileImageUrl: user.ProfileImage,
			FollowerCount:   user.FollowerCount,
			IsVerified:      user.IsVerified,
		}
		dtosList = append(dtosList, dto)
	}

	log.Printf("[DEBUG] userFollowService.GetTopUsersByFollowerCount: Mapped DTOs = %+v", dtosList)

	return dtosList, nil
}

func (s *userFollowService) GetAllUserFollows() ([]*models.UserFollow, error) {
	return s.userFollowRepository.GetAllUserFollows()
}
