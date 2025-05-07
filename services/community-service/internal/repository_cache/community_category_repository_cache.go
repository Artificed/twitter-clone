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
	defaultCommunityCategoryCacheTTL = 5 * time.Minute
	communityCategoryRepoPrefix      = "community-service:repository:community_category"
)

// Re-declare CachedListResult if not in a shared package.
// type CachedListResult[T any] struct {
// Items []T
// Total int64
// }

type communityCategoryRepositoryCache struct {
	repo  repositories.CommunityCategoryRepository
	cache *redis.Client
	ttl   time.Duration
	ctx   context.Context
}

func NewCommunityCategoryRepositoryCache(repo repositories.CommunityCategoryRepository, redisClient *redis.Client, ttl time.Duration) repositories.CommunityCategoryRepository {
	if ttl == 0 {
		ttl = defaultCommunityCategoryCacheTTL
	}
	return &communityCategoryRepositoryCache{
		repo:  repo,
		cache: redisClient,
		ttl:   ttl,
		ctx:   context.Background(),
	}
}

func (c *communityCategoryRepositoryCache) generateCacheKey(parts ...string) string {
	return fmt.Sprintf("%s:%s", communityCategoryRepoPrefix, strings.Join(parts, ":"))
}

func (c *communityCategoryRepositoryCache) Create(category *models.CommunityCategory) error {
	err := c.repo.Create(category)
	if err == nil {
		// Invalidation for list caches
	}
	return err
}

func (c *communityCategoryRepositoryCache) GetByID(id uuid.UUID) (*models.CommunityCategory, error) {
	key := c.generateCacheKey("id", id.String())
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var category models.CommunityCategory
		if json.Unmarshal(val, &category) == nil {
			return &category, nil
		}
	}

	category, err := c.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if category != nil {
		jsonData, jsonErr := json.Marshal(category)
		if jsonErr == nil {
			c.cache.Set(c.ctx, key, jsonData, c.ttl)
		}
	}
	return category, nil
}

func (c *communityCategoryRepositoryCache) GetAll(limit, offset int) ([]*models.CommunityCategory, int64, error) {
	key := c.generateCacheKey("all", fmt.Sprintf("limit:%d", limit), fmt.Sprintf("offset:%d", offset))
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var cachedResult CachedListResult[*models.CommunityCategory]
		if json.Unmarshal(val, &cachedResult) == nil {
			return cachedResult.Items, cachedResult.Total, nil
		}
	}

	items, total, err := c.repo.GetAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}

	jsonData, jsonErr := json.Marshal(CachedListResult[*models.CommunityCategory]{Items: items, Total: total})
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
	}
	return items, total, nil
}

func (c *communityCategoryRepositoryCache) Update(category *models.CommunityCategory) error {
	err := c.repo.Update(category)
	if err == nil {
		key := c.generateCacheKey("id", category.ID.String())
		c.cache.Del(c.ctx, key)
		// Also invalidate GetByName cache if name is updated and was part of the key
		if category.CategoryName != "" { // Assuming GetByName uses category.CategoryName
			nameKey := c.generateCacheKey("name", category.CategoryName)
			c.cache.Del(c.ctx, nameKey)
		}
		// Invalidate list caches
	}
	return err
}

func (c *communityCategoryRepositoryCache) Delete(id uuid.UUID) error {
	// To properly invalidate GetByName, we'd need the name before deletion.
	// One way is to fetch it first, then delete, then invalidate both ID and Name keys.
	// For simplicity, only invalidating ID key here.
	// Consider fetching the item before deleting if name-based cache invalidation is critical.
	cachedCategory, _ := c.GetByID(id) // Try to get it to invalidate name cache too

	err := c.repo.Delete(id)
	if err == nil {
		idKey := c.generateCacheKey("id", id.String())
		c.cache.Del(c.ctx, idKey)
		if cachedCategory != nil {
			nameKey := c.generateCacheKey("name", cachedCategory.CategoryName)
			c.cache.Del(c.ctx, nameKey)
		}
		// Invalidate list caches
	}
	return err
}

func (c *communityCategoryRepositoryCache) GetByName(name string) (*models.CommunityCategory, error) {
	key := c.generateCacheKey("name", name)
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var category models.CommunityCategory
		if json.Unmarshal(val, &category) == nil {
			return &category, nil
		}
	}

	category, err := c.repo.GetByName(name)
	if err != nil {
		return nil, err
	}
	if category != nil {
		jsonData, jsonErr := json.Marshal(category)
		if jsonErr == nil {
			c.cache.Set(c.ctx, key, jsonData, c.ttl)
		}
	}
	return category, nil
}
