package repositories

import (
	"errors"

	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PollRepository struct {
	db *gorm.DB
}

func NewPollRepository(db *gorm.DB) *PollRepository {
	return &PollRepository{db: db}
}

func (r *PollRepository) Create(poll *models.Poll) (*models.Poll, error) {
	err := r.db.Create(poll).Error
	return poll, err
}

func (r *PollRepository) FindByID(id uuid.UUID) (*models.Poll, error) {
	var poll models.Poll
	err := r.db.First(&poll, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &poll, nil
}

func (r *PollRepository) FindWithAssociations(id uuid.UUID) (*models.Poll, error) {
	var poll models.Poll
	// Preload Options and Votes within Options
	err := r.db.Preload("Options.Votes").First(&poll, "id = ?", id).Error
	// Alternative: Preload Options, then Votes separately if needed
	// err := r.db.Preload("Options").Preload("Votes").First(&poll, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &poll, nil
}

func (r *PollRepository) FindByThreadID(threadID uuid.UUID) (*models.Poll, error) {
	var poll models.Poll
	// Assuming a thread can only have one poll
	err := r.db.Preload(clause.Associations).Where("thread_id = ?", threadID).First(&poll).Error
	if err != nil {
		return nil, err // Could be gorm.ErrRecordNotFound
	}
	return &poll, nil
}

func (r *PollRepository) Update(poll *models.Poll) (*models.Poll, error) {
	err := r.db.Save(poll).Error
	return poll, err
}

func (r *PollRepository) Delete(id uuid.UUID) error {
	// Consider deleting associated options and votes as well, or use DB constraints
	return r.db.Delete(&models.Poll{}, "id = ?", id).Error
}

func (r *PollRepository) DeleteByThreadID(threadID uuid.UUID) error {
	// Find the poll associated with the thread first
	var poll models.Poll
	err := r.db.Where("thread_id = ?", threadID).Select("id").First(&poll).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// No poll associated with this thread, nothing to delete
			return nil
		}
		// Other error finding the poll
		return err
	}
	// If a poll exists, delete it (assuming cascade delete handles options/votes, or handle them explicitly before this)
	return r.db.Delete(&models.Poll{}, "id = ?", poll.ID).Error
}
