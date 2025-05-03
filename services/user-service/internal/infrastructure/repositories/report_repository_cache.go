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

type reportRepositoryCache struct {
	reportRepository repositories.ReportRepository
	redis            *redis.Client
	logger           *zap.Logger
}

func NewReportRepositoryCache(reportRepository repositories.ReportRepository, redis *redis.Client) repositories.ReportRepository {
	return &reportRepositoryCache{
		reportRepository: reportRepository,
		redis:            redis,
		logger:           logging.GetLogger().Named("ReportRepositoryCache"),
	}
}


func reportCacheKeyByID(id uuid.UUID) string {
	return fmt.Sprintf("report:id:%s", id.String())
}

func reportCacheKeyByReporter(reporterID uuid.UUID) string {
	return fmt.Sprintf("report:reporter:%s", reporterID.String())
}

func reportCacheKeyByReportedUser(reportedUserID uuid.UUID) string {
	return fmt.Sprintf("report:reported_user:%s", reportedUserID.String())
}

func reportCacheKeyByStatus(status models.ReportStatus) string {
	return fmt.Sprintf("report:status:%s", status)
}

func reportCacheKeyAll(offset, limit int) string {
	return fmt.Sprintf("report:all:offset%d:limit%d", offset, limit)
}

func reportCacheKeyAllCount() string {
	return "report:all:count"
}

func (c *reportRepositoryCache) invalidateReportCaches(ctx context.Context, report *models.Report) {
	keysToInvalidate := []string{
		reportCacheKeyByID(report.ID),
		reportCacheKeyByReporter(report.ReporterID),
		reportCacheKeyByReportedUser(report.ReportedUserID),
		reportCacheKeyByStatus(report.Status),
		reportCacheKeyAllCount(),
	}

	deletedCount, err := c.redis.Del(ctx, keysToInvalidate...).Result()
	if err != nil {
		c.logger.Error("Failed to invalidate report cache", zap.Error(err), zap.Strings("keys", keysToInvalidate))
	} else {
		c.logger.Debug("Invalidated report cache", zap.Int64("deletedCount", deletedCount), zap.Strings("keys", keysToInvalidate))
	}
}

func (c *reportRepositoryCache) CreateReport(report *models.Report) (*models.Report, error) {
	createdReport, err := c.reportRepository.CreateReport(report)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	c.invalidateReportCaches(ctx, createdReport)

	return createdReport, nil
}

func (c *reportRepositoryCache) FindReportByID(id uuid.UUID) (*models.Report, error) {
	ctx := context.Background()
	cacheKey := reportCacheKeyByID(id)

	val, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var report models.Report
		if json.Unmarshal([]byte(val), &report) == nil {
			c.logger.Debug("Cache hit for FindReportByID", zap.String("key", cacheKey))
			return &report, nil
		}
		c.logger.Warn("Failed to unmarshal cached report for ID", zap.String("key", cacheKey), zap.Error(err))
	}
	if err != redis.Nil {
		c.logger.Error("Redis error getting report by ID", zap.String("key", cacheKey), zap.Error(err))
	}

	c.logger.Debug("Cache miss for FindReportByID", zap.String("key", cacheKey))
	report, err := c.reportRepository.FindReportByID(id)
	if err != nil {
		return nil, err
	}

	data, marshalErr := json.Marshal(report)
	if marshalErr != nil {
		c.logger.Error("Failed to marshal report for caching", zap.String("key", cacheKey), zap.Error(marshalErr))
	} else {
		setErr := c.redis.Set(ctx, cacheKey, data, 1*time.Hour).Err()
		if setErr != nil {
			c.logger.Error("Failed to cache report by ID", zap.String("key", cacheKey), zap.Error(setErr))
		}
	}

	return report, nil
}

