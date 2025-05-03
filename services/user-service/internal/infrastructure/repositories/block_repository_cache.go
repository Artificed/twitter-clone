package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type blockRepositoryCache struct {
	blockRepository repositories.BlockRepository
	redis           *redis.Client
	logger          *zap.Logger
}

func NewBlockRepositoryCache(blockRepository repositories.BlockRepository, redis *redis.Client) repositories.BlockRepository {
	return &blockRepositoryCache{
		blockRepository: blockRepository,
		redis:           redis,
		logger:          logging.GetLogger().Named("BlockRepositoryCache"),
	}
}

func blockStatusKey(blockerID, blockedUserID uuid.UUID) string {
	return fmt.Sprintf("block:status:%s:%s", blockerID, blockedUserID)
}

func blockedByUserKey(blockerID uuid.UUID) string {
	return fmt.Sprintf("block:blocked_by:%s", blockerID)
}

func blockersOfUserKey(blockedUserID uuid.UUID) string {
	return fmt.Sprintf("block:blockers_of:%s", blockedUserID)
}

func (c *blockRepositoryCache) BlockUser(blockerID, blockedUserID uuid.UUID) (*models.Block, error) {
	block, err := c.blockRepository.BlockUser(blockerID, blockedUserID)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	keysToInvalidate := []string{
		blockStatusKey(blockerID, blockedUserID),
		blockStatusKey(blockedUserID, blockerID), 
		blockedByUserKey(blockerID),
		blockersOfUserKey(blockedUserID),
	}
	deletedCount, err := c.redis.Del(ctx, keysToInvalidate...).Result()
	if err != nil {
		c.logger.Error("Failed to invalidate block cache on BlockUser", zap.Error(err), zap.Strings("keys", keysToInvalidate))
	} else {
		c.logger.Debug("Invalidated block cache on BlockUser", zap.Int64("deletedCount", deletedCount), zap.Strings("keys", keysToInvalidate))
	}

	return block, nil
}

func (c *blockRepositoryCache) UnblockUser(blockerID, blockedUserID uuid.UUID) error {
	err := c.blockRepository.UnblockUser(blockerID, blockedUserID)
	if err != nil {
		return err
	}

	ctx := context.Background()
	keysToInvalidate := []string{
		blockStatusKey(blockerID, blockedUserID),
		blockStatusKey(blockedUserID, blockerID),
		blockedByUserKey(blockerID),
		blockersOfUserKey(blockedUserID),
	}
	deletedCount, err := c.redis.Del(ctx, keysToInvalidate...).Result()
	if err != nil {
		c.logger.Error("Failed to invalidate block cache on UnblockUser", zap.Error(err), zap.Strings("keys", keysToInvalidate))
	} else {
		c.logger.Debug("Invalidated block cache on UnblockUser", zap.Int64("deletedCount", deletedCount), zap.Strings("keys", keysToInvalidate))
	}

	return nil
}

func (c *blockRepositoryCache) IsBlocking(blockerID, blockedUserID uuid.UUID) (bool, error) {
	ctx := context.Background()
	cacheKey := blockStatusKey(blockerID, blockedUserID)

	val, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		isBlocking, parseErr := strconv.ParseBool(val)
		if parseErr == nil {
			c.logger.Debug("Cache hit for IsBlocking", zap.String("key", cacheKey))
			return isBlocking, nil
		}
		c.logger.Warn("Failed to parse cached IsBlocking value", zap.String("key", cacheKey), zap.String("value", val), zap.Error(parseErr))
	}
	if err != redis.Nil {
		c.logger.Error("Redis error getting IsBlocking", zap.String("key", cacheKey), zap.Error(err))
	}

	c.logger.Debug("Cache miss for IsBlocking", zap.String("key", cacheKey))
	isBlocking, err := c.blockRepository.IsBlocking(blockerID, blockedUserID)
	if err != nil {
		return false, err
	}

	err = c.redis.Set(ctx, cacheKey, strconv.FormatBool(isBlocking), 1*time.Hour).Err()
	if err != nil {
		c.logger.Error("Failed to cache IsBlocking result", zap.String("key", cacheKey), zap.Error(err))
	}

	return isBlocking, nil
}

func (c *blockRepositoryCache) GetBlockedUserIDs(blockerID uuid.UUID) ([]uuid.UUID, error) {
	ctx := context.Background()
	cacheKey := blockedByUserKey(blockerID)

	val, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var ids []uuid.UUID
		if json.Unmarshal([]byte(val), &ids) == nil {
			c.logger.Debug("Cache hit for GetBlockedUserIDs", zap.String("key", cacheKey))
			return ids, nil
		}
		c.logger.Warn("Failed to unmarshal cached GetBlockedUserIDs", zap.String("key", cacheKey), zap.Error(err))
	}
	if err != redis.Nil {
		c.logger.Error("Redis error getting GetBlockedUserIDs", zap.String("key", cacheKey), zap.Error(err))
	}

	c.logger.Debug("Cache miss for GetBlockedUserIDs", zap.String("key", cacheKey))
	ids, err := c.blockRepository.GetBlockedUserIDs(blockerID)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(ids)
	if err != nil {
		c.logger.Error("Failed to marshal GetBlockedUserIDs for caching", zap.String("key", cacheKey), zap.Error(err))
	} else {
		err = c.redis.Set(ctx, cacheKey, data, 1*time.Hour).Err()
		if err != nil {
			c.logger.Error("Failed to cache GetBlockedUserIDs result", zap.String("key", cacheKey), zap.Error(err))
		}
	}

	return ids, nil
}

func (c *blockRepositoryCache) GetBlockerIDs(blockedUserID uuid.UUID) ([]uuid.UUID, error) {
	ctx := context.Background()
	cacheKey := blockersOfUserKey(blockedUserID)

	val, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var ids []uuid.UUID
		if json.Unmarshal([]byte(val), &ids) == nil {
			c.logger.Debug("Cache hit for GetBlockerIDs", zap.String("key", cacheKey))
			return ids, nil
		}
		c.logger.Warn("Failed to unmarshal cached GetBlockerIDs", zap.String("key", cacheKey), zap.Error(err))
	}
	if err != redis.Nil {
		c.logger.Error("Redis error getting GetBlockerIDs", zap.String("key", cacheKey), zap.Error(err))
	}

	c.logger.Debug("Cache miss for GetBlockerIDs", zap.String("key", cacheKey))
	ids, err := c.blockRepository.GetBlockerIDs(blockedUserID)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(ids)
	if err != nil {
		c.logger.Error("Failed to marshal GetBlockerIDs for caching", zap.String("key", cacheKey), zap.Error(err))
	} else {
		err = c.redis.Set(ctx, cacheKey, data, 1*time.Hour).Err()
		if err != nil {
			c.logger.Error("Failed to cache GetBlockerIDs result", zap.String("key", cacheKey), zap.Error(err))
		}
	}

	return ids, nil
}
