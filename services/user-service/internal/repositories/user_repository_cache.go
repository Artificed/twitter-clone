package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/models"
	"github.com/redis/go-redis/v9"
)

type UserRepositoryCache struct {
	userRepository *UserRepository
	redis          *redis.Client
}

func NewUserRepositoryCache(userRepository *UserRepository, redis *redis.Client) *UserRepositoryCache {
	return &UserRepositoryCache{
		userRepository: userRepository,
		redis:          redis,
	}
}

func (c *UserRepositoryCache) FindUserByUsername(username string) (*models.User, error) {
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
