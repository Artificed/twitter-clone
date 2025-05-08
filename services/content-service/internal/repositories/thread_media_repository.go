package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ThreadMediaRepository struct {
	db *gorm.DB
}

func NewThreadMediaRepository(db *gorm.DB) *ThreadMediaRepository {
	return &ThreadMediaRepository{db: db}
}

func (r *ThreadMediaRepository) Create(media *models.ThreadMedia) (*models.ThreadMedia, error) {
	err := r.db.Create(media).Error
	return media, err
}

func (r *ThreadMediaRepository) FindByID(id uuid.UUID) (*models.ThreadMedia, error) {
	var media models.ThreadMedia
	err := r.db.First(&media, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &media, nil
}

func (r *ThreadMediaRepository) FindByThreadID(threadID uuid.UUID) ([]models.ThreadMedia, error) {
	var medias []models.ThreadMedia
	err := r.db.Where("thread_id = ?", threadID).Find(&medias).Error
	return medias, err
}

func (r *ThreadMediaRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.ThreadMedia{}, "id = ?", id).Error
}

func (r *ThreadMediaRepository) DeleteByThreadID(threadID uuid.UUID) error {
	return r.db.Where("thread_id = ?", threadID).Delete(&models.ThreadMedia{}).Error
}

func (r *ThreadMediaRepository) FindByCommunityID(communityID uuid.UUID, limit, offset int) ([]models.ThreadMedia, error) {
	var medias []models.ThreadMedia
	err := r.db.Table("thread_media").
		Select("thread_media.*").
		Joins("JOIN threads ON threads.id = thread_media.thread_id").
		Where("threads.community_id = ?", communityID).
		Order("thread_media.id DESC").
		Limit(limit).
		Offset(offset).
		Find(&medias).Error
	if err != nil {
		return nil, err
	}
	return medias, nil
}
