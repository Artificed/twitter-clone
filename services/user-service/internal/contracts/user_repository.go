package contracts

import "github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/models"

type UserRepository interface {
	GetUsers() ([]*models.User, error)
	FindUserById(id string) (*models.User, error)
	FindUserByUsername(username string) (*models.User, error)
	InsertUser(*models.User) (*models.User, error)
}
