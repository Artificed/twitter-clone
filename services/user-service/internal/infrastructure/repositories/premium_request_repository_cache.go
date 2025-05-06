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

type premiumRequestRepositoryCache struct {
	premiumRequestRepository repositories.PremiumRequestRepository
	redis                    *redis.Client
	logger                   *zap.Logger
}

func NewPremiumRequestRepositoryCache(premiumRequestRepository repositories.PremiumRequestRepository, redis *redis.Client) repositories.PremiumRequestRepository {
	return &premiumRequestRepositoryCache{
		premiumRequestRepository: premiumRequestRepository,
		redis:                    redis,
		logger:                   logging.GetLogger().Named("PremiumRequestRepositoryCache"),
	}
}

func premiumRequestCacheKeyByID(id uuid.UUID) string {
	return fmt.Sprintf("premium_request:id:%s", id.String())
}

func premiumRequestCacheKeyByUserID(userID uuid.UUID) string {
	return fmt.Sprintf("premium_request:user_id:%s", userID.String())
}

func premiumRequestCacheKeyByStatus(status models.PremiumRequestStatus) string {
	return fmt.Sprintf("premium_request:status:%s", status)
}

func premiumRequestCacheKeyAll(offset, limit int) string {
	return fmt.Sprintf("premium_request:all:offset%d:limit%d", offset, limit)
}

func premiumRequestCacheKeyAllCount() string {
	return "premium_request:all:count"
}

func (c *premiumRequestRepositoryCache) invalidatePremiumRequestCaches(ctx context.Context, premiumRequest *models.PremiumRequest) {
	keysToInvalidate := []string{
		premiumRequestCacheKeyByID(premiumRequest.ID),
		premiumRequestCacheKeyByUserID(premiumRequest.UserID),
		premiumRequestCacheKeyByStatus(premiumRequest.Status),
		premiumRequestCacheKeyAllCount(),
	}

	// Invalidate paginated list caches - this is a simplification.
	// A more robust solution might involve SCAN and DEL for patterns like "premium_request:all:offset*"
	// or maintaining a set of all active pagination keys.
	// For now, we'll clear a few common pagination scenarios or rely on TTL.
	for i := 0; i < 5; i++ { // Example: invalidate first 5 pages with common limits
		keysToInvalidate = append(keysToInvalidate, premiumRequestCacheKeyAll(i*10, 10))
	}

	delCmd := c.redis.Del(ctx, keysToInvalidate...)
	if err := delCmd.Err(); err != nil {
		c.logger.Error("Failed to invalidate premium request cache", zap.Error(err), zap.Strings("keys", keysToInvalidate))
	} else {
		c.logger.Debug("Invalidated premium request cache", zap.Int64("deletedCount", delCmd.Val()), zap.Strings("keys", keysToInvalidate))
	}
}

func (c *premiumRequestRepositoryCache) CreatePremiumRequest(premiumRequest *models.PremiumRequest) (*models.PremiumRequest, error) {
	createdPremiumRequest, err := c.premiumRequestRepository.CreatePremiumRequest(premiumRequest)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	c.invalidatePremiumRequestCaches(ctx, createdPremiumRequest)

	return createdPremiumRequest, nil
}

func (c *premiumRequestRepositoryCache) FindPremiumRequestByID(id uuid.UUID) (*models.PremiumRequest, error) {
	ctx := context.Background()
	cacheKey := premiumRequestCacheKeyByID(id)

	val, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var premiumRequest models.PremiumRequest
		if json.Unmarshal([]byte(val), &premiumRequest) == nil {
			c.logger.Debug("Cache hit for FindPremiumRequestByID", zap.String("key", cacheKey))
			return &premiumRequest, nil
		}
		c.logger.Warn("Failed to unmarshal cached premium request for ID", zap.String("key", cacheKey), zap.Error(err))
	}
	if err != redis.Nil {
		c.logger.Error("Redis error getting premium request by ID", zap.String("key", cacheKey), zap.Error(err))
	}

	c.logger.Debug("Cache miss for FindPremiumRequestByID", zap.String("key", cacheKey))
	premiumRequest, err := c.premiumRequestRepository.FindPremiumRequestByID(id)
	if err != nil {
		return nil, err
	}

	data, marshalErr := json.Marshal(premiumRequest)
	if marshalErr != nil {
		c.logger.Error("Failed to marshal premium request for caching", zap.String("key", cacheKey), zap.Error(marshalErr))
	} else {
		setErr := c.redis.Set(ctx, cacheKey, data, 1*time.Hour).Err()
		if setErr != nil {
			c.logger.Error("Failed to cache premium request by ID", zap.String("key", cacheKey), zap.Error(setErr))
		}
	}

	return premiumRequest, nil
}

