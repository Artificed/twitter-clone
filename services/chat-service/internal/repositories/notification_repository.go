package repositories

import (
	"context"
	"fmt"

	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/db"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type NotificationRepository interface {
	CreateNotification(ctx context.Context, notification *models.Notification) error
	FindNotificationsByReceiverID(ctx context.Context, receiverID string) ([]*models.Notification, error) 
	FindNotificationsByReceiverIDAndType(ctx context.Context, receiverID string, notificationType models.NotificationType) ([]*models.Notification, error) 
	MarkNotificationAsRead(ctx context.Context, notificationID, receiverID string) error
	MarkAllNotificationsAsRead(ctx context.Context, receiverID string) error
	GetUnreadNotificationCount(ctx context.Context, receiverID string) (int64, error)
	DeleteNotification(ctx context.Context, notificationID, receiverID string) error
}

type gormNotificationRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewNotificationRepository() NotificationRepository {
	return &gormNotificationRepository{
		db:     db.GetDB(),
		logger: logging.GetLogger().Named("NotificationRepository"),
	}
}

func (r *gormNotificationRepository) CreateNotification(ctx context.Context, notification *models.Notification) error {
	r.logger.Debug("Creating notification", zap.String("receiverID", notification.ReceiverID))
	if err := r.db.WithContext(ctx).Create(notification).Error; err != nil {
		r.logger.Error("Error creating notification", zap.Error(err))
		return fmt.Errorf("failed to create notification: %w", err)
	}
	return nil
}

func (r *gormNotificationRepository) FindNotificationsByReceiverID(ctx context.Context, receiverID string) ([]*models.Notification, error) {
	var notifications []*models.Notification
	r.logger.Debug("Finding notifications by receiver ID", zap.String("receiverID", receiverID)) 

	if _, err := uuid.Parse(receiverID); err != nil {
		return nil, fmt.Errorf("invalid receiver ID format: %w", err)
	}

	query := r.db.WithContext(ctx).Where("receiver_id = ?", receiverID).Order("created_at DESC")

	err := query.Find(&notifications).Error
	if err != nil {
		r.logger.Error("Error finding notifications by receiver ID", zap.String("receiverID", receiverID), zap.Error(err))
		return nil, fmt.Errorf("failed to find notifications: %w", err)
	}

	r.logger.Debug("Found notifications for receiver", zap.String("receiverID", receiverID), zap.Int("count", len(notifications)))
	return notifications, nil
}

func (r *gormNotificationRepository) FindNotificationsByReceiverIDAndType(ctx context.Context, receiverID string, notificationType models.NotificationType) ([]*models.Notification, error) {
	var notifications []*models.Notification
	r.logger.Debug("Finding notifications by receiver ID and type",
		zap.String("receiverID", receiverID),
		zap.String("type", string(notificationType))) 

	if _, err := uuid.Parse(receiverID); err != nil {
		return nil, fmt.Errorf("invalid receiver ID format: %w", err)
	}

	query := r.db.WithContext(ctx).
		Where("receiver_id = ? AND type = ?", receiverID, notificationType).
		Order("created_at DESC")

	err := query.Find(&notifications).Error
	if err != nil {
		r.logger.Error("Error finding notifications by receiver ID and type",
			zap.String("receiverID", receiverID),
			zap.String("type", string(notificationType)),
			zap.Error(err))
		return nil, fmt.Errorf("failed to find notifications by type: %w", err)
	}

	r.logger.Debug("Found notifications for receiver by type",
		zap.String("receiverID", receiverID),
		zap.String("type", string(notificationType)),
		zap.Int("count", len(notifications)))
	return notifications, nil
}

func (r *gormNotificationRepository) MarkNotificationAsRead(ctx context.Context, notificationID, receiverID string) error {
	r.logger.Debug("Marking notification as read", zap.String("notificationID", notificationID), zap.String("receiverID", receiverID))

	if _, err := uuid.Parse(notificationID); err != nil {
		return fmt.Errorf("invalid notification ID format: %w", err)
	}
	if _, err := uuid.Parse(receiverID); err != nil {
		return fmt.Errorf("invalid receiver ID format: %w", err)
	}

	err := r.db.WithContext(ctx).Model(&models.Notification{}).
		Where("id = ? AND receiver_id = ?", notificationID, receiverID).
		Update("read", true).Error
	if err != nil {
		r.logger.Error("Error marking notification as read", zap.String("notificationID", notificationID), zap.String("receiverID", receiverID), zap.Error(err))
		return fmt.Errorf("failed to mark notification as read: %w", err)
	}

	return nil
}

func (r *gormNotificationRepository) MarkAllNotificationsAsRead(ctx context.Context, receiverID string) error {
	r.logger.Debug("Marking all notifications as read", zap.String("receiverID", receiverID))

	if _, err := uuid.Parse(receiverID); err != nil {
		return fmt.Errorf("invalid receiver ID format: %w", err)
	}

	err := r.db.WithContext(ctx).Model(&models.Notification{}).
		Where("receiver_id = ?", receiverID).
		Update("read", true).Error
	if err != nil {
		r.logger.Error("Error marking all notifications as read", zap.String("receiverID", receiverID), zap.Error(err))
		return fmt.Errorf("failed to mark all notifications as read: %w", err)
	}

	return nil
}

func (r *gormNotificationRepository) GetUnreadNotificationCount(ctx context.Context, receiverID string) (int64, error) {
	r.logger.Debug("Getting unread notification count", zap.String("receiverID", receiverID))

	if _, err := uuid.Parse(receiverID); err != nil {
		return 0, fmt.Errorf("invalid receiver ID format: %w", err)
	}

	var count int64
	err := r.db.WithContext(ctx).Model(&models.Notification{}).
		Where("receiver_id = ? AND read = ?", receiverID, false).
		Count(&count).Error
	if err != nil {
		r.logger.Error("Error getting unread notification count", zap.String("receiverID", receiverID), zap.Error(err))
		return 0, fmt.Errorf("failed to get unread notification count: %w", err)
	}

	return count, nil
}

func (r *gormNotificationRepository) DeleteNotification(ctx context.Context, notificationID, receiverID string) error {
	r.logger.Debug("Deleting notification", zap.String("notificationID", notificationID), zap.String("receiverID", receiverID))

	if _, err := uuid.Parse(notificationID); err != nil {
		return fmt.Errorf("invalid notification ID format: %w", err)
	}
	if _, err := uuid.Parse(receiverID); err != nil {
		return fmt.Errorf("invalid receiver ID format: %w", err)
	}

	err := r.db.WithContext(ctx).Where("id = ? AND receiver_id = ?", notificationID, receiverID).Delete(&models.Notification{}).Error
	if err != nil {
		r.logger.Error("Error deleting notification", zap.String("notificationID", notificationID), zap.String("receiverID", receiverID), zap.Error(err))
		return fmt.Errorf("failed to delete notification: %w", err)
	}

	return nil
}
