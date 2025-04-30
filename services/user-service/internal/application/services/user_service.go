package services

import (
	"context"
	"errors"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/infrastructure/client"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/infrastructure/messaging"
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

	if verificationCode == "google-oauth" {
		log.Println("[DEBUG] Using special verification code for Google OAuth")
		return true, nil
	}

	code, err := strconv.Atoi(verificationCode)
	if err != nil {
		return false, errors.New("invalid verification code format")
	}

	authClient, conn, err := client.NewAuthServiceClient()
	if err != nil {
		return false, err
	}
	defer conn.Close()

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

func ValidateEmail(email string) error {
	if !strings.Contains(email, "@") {
		log.Println("[DEBUG] Email validation failed: missing @")
		return errors.New("invalid email format, missing '@'")
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		log.Println("[DEBUG] Email validation failed: multiple @")
		return errors.New("invalid email format, must contain exactly one '@'")
	}

	namePart := parts[0]
	domainPart := parts[1]

	if namePart == "" {
		log.Println("[DEBUG] Email validation failed: empty name part")
		return errors.New("invalid email format, missing name part before '@'")
	}

	if !strings.HasSuffix(domainPart, ".com") {
		log.Println("[DEBUG] Email validation failed: domain does not end with .com")
		return errors.New("invalid email format, domain must end with '.com'")
	}

	domainName := strings.TrimSuffix(domainPart, ".com")
	if domainName == "" || strings.Contains(domainName, " ") {
		log.Println("[DEBUG] Email validation failed: invalid domain name")
		return errors.New("invalid email format, invalid domain name before '.com'")
	}

	return nil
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
	log.Printf("[DEBUG] RegisterUser called with: name=%s, username=%s, email=%s", name, username, email)
	_, err := s.checkVerificationCode(email, verificationCode)
	if err != nil {
		log.Printf("[DEBUG] Verification code check failed: %v", err)
		return nil, err
	}

	if name == "" || username == "" || email == "" || password == "" ||
		gender == "" || profileImage == "" || bannerImage == "" {
		log.Println("[DEBUG] Missing required fields")
		return nil, errors.New("missing required fields")
	}

	nameRegex := regexp.MustCompile(`^[A-Za-z ]{5,}$`)
	if !nameRegex.MatchString(name) {
		log.Println("[DEBUG] Name validation failed")
		return nil, errors.New("name must be at least 5 characters and contain only letters and spaces")
	}

	existingUser, err := s.userRepository.FindUserByUsername(username)
	if err == nil && existingUser != nil {
		log.Println("[DEBUG] Username already taken")
		return nil, errors.New("username already taken")
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("[DEBUG] Error checking username: %v", err)
		return nil, err
	}

	err = ValidateEmail(email)
	if err != nil {
		log.Println("[DEBUG] Email validation failed")
		return nil, errors.New("invalid email format, must follow pattern: name@domain.com")
	}

	existingUserByEmail, err := s.userRepository.FindUserByEmail(email)
	if err == nil && existingUserByEmail != nil {
		log.Println("[DEBUG] Email already registered")
		return nil, errors.New("email already registered")
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("[DEBUG] Error checking email: %v", err)
		return nil, err
	}

	if err := validatePassword(password); err != nil {
		log.Printf("[DEBUG] Password validation failed: %v", err)
		return nil, err
	}

	if gender != "male" && gender != "female" {
		log.Println("[DEBUG] Gender validation failed")
		return nil, errors.New("gender must be either male or female")
	}

	if dateOfBirth == nil {
		log.Println("[DEBUG] Date of birth is nil")
		return nil, errors.New("date of birth is required")
	} else {
		age := calculateAge(*dateOfBirth)
		log.Printf("[DEBUG] Calculated age: %d", age)
		if age < 13 {
			log.Println("[DEBUG] User is under 13 years old")
			return nil, errors.New("user must be at least 13 years old")
		}
	}

	encryptedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("[DEBUG] Password encryption failed: %v", err)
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
		IsActive:               true,
	}
	if dateOfBirth != nil {
		user.DateOfBirth = *dateOfBirth
	}

	log.Printf("[DEBUG] About to create user: %+v", user)
	createdUser, err := s.userRepository.RegisterUser(user)
	if err != nil {
		log.Printf("[DEBUG] User creation failed: %v", err)
		return nil, err
	}
	log.Printf("[DEBUG] User created: %+v", createdUser)

	messaging.SendRegistrationSuccessMessage(createdUser.Email, createdUser.Email, createdUser.ID.String())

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

func (s *UserService) FindUserByEmail(email string) (*models.User, error) {
	if email == "" {
		return nil, status.Errorf(codes.InvalidArgument, "Email cannot be empty")
	}

	err := ValidateEmail(email)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid email format: %v", err)
	}

	userModel, err := s.userRepository.FindUserByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "User with email %s not found", email)
		}

		return nil, status.Errorf(codes.Internal, "Failed to retrieve user due to an internal error")
	}

	return userModel, nil
}

func (s *UserService) GetAllUsers() ([]*models.User, error) {
	users, err := s.userRepository.GetAllUsers()

	if err != nil {
		return nil, status.Errorf(codes.Internal, "An unexpected error occured: %s", err)
	}

	return users, nil
}
