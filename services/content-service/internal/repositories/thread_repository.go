package repositories

import (
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ThreadRepository struct {
	db *gorm.DB
}

func (r *ThreadRepository) DB() *gorm.DB {
	return r.db
}

func NewThreadRepository(db *gorm.DB) *ThreadRepository {
	return &ThreadRepository{db: db}
}

func (r *ThreadRepository) Create(thread *models.Thread) (*models.Thread, error) {
	err := r.db.Create(thread).Error
	return thread, err
}

func (r *ThreadRepository) FindByID(id uuid.UUID) (*models.Thread, error) {
	var thread models.Thread
	err := r.db.Where("id = ?", id).
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now()).
		First(&thread).Error
	if err != nil {
		return nil, err
	}
	return &thread, nil
}

func (r *ThreadRepository) FindWithAssociations(id uuid.UUID) (*models.Thread, error) {
	var thread models.Thread
	err := r.db.Preload(clause.Associations).
		Where("id = ?", id).
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now()).
		First(&thread).Error
	if err != nil {
		return nil, err
	}
	return &thread, nil
}

func (r *ThreadRepository) FindByUserID(userID uuid.UUID, page, limit int) (*PaginatedResult[models.Thread], error) {
	var threads []models.Thread
	var total int64

	offset := (page - 1) * limit

	query := r.db.Model(&models.Thread{}).
		Where("user_id = ? AND parent_thread_id IS NULL", userID).
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now())

	err := query.Count(&total).Error
	if err != nil {
		return nil, err
	}

	err = query.Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&threads).Error
	if err != nil {
		return nil, err
	}

	result := &PaginatedResult[models.Thread]{
		Data:  threads,
		Total: total,
	}
	return result, nil
}

func (r *ThreadRepository) FindReplies(parentThreadID uuid.UUID, page, limit int) (*PaginatedResult[models.Thread], error) {
	var replies []models.Thread
	var total int64

	offset := (page - 1) * limit

	query := r.db.Model(&models.Thread{}).
		Where("parent_thread_id = ?", parentThreadID).
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now())

	err := query.Count(&total).Error
	if err != nil {
		return nil, err
	}

	err = query.Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&replies).Error
	if err != nil {
		return nil, err
	}

	result := &PaginatedResult[models.Thread]{
		Data:  replies,
		Total: total,
	}
	return result, nil
}

func (r *ThreadRepository) FindAll(page, limit int) (*PaginatedResult[models.Thread], error) {
	var threads []models.Thread
	var total int64

	offset := (page - 1) * limit

	query := r.db.Model(&models.Thread{}).
		Where("parent_thread_id IS NULL AND is_advertisement = ?", false).
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now())

	err := query.Count(&total).Error
	if err != nil {
		return nil, err
	}

	err = query.Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&threads).Error

	result := &PaginatedResult[models.Thread]{
		Data:  threads,
		Total: total,
	}
	return result, err
}

func (r *ThreadRepository) FindNonAdvertisementsSortedByNewest(offset, limit int) (*PaginatedResult[models.Thread], error) {
	var threads []models.Thread
	var total int64

	query := r.db.Model(&models.Thread{}).
		Where("parent_thread_id IS NULL AND is_advertisement = ?", false).
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now())

	err := query.Count(&total).Error
	if err != nil {
		return nil, err
	}

	err = query.Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&threads).Error

	result := &PaginatedResult[models.Thread]{
		Data:  threads,
		Total: total,
	}
	return result, err
}

func (r *ThreadRepository) FindAllByUserID(userID uuid.UUID) ([]models.Thread, error) {
	var threads []models.Thread
	err := r.db.Model(&models.Thread{}).
		Where("user_id = ? AND parent_thread_id IS NULL", userID).
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now()).
		Order("created_at DESC").
		Find(&threads).Error
	if err != nil {
		return nil, err
	}
	return threads, nil
}

// FindAllRepliesByUserID retrieves all replies (threads with a parent) created by a specific user.
func (r *ThreadRepository) FindAllRepliesByUserID(userID uuid.UUID) ([]models.Thread, error) {
	var replies []models.Thread
	err := r.db.Model(&models.Thread{}).
		Where("user_id = ? AND parent_thread_id IS NOT NULL", userID).
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now()).
		Order("created_at DESC").
		Find(&replies).Error
	if err != nil {
		return nil, err
	}
	return replies, nil
}

