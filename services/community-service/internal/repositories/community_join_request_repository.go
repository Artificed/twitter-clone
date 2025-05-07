package repositories

import (
	"errors"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CommunityJoinRequestRepository interface {
	Create(request *models.CommunityJoinRequest) error
	GetByID(id uuid.UUID) (*models.CommunityJoinRequest, error)
	FindByUserIDAndStatus(userID uuid.UUID, status string, limit, offset int) ([]*models.CommunityJoinRequest, int64, error)
	FindByCommunityIDAndStatus(communityID uuid.UUID, status string, limit, offset int) ([]*models.CommunityJoinRequest, int64, error)
	UpdateStatus(requestID uuid.UUID, status string) error
	Delete(id uuid.UUID) error
	GetByCommunityIDAndUserIDPending(communityID, userID uuid.UUID) (*models.CommunityJoinRequest, error)
}

type communityJoinRequestRepository struct {
	db *gorm.DB
}

func NewCommunityJoinRequestRepository(db *gorm.DB) CommunityJoinRequestRepository {
	return &communityJoinRequestRepository{db: db}
}

func (r *communityJoinRequestRepository) Create(request *models.CommunityJoinRequest) error {
	if request.ID == uuid.Nil {
		request.ID = uuid.New()
	}
	return r.db.Create(request).Error
}

func (r *communityJoinRequestRepository) GetByID(id uuid.UUID) (*models.CommunityJoinRequest, error) {
	var request models.CommunityJoinRequest
	err := r.db.First(&request, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &request, nil
}

func (r *communityJoinRequestRepository) FindByUserIDAndStatus(userID uuid.UUID, status string, limit, offset int) ([]*models.CommunityJoinRequest, int64, error) {
	var requests []*models.CommunityJoinRequest
	var total int64

	query := r.db.Model(&models.CommunityJoinRequest{}).Where("user_id = ? AND status = ?", userID, status)

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Limit(limit).Offset(offset).Find(&requests).Error
	return requests, total, err
}

func (r *communityJoinRequestRepository) FindByCommunityIDAndStatus(communityID uuid.UUID, status string, limit, offset int) ([]*models.CommunityJoinRequest, int64, error) {
	var requests []*models.CommunityJoinRequest
	var total int64

	query := r.db.Model(&models.CommunityJoinRequest{}).Where("community_id = ? AND status = ?", communityID, status)

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Limit(limit).Offset(offset).Find(&requests).Error
	return requests, total, err
}

func (r *communityJoinRequestRepository) UpdateStatus(requestID uuid.UUID, status string) error {
	return r.db.Model(&models.CommunityJoinRequest{}).Where("id = ?", requestID).Update("status", status).Error
}

func (r *communityJoinRequestRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.CommunityJoinRequest{}, "id = ?", id).Error
}

func (r *communityJoinRequestRepository) GetByCommunityIDAndUserIDPending(communityID, userID uuid.UUID) (*models.CommunityJoinRequest, error) {
	var request models.CommunityJoinRequest
	err := r.db.First(&request, "community_id = ? AND user_id = ? AND status = 'Pending'", communityID, userID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &request, nil
}
