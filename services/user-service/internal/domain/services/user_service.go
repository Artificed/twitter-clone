package services

import "github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"

type UserService interface {
	FindUserByUsername(username string) (*models.User, error)
}
