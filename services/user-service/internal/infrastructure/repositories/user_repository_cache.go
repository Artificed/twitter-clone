package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	"github.com/redis/go-redis/v9"
)

type userRepositoryCache struct {
	userRepository repositories.UserRepository
	redis          *redis.Client
}

func NewUserRepositoryCache(userRepository *repositories.UserRepository, redis *redis.Client) repositories.UserRepository {
	return &userRepositoryCache{
		userRepository: *userRepository,
		redis:          redis,
	}
}

func (c *userRepositoryCache) RegisterUser(user *models.User) (*models.User, error) {
	createdUser, err := c.userRepository.RegisterUser(user)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	cacheKey := fmt.Sprintf("user:id:%s", createdUser.ID)
	data, _ := json.Marshal(createdUser)
	c.redis.Set(ctx, cacheKey, data, 24*time.Hour)

	return createdUser, nil
}

func (c *userRepositoryCache) FindUserByUsername(username string) (*models.User, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("user:username:%s", username)

	value, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var user models.User
		if json.Unmarshal([]byte(value), &user) == nil {
			return &user, nil
		}
	}

	user, err := c.userRepository.FindUserByUsername(username)
	if err != nil {
		return nil, err
	}

	data, _ := json.Marshal(user)
	c.redis.Set(ctx, cacheKey, data, 24*time.Hour)
	return user, nil
}

func (c *userRepositoryCache) FindUserById(id string) (*models.User, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("user:id:%s", id)

	value, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var user models.User
		if json.Unmarshal([]byte(value), &user) == nil {
			return &user, nil
		}
	}

	user, err := c.userRepository.FindUserById(id)
	if err != nil {
		return nil, err
	}

	data, _ := json.Marshal(user)
	c.redis.Set(ctx, cacheKey, data, 24*time.Hour)
	return user, nil
}

func (c *userRepositoryCache) FindUserByEmail(email string) (*models.User, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("user:email:%s", email)

	value, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var user models.User
		if json.Unmarshal([]byte(value), &user) == nil {
			return &user, nil
		}
	}

	user, err := c.userRepository.FindUserByEmail(email)
	if err != nil {
		return nil, err
	}

	data, _ := json.Marshal(user)
	c.redis.Set(ctx, cacheKey, data, 24*time.Hour)
	return user, nil
}

func (c *userRepositoryCache) GetAllUsers() ([] *models.User, error) {
	return c.userRepository.GetAllUsers()
}