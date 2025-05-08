package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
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
	defaultCommunityCacheTTL = 5 * time.Minute
	communityRepoPrefix      = "community-service:repository:community"
)

// CachedListResult is a generic struct for caching list results with a total count.
// This might be defined in a more shared package if used by many cache decorators.
// For now, defining it here. If you have a shared spot, this can be removed.
type CachedListResult[T any] struct {
	Items []T
	Total int64
}

type communityRepositoryCache struct {
	repo  repositories.CommunityRepository
	cache *redis.Client
	ttl   time.Duration
	ctx   context.Context
}

func NewCommunityRepositoryCache(repo repositories.CommunityRepository, redisClient *redis.Client, ttl time.Duration) repositories.CommunityRepository {
	if ttl == 0 {
		ttl = defaultCommunityCacheTTL
	}
	return &communityRepositoryCache{
		repo:  repo,
		cache: redisClient,
		ttl:   ttl,
		ctx:   context.Background(),
	}
}

func (c *communityRepositoryCache) generateCacheKey(parts ...string) string {
	return fmt.Sprintf("%s:%s", communityRepoPrefix, strings.Join(parts, ":"))
}

func (c *communityRepositoryCache) Create(community *models.Community) error {
	err := c.repo.Create(community)
	if err == nil {
		// Invalidation: After creating a new community, any cached lists
		// (like FindAll or Search results) might be stale.
		// A simple strategy is to clear all list caches for communities.
		// e.g., c.clearListCaches() - this method would need to be implemented
		// to delete keys matching patterns like "communityRepoPrefix:all:*"
		// and "communityRepoPrefix:search:*"
		// For now, we are not implementing broad pattern deletion here.
	}
	return err
}

func (c *communityRepositoryCache) GetByID(id uuid.UUID) (*models.Community, error) {
	key := c.generateCacheKey("id", id.String())
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var community models.Community
		if json.Unmarshal(val, &community) == nil {
			return &community, nil
		}
	}

	community, err := c.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if community != nil {
		jsonData, jsonErr := json.Marshal(community)
		if jsonErr == nil {
			c.cache.Set(c.ctx, key, jsonData, c.ttl)
		}
	}
	return community, nil
}

func (c *communityRepositoryCache) Update(community *models.Community) error {
	err := c.repo.Update(community)
	if err == nil {
		key := c.generateCacheKey("id", community.ID.String())
		c.cache.Del(c.ctx, key)
		// Also, invalidate list caches as this update might affect them.
	}
	return err
}

func (c *communityRepositoryCache) FindAll(limit, offset int) ([]*models.Community, int64, error) {
	key := c.generateCacheKey("all", fmt.Sprintf("limit:%d", limit), fmt.Sprintf("offset:%d", offset))
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var cachedResult CachedListResult[*models.Community]
		if json.Unmarshal(val, &cachedResult) == nil {
			return cachedResult.Items, cachedResult.Total, nil
		}
	}

	items, total, err := c.repo.FindAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}

	jsonData, jsonErr := json.Marshal(CachedListResult[*models.Community]{Items: items, Total: total})
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
	}
	return items, total, nil
}

func (c *communityRepositoryCache) Search(query string, limit, offset int) ([]*models.Community, int64, error) {
	// Consider hashing the 'query' for shorter and more consistent cache keys if it can be very long.
	key := c.generateCacheKey("search", query, fmt.Sprintf("limit:%d", limit), fmt.Sprintf("offset:%d", offset))
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var cachedResult CachedListResult[*models.Community]
		if json.Unmarshal(val, &cachedResult) == nil {
			return cachedResult.Items, cachedResult.Total, nil
		}
	}

	items, total, err := c.repo.Search(query, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	jsonData, jsonErr := json.Marshal(CachedListResult[*models.Community]{Items: items, Total: total})
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
	}
	return items, total, nil
}

func (c *communityRepositoryCache) FindManyByIDs(ids []uuid.UUID, limit, offset int) ([]*models.Community, int64, error) {
	idsStr := make([]string, len(ids))
	for i, id := range ids {
		idsStr[i] = id.String()
	}
	sort.Strings(idsStr) // Ensure cache key consistency
	idsKeyPart := strings.Join(idsStr, ",")

	key := c.generateCacheKey("by_ids", idsKeyPart, fmt.Sprintf("limit:%d", limit), fmt.Sprintf("offset:%d", offset))
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var cachedResult CachedListResult[*models.Community]
		if json.Unmarshal(val, &cachedResult) == nil {
			return cachedResult.Items, cachedResult.Total, nil
		}
	}

	items, total, err := c.repo.FindManyByIDs(ids, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	jsonData, jsonErr := json.Marshal(CachedListResult[*models.Community]{Items: items, Total: total})
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
	}
	return items, total, nil
}

func (c *communityRepositoryCache) FindJoinedByUserID(userID uuid.UUID, limit, offset int) ([]*models.Community, int64, error) {
	key := c.generateCacheKey("joined_by_user", userID.String(), fmt.Sprintf("limit:%d", limit), fmt.Sprintf("offset:%d", offset))
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var cachedResult CachedListResult[*models.Community]
		if json.Unmarshal(val, &cachedResult) == nil {
			return cachedResult.Items, cachedResult.Total, nil
		}
	}

	items, total, err := c.repo.FindJoinedByUserID(userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	jsonData, jsonErr := json.Marshal(CachedListResult[*models.Community]{Items: items, Total: total})
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
	}
	return items, total, nil
}

