package services

import (
	"errors"
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type SecurityQuestionService struct {
	securityquestionRepository repositories.SecurityQuestionRepository
}

func NewSecurityQuestionService(securityquestionRepository repositories.SecurityQuestionRepository) services.SecurityQuestionService {
	return &SecurityQuestionService{
		securityquestionRepository: securityquestionRepository,
	}
}

func (s *SecurityQuestionService) CreateSecurityQuestion(userID string, question string, answer string) (string, error) {
	if userID == "" || question == "" || answer == "" {
		return "", status.Errorf(codes.InvalidArgument, "missing required fields")
	}

	log.Println("Creating a security question!")

	securityQuestion := &models.SecurityQuestion{
		UserID:   userID,
		Question: question,
		Answer:   answer,
	}

	securityQuestion, err := s.securityquestionRepository.CreateSecurityQuestion(securityQuestion)
	if err != nil {
		return "", status.Errorf(codes.Internal, "Failed to create securityquestion due to an internal error")
	}

	return securityQuestion.ID, nil
}

func (s *SecurityQuestionService) GetSecurityQuestionByUserID(userID string) (*models.SecurityQuestion, error) {
	if userID == "" {
		return nil, status.Errorf(codes.InvalidArgument, "UserID cannot be empty")
	}

	securityquestion, err := s.securityquestionRepository.FindSecurityQuestionByUserId(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "SecurityQuestion for user %s not found", userID)
		}
		return nil, status.Errorf(codes.Internal, "Failed to retrieve securityquestion due to an internal error")
	}

	return securityquestion, nil
}
