package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/dtos"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	domainRepos "github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type userRepositoryCache struct {
	userRepository domainRepos.UserRepository
	redis          *redis.Client
	logger         *zap.Logger
}

func NewUserRepositoryCache(userRepository domainRepos.UserRepository, redis *redis.Client) domainRepos.UserRepository {
	return &userRepositoryCache{
		userRepository: userRepository,
		redis:          redis,
		logger:         logging.GetLogger().Named("UserRepositoryCache"),
	}
}

func (c *userRepositoryCache) RegisterUser(user *models.User) (*models.User, error) {
	createdUser, err := c.userRepository.RegisterUser(user)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	c.redis.Del(ctx, "users:all")

	cacheKeyID := fmt.Sprintf("user:id:%s", createdUser.ID)
	cacheKeyUsername := fmt.Sprintf("user:username:%s", createdUser.Username)
	cacheKeyEmail := fmt.Sprintf("user:email:%s", createdUser.Email)
	data, err := json.Marshal(createdUser)
	if err != nil {
		c.logger.Error("Failed to marshal user for caching", zap.Error(err), zap.String("userID", createdUser.ID.String()))
	} else {
		expiration := 24 * time.Hour
		c.redis.Set(ctx, cacheKeyID, data, expiration)
		c.redis.Set(ctx, cacheKeyUsername, data, expiration)
		c.redis.Set(ctx, cacheKeyEmail, data, expiration)
		c.logger.Debug("Cached new user", zap.String("userID", createdUser.ID.String()))
	}

	return createdUser, nil
}

func (c *userRepositoryCache) FindUserByUsername(username string) (*models.User, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("user:username:%s", username)

	value, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var user models.User
		if json.Unmarshal([]byte(value), &user) == nil {
			c.logger.Debug("Cache hit for FindUserByUsername", zap.String("username", username))
			return &user, nil
		}
		c.logger.Warn("Failed to unmarshal cached user data for username", zap.String("username", username))
	}
	if err != redis.Nil {
		c.logger.Error("Redis error getting user by username", zap.String("username", username), zap.Error(err))
	}

	c.logger.Debug("Cache miss for FindUserByUsername", zap.String("username", username))
	user, err := c.userRepository.FindUserByUsername(username)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(user)
	if err != nil {
		c.logger.Error("Failed to marshal user for caching", zap.Error(err), zap.String("username", username))
	} else {
		c.redis.Set(ctx, cacheKey, data, 24*time.Hour)
		cacheKeyID := fmt.Sprintf("user:id:%s", user.ID)
		cacheKeyEmail := fmt.Sprintf("user:email:%s", user.Email)
		c.redis.Set(ctx, cacheKeyID, data, 24*time.Hour)
		c.redis.Set(ctx, cacheKeyEmail, data, 24*time.Hour)
	}
	return user, nil
}

func (c *userRepositoryCache) FindUserById(id string) (*models.User, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("user:id:%s", id)

	value, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var user models.User
		if json.Unmarshal([]byte(value), &user) == nil {
			c.logger.Debug("Cache hit for FindUserById", zap.String("id", id))
			return &user, nil
		}
		c.logger.Warn("Failed to unmarshal cached user data for id", zap.String("id", id))
	}
	if err != redis.Nil {
		c.logger.Error("Redis error getting user by id", zap.String("id", id), zap.Error(err))
	}

	c.logger.Debug("Cache miss for FindUserById", zap.String("id", id))
	user, err := c.userRepository.FindUserById(id)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(user)
	if err != nil {
		c.logger.Error("Failed to marshal user for caching", zap.Error(err), zap.String("id", id))
	} else {
		c.redis.Set(ctx, cacheKey, data, 24*time.Hour)
		cacheKeyUsername := fmt.Sprintf("user:username:%s", user.Username)
		cacheKeyEmail := fmt.Sprintf("user:email:%s", user.Email)
		c.redis.Set(ctx, cacheKeyUsername, data, 24*time.Hour)
		c.redis.Set(ctx, cacheKeyEmail, data, 24*time.Hour)
	}
	return user, nil
}

