package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/google/uuid"
)

type BlockRepository interface {
	BlockUser(blockerID, blockedUserID uuid.UUID) (*models.Block, error)
	UnblockUser(blockerID, blockedUserID uuid.UUID) error
	IsBlocking(blockerID, blockedUserID uuid.UUID) (bool, error)
	GetBlockedUserIDs(blockerID uuid.UUID) ([]uuid.UUID, error)
	GetBlockerIDs(blockedUserID uuid.UUID) ([]uuid.UUID, error)
}
