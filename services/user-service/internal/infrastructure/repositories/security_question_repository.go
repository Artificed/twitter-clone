package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	"gorm.io/gorm"
)

type securityQuestionRepository struct {
	db *gorm.DB
}

func NewSecurityQuestionRepository(db *gorm.DB) repositories.SecurityQuestionRepository {
	return &securityQuestionRepository{
		db: db,
	}
}

func (r *securityQuestionRepository) FindSecurityQuestionById(id string) (*models.SecurityQuestion, error) {
	var sq models.SecurityQuestion
	result := r.db.Where("id = ?", id).First(&sq)
	if result.Error != nil {
		return nil, result.Error
	}
	return &sq, nil
}

func (r *securityQuestionRepository) FindSecurityQuestionByUserId(userId string) (*models.SecurityQuestion, error) {
	var sq models.SecurityQuestion
	result := r.db.Where("user_id = ?", userId).First(&sq)
	if result.Error != nil {
		return nil, result.Error
	}
	return &sq, nil
}

func (r *securityQuestionRepository) CreateSecurityQuestion(securityQuestion *models.SecurityQuestion) (*models.SecurityQuestion, error) {
	result := r.db.Create(securityQuestion)
	if result.Error != nil {
		return nil, result.Error
	}
	return securityQuestion, nil
}
