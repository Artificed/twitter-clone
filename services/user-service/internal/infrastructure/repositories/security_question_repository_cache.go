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

type securityQuestionRepositoryCache struct {
	securityQuestionRepository repositories.SecurityQuestionRepository
	redis                      *redis.Client
}

func NewSecurityQuestionRepositoryCache(securityQuestionRepository *repositories.SecurityQuestionRepository, redis *redis.Client) repositories.SecurityQuestionRepository {
	return &securityQuestionRepositoryCache{
		securityQuestionRepository: *securityQuestionRepository,
		redis:                      redis,
	}
}

func (c *securityQuestionRepositoryCache) FindSecurityQuestionById(id string) (*models.SecurityQuestion, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("securityquestion:id:%s", id)

	value, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var sq models.SecurityQuestion
		if json.Unmarshal([]byte(value), &sq) == nil {
			return &sq, nil
		}
	}

	sq, err := c.securityQuestionRepository.FindSecurityQuestionById(id)
	if err != nil {
		return nil, err
	}

	data, _ := json.Marshal(sq)
	c.redis.Set(ctx, cacheKey, data, 24*time.Hour)
	return sq, nil
}

func (c *securityQuestionRepositoryCache) FindSecurityQuestionByUserId(userId string) (*models.SecurityQuestion, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("securityquestion:user_id:%s", userId)

	value, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var sq models.SecurityQuestion
		if json.Unmarshal([]byte(value), &sq) == nil {
			return &sq, nil
		}
	}

	sq, err := c.securityQuestionRepository.FindSecurityQuestionByUserId(userId)
	if err != nil {
		return nil, err
	}

	data, _ := json.Marshal(sq)
	c.redis.Set(ctx, cacheKey, data, 24*time.Hour)
	return sq, nil
}

func (c *securityQuestionRepositoryCache) CreateSecurityQuestion(securityQuestion *models.SecurityQuestion) (*models.SecurityQuestion, error) {
	createdSQ, err := c.securityQuestionRepository.CreateSecurityQuestion(securityQuestion)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	cacheKey := fmt.Sprintf("securityquestion:id:%s", createdSQ.ID)
	data, _ := json.Marshal(createdSQ)
	c.redis.Set(ctx, cacheKey, data, 24*time.Hour)

	// Optionally also cache by user_id for fast retrieval
	userCacheKey := fmt.Sprintf("securityquestion:user_id:%s", createdSQ.UserID)
	c.redis.Set(ctx, userCacheKey, data, 24*time.Hour)

	return createdSQ, nil
}
