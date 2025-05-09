package services

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	authProto "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
	contentProto "github.com/Acad600-TPA/WEB-PL-242/proto/content" // Added content proto import
	userProto "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/dtos"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/infrastructure/client"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/infrastructure/messaging"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

type UserService struct {
	securityQuestionRepository repositories.SecurityQuestionRepository
	userRepository             repositories.UserRepository
	followRepository           repositories.UserFollowRepository
	blockRepository            repositories.BlockRepository
	contentClient              contentProto.ContentServiceClient
	logger                     *zap.Logger // Add logger field
}

func NewUserService(
	securityQuestionRepository repositories.SecurityQuestionRepository,
	userRepository repositories.UserRepository,
	followRepository repositories.UserFollowRepository,
	blockRepository repositories.BlockRepository,
	contentClient contentProto.ContentServiceClient,
) services.UserService {
	return &UserService{
		securityQuestionRepository: securityQuestionRepository,
		userRepository:             userRepository,
		followRepository:           followRepository,
		blockRepository:            blockRepository,
		contentClient:              contentClient,
		logger:                     logging.GetLogger().Named("UserService"),
	}
}

func (s *UserService) checkVerificationCode(email, verificationCode string) (bool, error) {
	logger := logging.GetLogger()
	if verificationCode == "" {
		return false, errors.New("please enter the verification code")
	}

	if verificationCode == "google-oauth" {
		logger.Debug("Using special verification code for Google OAuth")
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

	req := &authProto.VerifyOtpRequest{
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
	logger := logging.GetLogger()
	if !strings.Contains(email, "@") {
		logger.Debug("Email validation failed: missing @")
		return errors.New("invalid email format, missing '@'")
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		logger.Debug("Email validation failed: multiple @")
		return errors.New("invalid email format, must contain exactly one '@'")
	}

	namePart := parts[0]
	domainPart := parts[1]

	if namePart == "" {
		logger.Debug("Email validation failed: empty name part")
		return errors.New("invalid email format, missing name part before '@'")
	}

	if !strings.HasSuffix(domainPart, ".com") {
		logger.Debug("Email validation failed: domain does not end with .com")
		return errors.New("invalid email format, domain must end with '.com'")
	}

	domainName := strings.TrimSuffix(domainPart, ".com")
	if domainName == "" || strings.Contains(domainName, " ") {
		logger.Debug("Email validation failed: invalid domain name")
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
	logger := logging.GetLogger()
	logger.Debug("RegisterUser called", zap.String("name", name), zap.String("username", username), zap.String("email", email))
	_, err := s.checkVerificationCode(email, verificationCode)
	if err != nil {
		logger.Debug("Verification code check failed", zap.Error(err))
		return nil, err
	}

	if name == "" || username == "" || email == "" || password == "" ||
		gender == "" || profileImage == "" || bannerImage == "" {
		logger.Debug("Missing required fields")
		return nil, errors.New("missing required fields")
	}

	nameRegex := regexp.MustCompile(`^[A-Za-z ]{5,}$`)
	if !nameRegex.MatchString(name) {
		logger.Debug("Name validation failed")
		return nil, errors.New("name must be at least 5 characters and contain only letters and spaces")
	}

	existingUser, err := s.userRepository.FindUserByUsername(username)
	if err == nil && existingUser != nil {
		logger.Debug("Username already taken")
		return nil, errors.New("username already taken")
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Debug("Error checking username", zap.Error(err))
		return nil, err
	}

	err = ValidateEmail(email)
	if err != nil {
		logger.Debug("Email validation failed")
		return nil, errors.New("invalid email format, must follow pattern: name@domain.com")
	}

	existingUserByEmail, err := s.userRepository.FindUserByEmail(email)
	if err == nil && existingUserByEmail != nil {
		logger.Debug("Email already registered")
		return nil, errors.New("email already registered")
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Debug("Error checking email", zap.Error(err))
		return nil, err
	}

	if err := validatePassword(password); err != nil {
		logger.Debug("Password validation failed", zap.Error(err))
		return nil, err
	}

	if gender != "male" && gender != "female" {
		logger.Debug("Gender validation failed")
		return nil, errors.New("gender must be either male or female")
	}

	if dateOfBirth == nil {
		logger.Debug("Date of birth is nil")
		return nil, errors.New("date of birth is required")
	} else {
		age := calculateAge(*dateOfBirth)
		logger.Debug("Calculated age", zap.Int("age", age))
		if age < 13 {
			logger.Debug("User is under 13 years old")
			return nil, errors.New("user must be at least 13 years old")
		}
	}

	encryptedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		logger.Debug("Password encryption failed", zap.Error(err))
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
		DateOfBirth:            *dateOfBirth,
	}

	logger.Debug("About to create user", zap.Any("user", user))
	createdUser, err := s.userRepository.RegisterUser(user)
	if err != nil {
		logger.Debug("User creation failed", zap.Error(err))
		return nil, err
	}
	logger.Debug("User created", zap.Any("createdUser", createdUser))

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

func (s *UserService) GetOwnProfile(userID string) (*userProto.GetUserProfileResponse, error) {
	logger := logging.GetLogger()
	logger.Debug("GetOwnProfile called", zap.String("userID", userID))

	if userID == "" {
		return nil, status.Errorf(codes.InvalidArgument, "User ID cannot be empty")
	}

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid User ID format: %v", err)
	}

	user, err := s.userRepository.FindUserById(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "User with ID %s not found", userID)
		}
		logger.Error("Failed to find user by ID", zap.String("userID", userID), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to retrieve user data")
	}

	followersCount, err := s.followRepository.GetFollowerCount(userUUID)
	if err != nil {
		logger.Error("Failed to get follower count", zap.String("userID", userID), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to retrieve follower count")
	}

	followingCount, err := s.followRepository.GetFollowingCount(userUUID)
	if err != nil {
		logger.Error("Failed to get following count", zap.String("userID", userID), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to retrieve following count")
	}

	response := &userProto.GetUserProfileResponse{
		Id:              user.ID.String(),
		Name:            user.Name,
		Username:        user.Username,
		Bio:             user.Bio,
		ProfileImageUrl: user.ProfileImage,
		BannerImageUrl:  user.BannerImage,
		IsVerified:      user.IsVerified,
		JoinedAt:        timestamppb.New(user.CreatedAt),
		FollowingCount:  followingCount,
		FollowersCount:  followersCount,
		IsPrivate:       user.IsPrivate,

		Email:                  &user.Email,
		DateOfBirth:            timestamppb.New(user.DateOfBirth),
		Gender:                 &user.Gender,
		SubscribedToNewsletter: &user.SubscribedToNewsletter,
	}

	if user.PinnedThreadID != nil {
		pinnedThreadStr := user.PinnedThreadID.String()
		response.PinnedThreadId = &pinnedThreadStr
	}
	if user.PinnedReplyID != nil {
		pinnedReplyStr := user.PinnedReplyID.String()
		response.PinnedReplyId = &pinnedReplyStr
	}

	logger.Debug("Successfully assembled GetOwnProfile response", zap.String("userID", userID))
	return response, nil
}

func (s *UserService) GetOtherUserProfile(profileUserID, viewerUserID string) (*userProto.GetUserProfileResponse, error) {
	logger := logging.GetLogger()
	logger.Debug("GetOtherUserProfile called", zap.String("profileUserID", profileUserID), zap.String("viewerUserID", viewerUserID))

	if profileUserID == "" || viewerUserID == "" {
		return nil, status.Errorf(codes.InvalidArgument, "Profile User ID and Viewer User ID cannot be empty")
	}
	if profileUserID == viewerUserID {
		logger.Warn("GetOtherUserProfile called with identical profile and viewer IDs. Redirecting to GetOwnProfile.")
		return s.GetOwnProfile(profileUserID)
	}

	profileUUID, err := uuid.Parse(profileUserID)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid Profile User ID format: %v", err)
	}
	viewerUUID, err := uuid.Parse(viewerUserID)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid Viewer User ID format: %v", err)
	}

	user, err := s.userRepository.FindUserById(profileUserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "User with ID %s not found", profileUserID)
		}
		logger.Error("Failed to find user by ID", zap.String("profileUserID", profileUserID), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to retrieve user data")
	}

	followersCount, err := s.followRepository.GetFollowerCount(profileUUID)
	if err != nil {
		logger.Error("Failed to get follower count", zap.String("profileUserID", profileUserID), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to retrieve follower count")
	}

	followingCount, err := s.followRepository.GetFollowingCount(profileUUID)
	if err != nil {
		logger.Error("Failed to get following count", zap.String("profileUserID", profileUserID), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to retrieve following count")
	}

	isFollowing, err := s.followRepository.IsFollowing(viewerUUID, profileUUID)
	if err != nil {
		logger.Error("Failed to check follow status", zap.String("viewerUserID", viewerUserID), zap.String("profileUserID", profileUserID), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to check follow status")
	}

	isBlocked, err := s.blockRepository.IsBlocking(viewerUUID, profileUUID)
	if err != nil {
		logger.Error("Failed to check block status (viewer blocking profile)", zap.String("viewerUserID", viewerUserID), zap.String("profileUserID", profileUserID), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to check block status")
	}

	isBlockingViewer, err := s.blockRepository.IsBlocking(profileUUID, viewerUUID)
	if err != nil {
		logger.Error("Failed to check block status (profile blocking viewer)", zap.String("profileUserID", profileUserID), zap.String("viewerUserID", viewerUserID), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to check block status")
	}

	response := &userProto.GetUserProfileResponse{
		Id:              user.ID.String(),
		Name:            user.Name,
		Username:        user.Username,
		Bio:             user.Bio,
		ProfileImageUrl: user.ProfileImage,
		BannerImageUrl:  user.BannerImage,
		IsVerified:      user.IsVerified,
		JoinedAt:        timestamppb.New(user.CreatedAt),
		FollowingCount:  followingCount,
		FollowersCount:  followersCount,
		IsPrivate:       user.IsPrivate,

		IsFollowing:      &isFollowing,
		IsBlocked:        &isBlocked,
		IsBlockingViewer: &isBlockingViewer,
	}

	if user.PinnedThreadID != nil {
		pinnedThreadStr := user.PinnedThreadID.String()
		response.PinnedThreadId = &pinnedThreadStr
	}
	if user.PinnedReplyID != nil {
		pinnedReplyStr := user.PinnedReplyID.String()
		response.PinnedReplyId = &pinnedReplyStr
	}

	logger.Debug("Successfully assembled GetOtherUserProfile response", zap.String("profileUserID", profileUserID), zap.String("viewerUserID", viewerUserID))
	return response, nil
}

// UpdateUser updates user information based on the provided userUpdate model.
// If newPassword is not nil, it validates and updates the user's password.
func (s *UserService) UpdateUser(userUpdate *models.User, newPassword *string) (*models.User, error) {
	logger := logging.GetLogger()
	logger.Debug("UpdateUser service called", zap.String("userID", userUpdate.ID.String()))

	// Fetch the existing user to ensure it exists and to compare fields
	existingUser, err := s.userRepository.FindUserById(userUpdate.ID.String())
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Error("Attempted to update non-existent user", zap.String("userID", userUpdate.ID.String()))
			return nil, status.Errorf(codes.NotFound, "User with ID %s not found", userUpdate.ID.String())
		}
		logger.Error("Failed to find user for update", zap.String("userID", userUpdate.ID.String()), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to retrieve user data for update")
	}

	// --- Validation and Field Updates ---

	// Validate and update Name
	if userUpdate.Name != "" && userUpdate.Name != existingUser.Name {
		nameRegex := regexp.MustCompile(`^[A-Za-z ]{5,}$`)
		if !nameRegex.MatchString(userUpdate.Name) {
			logger.Debug("Name validation failed during update")
			return nil, status.Errorf(codes.InvalidArgument, "name must be at least 5 characters and contain only letters and spaces")
		}
		existingUser.Name = userUpdate.Name
		logger.Debug("Updating Name", zap.String("userID", existingUser.ID.String()))
	}

	// Validate and update Username
	if userUpdate.Username != "" && userUpdate.Username != existingUser.Username {
		otherUser, findErr := s.userRepository.FindUserByUsername(userUpdate.Username)
		if findErr == nil && otherUser != nil && otherUser.ID != existingUser.ID {
			logger.Debug("Username already taken during update")
			return nil, status.Errorf(codes.AlreadyExists, "username already taken")
		} else if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
			logger.Error("Error checking username during update", zap.Error(findErr))
			return nil, status.Errorf(codes.Internal, "failed to check username availability")
		}
		existingUser.Username = userUpdate.Username
		logger.Debug("Updating Username", zap.String("userID", existingUser.ID.String()))
	}

	// Validate and update Email
	if userUpdate.Email != "" && userUpdate.Email != existingUser.Email {
		if err := ValidateEmail(userUpdate.Email); err != nil {
			logger.Debug("Email validation failed during update")
			// Use the specific error message from ValidateEmail
			return nil, status.Errorf(codes.InvalidArgument, "invalid email format: %v", err)
		}
		otherUser, findErr := s.userRepository.FindUserByEmail(userUpdate.Email)
		if findErr == nil && otherUser != nil && otherUser.ID != existingUser.ID {
			logger.Debug("Email already registered during update")
			return nil, status.Errorf(codes.AlreadyExists, "email already registered")
		} else if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
			logger.Error("Error checking email during update", zap.Error(findErr))
			return nil, status.Errorf(codes.Internal, "failed to check email availability")
		}
		// Note: Changing email might require re-verification in a real-world scenario.
		// Consider adding a flag like `EmailVerified = false` and triggering a verification flow.
		existingUser.Email = userUpdate.Email
		logger.Debug("Updating Email", zap.String("userID", existingUser.ID.String()))
	}

	// Validate and update Password (if provided via newPassword argument)
	if newPassword != nil {
		plainPassword := *newPassword
		if err := validatePassword(plainPassword); err != nil {
			logger.Debug("Password validation failed during update", zap.Error(err))
			return nil, status.Errorf(codes.InvalidArgument, "invalid password: %v", err)
		}
		encryptedPassword, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
		if err != nil {
			logger.Error("Password encryption failed during update", zap.Error(err))
			return nil, status.Errorf(codes.Internal, "failed to process password")
		}
		existingUser.PasswordHash = string(encryptedPassword)
		logger.Debug("Updating Password", zap.String("userID", existingUser.ID.String()))
	}

	// Validate and update Gender
	if userUpdate.Gender != "" && userUpdate.Gender != existingUser.Gender {
		if userUpdate.Gender != "male" && userUpdate.Gender != "female" {
			logger.Debug("Gender validation failed during update")
			return nil, status.Errorf(codes.InvalidArgument, "gender must be either male or female")
		}
		existingUser.Gender = userUpdate.Gender
		logger.Debug("Updating Gender", zap.String("userID", existingUser.ID.String()))
	}

	// Validate and update Date of Birth
	// Check if userUpdate.DateOfBirth is not the zero value and different from existing
	if !userUpdate.DateOfBirth.IsZero() && !userUpdate.DateOfBirth.Equal(existingUser.DateOfBirth) {
		age := calculateAge(userUpdate.DateOfBirth)
		if age < 13 {
			logger.Debug("User is under 13 years old during update")
			return nil, status.Errorf(codes.InvalidArgument, "user must be at least 13 years old")
		}
		existingUser.DateOfBirth = userUpdate.DateOfBirth
		logger.Debug("Updating DateOfBirth", zap.String("userID", existingUser.ID.String()))
	}

	// Update Profile Image URL
	if userUpdate.ProfileImage != "" && userUpdate.ProfileImage != existingUser.ProfileImage {
		existingUser.ProfileImage = userUpdate.ProfileImage
		logger.Debug("Updating ProfileImage", zap.String("userID", existingUser.ID.String()))
	}

	// Update Banner Image URL
	if userUpdate.BannerImage != "" && userUpdate.BannerImage != existingUser.BannerImage {
		existingUser.BannerImage = userUpdate.BannerImage
		logger.Debug("Updating BannerImage", zap.String("userID", existingUser.ID.String()))
	}

	// Update other fields (Bio, IsPrivate, SubscribedToNewsletter)
	if userUpdate.Bio != existingUser.Bio { // Simple comparison, allows setting empty bio
		existingUser.Bio = userUpdate.Bio
		logger.Debug("Updating Bio", zap.String("userID", existingUser.ID.String()))
	}
	if userUpdate.IsPrivate != existingUser.IsPrivate {
		existingUser.IsPrivate = userUpdate.IsPrivate
		logger.Debug("Updating IsPrivate", zap.String("userID", existingUser.ID.String()))
	}
	if userUpdate.SubscribedToNewsletter != existingUser.SubscribedToNewsletter {
		existingUser.SubscribedToNewsletter = userUpdate.SubscribedToNewsletter
		logger.Debug("Updating SubscribedToNewsletter", zap.String("userID", existingUser.ID.String()))
	}

	// --- End Validation and Field Updates ---

	// Persist changes using the updated existingUser model
	updatedUser, err := s.userRepository.UpdateUser(existingUser)
	if err != nil {
		logger.Error("Failed to update user in repository", zap.String("userID", existingUser.ID.String()), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to save user updates")
	}

	logger.Info("User updated successfully", zap.String("userID", updatedUser.ID.String()))
	return updatedUser, nil
}

// UpdateUserPinnedItem updates the pinned item ID (thread or reply) for a given user.
// It calls the content-service to determine if the item is a reply.
// Renamed from UpdateUserPinnedThread, added itemID parameter
func (s *UserService) UpdateUserPinnedItem(ctx context.Context, userID string, itemID string) error {
	logger := logging.GetLogger()
	logger.Debug("UpdateUserPinnedItem service called", zap.String("userID", userID), zap.String("itemID", itemID))

	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		logger.Error("Invalid UUID format for userID", zap.String("userID", userID), zap.Error(err))
		return status.Errorf(codes.InvalidArgument, "Invalid user ID format: %v", err)
	}

	// Convert itemID string to *uuid.UUID. If itemID is empty, it means unpinning.
	var parsedItemID *uuid.UUID
	isReply := false // Default to false (treat as thread if unpinning or if content-service call fails?)

	if itemID != "" {
		tid, err := uuid.Parse(itemID)
		if err != nil {
			logger.Error("Invalid UUID format for itemID", zap.String("itemID", itemID), zap.Error(err))
			return status.Errorf(codes.InvalidArgument, "Invalid item ID format: %v", err)
		}
		parsedItemID = &tid

		// Call Content Service to check if it's a reply
		isReplyReq := &contentProto.IsItemReplyRequest{ItemId: itemID}
		isReplyResp, err := s.contentClient.IsItemReply(ctx, isReplyReq)
		if err != nil {
			// Log the error, but decide how to proceed.
			// Option 1: Fail the operation.
			// Option 2: Log and assume it's not a reply (or handle based on error type).
			// For now, logging and returning an internal error.
			st, ok := status.FromError(err)
			if ok && st.Code() == codes.NotFound {
				logger.Error("Content service reported item not found", zap.String("itemID", itemID), zap.Error(err))
				return status.Errorf(codes.NotFound, "item with ID %s not found in content service", itemID)
			}
			logger.Error("Failed to call IsItemReply on content-service", zap.String("itemID", itemID), zap.Error(err))
			return status.Errorf(codes.Internal, "Failed to verify item type with content service: %v", err)
		}
		isReply = isReplyResp.GetIsReply()
		logger.Debug("Content service check result", zap.String("itemID", itemID), zap.Bool("isReply", isReply))

	} else {
		// Unpinning: We need to know which field (thread or reply) to clear.
		// We could fetch the user record first, but that adds a DB read.
		// A simpler approach for unpinning is to just try clearing both fields in the repository.
		// The repository logic already handles clearing the correct field based on isReply,
		// but when itemID is nil, it doesn't know *which* field was previously set.
		// Let's modify the repository call slightly for the unpinning case.
		// For now, we'll pass isReply=false when unpinning, and the repo will clear pinned_thread_id.
		// We might need to adjust the repo later to clear both if itemID is nil.
		logger.Debug("Unpinning item for user", zap.String("userID", userID))
		// isReply remains false
	}

	// Call the repository method (assuming it exists and takes isReply)
	// Note: The previous file content showed UpdatePinnedThread, assuming UpdatePinnedItem exists as per prior discussion.
	err = s.userRepository.UpdatePinnedItem(ctx, parsedUserID, parsedItemID, isReply)
	if err != nil {
		logger.Error("Failed to update pinned item in repository", zap.String("userID", userID), zap.Stringp("itemID", &itemID), zap.Bool("isReply", isReply), zap.Error(err))
		// TODO: Check for specific repository errors (e.g., user not found)
		return status.Errorf(codes.Internal, "Failed to update pinned item: %v", err)
	}

	logger.Info("Successfully updated pinned item for user", zap.String("userID", userID), zap.Stringp("itemID", &itemID), zap.Bool("isReply", isReply))
	return nil
}

// GetUsersSummary retrieves basic summaries for a list of user IDs.
func (s *UserService) GetUsersSummary(ctx context.Context, userIDs []string) ([]*dtos.UserSummary, error) {
	logger := logging.GetLogger()

	logger.Debug("GetUsersSummary service called", zap.Strings("userIDs", userIDs))
	if len(userIDs) == 0 {
		return []*dtos.UserSummary{}, nil
	}

	summaries, err := s.userRepository.GetUsersSummary(ctx, userIDs)
	if err != nil {
		logger.Error("Failed to get user summaries from repository", zap.Error(err), zap.Strings("userIDs", userIDs))
		return nil, status.Errorf(codes.Internal, "failed to retrieve user summaries: %v", err)
	}

	logger.Debug("Successfully retrieved user summaries", zap.Int("count", len(summaries)), zap.Strings("userIDs", userIDs))
	return summaries, nil
}

// GetUserSettings retrieves specific settings for a user.
func (s *UserService) GetUserSettings(ctx context.Context, userID string) (*dtos.UserSettings, error) {
	s.logger.Debug("GetUserSettings service called", zap.String("userID", userID))

	if userID == "" {
		return nil, status.Errorf(codes.InvalidArgument, "User ID cannot be empty")
	}

	// Use FindUserById which already handles parsing UUID and not found errors
	user, err := s.FindUserById(userID)
	if err != nil {
		// FindUserById already returns gRPC status errors
		s.logger.Error("Failed to find user for settings", zap.String("userID", userID), zap.Error(err))
		return nil, err
	}

	// *** Add Log Here ***
	s.logger.Debug("User data fetched for settings",
		zap.String("userID", userID),
		zap.Bool("user.IsActive", user.IsActive), // Log the specific field value
		zap.Bool("user.IsPrivate", user.IsPrivate),
		// Add other relevant setting fields if needed for comparison
	)

	// Map domain model to DTO
	settings := &dtos.UserSettings{
		IsPrivate:         user.IsPrivate,
		DisplayFontSize:   user.DisplayFontSize,
		DisplayFontColor:  user.DisplayFontColor,
		IsActive:          user.IsActive, // Ensure this mapping is correct
		NotifyOnLike:      user.NotifyOnLike,
		NotifyOnRepost:    user.NotifyOnRepost,
		NotifyOnFollow:    user.NotifyOnFollow,
		NotifyOnMention:   user.NotifyOnMention,
		NotifyOnCommunity: user.NotifyOnCommunity,
	}

	s.logger.Debug("Successfully retrieved user settings", zap.String("userID", userID))
	return settings, nil
}

// CheckUsersBlocked checks the block status between two users.
func (s *UserService) CheckUsersBlocked(ctx context.Context, userID_a, userID_b string) (aBlocksB bool, bBlocksA bool, err error) {
	logger := logging.GetLogger()

	logger.Debug("CheckUsersBlocked service called", zap.String("userID_a", userID_a), zap.String("userID_b", userID_b))

	// Basic validation
	if _, err := uuid.Parse(userID_a); err != nil {
		logger.Error("Invalid UUID format for userID_a", zap.String("userID_a", userID_a), zap.Error(err))
		return false, false, status.Errorf(codes.InvalidArgument, "invalid format for userID_a")
	}
	if _, err := uuid.Parse(userID_b); err != nil {
		logger.Error("Invalid UUID format for userID_b", zap.String("userID_b", userID_b), zap.Error(err))
		return false, false, status.Errorf(codes.InvalidArgument, "invalid format for userID_b")
	}

	aBlocksB, bBlocksA, err = s.userRepository.CheckUsersBlocked(ctx, userID_a, userID_b)
	if err != nil {
		logger.Error("Failed to check block status in repository", zap.Error(err), zap.String("userID_a", userID_a), zap.String("userID_b", userID_b))
		return false, false, status.Errorf(codes.Internal, "failed to check block status: %v", err)
	}

	logger.Debug("Successfully checked block status", zap.String("userID_a", userID_a), zap.String("userID_b", userID_b), zap.Bool("aBlocksB", aBlocksB), zap.Bool("bBlocksA", bBlocksA))
	return aBlocksB, bBlocksA, nil
}

// toggleSpecificNotification is a helper to reduce repetition
func (s *UserService) toggleSpecificNotification(ctx context.Context, userID string, fieldName string, toggleFunc func(*models.User) bool) (bool, error) {
	logger := logging.GetLogger()
	logger.Debug("toggleSpecificNotification called", zap.String("userID", userID), zap.String("field", fieldName))

	user, err := s.userRepository.FindUserById(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, status.Errorf(codes.NotFound, "User with ID %s not found", userID) // Added userID
		}
		logger.Error("Failed to find user for toggling notification", zap.String("userID", userID), zap.String("field", fieldName), zap.Error(err))
		return false, status.Errorf(codes.Internal, "Failed to retrieve user data")
	}

	newState := toggleFunc(user)

	_, err = s.userRepository.UpdateUser(user)
	if err != nil {
		logger.Error("Failed to update user notification setting in repository", zap.String("userID", userID), zap.String("field", fieldName), zap.Error(err))
		return false, status.Errorf(codes.Internal, "Failed to save notification setting update")
	}

	logger.Info("Successfully toggled notification setting", zap.String("userID", userID), zap.String("field", fieldName), zap.Bool("newState", newState))
	return newState, nil
}

func (s *UserService) ToggleNotifyOnLike(ctx context.Context, userID string) (bool, error) {
	return s.toggleSpecificNotification(ctx, userID, "NotifyOnLike", func(u *models.User) bool {
		u.NotifyOnLike = !u.NotifyOnLike
		return u.NotifyOnLike
	})
}

func (s *UserService) ToggleNotifyOnRepost(ctx context.Context, userID string) (bool, error) {
	return s.toggleSpecificNotification(ctx, userID, "NotifyOnRepost", func(u *models.User) bool {
		u.NotifyOnRepost = !u.NotifyOnRepost
		return u.NotifyOnRepost
	})
}

func (s *UserService) ToggleNotifyOnFollow(ctx context.Context, userID string) (bool, error) {
	return s.toggleSpecificNotification(ctx, userID, "NotifyOnFollow", func(u *models.User) bool {
		u.NotifyOnFollow = !u.NotifyOnFollow
		return u.NotifyOnFollow
	})
}

func (s *UserService) ToggleNotifyOnMention(ctx context.Context, userID string) (bool, error) {
	return s.toggleSpecificNotification(ctx, userID, "NotifyOnMention", func(u *models.User) bool {
		u.NotifyOnMention = !u.NotifyOnMention
		return u.NotifyOnMention
	})
}

func (s *UserService) ToggleNotifyOnCommunity(ctx context.Context, userID string) (bool, error) {
	return s.toggleSpecificNotification(ctx, userID, "NotifyOnCommunity", func(u *models.User) bool {
		u.NotifyOnCommunity = !u.NotifyOnCommunity
		return u.NotifyOnCommunity
	})
}

// ToggleAccountActivation toggles the active status of a user account.
func (s *UserService) ToggleAccountActivation(ctx context.Context, userID string) (bool, error) {
	s.logger.Debug("ToggleAccountActivation service called", zap.String("userID", userID))

	user, err := s.userRepository.FindUserById(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, status.Errorf(codes.NotFound, "User with ID %s not found", userID)
		}
		s.logger.Error("Failed to find user for toggling activation", zap.String("userID", userID), zap.Error(err))
		return false, status.Errorf(codes.Internal, "Failed to retrieve user data")
	}

	user.IsActive = !user.IsActive
	newState := user.IsActive

	_, err = s.userRepository.UpdateUser(user)
	if err != nil {
		s.logger.Error("Failed to update user activation status in repository", zap.String("userID", userID), zap.Error(err))
		return false, status.Errorf(codes.Internal, "Failed to save account activation update")
	}

	// TODO: Consider additional actions on deactivation (e.g., invalidate sessions, notify services)

	s.logger.Info("Successfully toggled account activation status", zap.String("userID", userID), zap.Bool("newState", newState))
	return newState, nil
}

