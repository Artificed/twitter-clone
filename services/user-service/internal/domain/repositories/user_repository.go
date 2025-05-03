package repositories

import "github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"

type UserRepository interface {
	FindUserByUsername(username string) (*models.User, error)
	FindUserById(id string) (*models.User, error)
	FindUserByEmail(email string) (*models.User, error)
	RegisterUser(user *models.User) (*models.User, error)
	UpdateUser(user *models.User) (*models.User, error)
	GetAllUsers() ([]*models.User, error)
}
