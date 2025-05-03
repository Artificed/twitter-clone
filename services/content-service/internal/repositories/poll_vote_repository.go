package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IPollVoteRepository interface {
	Create(vote *models.PollVote) (*models.PollVote, error)
	FindByID(id uuid.UUID) (*models.PollVote, error)
	FindByPollID(pollID uuid.UUID) ([]models.PollVote, error)
	FindByUserID(userID uuid.UUID) ([]models.PollVote, error)
	FindByUserAndPoll(userID, pollID uuid.UUID) (*models.PollVote, error)
	Delete(id uuid.UUID) error
	DeleteByUserAndPoll(userID, pollID uuid.UUID) error
	CountByOptionID(optionID uuid.UUID) (int64, error)
	CountByPollID(pollID uuid.UUID) (int64, error)
	DeleteByPollID(pollID uuid.UUID) error
}

type PollVoteRepository struct {
	db *gorm.DB
}

func NewPollVoteRepository(db *gorm.DB) IPollVoteRepository {
	return &PollVoteRepository{db: db}
}

func (r *PollVoteRepository) Create(vote *models.PollVote) (*models.PollVote, error) {
	err := r.db.Create(vote).Error
	return vote, err
}

func (r *PollVoteRepository) FindByID(id uuid.UUID) (*models.PollVote, error) {
	var vote models.PollVote
	err := r.db.First(&vote, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &vote, nil
}

func (r *PollVoteRepository) FindByPollID(pollID uuid.UUID) ([]models.PollVote, error) {
	var votes []models.PollVote
	err := r.db.Where("poll_id = ?", pollID).Find(&votes).Error
	return votes, err
}

func (r *PollVoteRepository) FindByUserID(userID uuid.UUID) ([]models.PollVote, error) {
	var votes []models.PollVote
	err := r.db.Where("user_id = ?", userID).Find(&votes).Error
	return votes, err
}

func (r *PollVoteRepository) FindByUserAndPoll(userID, pollID uuid.UUID) (*models.PollVote, error) {
	var vote models.PollVote
	err := r.db.Where("user_id = ? AND poll_id = ?", userID, pollID).First(&vote).Error
	if err != nil {
		return nil, err // Could be gorm.ErrRecordNotFound
	}
	return &vote, nil
}

func (r *PollVoteRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.PollVote{}, "id = ?", id).Error
}

func (r *PollVoteRepository) DeleteByUserAndPoll(userID, pollID uuid.UUID) error {
	return r.db.Where("user_id = ? AND poll_id = ?", userID, pollID).Delete(&models.PollVote{}).Error
}

func (r *PollVoteRepository) CountByOptionID(optionID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&models.PollVote{}).Where("option_id = ?", optionID).Count(&count).Error
	return count, err
}

func (r *PollVoteRepository) CountByPollID(pollID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&models.PollVote{}).Where("poll_id = ?", pollID).Count(&count).Error
	return count, err
}

func (r *PollVoteRepository) DeleteByPollID(pollID uuid.UUID) error {
	return r.db.Where("poll_id = ?", pollID).Delete(&models.PollVote{}).Error
}
