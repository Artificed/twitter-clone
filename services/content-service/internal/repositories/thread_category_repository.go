package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ThreadCategoryRepository struct {
	db *gorm.DB
}

func NewThreadCategoryRepository(db *gorm.DB) *ThreadCategoryRepository {
	return &ThreadCategoryRepository{db: db}
}

func (r *ThreadCategoryRepository) Create(category *models.ThreadCategory) (*models.ThreadCategory, error) {
	err := r.db.Create(category).Error
	return category, err
}

func (r *ThreadCategoryRepository) FindByID(id uuid.UUID) (*models.ThreadCategory, error) {
	var category models.ThreadCategory
	err := r.db.First(&category, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *ThreadCategoryRepository) FindByName(name string) (*models.ThreadCategory, error) {
	var category models.ThreadCategory
	err := r.db.Where("category_name = ?", name).First(&category).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *ThreadCategoryRepository) FindAll() ([]models.ThreadCategory, error) {
	var categories []models.ThreadCategory
	err := r.db.Find(&categories).Error
	return categories, err
}

func (r *ThreadCategoryRepository) Update(category *models.ThreadCategory) (*models.ThreadCategory, error) {
	err := r.db.Save(category).Error
	return category, err
}

func (r *ThreadCategoryRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.ThreadCategory{}, "id = ?", id).Error
}

func (r *ThreadCategoryRepository) FindOrCreate(category *models.ThreadCategory) (*models.ThreadCategory, error) {
	err := r.db.FirstOrCreate(category, models.ThreadCategory{CategoryName: category.CategoryName}).Error
	return category, err
}
