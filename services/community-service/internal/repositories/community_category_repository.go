package repositories

import (
	"errors"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CommunityCategoryRepository interface {
	Create(category *models.CommunityCategory) error
	GetByID(id uuid.UUID) (*models.CommunityCategory, error)
	GetAll(limit, offset int) ([]*models.CommunityCategory, int64, error)
	Update(category *models.CommunityCategory) error
	Delete(id uuid.UUID) error
	GetByName(name string) (*models.CommunityCategory, error)
	GetByCommunityID(communityID uuid.UUID) ([]*models.CommunityCategory, error)
	FindAll() ([]*models.CommunityCategory, error) 
}

type communityCategoryRepository struct {
	db *gorm.DB
}

func NewCommunityCategoryRepository(db *gorm.DB) CommunityCategoryRepository {
	return &communityCategoryRepository{db: db}
}

func (r *communityCategoryRepository) Create(category *models.CommunityCategory) error {
	if category.ID == uuid.Nil {
		category.ID = uuid.New()
	}
	return r.db.Create(category).Error
}

func (r *communityCategoryRepository) GetByID(id uuid.UUID) (*models.CommunityCategory, error) {
	var category models.CommunityCategory
	err := r.db.First(&category, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &category, nil
}

func (r *communityCategoryRepository) GetAll(limit, offset int) ([]*models.CommunityCategory, int64, error) {
	var categories []*models.CommunityCategory
	var total int64

	query := r.db.Model(&models.CommunityCategory{})

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Limit(limit).Offset(offset).Find(&categories).Error
	return categories, total, err
}

func (r *communityCategoryRepository) Update(category *models.CommunityCategory) error {
	return r.db.Save(category).Error
}

func (r *communityCategoryRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.CommunityCategory{}, "id = ?", id).Error
}

func (r *communityCategoryRepository) GetByName(name string) (*models.CommunityCategory, error) {
	var category models.CommunityCategory
	err := r.db.First(&category, "category_name = ?", name).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &category, nil
}

// GetByCommunityID retrieves all categories associated with a specific community ID.
// It joins through the community_category_mappings table.
func (r *communityCategoryRepository) GetByCommunityID(communityID uuid.UUID) ([]*models.CommunityCategory, error) {
	var categories []*models.CommunityCategory
	err := r.db.Joins("JOIN community_category_mappings ccm ON ccm.category_id = community_categories.id").
		Where("ccm.community_id = ?", communityID).
		Find(&categories).Error
	if err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *communityCategoryRepository) FindAll() ([]*models.CommunityCategory, error) {
	var categories []*models.CommunityCategory
	err := r.db.Order("category_name ASC").Find(&categories).Error
	if err != nil {
		return nil, err
	}
	return categories, nil
}
