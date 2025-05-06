package services

import (
	"context" // Added context
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/dtos"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/infrastructure/client"
	"gorm.io/gorm"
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

	err := client.TriggerNotification(context.Background(), userId, followerId, "Follow", "You got a new follower!", "", "")

	if err != nil {
		return nil, fmt.Errorf("failed to trigger notification: %w", err)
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

func (s *userFollowService) IsFollowing(ctx context.Context, followerID, followingID string) (bool, error) {
	log.Printf("[DEBUG] Checking if follower %s is following %s", followerID, followingID)
	_, err := s.userFollowRepository.FindUserFollowByUsers(followerID, followingID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[DEBUG] Follow relationship not found between %s and %s", followerID, followingID)
			return false, nil
		}
		log.Printf("[ERROR] IsFollowing: Error checking follow status: %v", err)
		return false, err
	}
	log.Printf("[DEBUG] Follow relationship found between %s and %s", followerID, followingID)
	return true, nil
}

func (s *userFollowService) ToggleFollow(ctx context.Context, followerID, followingID string) (bool, error) {
	log.Printf("[DEBUG] Toggling follow status between follower %s and following %s", followerID, followingID)
	isFollowing, err := s.IsFollowing(ctx, followerID, followingID)
	if err != nil {
		return false, err
	}

	if isFollowing {
		log.Printf("[DEBUG] Currently following, attempting to unfollow %s -> %s", followerID, followingID)
		followRecord, findErr := s.userFollowRepository.FindUserFollowByUsers(followerID, followingID)
		if findErr != nil {
			if errors.Is(findErr, gorm.ErrRecordNotFound) { // Adjust error check
				log.Printf("[WARN] ToggleFollow: Record not found for unfollow, despite IsFollowing being true (%s -> %s)", followerID, followingID)
				// Treat as already unfollowed? Or return error? Returning false (not following).
				return false, nil
			}
			log.Printf("[ERROR] ToggleFollow: Error finding follow record to delete: %v", findErr)
			return false, findErr
		}

		// Use the existing DeleteUserFollow method with the found ID.
		deleteErr := s.DeleteUserFollow(followRecord.ID) // Assuming UserFollow model has an ID field
		if deleteErr != nil {
			log.Printf("[ERROR] ToggleFollow: Error deleting follow record %s: %v", followRecord.ID, deleteErr)
			return false, deleteErr // Return false as the state is uncertain or failed.
		}
		log.Printf("[DEBUG] Successfully unfollowed %s -> %s", followerID, followingID)
		return false, nil // Now not following
	} else {
		// Not currently following, so follow.
		log.Printf("[DEBUG] Not currently following, attempting to follow %s -> %s", followerID, followingID)
		// Use the existing CreateUserFollow method. Note the argument order difference.
		_, createErr := s.CreateUserFollow(followingID, followerID) // CreateUserFollow expects (userId, followerId)
		if createErr != nil {
			log.Printf("[ERROR] ToggleFollow: Error creating follow record: %v", createErr)
			return false, createErr
		}
		log.Printf("[DEBUG] Successfully followed %s -> %s", followerID, followingID)
		return true, nil // Now following
	}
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
