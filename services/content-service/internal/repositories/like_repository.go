package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LikeRepository struct {
	db *gorm.DB
}

func NewLikeRepository(db *gorm.DB) *LikeRepository {
	return &LikeRepository{db: db}
}

func (r *LikeRepository) Create(like *models.Like) (*models.Like, error) {
	err := r.db.Create(like).Error
	return like, err
}

func (r *LikeRepository) FindByID(id uuid.UUID) (*models.Like, error) {
	var like models.Like
	err := r.db.First(&like, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &like, nil
}

func (r *LikeRepository) FindByUserID(userID uuid.UUID) ([]models.Like, error) {
	var likes []models.Like
	err := r.db.Where("user_id = ?", userID).Find(&likes).Error
	return likes, err
}

func (r *LikeRepository) FindByThreadID(threadID uuid.UUID) ([]models.Like, error) {
	var likes []models.Like
	err := r.db.Where("thread_id = ?", threadID).Find(&likes).Error
	return likes, err
}

func (r *LikeRepository) FindByUserAndThread(userID, threadID uuid.UUID) (*models.Like, error) {
	var like models.Like
	err := r.db.Where("user_id = ? AND thread_id = ?", userID, threadID).First(&like).Error
	if err != nil {
		return nil, err // Could be gorm.ErrRecordNotFound
	}
	return &like, nil
}

func (r *LikeRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Like{}, "id = ?", id).Error
}

func (r *LikeRepository) DeleteByUserAndThread(userID, threadID uuid.UUID) error {
	return r.db.Where("user_id = ? AND thread_id = ?", userID, threadID).Delete(&models.Like{}).Error
}

func (r *LikeRepository) DeleteByThreadID(threadID uuid.UUID) error {
	return r.db.Where("thread_id = ?", threadID).Delete(&models.Like{}).Error
}

func (r *LikeRepository) CountByThreadID(threadID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&models.Like{}).Where("thread_id = ?", threadID).Count(&count).Error
	return count, err
}

func (r *LikeRepository) HasUserLikedThread(userID, threadID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.Model(&models.Like{}).Where("user_id = ? AND thread_id = ?", userID, threadID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *LikeRepository) FindThreadIDsByUserID(userID uuid.UUID) ([]uuid.UUID, error) {
	var threadIDs []uuid.UUID
	err := r.db.Model(&models.Like{}).Where("user_id = ?", userID).Pluck("thread_id", &threadIDs).Error
	if err != nil {
		return nil, err
	}
	return threadIDs, nil
}
