package repositories

import (
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/google/uuid"
)

type PremiumRequestRepository interface {
	CreatePremiumRequest(premiumRequest *models.PremiumRequest) (*models.PremiumRequest, error)
	FindPremiumRequestByID(id uuid.UUID) (*models.PremiumRequest, error)
	FindPremiumRequestsByUserID(userID uuid.UUID) ([]*models.PremiumRequest, error)
	FindPremiumRequestsByStatus(status models.PremiumRequestStatus) ([]*models.PremiumRequest, error)
	UpdatePremiumRequestStatus(id uuid.UUID, status models.PremiumRequestStatus, approvedAt *time.Time) error
	GetAllPremiumRequests(offset, limit int) ([]*models.PremiumRequest, int64, error)
}
