package repositories

import (
	"errors"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CommunityCategoryMappingRepository interface {
	Create(communityCategoryMapping *models.CommunityCategoryMapping) error
	GetByCommunityIDAndCategoryID(communityID, categoryID uuid.UUID) (*models.CommunityCategoryMapping, error)
	FindByCommunityID(communityID uuid.UUID, limit, offset int) ([]*models.CommunityCategoryMapping, int64, error)
	FindByCategoryID(categoryID uuid.UUID, limit, offset int) ([]*models.CommunityCategoryMapping, int64, error)
	Delete(communityID, categoryID uuid.UUID) error
	DeleteByCommunityID(communityID uuid.UUID) error
	DeleteByCategoryID(categoryID uuid.UUID) error
}

type communityCategoryMappingRepository struct {
	db *gorm.DB
}

func NewCommunityCategoryMappingRepository(db *gorm.DB) CommunityCategoryMappingRepository {
	return &communityCategoryMappingRepository{db: db}
}

func (r *communityCategoryMappingRepository) Create(communityCategoryMapping *models.CommunityCategoryMapping) error {
	if communityCategoryMapping.ID == uuid.Nil {
		communityCategoryMapping.ID = uuid.New()
	}
	return r.db.Create(communityCategoryMapping).Error
}

func (r *communityCategoryMappingRepository) GetByCommunityIDAndCategoryID(communityID, categoryID uuid.UUID) (*models.CommunityCategoryMapping, error) {
	var chc models.CommunityCategoryMapping
	err := r.db.Where("community_id = ? AND category_id = ?", communityID, categoryID).First(&chc).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &chc, nil
}

func (r *communityCategoryMappingRepository) FindByCommunityID(communityID uuid.UUID, limit, offset int) ([]*models.CommunityCategoryMapping, int64, error) {
	var chcs []*models.CommunityCategoryMapping
	var total int64

	query := r.db.Model(&models.CommunityCategoryMapping{}).Where("community_id = ?", communityID)

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Limit(limit).Offset(offset).Find(&chcs).Error
	return chcs, total, err
}

func (r *communityCategoryMappingRepository) FindByCategoryID(categoryID uuid.UUID, limit, offset int) ([]*models.CommunityCategoryMapping, int64, error) {
	var chcs []*models.CommunityCategoryMapping
	var total int64

	query := r.db.Model(&models.CommunityCategoryMapping{}).Where("category_id = ?", categoryID)

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Limit(limit).Offset(offset).Find(&chcs).Error
	return chcs, total, err
}

func (r *communityCategoryMappingRepository) Delete(communityID, categoryID uuid.UUID) error {
	return r.db.Where("community_id = ? AND category_id = ?", communityID, categoryID).Delete(&models.CommunityCategoryMapping{}).Error
}

func (r *communityCategoryMappingRepository) DeleteByCommunityID(communityID uuid.UUID) error {
	return r.db.Where("community_id = ?", communityID).Delete(&models.CommunityCategoryMapping{}).Error
}

func (r *communityCategoryMappingRepository) DeleteByCategoryID(categoryID uuid.UUID) error {
	return r.db.Where("category_id = ?", categoryID).Delete(&models.CommunityCategoryMapping{}).Error
}
