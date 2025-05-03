package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type userRepositoryCache struct {
	userRepository repositories.UserRepository
	redis          *redis.Client
	logger         *zap.Logger
}

func NewUserRepositoryCache(userRepository repositories.UserRepository, redis *redis.Client) repositories.UserRepository {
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
		// Don't fail the operation, just log the caching error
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
		// Fallback to DB, but log the error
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
		// Also cache by ID and email if found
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
		// Also cache by username and email if found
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
		// Also cache by ID and username if found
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
		c.redis.Set(ctx, cacheKey, data, 1*time.Hour) // Shorter expiry for potentially large/volatile list
	}
	return users, nil
}

func (c *userRepositoryCache) UpdateUser(user *models.User) (*models.User, error) {
	updatedUser, err := c.userRepository.UpdateUser(user)
	if err != nil {
		c.logger.Error("Error updating user in underlying repository", zap.Error(err), zap.String("userID", user.ID.String()))
		return nil, err
	}

	// Invalidate cache entries after successful update
	ctx := context.Background()
	cacheKeyID := fmt.Sprintf("user:id:%s", updatedUser.ID)
	cacheKeyUsername := fmt.Sprintf("user:username:%s", updatedUser.Username)
	cacheKeyEmail := fmt.Sprintf("user:email:%s", updatedUser.Email)
	cacheKeyAll := "users:all"

	// Invalidate individual user caches and the 'all users' cache
	keysToInvalidate := []string{cacheKeyID, cacheKeyUsername, cacheKeyEmail, cacheKeyAll}
	deletedCount, delErr := c.redis.Del(ctx, keysToInvalidate...).Result()
	if delErr != nil {
		c.logger.Error("Failed to invalidate user cache entries after update",
			zap.Error(delErr),
			zap.Strings("keys", keysToInvalidate))
		// Log the error but don't fail the operation
	} else {
		c.logger.Debug("Invalidated user cache entries after update",
			zap.Int64("deletedCount", deletedCount),
			zap.String("userID", updatedUser.ID.String()))
	}

	// Re-cache the updated user immediately
	data, marshalErr := json.Marshal(updatedUser)
	if marshalErr != nil {
		c.logger.Error("Failed to marshal updated user for caching", zap.Error(marshalErr), zap.String("userID", updatedUser.ID.String()))
	} else {
		expiration := 24 * time.Hour
		// Set cache for ID, Username, and Email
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

// UpdatePinnedItem calls the underlying repository and invalidates relevant caches.
// Renamed from UpdatePinnedThread, added isReply parameter
func (c *userRepositoryCache) UpdatePinnedItem(ctx context.Context, userID uuid.UUID, itemID *uuid.UUID, isReply bool) error {
	// Call the actual repository method first, passing the isReply flag
	err := c.userRepository.UpdatePinnedItem(ctx, userID, itemID, isReply)
	if err != nil {
		c.logger.Error("Error updating pinned item in underlying repository", zap.Error(err), zap.String("userID", userID.String()), zap.Bool("isReply", isReply))
		return err // Return the error from the repository
	}

	// If the update was successful, invalidate the cache for this user.
	// We need the user's username and email to invalidate all keys.
	// Fetch the user data (potentially from cache first, then DB if needed) to get username/email.
	// Using FindUserById which already has caching logic.
	user, findErr := c.FindUserById(userID.String()) // Use the cached FindUserById
	if findErr != nil {
		c.logger.Error("Failed to find user data for cache invalidation after updating pinned item",
			zap.Error(findErr),
			zap.String("userID", userID.String()))
		// Don't return an error here, the primary operation succeeded. Just log.
		return nil
	}

	// Invalidate cache entries
	cacheKeyID := fmt.Sprintf("user:id:%s", userID.String())
	cacheKeyUsername := fmt.Sprintf("user:username:%s", user.Username)
	cacheKeyEmail := fmt.Sprintf("user:email:%s", user.Email)
	cacheKeyAll := "users:all" // Invalidate the list cache as well

	keysToInvalidate := []string{cacheKeyID, cacheKeyUsername, cacheKeyEmail, cacheKeyAll}
	deletedCount, delErr := c.redis.Del(context.Background(), keysToInvalidate...).Result() // Use a background context for cache ops
	if delErr != nil {
		c.logger.Error("Failed to invalidate user cache entries after updating pinned item",
			zap.Error(delErr),
			zap.Strings("keys", keysToInvalidate))
		// Log the error but don't fail the operation
	} else {
		c.logger.Debug("Invalidated user cache entries after updating pinned item",
			zap.Int64("deletedCount", deletedCount),
			zap.String("userID", userID.String()))
	}

	// Optionally: Re-cache the updated user data immediately.
	// However, for a simple field update like pinned item IDs, invalidation is often sufficient.

	return nil // Return nil because the repository update was successful
}
