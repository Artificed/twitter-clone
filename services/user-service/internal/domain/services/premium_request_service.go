package services

import (
	"context"

	// Assuming DTOs might be needed
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/google/uuid"
)

type PremiumRequestService interface {
	CreatePremiumRequest(ctx context.Context, userID uuid.UUID, identityCardNumber int, reason, faceImageURL string) (*models.PremiumRequest, error)
	GetPremiumRequestByID(ctx context.Context, id uuid.UUID) (*models.PremiumRequest, error)
	GetPremiumRequestsByUserID(ctx context.Context, userID uuid.UUID) ([]*models.PremiumRequest, error)
	GetPremiumRequestsByStatus(ctx context.Context, status models.PremiumRequestStatus) ([]*models.PremiumRequest, error)
	ApprovePremiumRequest(ctx context.Context, id uuid.UUID, adminUserID uuid.UUID) (*models.PremiumRequest, error)
	RejectPremiumRequest(ctx context.Context, id uuid.UUID, adminUserID uuid.UUID) (*models.PremiumRequest, error)
	GetAllPremiumRequests(ctx context.Context) ([]*models.PremiumRequest, error)
	UpdatePremiumRequestStatus(ctx context.Context, id uuid.UUID, newStatus models.PremiumRequestStatus, adminUserID uuid.UUID) (*models.PremiumRequest, error)
}
