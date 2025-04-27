package services

import (
	"errors"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type UserService struct {
	securityQuestionRepository repositories.SecurityQuestionRepository
	userRepository             repositories.UserRepository
}

func NewUserService(securityQuestionRepository repositories.SecurityQuestionRepository, userRepository repositories.UserRepository) services.UserService {
	return &UserService{
		securityQuestionRepository: securityQuestionRepository,
		userRepository:             userRepository,
	}
}

func (s *UserService) RegisterUser(
	name string,
	username string,
	email string,
	password string,
	gender string,
	profileImage string,
	bannerImage string,
	dateOfBirth *time.Time,
	subscribedToNewsletter bool,
) (*models.User, error) {
	if name == "" || username == "" || email == "" || password == "" ||
		gender == "" || profileImage == "" || bannerImage == "" {
		return nil, errors.New("missing required fields")
	}

	encryptedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:                   name,
		Username:               username,
		Email:                  email,
		PasswordHash:           string(encryptedPassword),
		Gender:                 gender,
		ProfileImage:           profileImage,
		BannerImage:            bannerImage,
		SubscribedToNewsletter: subscribedToNewsletter,
	}
	if dateOfBirth != nil {
		user.DateOfBirth = *dateOfBirth
	}

	createdUser, err := s.userRepository.RegisterUser(user)
	if err != nil {
		return nil, err
	}
	return createdUser, nil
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

func (s *UserService) FindUserById(id string) (*models.User, error) {
	if id == "" {
		return nil, status.Errorf(codes.InvalidArgument, "User ID cannot be empty")
	}

	userModel, err := s.userRepository.FindUserById(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "User with ID %s not found", id)
		}

		return nil, status.Errorf(codes.Internal, "Failed to retrieve user due to an internal error")
	}

	return userModel, nil
}
