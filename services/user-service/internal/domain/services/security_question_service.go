package services

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
)

type SecurityQuestionService interface {
	CreateSecurityQuestion(userID string, question string, answer string) (string, error)
	GetSecurityQuestionByUserID(userID string) (*models.SecurityQuestion, error)
}
