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
		c.cache.Del(c.ctx, c.generateCacheKey("all_simple"))
		// Invalidation for other list caches if any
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
		if category.CategoryName != "" {
			nameKey := c.generateCacheKey("name", category.CategoryName)
			c.cache.Del(c.ctx, nameKey)
		}
		c.cache.Del(c.ctx, c.generateCacheKey("all_simple"))
	}
	return err
}

func (c *communityCategoryRepositoryCache) Delete(id uuid.UUID) error {
	cachedCategory, _ := c.GetByID(id)

	err := c.repo.Delete(id)
	if err == nil {
		idKey := c.generateCacheKey("id", id.String())
		c.cache.Del(c.ctx, idKey)
		if cachedCategory != nil {
			nameKey := c.generateCacheKey("name", cachedCategory.CategoryName)
			c.cache.Del(c.ctx, nameKey)
		}
		c.cache.Del(c.ctx, c.generateCacheKey("all_simple"))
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

func (c *communityCategoryRepositoryCache) GetByCommunityID(communityID uuid.UUID) ([]*models.CommunityCategory, error) {
	key := c.generateCacheKey("by_community_id", communityID.String())
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var categories []*models.CommunityCategory
		if json.Unmarshal(val, &categories) == nil {
			return categories, nil
		}
	}

	categories, err := c.repo.GetByCommunityID(communityID)
	if err != nil {
		return nil, err
	}

	if categories != nil {
		jsonData, jsonErr := json.Marshal(categories)
		if jsonErr == nil {
			c.cache.Set(c.ctx, key, jsonData, c.ttl)
		}
	}
	return categories, nil
}

func (c *communityCategoryRepositoryCache) FindAll() ([]*models.CommunityCategory, error) {
	key := c.generateCacheKey("all_simple") // Simple key as there are no params
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var categories []*models.CommunityCategory
		if json.Unmarshal(val, &categories) == nil {
			return categories, nil
		}
	}

	categories, err := c.repo.FindAll()
	if err != nil {
		return nil, err
	}

	if categories != nil { 
		jsonData, jsonErr := json.Marshal(categories)
		if jsonErr == nil {
			c.cache.Set(c.ctx, key, jsonData, c.ttl) 
		}
	}
	return categories, nil
}