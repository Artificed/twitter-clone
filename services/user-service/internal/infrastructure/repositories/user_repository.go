package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repositories.UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) RegisterUser(user *models.User) (*models.User, error) {
    result := r.db.Create(user)
    if result.Error != nil {
        return nil, result.Error
    }
    return user, nil
}

// func (r *userRepository) GetUsers() ([]*models.User, error) {
// 	var users []*models.User
//
// 	result := r.db.Find(&users)
//
// 	if result.Error != nil {
// 		return nil, result.Error
// 	}
//
// 	return users, nil
// }

// func (r *userRepository) FindUserById(id string) (*models.User, error) {
// 	var user *models.User
//
// 	result := r.db.Where("id = ?", id).First(&user)
//
// 	if result.Error != nil {
// 		return nil, result.Error
// 	}
//
// 	return user, nil
// }

func (r *userRepository) FindUserByUsername(username string) (*models.User, error) {
	var user *models.User

	result := r.db.Where("username = ?", username).First(&user)

	if result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

// func (r *userRepository) InsertUser(user *models.User) (*models.User, error) {
// 	result := r.db.Create(user)
//
// 	if result.Error != nil {
// 		return nil, result.Error
// 	}
//
// 	return user, nil
// }
