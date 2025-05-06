package repositories

import (
	"fmt"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type premiumRequestRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewPremiumRequestRepository(db *gorm.DB) repositories.PremiumRequestRepository {
	return &premiumRequestRepository{
		db:     db,
		logger: logging.GetLogger().Named("PremiumRequestRepository"),
	}
}

func (r *premiumRequestRepository) CreatePremiumRequest(premiumRequest *models.PremiumRequest) (*models.PremiumRequest, error) {
	r.logger.Debug("Creating premium request", zap.Any("premiumRequestInput", premiumRequest))
	result := r.db.Create(premiumRequest)
	if result.Error != nil {
		r.logger.Error("Failed to create premium request", zap.Error(result.Error))
		return nil, fmt.Errorf("failed to create premium request: %w", result.Error)
	}
	r.logger.Info("Premium request created successfully", zap.String("premiumRequestID", premiumRequest.ID.String()))
	return premiumRequest, nil
}

func (r *premiumRequestRepository) FindPremiumRequestByID(id uuid.UUID) (*models.PremiumRequest, error) {
	var premiumRequest models.PremiumRequest
	r.logger.Debug("Finding premium request by ID", zap.String("premiumRequestID", id.String()))
	result := r.db.Where("id = ?", id).First(&premiumRequest)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			r.logger.Warn("Premium request not found by ID", zap.String("premiumRequestID", id.String()))
			return nil, result.Error // Return gorm.ErrRecordNotFound
		}
		r.logger.Error("Failed to find premium request by ID", zap.String("premiumRequestID", id.String()), zap.Error(result.Error))
		return nil, fmt.Errorf("failed to find premium request by ID %s: %w", id, result.Error)
	}
	r.logger.Debug("Premium request found by ID", zap.String("premiumRequestID", id.String()))
	return &premiumRequest, nil
}

func (r *premiumRequestRepository) FindPremiumRequestsByUserID(userID uuid.UUID) ([]*models.PremiumRequest, error) {
	var premiumRequests []*models.PremiumRequest
	r.logger.Debug("Finding premium requests by user ID", zap.String("userID", userID.String()))
	result := r.db.Where("user_id = ?", userID).Find(&premiumRequests)
	if result.Error != nil {
		r.logger.Error("Failed to find premium requests by user ID", zap.String("userID", userID.String()), zap.Error(result.Error))
		return nil, fmt.Errorf("failed to find premium requests by user ID %s: %w", userID, result.Error)
	}
	r.logger.Debug("Found premium requests by user ID", zap.String("userID", userID.String()), zap.Int("count", len(premiumRequests)))
	return premiumRequests, nil
}

func (r *premiumRequestRepository) FindPremiumRequestsByStatus(status models.PremiumRequestStatus) ([]*models.PremiumRequest, error) {
	var premiumRequests []*models.PremiumRequest
	r.logger.Debug("Finding premium requests by status", zap.String("status", string(status)))
	result := r.db.Where("status = ?", status).Find(&premiumRequests)
	if result.Error != nil {
		r.logger.Error("Failed to find premium requests by status", zap.String("status", string(status)), zap.Error(result.Error))
		return nil, fmt.Errorf("failed to find premium requests by status %s: %w", status, result.Error)
	}
	r.logger.Debug("Found premium requests by status", zap.String("status", string(status)), zap.Int("count", len(premiumRequests)))
	return premiumRequests, nil
}

func (r *premiumRequestRepository) UpdatePremiumRequestStatus(id uuid.UUID, status models.PremiumRequestStatus, approvedAt *time.Time) error {
	r.logger.Debug("Updating premium request status", zap.String("premiumRequestID", id.String()), zap.String("newStatus", string(status)))
	updates := map[string]interface{}{"status": status}
	if status == models.PremiumRequestStatusApproved && approvedAt != nil {
		updates["approve_at"] = approvedAt
	} else if status != models.PremiumRequestStatusApproved {
		updates["approve_at"] = gorm.Expr("NULL")
	}

	result := r.db.Model(&models.PremiumRequest{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		r.logger.Error("Failed to update premium request status", zap.String("premiumRequestID", id.String()), zap.Error(result.Error))
		return fmt.Errorf("failed to update premium request status for ID %s: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		r.logger.Warn("Premium request not found for status update", zap.String("premiumRequestID", id.String()))
		return gorm.ErrRecordNotFound
	}
	r.logger.Info("Premium request status updated successfully", zap.String("premiumRequestID", id.String()), zap.String("newStatus", string(status)))
	return nil
}

func (r *premiumRequestRepository) GetAllPremiumRequests(offset, limit int) ([]*models.PremiumRequest, int64, error) {
	var premiumRequests []*models.PremiumRequest
	var totalCount int64
	r.logger.Debug("Getting all premium requests", zap.Int("offset", offset), zap.Int("limit", limit))

	countResult := r.db.Model(&models.PremiumRequest{}).Count(&totalCount)
	if countResult.Error != nil {
		r.logger.Error("Failed to count all premium requests", zap.Error(countResult.Error))
		return nil, 0, fmt.Errorf("failed to count all premium requests: %w", countResult.Error)
	}

	result := r.db.Order("created_at DESC").Offset(offset).Limit(limit).Find(&premiumRequests)
	if result.Error != nil {
		r.logger.Error("Failed to get all premium requests", zap.Error(result.Error))
		return nil, 0, fmt.Errorf("failed to get all premium requests: %w", result.Error)
	}

	r.logger.Debug("Retrieved all premium requests successfully", zap.Int("retrievedCount", len(premiumRequests)), zap.Int64("totalCount", totalCount))
	return premiumRequests, totalCount, nil
}
