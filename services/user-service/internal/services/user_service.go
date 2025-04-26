package services

import (
	"errors"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/repositories"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type UserService struct {
	userRepository *repositories.UserRepositoryCache
}

func NewUserService(userRepository *repositories.UserRepositoryCache) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

func (s *UserService) FindUserByUsername(username string) (*models.User, error) {
	if username == "" {
		return nil, status.Errorf(codes.InvalidArgument, "User ID cannot be empty")
	}

	userModel, err := s.userRepository.FindUserByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "User with username %s not found", username)
		}

		return nil, status.Errorf(codes.Internal, "Failed to retrieve user due to an internal error")
	}

	return userModel, nil
}