func (c *userRepositoryCache) FindUserByEmail(email string) (*models.User, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("user:email:%s", email)

	value, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var user models.User
		if json.Unmarshal([]byte(value), &user) == nil {
			c.logger.Debug("Cache hit for FindUserByEmail", zap.String("email", email))
			return &user, nil
		}
		c.logger.Warn("Failed to unmarshal cached user data for email", zap.String("email", email))
	}
	if err != redis.Nil {
		c.logger.Error("Redis error getting user by email", zap.String("email", email), zap.Error(err))
	}

	c.logger.Debug("Cache miss for FindUserByEmail", zap.String("email", email))
	user, err := c.userRepository.FindUserByEmail(email)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(user)
	if err != nil {
		c.logger.Error("Failed to marshal user for caching", zap.Error(err), zap.String("email", email))
	} else {
		c.redis.Set(ctx, cacheKey, data, 24*time.Hour)
		cacheKeyID := fmt.Sprintf("user:id:%s", user.ID)
		cacheKeyUsername := fmt.Sprintf("user:username:%s", user.Username)
		c.redis.Set(ctx, cacheKeyID, data, 24*time.Hour)
		c.redis.Set(ctx, cacheKeyUsername, data, 24*time.Hour)
	}
	return user, nil
}

func (c *userRepositoryCache) GetAllUsers() ([]*models.User, error) {
	ctx := context.Background()
	cacheKey := "users:all"

	value, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var users []*models.User
		if json.Unmarshal([]byte(value), &users) == nil {
			c.logger.Debug("Cache hit for GetAllUsers")
			return users, nil
		}
		c.logger.Warn("Failed to unmarshal cached data for GetAllUsers")
	}
	if err != redis.Nil {
		c.logger.Error("Redis error getting all users", zap.Error(err))
	}

	c.logger.Debug("Cache miss for GetAllUsers")
	users, err := c.userRepository.GetAllUsers()
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(users)
	if err != nil {
		c.logger.Error("Failed to marshal all users for caching", zap.Error(err))
	} else {
		c.redis.Set(ctx, cacheKey, data, 1*time.Hour)
	}
	return users, nil
}

func (c *userRepositoryCache) UpdateUser(user *models.User) (*models.User, error) {
	updatedUser, err := c.userRepository.UpdateUser(user)
	if err != nil {
		c.logger.Error("Error updating user in underlying repository", zap.Error(err), zap.String("userID", user.ID.String()))
		return nil, err
	}

	ctx := context.Background()
	cacheKeyID := fmt.Sprintf("user:id:%s", updatedUser.ID)
	cacheKeyUsername := fmt.Sprintf("user:username:%s", updatedUser.Username)
	cacheKeyEmail := fmt.Sprintf("user:email:%s", updatedUser.Email)
	cacheKeyAll := "users:all"

	keysToInvalidate := []string{cacheKeyID, cacheKeyUsername, cacheKeyEmail, cacheKeyAll}
	deletedCount, delErr := c.redis.Del(ctx, keysToInvalidate...).Result()
	if delErr != nil {
		c.logger.Error("Failed to invalidate user cache entries after update",
			zap.Error(delErr),
			zap.Strings("keys", keysToInvalidate))
	} else {
		c.logger.Debug("Invalidated user cache entries after update",
			zap.Int64("deletedCount", deletedCount),
			zap.String("userID", updatedUser.ID.String()))
	}

	data, marshalErr := json.Marshal(updatedUser)
	if marshalErr != nil {
		c.logger.Error("Failed to marshal updated user for caching", zap.Error(marshalErr), zap.String("userID", updatedUser.ID.String()))
	} else {
		expiration := 24 * time.Hour
		setErrID := c.redis.Set(ctx, cacheKeyID, data, expiration).Err()
		setErrUsername := c.redis.Set(ctx, cacheKeyUsername, data, expiration).Err()
		setErrEmail := c.redis.Set(ctx, cacheKeyEmail, data, expiration).Err()

		if setErrID != nil || setErrUsername != nil || setErrEmail != nil {
			c.logger.Error("Failed to re-cache updated user",
				zap.Error(setErrID),
				zap.Error(setErrUsername),
				zap.Error(setErrEmail),
				zap.String("userID", updatedUser.ID.String()))
		} else {
			c.logger.Debug("Re-cached updated user", zap.String("userID", updatedUser.ID.String()))
		}
	}

	return updatedUser, nil
}

func (c *userRepositoryCache) UpdatePinnedItem(ctx context.Context, userID uuid.UUID, itemID *uuid.UUID, isReply bool) error {
	err := c.userRepository.UpdatePinnedItem(ctx, userID, itemID, isReply)
	if err != nil {
		c.logger.Error("Error updating pinned item in underlying repository", zap.Error(err), zap.String("userID", userID.String()), zap.Bool("isReply", isReply))
		return err
	}

	user, findErr := c.FindUserById(userID.String())
	if findErr != nil {
		c.logger.Error("Failed to find user data for cache invalidation after updating pinned item",
			zap.Error(findErr),
			zap.String("userID", userID.String()))
		return nil
	}

	cacheKeyID := fmt.Sprintf("user:id:%s", userID.String())
	cacheKeyUsername := fmt.Sprintf("user:username:%s", user.Username)
	cacheKeyEmail := fmt.Sprintf("user:email:%s", user.Email)
	cacheKeyAll := "users:all"

	keysToInvalidate := []string{cacheKeyID, cacheKeyUsername, cacheKeyEmail, cacheKeyAll}
	deletedCount, delErr := c.redis.Del(context.Background(), keysToInvalidate...).Result()
	if delErr != nil {
		c.logger.Error("Failed to invalidate user cache entries after updating pinned item",
			zap.Error(delErr),
			zap.Strings("keys", keysToInvalidate))
	} else {
		c.logger.Debug("Invalidated user cache entries after updating pinned item",
			zap.Int64("deletedCount", deletedCount),
			zap.String("userID", userID.String()))
	}

	return nil
}