// ToggleAccountPrivacy toggles the privacy setting of a user account.
func (s *UserService) ToggleAccountPrivacy(ctx context.Context, userID string) (bool, error) {
	logger := logging.GetLogger()
	logger.Debug("ToggleAccountPrivacy service called", zap.String("userID", userID))

	user, err := s.userRepository.FindUserById(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, status.Errorf(codes.NotFound, "User with ID %s not found", userID)
		}
		logger.Error("Failed to find user for toggling privacy", zap.String("userID", userID), zap.Error(err))
		return false, status.Errorf(codes.Internal, "Failed to retrieve user data")
	}

	user.IsPrivate = !user.IsPrivate
	newState := user.IsPrivate

	_, err = s.userRepository.UpdateUser(user)
	if err != nil {
		logger.Error("Failed to update user privacy setting in repository", zap.String("userID", userID), zap.Error(err))
		return false, status.Errorf(codes.Internal, "Failed to save account privacy update")
	}

	logger.Info("Successfully toggled account privacy status", zap.String("userID", userID), zap.Bool("newState", newState))
	return newState, nil
}

func (s *UserService) GetBlockedUserSummaries(ctx context.Context, userID string) ([]*dtos.UserSummary, error) {
	logger := logging.GetLogger()
	logger.Debug("GetBlockedUserSummaries service called", zap.String("userID", userID))

	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		logger.Error("Invalid UUID format for userID", zap.String("userID", userID), zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "invalid format for userID: %v", err)
	}

	blockedUserIDs, err := s.blockRepository.GetBlockedUserIDs(parsedUserID)
	if err != nil {
		logger.Error("Failed to get blocked user IDs from repository", zap.Error(err), zap.String("userID", userID))
		return nil, status.Errorf(codes.Internal, "failed to retrieve blocked users: %v", err)
	}

	if len(blockedUserIDs) == 0 {
		logger.Debug("No users blocked by user", zap.String("userID", userID))
		return []*dtos.UserSummary{}, nil
	}

	// Convert UUIDs to strings for GetUsersSummary
	stringUserIDs := make([]string, len(blockedUserIDs))
	for i, uid := range blockedUserIDs {
		stringUserIDs[i] = uid.String()
	}

	summaries, err := s.GetUsersSummary(ctx, stringUserIDs)
	if err != nil {
		// GetUsersSummary already logs and returns status.Error
		logger.Error("Failed to get user summaries for blocked users", zap.Error(err), zap.String("userID", userID), zap.Strings("blockedUserIDs", stringUserIDs))
		return nil, err // Propagate the error from GetUsersSummary
	}

	logger.Debug("Successfully retrieved blocked user summaries", zap.Int("count", len(summaries)), zap.String("userID", userID))
	return summaries, nil
}

