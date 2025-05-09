package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/repositories"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	defaultCommunityCategoryMappingCacheTTL = 5 * time.Minute
	communityCategoryMappingRepoPrefix      = "community-service:repository:community_category_mapping"
)

type communityCategoryMappingRepositoryCache struct {
	repo  repositories.CommunityCategoryMappingRepository
	cache *redis.Client
	ttl   time.Duration
	ctx   context.Context
}

func NewCommunityCategoryMappingRepositoryCache(repo repositories.CommunityCategoryMappingRepository, redisClient *redis.Client, ttl time.Duration) repositories.CommunityCategoryMappingRepository {
	if ttl == 0 {
		ttl = defaultCommunityCategoryMappingCacheTTL
	}
	return &communityCategoryMappingRepositoryCache{
		repo:  repo,
		cache: redisClient,
		ttl:   ttl,
		ctx:   context.Background(),
	}
}

func (c *communityCategoryMappingRepositoryCache) generateCacheKey(parts ...string) string {
	return fmt.Sprintf("%s:%s", communityCategoryMappingRepoPrefix, strings.Join(parts, ":"))
}

func (c *communityCategoryMappingRepositoryCache) Create(mapping *models.CommunityCategoryMapping) error {
	err := c.repo.Create(mapping)
	if err == nil {
		c.invalidateCachesForMapping(mapping.CommunityID, mapping.CategoryID)
	}
	return err
}

func (c *communityCategoryMappingRepositoryCache) GetByCommunityIDAndCategoryID(communityID, categoryID uuid.UUID) (*models.CommunityCategoryMapping, error) {
	key := c.generateCacheKey("community_category", communityID.String(), categoryID.String())
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var mapping models.CommunityCategoryMapping
		if json.Unmarshal(val, &mapping) == nil {
			return &mapping, nil
		}
	}

	mapping, err := c.repo.GetByCommunityIDAndCategoryID(communityID, categoryID)
	if err != nil {
		return nil, err
	}
	if mapping != nil {
		jsonData, jsonErr := json.Marshal(mapping)
		if jsonErr == nil {
			c.cache.Set(c.ctx, key, jsonData, c.ttl)
		}
	}
	return mapping, nil
}

func (c *communityCategoryMappingRepositoryCache) FindByCommunityID(communityID uuid.UUID, limit, offset int) ([]*models.CommunityCategoryMapping, int64, error) {
	key := c.generateCacheKey("community_id", communityID.String(), fmt.Sprintf("limit:%d", limit), fmt.Sprintf("offset:%d", offset))
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var cachedResult CachedListResult[*models.CommunityCategoryMapping]
		if json.Unmarshal(val, &cachedResult) == nil {
			return cachedResult.Items, cachedResult.Total, nil
		}
	}

	items, total, err := c.repo.FindByCommunityID(communityID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	jsonData, jsonErr := json.Marshal(CachedListResult[*models.CommunityCategoryMapping]{Items: items, Total: total})
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
	}
	return items, total, nil
}

func (c *communityCategoryMappingRepositoryCache) FindByCategoryID(categoryID uuid.UUID, limit, offset int) ([]*models.CommunityCategoryMapping, int64, error) {
	key := c.generateCacheKey("category_id", categoryID.String(), fmt.Sprintf("limit:%d", limit), fmt.Sprintf("offset:%d", offset))
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var cachedResult CachedListResult[*models.CommunityCategoryMapping]
		if json.Unmarshal(val, &cachedResult) == nil {
			return cachedResult.Items, cachedResult.Total, nil
		}
	}

	items, total, err := c.repo.FindByCategoryID(categoryID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	jsonData, jsonErr := json.Marshal(CachedListResult[*models.CommunityCategoryMapping]{Items: items, Total: total})
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
	}
	return items, total, nil
}

func (c *communityCategoryMappingRepositoryCache) Delete(communityID, categoryID uuid.UUID) error {
	err := c.repo.Delete(communityID, categoryID)
	if err == nil {
		c.invalidateCachesForMapping(communityID, categoryID)
	}
	return err
}

func (c *communityCategoryMappingRepositoryCache) DeleteByCommunityID(communityID uuid.UUID) error {
	err := c.repo.DeleteByCommunityID(communityID)
	if err == nil {
		//  clear all lists by communityID.
	}
	return err
}

func (c *communityCategoryMappingRepositoryCache) DeleteByCategoryID(categoryID uuid.UUID) error {
	err := c.repo.DeleteByCategoryID(categoryID)
	if err == nil {
		// Broad invalidation for lists by categoryID.
	}
	return err
}

func (c *communityCategoryMappingRepositoryCache) invalidateCachesForMapping(communityID, categoryID uuid.UUID) {
	keyCommunityCategory := c.generateCacheKey("community_category", communityID.String(), categoryID.String())
	c.cache.Del(c.ctx, keyCommunityCategory)
}
