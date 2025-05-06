package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BookmarkRepository struct {
	db *gorm.DB
}

func NewBookmarkRepository(db *gorm.DB) *BookmarkRepository {
	return &BookmarkRepository{db: db}
}

func (r *BookmarkRepository) Create(bookmark *models.Bookmark) (*models.Bookmark, error) {
	err := r.db.Create(bookmark).Error
	return bookmark, err
}

func (r *BookmarkRepository) FindByID(id uuid.UUID) (*models.Bookmark, error) {
	var bookmark models.Bookmark
	err := r.db.First(&bookmark, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &bookmark, nil
}

func (r *BookmarkRepository) FindByUserID(userID uuid.UUID) ([]models.Bookmark, error) {
	var bookmarks []models.Bookmark
	err := r.db.Where("user_id = ?", userID).Find(&bookmarks).Error
	return bookmarks, err
}

func (r *BookmarkRepository) FindByThreadID(threadID uuid.UUID) ([]models.Bookmark, error) {
	var bookmarks []models.Bookmark
	err := r.db.Where("thread_id = ?", threadID).Find(&bookmarks).Error
	return bookmarks, err
}

func (r *BookmarkRepository) FindByUserAndThread(userID, threadID uuid.UUID) (*models.Bookmark, error) {
	var bookmark models.Bookmark
	err := r.db.Where("user_id = ? AND thread_id = ?", userID, threadID).First(&bookmark).Error
	if err != nil {
		return nil, err // Could be gorm.ErrRecordNotFound
	}
	return &bookmark, nil
}

func (r *BookmarkRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Bookmark{}, "id = ?", id).Error
}

func (r *BookmarkRepository) DeleteByUserAndThread(userID, threadID uuid.UUID) error {
	return r.db.Where("user_id = ? AND thread_id = ?", userID, threadID).Delete(&models.Bookmark{}).Error
}

func (r *BookmarkRepository) DeleteByThreadID(threadID uuid.UUID) error {
	return r.db.Where("thread_id = ?", threadID).Delete(&models.Bookmark{}).Error
}

func (r *BookmarkRepository) FindThreadIDsByUserID(userID uuid.UUID) ([]uuid.UUID, error) {
	var threadIDs []uuid.UUID
	err := r.db.Model(&models.Bookmark{}).Where("user_id = ?", userID).Pluck("thread_id", &threadIDs).Error
	if err != nil {
		return nil, err
	}
	return threadIDs, nil
}

func (r *BookmarkRepository) CountByThreadID(threadID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&models.Bookmark{}).Where("thread_id = ?", threadID).Count(&count).Error
	return count, err
}

func (r *BookmarkRepository) HasUserBookmarkedThread(userID, threadID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.Model(&models.Bookmark{}).Where("user_id = ? AND thread_id = ?", userID, threadID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
