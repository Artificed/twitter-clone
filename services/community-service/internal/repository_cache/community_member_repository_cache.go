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
	defaultCommunityMemberCacheTTL = 5 * time.Minute
	communityMemberRepoPrefix      = "community-service:repository:community_member"
)

type communityMemberRepositoryCache struct {
	repo  repositories.CommunityMemberRepository
	cache *redis.Client
	ttl   time.Duration
	ctx   context.Context
}

func NewCommunityMemberRepositoryCache(repo repositories.CommunityMemberRepository, redisClient *redis.Client, ttl time.Duration) repositories.CommunityMemberRepository {
	if ttl == 0 {
		ttl = defaultCommunityMemberCacheTTL
	}
	return &communityMemberRepositoryCache{
		repo:  repo,
		cache: redisClient,
		ttl:   ttl,
		ctx:   context.Background(),
	}
}

func (c *communityMemberRepositoryCache) generateCacheKey(parts ...string) string {
	return fmt.Sprintf("%s:%s", communityMemberRepoPrefix, strings.Join(parts, ":"))
}

func (c *communityMemberRepositoryCache) Create(member *models.CommunityMember) error {
	err := c.repo.Create(member)
	if err == nil {
		c.invalidateCachesForMember(member.CommunityID, member.UserID)
	}
	return err
}

func (c *communityMemberRepositoryCache) GetByCommunityIDAndUserID(communityID, userID uuid.UUID) (*models.CommunityMember, error) {
	key := c.generateCacheKey("community_user", communityID.String(), userID.String())
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var member models.CommunityMember
		if json.Unmarshal(val, &member) == nil {
			return &member, nil
		}
	}

	member, err := c.repo.GetByCommunityIDAndUserID(communityID, userID)
	if err != nil {
		return nil, err
	}
	if member != nil {
		jsonData, jsonErr := json.Marshal(member)
		if jsonErr == nil {
			c.cache.Set(c.ctx, key, jsonData, c.ttl)
		}
	}
	return member, nil
}

func (c *communityMemberRepositoryCache) FindByUserID(userID uuid.UUID, limit, offset int) ([]*models.CommunityMember, int64, error) {
	key := c.generateCacheKey("user_id", userID.String(), fmt.Sprintf("limit:%d", limit), fmt.Sprintf("offset:%d", offset))
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var cachedResult CachedListResult[*models.CommunityMember]
		if json.Unmarshal(val, &cachedResult) == nil {
			return cachedResult.Items, cachedResult.Total, nil
		}
	}

	items, total, err := c.repo.FindByUserID(userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	jsonData, jsonErr := json.Marshal(CachedListResult[*models.CommunityMember]{Items: items, Total: total})
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
	}
	return items, total, nil
}

func (c *communityMemberRepositoryCache) FindByCommunityID(communityID uuid.UUID, limit, offset int) ([]*models.CommunityMember, int64, error) {
	key := c.generateCacheKey("community_id", communityID.String(), fmt.Sprintf("limit:%d", limit), fmt.Sprintf("offset:%d", offset))
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var cachedResult CachedListResult[*models.CommunityMember]
		if json.Unmarshal(val, &cachedResult) == nil {
			return cachedResult.Items, cachedResult.Total, nil
		}
	}

	items, total, err := c.repo.FindByCommunityID(communityID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	jsonData, jsonErr := json.Marshal(CachedListResult[*models.CommunityMember]{Items: items, Total: total})
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
	}
	return items, total, nil
}

func (c *communityMemberRepositoryCache) FindByCommunityIDAndRole(communityID uuid.UUID, role string, limit, offset int) ([]*models.CommunityMember, int64, error) {
	key := c.generateCacheKey("community_id_role", communityID.String(), role, fmt.Sprintf("limit:%d", limit), fmt.Sprintf("offset:%d", offset))
	val, err := c.cache.Get(c.ctx, key).Bytes()
	if err == nil {
		var cachedResult CachedListResult[*models.CommunityMember]
		if json.Unmarshal(val, &cachedResult) == nil {
			return cachedResult.Items, cachedResult.Total, nil
		}
	}

	items, total, err := c.repo.FindByCommunityIDAndRole(communityID, role, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	jsonData, jsonErr := json.Marshal(CachedListResult[*models.CommunityMember]{Items: items, Total: total})
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
	}
	return items, total, nil
}

func (c *communityMemberRepositoryCache) UpdateRole(communityID, userID uuid.UUID, newRole string) error {
	err := c.repo.UpdateRole(communityID, userID, newRole)
	if err == nil {
		c.invalidateCachesForMember(communityID, userID)
	}
	return err
}

func (c *communityMemberRepositoryCache) Delete(communityID, userID uuid.UUID) error {
	err := c.repo.Delete(communityID, userID)
	if err == nil {
		c.invalidateCachesForMember(communityID, userID)
	}
	return err
}

func (c *communityMemberRepositoryCache) CountByCommunityID(communityID uuid.UUID) (int64, error) {
	key := c.generateCacheKey("count_community_id", communityID.String())
	val, err := c.cache.Get(c.ctx, key).Result()
	if err == nil {
		var count int64
		if json.Unmarshal([]byte(val), &count) == nil {
			return count, nil
		}
	}

	count, err := c.repo.CountByCommunityID(communityID)
	if err != nil {
		return 0, err
	}

	jsonData, jsonErr := json.Marshal(count)
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
	}
	return count, nil
}

func (c *communityMemberRepositoryCache) CountByCommunityIDAndRole(communityID uuid.UUID, role string) (int64, error) {
	key := c.generateCacheKey("count_community_id_role", communityID.String(), role)
	val, err := c.cache.Get(c.ctx, key).Result()
	if err == nil {
		var count int64
		if json.Unmarshal([]byte(val), &count) == nil {
			return count, nil
		}
	}

	count, err := c.repo.CountByCommunityIDAndRole(communityID, role)
	if err != nil {
		return 0, err
	}

	jsonData, jsonErr := json.Marshal(count)
	if jsonErr == nil {
		c.cache.Set(c.ctx, key, jsonData, c.ttl)
	}
	return count, nil
}

func (c *communityMemberRepositoryCache) invalidateCachesForMember(communityID, userID uuid.UUID) {
	keyCommunityUser := c.generateCacheKey("community_user", communityID.String(), userID.String())
	c.cache.Del(c.ctx, keyCommunityUser)

	countCommunityKey := c.generateCacheKey("count_community_id", communityID.String())
	c.cache.Del(c.ctx, countCommunityKey)

	rolesToInvalidate := []string{"Member", "Moderator", "Owner"} 
	for _, role := range rolesToInvalidate {
		countCommunityRoleKey := c.generateCacheKey("count_community_id_role", communityID.String(), role)
		c.cache.Del(c.ctx, countCommunityRoleKey)
	}
}