func (r *ThreadRepository) FindAllByIDs(threadIDs []uuid.UUID) ([]models.Thread, error) {
	var threads []models.Thread
	if len(threadIDs) == 0 {
		return threads, nil
	}
	err := r.db.Model(&models.Thread{}).
		Where("id IN ?", threadIDs).
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now()).
		Order("created_at DESC").
		Find(&threads).Error
	if err != nil {
		return nil, err
	}
	return threads, nil
}

func (r *ThreadRepository) FindAdvertisements(page, limit int) (*PaginatedResult[models.Thread], error) {
	var ads []models.Thread
	var total int64
	offset := (page - 1) * limit

	query := r.db.Model(&models.Thread{}).
		Where("is_advertisement = ?", true).
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now())

	err := query.Count(&total).Error
	if err != nil {
		return nil, err
	}

	err = query.Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&ads).Error

	result := &PaginatedResult[models.Thread]{
		Data:  ads,
		Total: total,
	}
	return result, err
}

func (r *ThreadRepository) Update(thread *models.Thread) (*models.Thread, error) {
	err := r.db.Save(thread).Error
	return thread, err
}

func (r *ThreadRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Thread{}, "id = ?", id).Error
}

func (r *ThreadRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&models.Thread{}).
		Where("parent_thread_id IS NULL").
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now()).
		Count(&count).Error
	return count, err
}

func (r *ThreadRepository) CountByUserID(userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&models.Thread{}).
		Where("user_id = ? AND parent_thread_id IS NULL", userID).
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now()).
		Count(&count).Error
	return count, err
}

func (r *ThreadRepository) CountReplies(parentThreadID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&models.Thread{}).
		Where("parent_thread_id = ?", parentThreadID).
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now()).
		Count(&count).Error
	return count, err
}

func (r *ThreadRepository) HasUserRepliedToThread(userID, parentThreadID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.Model(&models.Thread{}).
		Where("user_id = ? AND parent_thread_id = ?", userID, parentThreadID).
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now()).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// Add this method
func (r *ThreadRepository) DeleteRepliesByParentID(parentThreadID uuid.UUID) error {
	// This will delete all threads that have the specified parentThreadID
	// Note: This does not handle nested replies recursively. If replies can have replies,
	// a more complex recursive deletion or a different strategy might be needed.
	return r.db.Where("parent_thread_id = ?", parentThreadID).Delete(&models.Thread{}).Error
}

// FindThreadsWithMediaByUserID retrieves a list of media items associated with a user's top-level threads.
func (r *ThreadRepository) FindThreadsWithMediaByUserID(userID uuid.UUID) ([]dto.UserThreadMediaDTO, error) {
	var results []dto.UserThreadMediaDTO

	err := r.db.Table("threads").
		Select("threads.id as thread_id, threads.user_id, thread_media.media_type, thread_media.media_url").
		Joins("inner join thread_media on thread_media.thread_id = threads.id").
		Where("threads.user_id = ?", userID).
		Where("threads.parent_thread_id IS NULL"). // Ensure it's a top-level thread, not a reply
		Where("threads.scheduled_post_time IS NULL OR threads.scheduled_post_time <= ?", time.Now()).
		Order("threads.created_at DESC, thread_media.id"). // Order by thread creation then media ID
		Scan(&results).Error

	if err != nil {
		return nil, err
	}
	return results, nil
}

func (r *ThreadRepository) FindByCommunityID(communityID uuid.UUID) ([]models.Thread, error) {
	var threads []models.Thread
	err := r.db.Model(&models.Thread{}).
		Where("parent_thread_id IS NULL").
		Where("community_id = ?", communityID).
		Where("scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now()).
		Order("created_at DESC").
		Find(&threads).Error
	if err != nil {
		return nil, err
	}
	return threads, nil
}

func (r *ThreadRepository) FindThreadsByCommunityIDSortedByLikes(communityID uuid.UUID) ([]models.Thread, error) {
	var threads []models.Thread

	err := r.db.Model(&models.Thread{}).
		Select("threads.*, COUNT(likes.id) as like_count").  
		Joins("LEFT JOIN likes ON likes.thread_id = threads.id").
		Where("threads.community_id = ?", communityID).
		Where("threads.parent_thread_id IS NULL").
		Where("threads.scheduled_post_time IS NULL OR scheduled_post_time <= ?", time.Now()).
		Group("threads.id").  
		Order("like_count DESC"). 
		Find(&threads).Error

	if err != nil {
		return nil, err
	}

	return threads, nil
}
