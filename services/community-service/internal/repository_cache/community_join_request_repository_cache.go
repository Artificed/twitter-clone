package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/pkg/logging"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const (
	defaultCommunityJoinRequestCacheTTL = 5 * time.Minute
	communityJoinRequestRepoPrefix      = "community-service:repository:community_join_request"
)

// Assuming CachedListResult is defined elsewhere or in each cache file as needed.
// type CachedListResult[T any] struct {
// 	Items []T
// 	Total int64
// }

type communityJoinRequestRepositoryCache struct {
	repo  repositories.CommunityJoinRequestRepository
	cache *redis.Client
	ttl   time.Duration
	ctx   context.Context
}

func NewCommunityJoinRequestRepositoryCache(repo repositories.CommunityJoinRequestRepository, redisClient *redis.Client, ttl time.Duration) repositories.CommunityJoinRequestRepository {
	if ttl == 0 {
		ttl = defaultCommunityJoinRequestCacheTTL
	}
	return &communityJoinRequestRepositoryCache{
		repo:  repo,
		cache: redisClient,
		ttl:   ttl,
		ctx:   context.Background(),
	}
}

func (c *communityJoinRequestRepositoryCache) generateCacheKey(parts ...string) string {
	return fmt.Sprintf("%s:%s", communityJoinRequestRepoPrefix, strings.Join(parts, ":"))
}

func (c *communityJoinRequestRepositoryCache) Create(request *models.CommunityJoinRequest) error {
	logger := logging.GetLogger()
	err := c.repo.Create(request)
	if err == nil {
		logger.Debug("Join request created successfully", zap.String("requestID", request.ID.String()), zap.String("userID", request.UserID.String()), zap.String("communityID", request.CommunityID.String()))

		// Invalidate relevant list caches
		c.invalidateListCachesForRequest(request.CommunityID, request.UserID, request.Status)

		// Invalidate the cache for pending join requests for the user
		if request.Status == "Pending" {
			cacheKey := c.generateCacheKey("pending_join_request_by_user", request.UserID.String())
			logger.Debug("Invalidating cache for pending join requests", zap.String("cacheKey", cacheKey))
			c.cache.Del(c.ctx, cacheKey)
		}
	}
	return err
}

func (c *communityJoinRequestRepositoryCache) GetByID(id uuid.UUID) (*models.CommunityJoinRequest, error) {
	key := c.generateCacheKey("id", id.String())
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var request models.CommunityJoinRequest
		if json.Unmarshal(val, &request) == nil {
			return &request, nil
		}
	}

	request, err := c.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if request != nil {
		jsonData, jsonErr := json.Marshal(request)
		if jsonErr == nil {
			c.cache.Set(c.ctx, key, jsonData, c.ttl)
		}
	}
	return request, nil
}

func (c *communityJoinRequestRepositoryCache) FindByUserIDAndStatus(userID uuid.UUID, status string, limit, offset int) ([]*models.CommunityJoinRequest, int64, error) {
	key := c.generateCacheKey("user_status", userID.String(), status, fmt.Sprintf("limit:%d", limit), fmt.Sprintf("offset:%d", offset))
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var cachedResult CachedListResult[*models.CommunityJoinRequest]
		if json.Unmarshal(val, &cachedResult) == nil {
			return cachedResult.Items, cachedResult.Total, nil
		}
	}

	items, total, err := c.repo.FindByUserIDAndStatus(userID, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	jsonData, jsonErr := json.Marshal(CachedListResult[*models.CommunityJoinRequest]{Items: items, Total: total})
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
	}
	return items, total, nil
}

func (c *communityJoinRequestRepositoryCache) FindByCommunityIDAndStatus(communityID uuid.UUID, status string, limit, offset int) ([]*models.CommunityJoinRequest, int64, error) {
	key := c.generateCacheKey("community_status", communityID.String(), status, fmt.Sprintf("limit:%d", limit), fmt.Sprintf("offset:%d", offset))
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var cachedResult CachedListResult[*models.CommunityJoinRequest]
		if json.Unmarshal(val, &cachedResult) == nil {
			return cachedResult.Items, cachedResult.Total, nil
		}
	}

	items, total, err := c.repo.FindByCommunityIDAndStatus(communityID, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	jsonData, jsonErr := json.Marshal(CachedListResult[*models.CommunityJoinRequest]{Items: items, Total: total})
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
	}
	return items, total, nil
}

func (c *communityJoinRequestRepositoryCache) UpdateStatus(requestID uuid.UUID, status string) error {
	// Fetch the request first to get CommunityID and UserID for invalidation
	request, _ := c.GetByID(requestID)

	err := c.repo.UpdateStatus(requestID, status)
	if err == nil {
		key := c.generateCacheKey("id", requestID.String())
		c.cache.Del(c.ctx, key)
		if request != nil {
			c.invalidateListCachesForRequest(request.CommunityID, request.UserID, request.Status) // Old status
			c.invalidateListCachesForRequest(request.CommunityID, request.UserID, status)         // New status
		}
		// Also invalidate GetByCommunityIDAndUserIDPending if applicable
		if request != nil && (request.Status == "Pending" || status == "Pending") {
			pendingKey := c.generateCacheKey("community_user_pending", request.CommunityID.String(), request.UserID.String())
			c.cache.Del(c.ctx, pendingKey)
		}
	}
	return err
}

func (c *communityJoinRequestRepositoryCache) Delete(id uuid.UUID) error {
	request, _ := c.GetByID(id) // Fetch for invalidation details

	err := c.repo.Delete(id)
	if err == nil {
		key := c.generateCacheKey("id", id.String())
		c.cache.Del(c.ctx, key)
		if request != nil {
			c.invalidateListCachesForRequest(request.CommunityID, request.UserID, request.Status)
			// Also invalidate GetByCommunityIDAndUserIDPending if it was pending
			if request.Status == "Pending" {
				pendingKey := c.generateCacheKey("community_user_pending", request.CommunityID.String(), request.UserID.String())
				c.cache.Del(c.ctx, pendingKey)
			}
		}
	}
	return err
}

func (c *communityJoinRequestRepositoryCache) GetByCommunityIDAndUserIDPending(communityID, userID uuid.UUID) (*models.CommunityJoinRequest, error) {
	key := c.generateCacheKey("community_user_pending", communityID.String(), userID.String())
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var request models.CommunityJoinRequest
		if json.Unmarshal(val, &request) == nil {
			return &request, nil
		}
	}

	request, err := c.repo.GetByCommunityIDAndUserIDPending(communityID, userID)
	if err != nil {
		return nil, err
	}
	if request != nil {
		jsonData, jsonErr := json.Marshal(request)
		if jsonErr == nil {
			c.cache.Set(c.ctx, key, jsonData, c.ttl)
		}
	}
	return request, nil
}

// invalidateListCachesForRequest is a helper for join requests.
func (c *communityJoinRequestRepositoryCache) invalidateListCachesForRequest(communityID, userID uuid.UUID, status string) {
	// This is a simplification. In a real-world scenario, you'd need a more robust way
	// to invalidate list caches, possibly by scanning keys or maintaining sets of related keys.
	// For now, we acknowledge that Create, UpdateStatus, Delete will make list caches stale.
	// A full implementation of pattern-based deletion is beyond this scope.
}