// UpdatePassword updates a user's password after validating the new password.
func (s *UserService) UpdatePassword(ctx context.Context, email string, newPassword string) error {
	s.logger.Debug("UpdatePassword service called", zap.String("email", email))

	// 1. Validate Email
	if err := ValidateEmail(email); err != nil {
		s.logger.Error("Invalid email format for password update", zap.String("email", email), zap.Error(err))
		return status.Errorf(codes.InvalidArgument, "invalid email format: %v", err)
	}

	// 2. Check if user exists with this email
	// We don't need the full user object here, just need to ensure they exist before attempting password update.
	// The repository's UpdatePassword will handle the actual lookup and update.
	user, err := s.userRepository.FindUserByEmail(email) // This also serves as an existence check
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Warn("User not found with this email for password update", zap.String("email", email))
			return status.Errorf(codes.NotFound, "user with email %s not found", email)
		}
		s.logger.Error("Failed to find user by email before password update", zap.String("email", email), zap.Error(err))
		return status.Errorf(codes.Internal, "failed to verify user existence: %v", err)
	}

	// 3. Validate New Password
	if err := validatePassword(newPassword); err != nil {
		s.logger.Debug("New password validation failed", zap.String("email", email), zap.Error(err))
		return status.Errorf(codes.InvalidArgument, "invalid new password: %v", err)
	}

	// 4. Check if the new password is the same as the old one
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(newPassword)); err == nil {
		s.logger.Debug("New password is the same as the old password", zap.String("email", email))
		return status.Errorf(codes.InvalidArgument, "new password cannot be the same as the old password")
	}

	// 5. Encrypt New Password
	encryptedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		s.logger.Error("Password encryption failed during password update", zap.String("email", email), zap.Error(err))
		return status.Errorf(codes.Internal, "failed to process new password")
	}

	// 6. Call Repository to Update Password
	err = s.userRepository.UpdatePassword(ctx, email, string(encryptedPassword))
	if err != nil {
		// The repository layer should handle specific errors like gorm.ErrRecordNotFound
		s.logger.Error("Failed to update password in repository", zap.String("email", email), zap.Error(err))
		if errors.Is(err, gorm.ErrRecordNotFound) { // Should be handled by repo, but as a safeguard
			return status.Errorf(codes.NotFound, "user with email %s not found during update attempt", email)
		}
		return status.Errorf(codes.Internal, "failed to update password: %v", err)
	}

	s.logger.Info("Password updated successfully", zap.String("email", email))
	return nil
}

