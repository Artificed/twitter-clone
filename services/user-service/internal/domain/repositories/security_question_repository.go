package repositories

import "github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"

type SecurityQuestionRepository interface {
	FindSecurityQuestionById(id string) (*models.SecurityQuestion, error)
	FindSecurityQuestionByUserId(id string) (*models.SecurityQuestion, error)
	CreateSecurityQuestion(securityquestion *models.SecurityQuestion) (*models.SecurityQuestion, error)
}
