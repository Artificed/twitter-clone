package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"go.uber.org/zap"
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
	logger := logging.GetLogger()
	logger.Debug("userRepository.RegisterUser called", zap.Any("inputUser", user))
	result := r.db.Create(user)
	if result.Error != nil {
		logger.Error("userRepository.RegisterUser failed", zap.Error(result.Error))
		return nil, result.Error
	}
	logger.Debug("userRepository.RegisterUser succeeded", zap.Any("createdUser", user))
	return user, nil
}

func (r *userRepository) FindUserByUsername(username string) (*models.User, error) {
	var user *models.User

	result := r.db.Where("username = ?", username).First(&user)

	if result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

func (r *userRepository) FindUserById(id string) (*models.User, error) {
	var user *models.User

	result := r.db.Where("id = ?", id).First(&user)

	if result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

func (r *userRepository) FindUserByEmail(email string) (*models.User, error) {
	var user *models.User

	result := r.db.Where("email = ?", email).First(&user)

	if result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

func (r *userRepository) GetAllUsers() ([]*models.User, error) {
	var users []*models.User

	result := r.db.Find(&users)

	if result.Error != nil {
		return nil, result.Error
	}

	return users, nil
}

func (r *userRepository) UpdateUser(user *models.User) (*models.User, error) {
	logger := logging.GetLogger()
	logger.Debug("userRepository.UpdateUser called", zap.Any("inputUser", user))
	result := r.db.Save(user)
	if result.Error != nil {
		logger.Error("userRepository.UpdateUser failed", zap.Error(result.Error))
		return nil, result.Error
	}
	logger.Debug("userRepository.UpdateUser succeeded", zap.Any("updatedUser", user))
	return user, nil
}
