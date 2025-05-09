package services

import (
	"time"

	"context"

	userProto "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/dtos" // Ensure dtos is imported
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/google/uuid"
)

type UserService interface {
	RegisterUser(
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
	) (*models.User, error)
	FindUserByUsername(username string) (*models.User, error)
	FindUserById(id string) (*models.User, error)
	FindUserByEmail(email string) (*models.User, error)
	GetAllUsers() ([]*models.User, error)
	GetOwnProfile(userID string) (*userProto.GetUserProfileResponse, error)
	GetOtherUserProfile(profileUserID, viewerUserID string) (*userProto.GetUserProfileResponse, error)
	UpdateUser(userUpdate *models.User, newPassword *string) (*models.User, error)
	UpdateUserPinnedItem(ctx context.Context, userID string, threadID string) error

	// New methods for chat service
	GetUsersSummary(ctx context.Context, userIDs []string) ([]*dtos.UserSummary, error)
	CheckUsersBlocked(ctx context.Context, userID_a, userID_b string) (aBlocksB bool, bBlocksA bool, err error)

	GetUserSettings(ctx context.Context, userID string) (*dtos.UserSettings, error)

	// --- Specific Notification Toggle Methods ---
	ToggleNotifyOnLike(ctx context.Context, userID string) (bool, error)
	ToggleNotifyOnRepost(ctx context.Context, userID string) (bool, error)
	ToggleNotifyOnFollow(ctx context.Context, userID string) (bool, error)
	ToggleNotifyOnMention(ctx context.Context, userID string) (bool, error)
	ToggleNotifyOnCommunity(ctx context.Context, userID string) (bool, error)

	// --- Other Toggle Methods ---
	ToggleAccountActivation(ctx context.Context, userID string) (bool, error)
	ToggleAccountPrivacy(ctx context.Context, userID string) (bool, error)

	GetBlockedUserSummaries(ctx context.Context, userID string) ([]*dtos.UserSummary, error)
	UpdatePassword(ctx context.Context, email string, newPassword string) error

	GetFollowerCount(ctx context.Context, userID uuid.UUID) (int64, error)
	GetUserDetails(ctx context.Context) ([]*dtos.UserDetails, error)
	GetAllUserDetails(ctx context.Context) ([]*dtos.UserDetails, error)
	UpdateUserBanStatus(ctx context.Context, userID string, isBanned bool) error
}
