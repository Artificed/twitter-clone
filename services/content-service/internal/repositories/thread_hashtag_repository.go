package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ThreadHashtagRepository struct {
	db *gorm.DB
}

func NewThreadHashtagRepository(db *gorm.DB) *ThreadHashtagRepository {
	return &ThreadHashtagRepository{db: db}
}

func (r *ThreadHashtagRepository) Create(mapping *models.ThreadHashtag) error {
	// Use FirstOrCreate to avoid duplicate entries
	return r.db.FirstOrCreate(mapping, models.ThreadHashtag{ThreadID: mapping.ThreadID, HashtagID: mapping.HashtagID}).Error
}

func (r *ThreadHashtagRepository) FindByThreadID(threadID uuid.UUID) ([]models.ThreadHashtag, error) {
	var mappings []models.ThreadHashtag
	err := r.db.Where("thread_id = ?", threadID).Preload("Hashtag").Find(&mappings).Error
	return mappings, err
}

func (r *ThreadHashtagRepository) FindByHashtagID(hashtagID uuid.UUID) ([]models.ThreadHashtag, error) {
	var mappings []models.ThreadHashtag
	err := r.db.Where("hashtag_id = ?", hashtagID).Preload("Hashtag").Find(&mappings).Error
	return mappings, err
}

func (r *ThreadHashtagRepository) Delete(threadID, hashtagID uuid.UUID) error {
	return r.db.Where("thread_id = ? AND hashtag_id = ?", threadID, hashtagID).Delete(&models.ThreadHashtag{}).Error
}

func (r *ThreadHashtagRepository) DeleteByThreadID(threadID uuid.UUID) error {
	return r.db.Where("thread_id = ?", threadID).Delete(&models.ThreadHashtag{}).Error
}

func (r *ThreadHashtagRepository) DeleteByHashtagID(hashtagID uuid.UUID) error {
	return r.db.Where("hashtag_id = ?", hashtagID).Delete(&models.ThreadHashtag{}).Error
}