func (c *reportRepositoryCache) FindReportsByReporter(reporterID uuid.UUID) ([]*models.Report, error) {
	ctx := context.Background()
	cacheKey := reportCacheKeyByReporter(reporterID)

	val, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var reports []*models.Report
		if json.Unmarshal([]byte(val), &reports) == nil {
			c.logger.Debug("Cache hit for FindReportsByReporter", zap.String("key", cacheKey))
			return reports, nil
		}
		c.logger.Warn("Failed to unmarshal cached reports for reporter", zap.String("key", cacheKey), zap.Error(err))
	}
	if err != redis.Nil {
		c.logger.Error("Redis error getting reports by reporter", zap.String("key", cacheKey), zap.Error(err))
	}

	c.logger.Debug("Cache miss for FindReportsByReporter", zap.String("key", cacheKey))
	reports, err := c.reportRepository.FindReportsByReporter(reporterID)
	if err != nil {
		return nil, err
	}

	data, marshalErr := json.Marshal(reports)
	if marshalErr != nil {
		c.logger.Error("Failed to marshal reports for caching", zap.String("key", cacheKey), zap.Error(marshalErr))
	} else {
		setErr := c.redis.Set(ctx, cacheKey, data, 30*time.Minute).Err() // Shorter expiry for lists
		if setErr != nil {
			c.logger.Error("Failed to cache reports by reporter", zap.String("key", cacheKey), zap.Error(setErr))
		}
	}

	return reports, nil
}

func (c *reportRepositoryCache) FindReportsByReportedUser(reportedUserID uuid.UUID) ([]*models.Report, error) {
	ctx := context.Background()
	cacheKey := reportCacheKeyByReportedUser(reportedUserID)

	val, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var reports []*models.Report
		if json.Unmarshal([]byte(val), &reports) == nil {
			c.logger.Debug("Cache hit for FindReportsByReportedUser", zap.String("key", cacheKey))
			return reports, nil
		}
		c.logger.Warn("Failed to unmarshal cached reports for reported user", zap.String("key", cacheKey), zap.Error(err))
	}
	if err != redis.Nil {
		c.logger.Error("Redis error getting reports by reported user", zap.String("key", cacheKey), zap.Error(err))
	}

	c.logger.Debug("Cache miss for FindReportsByReportedUser", zap.String("key", cacheKey))
	reports, err := c.reportRepository.FindReportsByReportedUser(reportedUserID)
	if err != nil {
		return nil, err
	}

	data, marshalErr := json.Marshal(reports)
	if marshalErr != nil {
		c.logger.Error("Failed to marshal reports for caching", zap.String("key", cacheKey), zap.Error(marshalErr))
	} else {
		setErr := c.redis.Set(ctx, cacheKey, data, 30*time.Minute).Err()
		if setErr != nil {
			c.logger.Error("Failed to cache reports by reported user", zap.String("key", cacheKey), zap.Error(setErr))
		}
	}

	return reports, nil
}

func (c *reportRepositoryCache) FindReportsByStatus(status models.ReportStatus) ([]*models.Report, error) {
	ctx := context.Background()
	cacheKey := reportCacheKeyByStatus(status)

	val, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var reports []*models.Report
		if json.Unmarshal([]byte(val), &reports) == nil {
			c.logger.Debug("Cache hit for FindReportsByStatus", zap.String("key", cacheKey))
			return reports, nil
		}
		c.logger.Warn("Failed to unmarshal cached reports for status", zap.String("key", cacheKey), zap.Error(err))
	}
	if err != redis.Nil {
		c.logger.Error("Redis error getting reports by status", zap.String("key", cacheKey), zap.Error(err))
	}

	c.logger.Debug("Cache miss for FindReportsByStatus", zap.String("key", cacheKey))
	reports, err := c.reportRepository.FindReportsByStatus(status)
	if err != nil {
		return nil, err
	}

	data, marshalErr := json.Marshal(reports)
	if marshalErr != nil {
		c.logger.Error("Failed to marshal reports for caching", zap.String("key", cacheKey), zap.Error(marshalErr))
	} else {
		setErr := c.redis.Set(ctx, cacheKey, data, 15*time.Minute).Err() // Potentially volatile, shorter expiry
		if setErr != nil {
			c.logger.Error("Failed to cache reports by status", zap.String("key", cacheKey), zap.Error(setErr))
		}
	}

	return reports, nil
}

