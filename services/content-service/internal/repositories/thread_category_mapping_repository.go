package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ThreadCategoryMappingRepository struct {
	db *gorm.DB
}

func NewThreadCategoryMappingRepository(db *gorm.DB) *ThreadCategoryMappingRepository {
	return &ThreadCategoryMappingRepository{db: db}
}

func (r *ThreadCategoryMappingRepository) Create(mapping *models.ThreadCategoryMapping) error {
	// Use FirstOrCreate to avoid duplicate entries if the relationship already exists
	return r.db.FirstOrCreate(mapping, models.ThreadCategoryMapping{ThreadID: mapping.ThreadID, CategoryID: mapping.CategoryID}).Error
}

func (r *ThreadCategoryMappingRepository) FindByThreadID(threadID uuid.UUID) ([]models.ThreadCategoryMapping, error) {
	var mappings []models.ThreadCategoryMapping
	err := r.db.Where("thread_id = ?", threadID).Find(&mappings).Error
	return mappings, err
}

func (r *ThreadCategoryMappingRepository) FindByCategoryID(categoryID uuid.UUID) ([]models.ThreadCategoryMapping, error) {
	var mappings []models.ThreadCategoryMapping
	err := r.db.Where("category_id = ?", categoryID).Find(&mappings).Error
	return mappings, err
}

func (r *ThreadCategoryMappingRepository) Delete(threadID, categoryID uuid.UUID) error {
	return r.db.Where("thread_id = ? AND category_id = ?", threadID, categoryID).Delete(&models.ThreadCategoryMapping{}).Error
}

func (r *ThreadCategoryMappingRepository) DeleteByThreadID(threadID uuid.UUID) error {
	return r.db.Where("thread_id = ?", threadID).Delete(&models.ThreadCategoryMapping{}).Error
}

func (r *ThreadCategoryMappingRepository) DeleteByCategoryID(categoryID uuid.UUID) error {
	return r.db.Where("category_id = ?", categoryID).Delete(&models.ThreadCategoryMapping{}).Error
}
