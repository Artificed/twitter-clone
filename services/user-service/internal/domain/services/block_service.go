package services

import (
	"context"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/google/uuid"
)

type BlockService interface {
	BlockUser(ctx context.Context, blockerID, blockedUserID uuid.UUID) (*models.Block, error)
	UnblockUser(ctx context.Context, blockerID, blockedUserID uuid.UUID) error
	ToggleBlock(ctx context.Context, blockerID, blockedUserID uuid.UUID) (bool, error)
	IsBlocking(ctx context.Context, blockerID, blockedUserID uuid.UUID) (bool, error)
	GetBlockedUserIDs(ctx context.Context, blockerID uuid.UUID) ([]uuid.UUID, error)
	GetBlockerIDs(ctx context.Context, blockedUserID uuid.UUID) ([]uuid.UUID, error)
}