func (c *communityRepositoryCache) FindPendingJoinRequestByUserID(userID uuid.UUID, limit, offset int) ([]*models.Community, int64, error) {
	logger := logging.GetLogger()

	key := c.generateCacheKey("pending_join_request_by_user", userID.String())
	logger.Debug("Fetching pending join requests from cache", zap.String("cacheKey", key))

	val, err := c.cache.Get(c.ctx, key).Bytes()
	var allRequests []*models.Community
	if err == nil {
		if json.Unmarshal(val, &allRequests) == nil {
			logger.Debug("Cache hit for pending join requests", zap.String("cacheKey", key))
			total := int64(len(allRequests))
			paginated := paginate(allRequests, limit, offset)
			return paginated, total, nil
		}
	}

	logger.Debug("Cache miss for pending join requests", zap.String("cacheKey", key))
	allRequests, total, err := c.repo.FindPendingJoinRequestByUserID(userID, 0, 0) // Fetch all data
	if err != nil {
		return nil, 0, err
	}

	jsonData, jsonErr := json.Marshal(allRequests)
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
		logger.Debug("Cached pending join requests", zap.String("cacheKey", key))
	} else {
		logger.Error("Error marshaling pending join requests for cache", zap.Error(jsonErr))
	}

	paginated := paginate(allRequests, limit, offset)
	return paginated, total, nil
}

func (c *communityRepositoryCache) GetCommunityDetailsWithMemberCount(communityID uuid.UUID) (*models.Community, int64, error) {
	key := c.generateCacheKey("details_with_member_count", communityID.String())
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var cachedResult struct {
			Community   *models.Community
			MemberCount int64
		}
		if json.Unmarshal(val, &cachedResult) == nil {
			return cachedResult.Community, cachedResult.MemberCount, nil
		}
	}

	community, memberCount, err := c.repo.GetCommunityDetailsWithMemberCount(communityID)
	if err != nil {
		return nil, 0, err
	}

	if community != nil {
		jsonData, jsonErr := json.Marshal(struct {
			Community   *models.Community
			MemberCount int64
		}{
			Community:   community,
			MemberCount: memberCount,
		})
		if jsonErr == nil {
			c.cache.Set(c.ctx, key, jsonData, c.ttl)
		}
	}

	return community, memberCount, nil
}

func (c *communityRepositoryCache) FindMembersByCommunityID(communityID uuid.UUID) ([]*models.CommunityMember, error) {
	logger := logging.GetLogger()

	key := c.generateCacheKey("community_members", communityID.String())
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var members []*models.CommunityMember
		if json.Unmarshal(val, &members) == nil {
			logger.Debug("Cache hit for FindMembersByCommunityID", zap.String("communityID", communityID.String()))
			return members, nil
		}
		logger.Warn("Failed to unmarshal cached community members", zap.String("communityID", communityID.String()))
	}
	if err != redis.Nil {
		logger.Error("Redis error fetching community members", zap.Error(err), zap.String("communityID", communityID.String()))
	}

	logger.Debug("Cache miss for FindMembersByCommunityID", zap.String("communityID", communityID.String()))
	members, err := c.repo.FindMembersByCommunityID(communityID)
	if err != nil {
		logger.Error("Error fetching community members from repository", zap.Error(err), zap.String("communityID", communityID.String()))
		return nil, err
	}

	data, err := json.Marshal(members)
	if err != nil {
		logger.Error("Failed to marshal community members for caching", zap.Error(err), zap.String("communityID", communityID.String()))
	} else {
		c.cache.Set(c.ctx, key, data, c.ttl)
		logger.Debug("Cached community members", zap.String("communityID", communityID.String()))
	}

	return members, nil
}

func (c *communityRepositoryCache) FindByCommunityID(communityID uuid.UUID, limit, offset int) ([]*models.CommunityMember, int64, error) {
	logger := logging.GetLogger()

	key := c.generateCacheKey("community_members", communityID.String(), fmt.Sprintf("limit:%d", limit), fmt.Sprintf("offset:%d", offset))
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var cachedResult struct {
			Members []*models.CommunityMember
			Total   int64
		}
		if json.Unmarshal(val, &cachedResult) == nil {
			logger.Debug("Cache hit for FindByCommunityID", zap.String("communityID", communityID.String()), zap.Int("limit", limit), zap.Int("offset", offset))
			return cachedResult.Members, cachedResult.Total, nil
		}
		logger.Warn("Failed to unmarshal cached community members", zap.String("communityID", communityID.String()))
	}
	if err != redis.Nil {
		logger.Error("Redis error fetching community members", zap.Error(err), zap.String("communityID", communityID.String()))
	}

	logger.Debug("Cache miss for FindByCommunityID", zap.String("communityID", communityID.String()), zap.Int("limit", limit), zap.Int("offset", offset))
	members, total, err := c.repo.FindByCommunityID(communityID, limit, offset)
	if err != nil {
		logger.Error("Error fetching community members from repository", zap.Error(err), zap.String("communityID", communityID.String()))
		return nil, 0, err
	}

	data, err := json.Marshal(struct {
		Members []*models.CommunityMember
		Total   int64
	}{Members: members, Total: total})
	if err != nil {
		logger.Error("Failed to marshal community members for caching", zap.Error(err), zap.String("communityID", communityID.String()))
	} else {
		c.cache.Set(c.ctx, key, data, c.ttl)
		logger.Debug("Cached community members", zap.String("communityID", communityID.String()), zap.Int("limit", limit), zap.Int("offset", offset))
	}

	return members, total, nil
}

func paginate(data []*models.Community, limit, offset int) []*models.Community {
	start := offset
	end := offset + limit
	if start > len(data) {
		return []*models.Community{}
	}
	if end > len(data) {
		end = len(data)
	}
	return data[start:end]
}