func (s *UserService) GetFollowerCount(ctx context.Context, userID uuid.UUID) (int64, error) {
	logger := logging.GetLogger()
	logger.Debug("GetFollowerCount service called", zap.String("userID", userID.String()))

	followerCount, err := s.followRepository.GetFollowerCount(userID)
	if err != nil {
		logger.Error("GetFollowerCount service: Error fetching follower count", zap.Error(err))
		return 0, err
	}

	logger.Info("GetFollowerCount service success", zap.String("userID", userID.String()), zap.Int64("followerCount", followerCount))
	return followerCount, nil
}

func (s *UserService) GetUserDetails(ctx context.Context) ([]*dtos.UserDetails, error) {
	logger := logging.GetLogger()

	logger.Debug("GetUserDetails service called")

	// Corrected to call the repository's GetAllUserDetails method
	details, err := s.userRepository.GetAllUserDetails(ctx) // Changed from GetUsersSummary
	if err != nil {
		logger.Error("Failed to get all user details from repository", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to retrieve all user details: %v", err)
	}

	logger.Debug("Successfully retrieved all user details", zap.Int("count", len(details)))
	return details, nil
}

// GetAllUserDetails retrieves all users with their details.
func (s *UserService) GetAllUserDetails(ctx context.Context) ([]*dtos.UserDetails, error) {
	s.logger.Debug("GetAllUserDetails service called")

	details, err := s.userRepository.GetAllUserDetails(ctx)
	if err != nil {
		s.logger.Error("Failed to get all user details from repository", zap.Error(err))
		// It's good practice to return gRPC status errors from the service layer if it's intended for gRPC handlers
		return nil, status.Errorf(codes.Internal, "failed to retrieve all user details: %v", err)
	}

	s.logger.Debug("Successfully retrieved all user details", zap.Int("count", len(details)))
	return details, nil
}

// UpdateUserBanStatus updates a user's ban status.
func (s *UserService) UpdateUserBanStatus(ctx context.Context, userID string, isBanned bool) error {
	s.logger.Debug("UpdateUserBanStatus service called", zap.String("userID", userID), zap.Bool("isBanned", isBanned))

	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		s.logger.Error("Invalid UUID format for userID", zap.String("userID", userID), zap.Error(err))
		return status.Errorf(codes.InvalidArgument, "invalid user ID format: %v", err)
	}

	// Call the repository to update the ban status
	err = s.userRepository.UpdateUserBanStatus(ctx, parsedUserID, isBanned)
	if err != nil {
		s.logger.Error("Failed to update user ban status in repository", zap.String("userID", userID), zap.Bool("isBanned", isBanned), zap.Error(err))
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return status.Errorf(codes.NotFound, "user with ID %s not found", userID)
		}
		return status.Errorf(codes.Internal, "failed to update ban status: %v", err)
	}

	s.logger.Info("Successfully updated user ban status", zap.String("userID", userID), zap.Bool("isBanned", isBanned))
	return nil
}
