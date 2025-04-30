package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PollOptionRepository struct {
	db *gorm.DB
}

func NewPollOptionRepository(db *gorm.DB) *PollOptionRepository {
	return &PollOptionRepository{db: db}
}

func (r *PollOptionRepository) Create(option *models.PollOption) (*models.PollOption, error) {
	err := r.db.Create(option).Error
	return option, err
}

func (r *PollOptionRepository) FindByID(id uuid.UUID) (*models.PollOption, error) {
	var option models.PollOption
	err := r.db.First(&option, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &option, nil
}

func (r *PollOptionRepository) FindByPollID(pollID uuid.UUID) ([]models.PollOption, error) {
	var options []models.PollOption
	err := r.db.Where("poll_id = ?", pollID).Find(&options).Error
	return options, err
}

func (r *PollOptionRepository) Update(option *models.PollOption) (*models.PollOption, error) {
	err := r.db.Save(option).Error
	return option, err
}

func (r *PollOptionRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.PollOption{}, "id = ?", id).Error
}

func (r *PollOptionRepository) DeleteByPollID(pollID uuid.UUID) error {
	return r.db.Where("poll_id = ?", pollID).Delete(&models.PollOption{}).Error
}