func (c *premiumRequestRepositoryCache) FindPremiumRequestsByUserID(userID uuid.UUID) ([]*models.PremiumRequest, error) {
	ctx := context.Background()
	cacheKey := premiumRequestCacheKeyByUserID(userID)

	val, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var premiumRequests []*models.PremiumRequest
		if json.Unmarshal([]byte(val), &premiumRequests) == nil {
			c.logger.Debug("Cache hit for FindPremiumRequestsByUserID", zap.String("key", cacheKey))
			return premiumRequests, nil
		}
		c.logger.Warn("Failed to unmarshal cached premium requests for user ID", zap.String("key", cacheKey), zap.Error(err))
	}
	if err != redis.Nil {
		c.logger.Error("Redis error getting premium requests by user ID", zap.String("key", cacheKey), zap.Error(err))
	}

	c.logger.Debug("Cache miss for FindPremiumRequestsByUserID", zap.String("key", cacheKey))
	premiumRequests, err := c.premiumRequestRepository.FindPremiumRequestsByUserID(userID)
	if err != nil {
		return nil, err
	}

	data, marshalErr := json.Marshal(premiumRequests)
	if marshalErr != nil {
		c.logger.Error("Failed to marshal premium requests for caching", zap.String("key", cacheKey), zap.Error(marshalErr))
	} else {
		setErr := c.redis.Set(ctx, cacheKey, data, 30*time.Minute).Err()
		if setErr != nil {
			c.logger.Error("Failed to cache premium requests by user ID", zap.String("key", cacheKey), zap.Error(setErr))
		}
	}

	return premiumRequests, nil
}

func (c *premiumRequestRepositoryCache) FindPremiumRequestsByStatus(status models.PremiumRequestStatus) ([]*models.PremiumRequest, error) {
	ctx := context.Background()
	cacheKey := premiumRequestCacheKeyByStatus(status)

	val, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var premiumRequests []*models.PremiumRequest
		if json.Unmarshal([]byte(val), &premiumRequests) == nil {
			c.logger.Debug("Cache hit for FindPremiumRequestsByStatus", zap.String("key", cacheKey))
			return premiumRequests, nil
		}
		c.logger.Warn("Failed to unmarshal cached premium requests for status", zap.String("key", cacheKey), zap.Error(err))
	}
	if err != redis.Nil {
		c.logger.Error("Redis error getting premium requests by status", zap.String("key", cacheKey), zap.Error(err))
	}

	c.logger.Debug("Cache miss for FindPremiumRequestsByStatus", zap.String("key", cacheKey))
	premiumRequests, err := c.premiumRequestRepository.FindPremiumRequestsByStatus(status)
	if err != nil {
		return nil, err
	}

	data, marshalErr := json.Marshal(premiumRequests)
	if marshalErr != nil {
		c.logger.Error("Failed to marshal premium requests for caching", zap.String("key", cacheKey), zap.Error(marshalErr))
	} else {
		setErr := c.redis.Set(ctx, cacheKey, data, 15*time.Minute).Err()
		if setErr != nil {
			c.logger.Error("Failed to cache premium requests by status", zap.String("key", cacheKey), zap.Error(setErr))
		}
	}

	return premiumRequests, nil
}

