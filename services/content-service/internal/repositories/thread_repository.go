package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ThreadRepository struct {
	db *gorm.DB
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
	err := r.db.First(&thread, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &thread, nil
}

func (r *ThreadRepository) FindWithAssociations(id uuid.UUID) (*models.Thread, error) {
	var thread models.Thread
	err := r.db.Preload(clause.Associations).First(&thread, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &thread, nil
}

func (r *ThreadRepository) FindByUserID(userID uuid.UUID, page, limit int) (*PaginatedResult[models.Thread], error) {
	var threads []models.Thread
	var total int64

	offset := (page - 1) * limit

	err := r.db.Model(&models.Thread{}).Where("user_id = ? AND parent_thread_id IS NULL", userID).Count(&total).Error
	if err != nil {
		return nil, err
	}

	err = r.db.Where("user_id = ? AND parent_thread_id IS NULL", userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&threads).Error

	result := &PaginatedResult[models.Thread]{
		Data:  threads,
		Total: total,
	}
	return result, err
}

func (r *ThreadRepository) FindReplies(parentThreadID uuid.UUID, page, limit int) (*PaginatedResult[models.Thread], error) {
	var replies []models.Thread
	var total int64

	offset := (page - 1) * limit

	err := r.db.Model(&models.Thread{}).Where("parent_thread_id = ?", parentThreadID).Count(&total).Error
	if err != nil {
		return nil, err
	}

	err = r.db.Where("parent_thread_id = ?", parentThreadID).
		Order("created_at ASC"). // Replies usually ordered oldest to newest
		Offset(offset).
		Limit(limit).
		Find(&replies).Error

	result := &PaginatedResult[models.Thread]{
		Data:  replies,
		Total: total,
	}
	return result, err
}

// FindAll retrieves all top-level threads with pagination.
// DEPRECATED: Use FindNonAdvertisementsSortedByNewest or FindAdvertisements for clearer intent.
func (r *ThreadRepository) FindAll(page, limit int) (*PaginatedResult[models.Thread], error) {
	var threads []models.Thread
	var total int64

	offset := (page - 1) * limit

	// This original FindAll implicitly fetched non-ads if is_advertisement defaults to false,
	// but it's better to be explicit.
	query := r.db.Model(&models.Thread{}).Where("parent_thread_id IS NULL AND is_advertisement = ?", false)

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

	query := r.db.Model(&models.Thread{}).Where("parent_thread_id IS NULL AND is_advertisement = ?", false)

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

func (r *ThreadRepository) FindAdvertisements(page, limit int) (*PaginatedResult[models.Thread], error) {
	var ads []models.Thread
	var total int64
	offset := (page - 1) * limit

	query := r.db.Model(&models.Thread{}).Where("is_advertisement = ?", true)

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
	err := r.db.Model(&models.Thread{}).Where("parent_thread_id IS NULL").Count(&count).Error
	return count, err
}

func (r *ThreadRepository) CountByUserID(userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&models.Thread{}).Where("user_id = ? AND parent_thread_id IS NULL", userID).Count(&count).Error
	return count, err
}

func (r *ThreadRepository) CountReplies(parentThreadID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&models.Thread{}).Where("parent_thread_id = ?", parentThreadID).Count(&count).Error
	return count, err
}