func (c *reportRepositoryCache) UpdateReportStatus(id uuid.UUID, status models.ReportStatus, approvedAt *time.Time) error {
	// Fetch the report first to get all details needed for invalidation
	// Use the non-cached version to ensure we get the state before update
	report, findErr := c.reportRepository.FindReportByID(id)
	if findErr != nil {
		c.logger.Error("Failed to find report before status update for cache invalidation", zap.String("reportID", id.String()), zap.Error(findErr))
		// Proceed with the update anyway, but invalidation might be incomplete
	}

	err := c.reportRepository.UpdateReportStatus(id, status, approvedAt)
	if err != nil {
		return err
	}

	// Invalidate caches if the update was successful
	ctx := context.Background()
	if report != nil {
		// Invalidate based on the old status as well
		oldStatusKey := reportCacheKeyByStatus(report.Status)
		c.redis.Del(ctx, oldStatusKey)
		// Update the report object with the new status for full invalidation
		report.Status = status
		c.invalidateReportCaches(ctx, report)
	} else {
		// If we couldn't fetch the report beforehand, do a broader invalidation
		// This is less efficient but safer.
		keysPattern := "report:*"
		iter := c.redis.Scan(ctx, 0, keysPattern, 0).Iterator()
		keysToDelete := []string{}
		for iter.Next(ctx) {
			keysToDelete = append(keysToDelete, iter.Val())
		}
		if err := iter.Err(); err != nil {
			c.logger.Error("Error scanning report keys for invalidation", zap.Error(err))
		} else if len(keysToDelete) > 0 {
			deletedCount, delErr := c.redis.Del(ctx, keysToDelete...).Result()
			if delErr != nil {
				c.logger.Error("Failed broad report cache invalidation", zap.Error(delErr))
			} else {
				c.logger.Debug("Performed broad report cache invalidation", zap.Int64("deletedCount", deletedCount))
			}
		}
	}

	return nil
}

func (c *reportRepositoryCache) GetAllReports(offset, limit int) ([]*models.Report, int64, error) {
	ctx := context.Background()
	listCacheKey := reportCacheKeyAll(offset, limit)
	countCacheKey := reportCacheKeyAllCount()

	var reports []*models.Report

	// Try fetching the list from cache
	listVal, listErr := c.redis.Get(ctx, listCacheKey).Result()
	if listErr == nil {
		if json.Unmarshal([]byte(listVal), &reports) == nil {
			c.logger.Debug("Cache hit for GetAllReports list", zap.String("key", listCacheKey))
			// Now try fetching the count from cache
			countVal, countErr := c.redis.Get(ctx, countCacheKey).Result()
			if countErr == nil {
				if parsedCount, parseErr := strconv.ParseInt(countVal, 10, 64); parseErr == nil {
					c.logger.Debug("Cache hit for GetAllReports count", zap.String("key", countCacheKey))
					return reports, parsedCount, nil // Both list and count from cache
				}
				c.logger.Warn("Failed to parse cached report count", zap.String("key", countCacheKey), zap.String("value", countVal))
			}
			// Count cache miss or error, will fetch from DB
		} else {
			c.logger.Warn("Failed to unmarshal cached reports list", zap.String("key", listCacheKey), zap.Error(listErr))
			// List cache hit but unmarshal failed, treat as miss
			reports = nil // Ensure we fetch from DB
		}
	}
	if listErr != redis.Nil {
		c.logger.Error("Redis error getting reports list", zap.String("key", listCacheKey), zap.Error(listErr))
	}

	c.logger.Debug("Cache miss or partial hit for GetAllReports", zap.String("listKey", listCacheKey), zap.String("countKey", countCacheKey))
	// Fetch from the underlying repository
	dbReports, dbCount, err := c.reportRepository.GetAllReports(offset, limit)
	if err != nil {
		return nil, 0, err
	}

	// Cache the results
	listData, listMarshalErr := json.Marshal(dbReports)
	if listMarshalErr != nil {
		c.logger.Error("Failed to marshal reports list for caching", zap.String("key", listCacheKey), zap.Error(listMarshalErr))
	} else {
		listSetErr := c.redis.Set(ctx, listCacheKey, listData, 5*time.Minute).Err() // Cache list for 5 mins
		if listSetErr != nil {
			c.logger.Error("Failed to cache reports list", zap.String("key", listCacheKey), zap.Error(listSetErr))
		}
	}

	countSetErr := c.redis.Set(ctx, countCacheKey, strconv.FormatInt(dbCount, 10), 5*time.Minute).Err() // Cache count for 5 mins
	if countSetErr != nil {
		c.logger.Error("Failed to cache reports count", zap.String("key", countCacheKey), zap.Error(countSetErr))
	}

	return dbReports, dbCount, nil
}
