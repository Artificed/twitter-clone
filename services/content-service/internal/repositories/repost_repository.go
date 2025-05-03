package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RepostRepository struct {
	db *gorm.DB
}

func NewRepostRepository(db *gorm.DB) *RepostRepository {
	return &RepostRepository{db: db}
}

func (r *RepostRepository) Create(repost *models.Repost) (*models.Repost, error) {
	err := r.db.Create(repost).Error
	return repost, err
}

func (r *RepostRepository) FindByID(id uuid.UUID) (*models.Repost, error) {
	var repost models.Repost
	err := r.db.First(&repost, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &repost, nil
}

func (r *RepostRepository) FindByUserID(userID uuid.UUID) ([]models.Repost, error) {
	var reposts []models.Repost
	err := r.db.Where("user_id = ?", userID).Find(&reposts).Error
	return reposts, err
}

func (r *RepostRepository) FindByThreadID(threadID uuid.UUID) ([]models.Repost, error) {
	var reposts []models.Repost
	err := r.db.Where("thread_id = ?", threadID).Find(&reposts).Error
	return reposts, err
}

func (r *RepostRepository) FindByUserAndThread(userID, threadID uuid.UUID) (*models.Repost, error) {
	var repost models.Repost
	err := r.db.Where("user_id = ? AND thread_id = ?", userID, threadID).First(&repost).Error
	if err != nil {
		return nil, err // Could be gorm.ErrRecordNotFound
	}
	return &repost, nil
}

func (r *RepostRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Repost{}, "id = ?", id).Error
}

func (r *RepostRepository) DeleteByUserAndThread(userID, threadID uuid.UUID) error {
	return r.db.Where("user_id = ? AND thread_id = ?", userID, threadID).Delete(&models.Repost{}).Error
}

// Add this method
func (r *RepostRepository) DeleteByThreadID(threadID uuid.UUID) error {
	return r.db.Where("thread_id = ?", threadID).Delete(&models.Repost{}).Error
}

func (r *RepostRepository) CountByThreadID(threadID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&models.Repost{}).Where("thread_id = ?", threadID).Count(&count).Error
	return count, err
}

func (r *RepostRepository) HasUserRepostedThread(userID, threadID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.Model(&models.Repost{}).Where("user_id = ? AND thread_id = ?", userID, threadID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
