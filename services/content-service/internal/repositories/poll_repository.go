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
	err := r.db.Preload("Options.Votes").First(&poll, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &poll, nil
}

func (r *PollRepository) FindByThreadID(threadID uuid.UUID) (*models.Poll, error) {
	var poll models.Poll
	err := r.db.Preload(clause.Associations).Where("thread_id = ?", threadID).First(&poll).Error
	if err != nil {
		return nil, err 
	}
	return &poll, nil
}

func (r *PollRepository) Update(poll *models.Poll) (*models.Poll, error) {
	err := r.db.Save(poll).Error
	return poll, err
}

func (r *PollRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Poll{}, "id = ?", id).Error
}

func (r *PollRepository) DeleteByThreadID(threadID uuid.UUID) error {
	var poll models.Poll
	err := r.db.Where("thread_id = ?", threadID).Select("id").First(&poll).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	return r.db.Delete(&models.Poll{}, "id = ?", poll.ID).Error
}
