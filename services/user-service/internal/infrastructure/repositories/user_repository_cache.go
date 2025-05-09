package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/dtos"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	domainRepos "github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories" // Alias domain repositories
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type userRepositoryCache struct {
	userRepository domainRepos.UserRepository // Use interface type
	redis          *redis.Client
	logger         *zap.Logger
}

// Ensure NewUserRepositoryCache returns the interface type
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

// --- New Method Implementations ---

// GetUsersSummary attempts to fetch summaries from cache, falling back to the DB for misses.
func (c *userRepositoryCache) GetUsersSummary(ctx context.Context, userIDs []string) ([]*dtos.UserSummary, error) {
	if len(userIDs) == 0 {
		return []*dtos.UserSummary{}, nil
	}

	summaries := make(map[string]*dtos.UserSummary)
	cacheKeys := make([]string, len(userIDs))
	missingIDs := []string{}

	// 1. Try fetching from cache
	for i, id := range userIDs {
		cacheKeys[i] = fmt.Sprintf("user_summary:%s", id)
	}

	cachedResults, err := c.redis.MGet(ctx, cacheKeys...).Result()
	if err != nil && err != redis.Nil {
		c.logger.Warn("Redis MGet error fetching user summaries, falling back to DB", zap.Error(err), zap.Strings("userIDs", userIDs))
		// Fallback to fetching all from DB if MGet fails significantly
		return c.userRepository.GetUsersSummary(ctx, userIDs)
	}

	// 2. Process cached results and identify misses
	for i, result := range cachedResults {
		userID := userIDs[i]
		if result != nil { // Cache hit
			var summary dtos.UserSummary
			if err := json.Unmarshal([]byte(result.(string)), &summary); err == nil {
				summaries[userID] = &summary
				c.logger.Debug("Cache hit for user summary", zap.String("userID", userID))
			} else {
				c.logger.Warn("Failed to unmarshal cached user summary, will refetch", zap.String("userID", userID), zap.Error(err))
				missingIDs = append(missingIDs, userID)
			}
		} else { // Cache miss
			c.logger.Debug("Cache miss for user summary", zap.String("userID", userID))
			missingIDs = append(missingIDs, userID)
		}
	}

	// 3. Fetch missing summaries from the underlying repository
	if len(missingIDs) > 0 {
		c.logger.Debug("Fetching missing summaries from DB", zap.Strings("missingIDs", missingIDs))
		dbSummaries, dbErr := c.userRepository.GetUsersSummary(ctx, missingIDs)
		if dbErr != nil {
			c.logger.Error("Failed to fetch missing summaries from DB", zap.Error(dbErr), zap.Strings("missingIDs", missingIDs))
			// Return partial results from cache if possible, or the error
			// For simplicity, return error here. Could also return partial + error indication.
			return nil, dbErr
		}

		// 4. Add fetched summaries to results and cache them
		pipe := c.redis.Pipeline()
		cacheDuration := 1 * time.Hour // Cache summaries for 1 hour
		addedToCacheCount := 0
		for _, summary := range dbSummaries {
			summaries[summary.ID.String()] = summary // Add to the result map

			// Cache the newly fetched summary
			data, marshalErr := json.Marshal(summary)
			if marshalErr != nil {
				c.logger.Error("Failed to marshal summary for caching", zap.Error(marshalErr), zap.String("userID", summary.ID.String()))
				continue // Skip caching this one
			}
			cacheKey := fmt.Sprintf("user_summary:%s", summary.ID.String())
			pipe.Set(ctx, cacheKey, data, cacheDuration)
			addedToCacheCount++
		}
		if addedToCacheCount > 0 {
			_, execErr := pipe.Exec(ctx)
			if execErr != nil {
				c.logger.Error("Failed to execute Redis pipeline for caching summaries", zap.Error(execErr))
				// Log error, but don't fail the overall operation
			} else {
				c.logger.Debug("Cached missing summaries", zap.Int("count", addedToCacheCount))
			}
		}
	}

	// 5. Convert map back to slice in the original order
	finalSummaries := make([]*dtos.UserSummary, 0, len(userIDs))
	for _, id := range userIDs {
		if summary, ok := summaries[id]; ok {
			finalSummaries = append(finalSummaries, summary)
		}
		// If a summary is missing after DB fetch + cache attempt, it means it didn't exist in DB.
	}

	return finalSummaries, nil
}