func (c *userRepositoryCache) GetUsersSummary(ctx context.Context, userIDs []string) ([]*dtos.UserSummary, error) {
	if len(userIDs) == 0 {
		return []*dtos.UserSummary{}, nil
	}

	summaries := make(map[string]*dtos.UserSummary)
	cacheKeys := make([]string, len(userIDs))
	missingIDs := []string{}

	for i, id := range userIDs {
		cacheKeys[i] = fmt.Sprintf("user_summary:%s", id)
	}

	cachedResults, err := c.redis.MGet(ctx, cacheKeys...).Result()
	if err != nil && err != redis.Nil {
		c.logger.Warn("Redis MGet error fetching user summaries, falling back to DB", zap.Error(err), zap.Strings("userIDs", userIDs))
		return c.userRepository.GetUsersSummary(ctx, userIDs)
	}

	for i, result := range cachedResults {
		userID := userIDs[i]
		if result != nil {
			var summary dtos.UserSummary
			if err := json.Unmarshal([]byte(result.(string)), &summary); err == nil {
				summaries[userID] = &summary
				c.logger.Debug("Cache hit for user summary", zap.String("userID", userID))
			} else {
				c.logger.Warn("Failed to unmarshal cached user summary, will refetch", zap.String("userID", userID), zap.Error(err))
				missingIDs = append(missingIDs, userID)
			}
		} else {
			c.logger.Debug("Cache miss for user summary", zap.String("userID", userID))
			missingIDs = append(missingIDs, userID)
		}
	}

	if len(missingIDs) > 0 {
		c.logger.Debug("Fetching missing summaries from DB", zap.Strings("missingIDs", missingIDs))
		dbSummaries, dbErr := c.userRepository.GetUsersSummary(ctx, missingIDs)
		if dbErr != nil {
			c.logger.Error("Failed to fetch missing summaries from DB", zap.Error(dbErr), zap.Strings("missingIDs", missingIDs))
			return nil, dbErr
		}

		pipe := c.redis.Pipeline()
		cacheDuration := 1 * time.Hour
		addedToCacheCount := 0
		for _, summary := range dbSummaries {
			summaries[summary.ID.String()] = summary

			data, marshalErr := json.Marshal(summary)
			if marshalErr != nil {
				c.logger.Error("Failed to marshal summary for caching", zap.Error(marshalErr), zap.String("userID", summary.ID.String()))
				continue
			}
			cacheKey := fmt.Sprintf("user_summary:%s", summary.ID.String())
			pipe.Set(ctx, cacheKey, data, cacheDuration)
			addedToCacheCount++
		}
		if addedToCacheCount > 0 {
			_, execErr := pipe.Exec(ctx)
			if execErr != nil {
				c.logger.Error("Failed to execute Redis pipeline for caching summaries", zap.Error(execErr))
			} else {
				c.logger.Debug("Cached missing summaries", zap.Int("count", addedToCacheCount))
			}
		}
	}

	finalSummaries := make([]*dtos.UserSummary, 0, len(userIDs))
	for _, id := range userIDs {
		if summary, ok := summaries[id]; ok {
			finalSummaries = append(finalSummaries, summary)
		}
	}

	return finalSummaries, nil
}

func (c *userRepositoryCache) CheckUsersBlocked(ctx context.Context, userID_a, userID_b string) (aBlocksB bool, bBlocksA bool, err error) {
	return c.userRepository.CheckUsersBlocked(ctx, userID_a, userID_b)
}

func (c *userRepositoryCache) GetUserDetails(ctx context.Context) ([]*dtos.UserDetails, error) {
	return c.GetAllUserDetails(ctx)
}