func (c *premiumRequestRepositoryCache) UpdatePremiumRequestStatus(id uuid.UUID, status models.PremiumRequestStatus, approvedAt *time.Time) error {
	premiumRequest, findErr := c.premiumRequestRepository.FindPremiumRequestByID(id) // Use non-cached to get pre-update state
	if findErr != nil {
		c.logger.Error("Failed to find premium request before status update for cache invalidation", zap.String("premiumRequestID", id.String()), zap.Error(findErr))
	}

	err := c.premiumRequestRepository.UpdatePremiumRequestStatus(id, status, approvedAt)
	if err != nil {
		return err
	}

	ctx := context.Background()
	if premiumRequest != nil {
		oldStatusKey := premiumRequestCacheKeyByStatus(premiumRequest.Status)
		c.redis.Del(ctx, oldStatusKey)
		premiumRequest.Status = status // Update for full invalidation
		c.invalidatePremiumRequestCaches(ctx, premiumRequest)
	} else {
		// Broad invalidation if prior state unknown
		keysPattern := "premium_request:*"
		iter := c.redis.Scan(ctx, 0, keysPattern, 0).Iterator()
		keysToDelete := []string{}
		for iter.Next(ctx) {
			keysToDelete = append(keysToDelete, iter.Val())
		}
		if err := iter.Err(); err != nil {
			c.logger.Error("Error scanning premium request keys for invalidation", zap.Error(err))
		} else if len(keysToDelete) > 0 {
			delCmd := c.redis.Del(ctx, keysToDelete...)
			if delErr := delCmd.Err(); delErr != nil {
				c.logger.Error("Failed broad premium request cache invalidation", zap.Error(delErr))
			} else {
				c.logger.Debug("Performed broad premium request cache invalidation", zap.Int64("deletedCount", delCmd.Val()))
			}
		}
	}

	return nil
}

func (c *premiumRequestRepositoryCache) GetAllPremiumRequests(offset, limit int) ([]*models.PremiumRequest, int64, error) {
	ctx := context.Background()
	listCacheKey := premiumRequestCacheKeyAll(offset, limit)
	countCacheKey := premiumRequestCacheKeyAllCount()

	var premiumRequests []*models.PremiumRequest

	listVal, listErr := c.redis.Get(ctx, listCacheKey).Result()
	if listErr == nil {
		if json.Unmarshal([]byte(listVal), &premiumRequests) == nil {
			c.logger.Debug("Cache hit for GetAllPremiumRequests list", zap.String("key", listCacheKey))
			countVal, countErr := c.redis.Get(ctx, countCacheKey).Result()
			if countErr == nil {
				if parsedCount, parseErr := strconv.ParseInt(countVal, 10, 64); parseErr == nil {
					c.logger.Debug("Cache hit for GetAllPremiumRequests count", zap.String("key", countCacheKey))
					return premiumRequests, parsedCount, nil
				}
				c.logger.Warn("Failed to parse cached premium request count", zap.String("key", countCacheKey), zap.String("value", countVal))
			}
		} else {
			c.logger.Warn("Failed to unmarshal cached premium requests list", zap.String("key", listCacheKey), zap.Error(listErr))
			premiumRequests = nil
		}
	}
	if listErr != redis.Nil {
		c.logger.Error("Redis error getting premium requests list", zap.String("key", listCacheKey), zap.Error(listErr))
	}

	c.logger.Debug("Cache miss or partial hit for GetAllPremiumRequests", zap.String("listKey", listCacheKey), zap.String("countKey", countCacheKey))
	dbPremiumRequests, dbCount, err := c.premiumRequestRepository.GetAllPremiumRequests(offset, limit)
	if err != nil {
		return nil, 0, err
	}

	listData, listMarshalErr := json.Marshal(dbPremiumRequests)
	if listMarshalErr != nil {
		c.logger.Error("Failed to marshal premium requests list for caching", zap.String("key", listCacheKey), zap.Error(listMarshalErr))
	} else {
		listSetErr := c.redis.Set(ctx, listCacheKey, listData, 5*time.Minute).Err()
		if listSetErr != nil {
			c.logger.Error("Failed to cache premium requests list", zap.String("key", listCacheKey), zap.Error(listSetErr))
		}
	}

	countSetErr := c.redis.Set(ctx, countCacheKey, strconv.FormatInt(dbCount, 10), 5*time.Minute).Err()
	if countSetErr != nil {
		c.logger.Error("Failed to cache premium requests count", zap.String("key", countCacheKey), zap.Error(countSetErr))
	}

	return dbPremiumRequests, dbCount, nil
}
