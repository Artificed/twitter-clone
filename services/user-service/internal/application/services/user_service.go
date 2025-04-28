package services

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/infrastructure/client"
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

func (s *UserService) checkVerificationCode(email, verificationCode string) (bool, error) {
	if verificationCode == "" {
		return false, errors.New("please enter the verification code")
	}

	authClient, conn, err := client.NewAuthServiceClient()
	if err != nil {
		return false, err
	}
	defer conn.Close()

	code, err := strconv.Atoi(verificationCode)
	if err != nil {
		return false, errors.New("invalid verification code format")
	}

	req := &pb.VerifyOtpRequest{
		Email:            email,
		VerificationCode: int32(code),
	}

	res, err := authClient.VerifyOtp(context.Background(), req)
	if err != nil {
		return false, err
	}

	success := res.GetSuccess()
	if !success {
		return false, errors.New("invalid verification code")
	}

	return true, nil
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
	verificationCode string,
) (*models.User, error) {
	_, err := s.checkVerificationCode(email, verificationCode)
	if err != nil {
		return nil, err
	}

	if name == "" || username == "" || email == "" || password == "" ||
		gender == "" || profileImage == "" || bannerImage == "" {
		return nil, errors.New("missing required fields")
	}

	nameRegex := regexp.MustCompile(`^[A-Za-z ]{5,}$`)
	if !nameRegex.MatchString(name) {
		return nil, errors.New("name must be at least 5 characters and contain only letters and spaces")
	}

	existingUser, err := s.userRepository.FindUserByUsername(username)
	if err == nil && existingUser != nil {
		return nil, errors.New("username already taken")
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.com$`)
	if !emailRegex.MatchString(email) {
		return nil, errors.New("invalid email format, must follow pattern: name@domain.com")
	}

	existingUserByEmail, err := s.userRepository.FindUserByEmail(email)
	if err == nil && existingUserByEmail != nil {
		return nil, errors.New("email already registered")
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if err := validatePassword(password); err != nil {
		return nil, err
	}

	if gender != "male" && gender != "female" {
		return nil, errors.New("gender must be either male or female")
	}

	if dateOfBirth == nil {
		return nil, errors.New("date of birth is required")
	} else {
		age := calculateAge(*dateOfBirth)
		if age < 13 {
			return nil, errors.New("user must be at least 13 years old")
		}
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

func validatePassword(password string) error {
	var errMessages []string

	if len(password) < 8 {
		errMessages = append(errMessages, "password must be at least 8 characters long")
	}

	if !regexp.MustCompile(`[A-Z]`).MatchString(password) {
		errMessages = append(errMessages, "password must contain at least one uppercase letter")
	}

	if !regexp.MustCompile(`[a-z]`).MatchString(password) {
		errMessages = append(errMessages, "password must contain at least one lowercase letter")
	}

	if !regexp.MustCompile(`[0-9]`).MatchString(password) {
		errMessages = append(errMessages, "password must contain at least one number")
	}

	if !regexp.MustCompile(`[^A-Za-z0-9]`).MatchString(password) {
		errMessages = append(errMessages, "password must contain at least one symbol")
	}

	if len(errMessages) > 0 {
		return errors.New(strings.Join(errMessages, "; "))
	}

	return nil
}

func calculateAge(birthDate time.Time) int {
	today := time.Now()
	age := today.Year() - birthDate.Year()

	if today.Month() < birthDate.Month() ||
		(today.Month() == birthDate.Month() && today.Day() < birthDate.Day()) {
		age--
	}

	return age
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