// CheckUsersBlocked passes the call directly to the underlying repository (no caching for now).
func (c *userRepositoryCache) CheckUsersBlocked(ctx context.Context, userID_a, userID_b string) (aBlocksB bool, bBlocksA bool, err error) {
	// Pass through to the actual repository implementation
	// Caching could be added later if needed (e.g., cache block:A:B -> true for 5 minutes)
	return c.userRepository.CheckUsersBlocked(ctx, userID_a, userID_b)
}

// GetUserDetails retrieves all users with their details, with caching.
// This method is added to satisfy the UserRepository interface. It calls GetAllUserDetails.
func (c *userRepositoryCache) GetUserDetails(ctx context.Context) ([]*dtos.UserDetails, error) {
	return c.GetAllUserDetails(ctx)
}

// GetAllUserDetails retrieves all users with their details, with caching.
func (c *userRepositoryCache) GetAllUserDetails(ctx context.Context) ([]*dtos.UserDetails, error) {
	cacheKey := "users:details:all"
	logger := c.logger.Named("GetAllUserDetails")

	// 1. Try fetching from cache
	cachedData, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var details []*dtos.UserDetails
		if jsonErr := json.Unmarshal([]byte(cachedData), &details); jsonErr == nil {
			logger.Debug("Cache hit for GetAllUserDetails")
			return details, nil
		} else {
			logger.Warn("Failed to unmarshal cached user details", zap.Error(jsonErr))
			//  to fetch from DB, cache will be overwritten
		}
	} else if err != redis.Nil {
		logger.Warn("Redis error while getting all user details", zap.Error(err))
		// Fallback to DB, but log the error
	}

	logger.Debug("Cache miss for GetAllUserDetails")
	// 2. Fetch from underlying repository if cache miss or error
	details, err := c.userRepository.GetAllUserDetails(ctx)
	if err != nil {
		logger.Error("Failed to get all user details from repository", zap.Error(err))
		return nil, err
	}

	// 3. Cache Proceedthe result
	data, marshalErr := json.Marshal(details)
	if marshalErr != nil {
		logger.Warn("Failed to marshal user details for caching", zap.Error(marshalErr))
	} else {
		if setErr := c.redis.Set(ctx, cacheKey, data, 10*time.Minute).Err(); setErr != nil { // Cache for 10 minutes
			logger.Warn("Failed to cache all user details", zap.Error(setErr))
		}
	}

	return details, nil
}

