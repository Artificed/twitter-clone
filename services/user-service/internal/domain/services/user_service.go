package services

import (
	"time"

	"context"

	userProto "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/dtos"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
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
}
