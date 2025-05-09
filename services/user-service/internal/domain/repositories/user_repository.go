package repositories

import (
	"context"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/dtos"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/google/uuid"
)

type UserRepository interface {
	FindUserByUsername(username string) (*models.User, error)
	FindUserById(id string) (*models.User, error)
	FindUserByEmail(email string) (*models.User, error)
	RegisterUser(user *models.User) (*models.User, error)
	UpdateUser(user *models.User) (*models.User, error)
	GetAllUsers() ([]*models.User, error)
	UpdatePinnedItem(ctx context.Context, userID uuid.UUID, itemID *uuid.UUID, isReply bool) error
	GetUsersSummary(ctx context.Context, userIDs []string) ([]*dtos.UserSummary, error)
	GetUserDetails(ctx context.Context) ([]*dtos.UserDetails, error)
	CheckUsersBlocked(ctx context.Context, userID_a, userID_b string) (aBlocksB bool, bBlocksA bool, err error)
	UpdatePassword(ctx context.Context, email string, newPasswordHash string) error
	GetAllUserDetails(ctx context.Context) ([]*dtos.UserDetails, error) // Added method
	UpdateUserBanStatus(ctx context.Context, userID uuid.UUID, isBanned bool) error
}