// UpdatePassword updates a user's password and invalidates relevant caches.
// It now takes an email instead of a userID.
func (c *userRepositoryCache) UpdatePassword(ctx context.Context, email string, newPasswordHash string) error {
	c.logger.Debug("userRepositoryCache.UpdatePassword called", zap.String("email", email))

	// 0. Before calling the DB, try to get the user by email to get their ID and current details for cache invalidation.
	// This also serves as a check if the user exists.
	user, findErr := c.FindUserByEmail(email) // Use the cached FindUserByEmail
	if findErr != nil {
		c.logger.Error("Failed to find user by email before password update",
			zap.Error(findErr),
			zap.String("email", email))
		// If user not found by email (cached or DB), then the update will also fail.
		// We can return the error from FindUserByEmail directly.
		return findErr
	}
	userID := user.ID.String() // Get the userID for subsequent operations and logging

	// 1. Call the underlying repository to update the password in the database.
	// The repository's UpdatePassword method now also takes email.
	err := c.userRepository.UpdatePassword(ctx, email, newPasswordHash)
	if err != nil {
		c.logger.Error("Error updating password in underlying repository", zap.Error(err), zap.String("email", email), zap.String("userID", userID))
		return err // Return the error from the repository
	}

	// 2. If the DB update was successful, invalidate the cache for this user.
	// We already have the user object from the FindUserByEmail call.
	// The user object contains the ID, username, and email needed for cache keys.

	// 3. Invalidate cache entries
	cacheKeyID := fmt.Sprintf("user:id:%s", userID)
	cacheKeyUsername := fmt.Sprintf("user:username:%s", user.Username)
	cacheKeyEmail := fmt.Sprintf("user:email:%s", user.Email) // email is the input param, but using user.Email for consistency
	cacheKeyAll := "users:all"                                // Invalidate the list cache as well

	keysToInvalidate := []string{cacheKeyID, cacheKeyUsername, cacheKeyEmail, cacheKeyAll}
	// Also invalidate the user_summary cache for this user
	cacheKeySummary := fmt.Sprintf("user_summary:%s", userID)
	keysToInvalidate = append(keysToInvalidate, cacheKeySummary)

	deletedCount, delErr := c.redis.Del(context.Background(), keysToInvalidate...).Result() // Use a background context for cache ops
	if delErr != nil {
		c.logger.Error("Failed to invalidate user cache entries after password update",
			zap.Error(delErr),
			zap.Strings("keys", keysToInvalidate),
			zap.String("userID", userID),
			zap.String("email", email))
		// Log the error but don't fail the operation, password update was successful.
	} else {
		c.logger.Debug("Invalidated user cache entries after password update",
			zap.Int64("deletedCount", deletedCount),
			zap.String("userID", userID),
			zap.String("email", email))
	}

	// 4. Optionally: Re-cache the updated user data immediately.
	// For now, we'll rely on subsequent reads to repopulate the cache.

	c.logger.Info("userRepositoryCache.UpdatePassword succeeded", zap.String("userID", userID), zap.String("email", email))
	return nil // Return nil because the repository update was successful
}

// UpdateUserBanStatus updates the ban status in the repository and invalidates cache.
func (c *userRepositoryCache) UpdateUserBanStatus(ctx context.Context, userID uuid.UUID, isBanned bool) error {
	c.logger.Debug("userRepositoryCache.UpdateUserBanStatus called", zap.String("userID", userID.String()), zap.Bool("isBanned", isBanned))

	err := c.userRepository.UpdateUserBanStatus(ctx, userID, isBanned)
	if err != nil {
		c.logger.Error("Failed to update user ban status in underlying repository", zap.String("userID", userID.String()), zap.Error(err))
		return err
	}

	// Invalidate cache for the specific user and the all users list
	user, findErr := c.FindUserById(userID.String()) // Use cached FindUserById to get details for key construction
	if findErr == nil && user != nil {
		cacheKeyUserByID := fmt.Sprintf("user:%s", userID.String())
		cacheKeyUserByUsername := fmt.Sprintf("user:%s", user.Username)
		cacheKeyUserByEmail := fmt.Sprintf("user:%s", user.Email)
		cacheKeyAllUsers := "users:all"
		cacheKeyAllUserDetails := "users_details:all"

		errs := c.redis.Del(context.Background(), cacheKeyUserByID, cacheKeyUserByUsername, cacheKeyUserByEmail, cacheKeyAllUsers, cacheKeyAllUserDetails).Err()
		if errs != nil {
			c.logger.Warn("Failed to invalidate user cache after ban status update", zap.String("userID", userID.String()), zap.Error(errs))
			// Non-fatal, proceed with operation
		} else {
			c.logger.Debug("Successfully invalidated user cache after ban status update", zap.String("userID", userID.String()))
		}
	} else {
		c.logger.Warn("Could not find user to invalidate cache after ban status update", zap.String("userID", userID.String()), zap.Error(findErr))
	}

	return nil
}