func (c *userRepositoryCache) GetAllUserDetails(ctx context.Context) ([]*dtos.UserDetails, error) {
	cacheKey := "users:details:all"
	logger := c.logger.Named("GetAllUserDetails")

	cachedData, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var details []*dtos.UserDetails
		if jsonErr := json.Unmarshal([]byte(cachedData), &details); jsonErr == nil {
			logger.Debug("Cache hit for GetAllUserDetails")
			return details, nil
		} else {
			logger.Warn("Failed to unmarshal cached user details", zap.Error(jsonErr))
		}
	} else if err != redis.Nil {
		logger.Warn("Redis error while getting all user details", zap.Error(err))
	}

	logger.Debug("Cache miss for GetAllUserDetails")
	details, err := c.userRepository.GetAllUserDetails(ctx)
	if err != nil {
		logger.Error("Failed to get all user details from repository", zap.Error(err))
		return nil, err
	}

	data, marshalErr := json.Marshal(details)
	if marshalErr != nil {
		logger.Warn("Failed to marshal user details for caching", zap.Error(marshalErr))
	} else {
		if setErr := c.redis.Set(ctx, cacheKey, data, 10*time.Minute).Err(); setErr != nil {
			logger.Warn("Failed to cache all user details", zap.Error(setErr))
		}
	}

	return details, nil
}

func (c *userRepositoryCache) UpdatePassword(ctx context.Context, email string, newPasswordHash string) error {
	c.logger.Debug("userRepositoryCache.UpdatePassword called", zap.String("email", email))

	user, findErr := c.FindUserByEmail(email)
	if findErr != nil {
		c.logger.Error("Failed to find user by email before password update",
			zap.Error(findErr),
			zap.String("email", email))
		return findErr
	}
	userID := user.ID.String()

	err := c.userRepository.UpdatePassword(ctx, email, newPasswordHash)
	if err != nil {
		c.logger.Error("Error updating password in underlying repository", zap.Error(err), zap.String("email", email), zap.String("userID", userID))
		return err
	}

	cacheKeyID := fmt.Sprintf("user:id:%s", userID)
	cacheKeyUsername := fmt.Sprintf("user:username:%s", user.Username)
	cacheKeyEmail := fmt.Sprintf("user:email:%s", user.Email)
	cacheKeyAll := "users:all"

	keysToInvalidate := []string{cacheKeyID, cacheKeyUsername, cacheKeyEmail, cacheKeyAll}
	cacheKeySummary := fmt.Sprintf("user_summary:%s", userID)
	keysToInvalidate = append(keysToInvalidate, cacheKeySummary)

	deletedCount, delErr := c.redis.Del(context.Background(), keysToInvalidate...).Result()
	if delErr != nil {
		c.logger.Error("Failed to invalidate user cache entries after password update",
			zap.Error(delErr),
			zap.Strings("keys", keysToInvalidate),
			zap.String("userID", userID),
			zap.String("email", email))
	} else {
		c.logger.Debug("Invalidated user cache entries after password update",
			zap.Int64("deletedCount", deletedCount),
			zap.String("userID", userID),
			zap.String("email", email))
	}

	c.logger.Info("userRepositoryCache.UpdatePassword succeeded", zap.String("userID", userID), zap.String("email", email))
	return nil
}

func (c *userRepositoryCache) UpdateUserBanStatus(ctx context.Context, userID uuid.UUID, isBanned bool) error {
	c.logger.Debug("userRepositoryCache.UpdateUserBanStatus called", zap.String("userID", userID.String()), zap.Bool("isBanned", isBanned))

	user, _ := c.FindUserById(userID.String())

	err := c.userRepository.UpdateUserBanStatus(ctx, userID, isBanned)
	if err != nil {
		c.logger.Error("Failed to update user ban status in underlying repository", zap.String("userID", userID.String()), zap.Error(err))
		return err
	}

	cacheKeyUserByID := fmt.Sprintf("user:id:%s", userID.String())
	cacheKeysToDelete := []string{cacheKeyUserByID, "users:all", "users_details:all", "users:details:all"}

	cacheKeySummary := fmt.Sprintf("user_summary:%s", userID.String())
	cacheKeysToDelete = append(cacheKeysToDelete, cacheKeySummary)

	if user != nil {
		cacheKeyUserByUsername := fmt.Sprintf("user:username:%s", user.Username)
		cacheKeyUserByEmail := fmt.Sprintf("user:email:%s", user.Email)
		cacheKeysToDelete = append(cacheKeysToDelete, cacheKeyUserByUsername, cacheKeyUserByEmail)
	}

	errs := c.redis.Del(context.Background(), cacheKeysToDelete...).Err()
	if errs != nil {
		c.logger.Warn("Failed to invalidate user cache after ban status update", zap.String("userID", userID.String()), zap.Error(errs))
	} else {
		c.logger.Debug("Successfully invalidated user cache after ban status update", zap.String("userID", userID.String()), zap.Strings("keys", cacheKeysToDelete))
	}

	return nil
}
