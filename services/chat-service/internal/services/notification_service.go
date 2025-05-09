package services

import (
	"context"
	"fmt"

	userClient "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/client/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type NotificationService struct {
	notificationRepo repositories.NotificationRepository
	userClient       userClient.Client
	logger *zap.Logger
}

func NewNotificationService(
	repo repositories.NotificationRepository,
	usrClient userClient.Client,
) *NotificationService {
	return &NotificationService{
		notificationRepo: repo,
		userClient:       usrClient,
		logger: logging.GetLogger().Named("NotificationService"),
	}
}

func (s *NotificationService) CreateNotification(ctx context.Context, receiverID, senderID string, notificationType models.NotificationType, message, threadID, communityID *string) (*models.Notification, error) {
	s.logger.Debug("Service: Creating notification",
		zap.String("receiverID", receiverID),
		zap.String("senderID", senderID),
		zap.String("type", string(notificationType)),
	)

	if _, err := uuid.Parse(receiverID); err != nil {
		return nil, fmt.Errorf("invalid ReceiverID format: %w", err)
	}
	if senderID != "" {
		if _, err := uuid.Parse(senderID); err != nil {
			return nil, fmt.Errorf("invalid SenderID format: %w", err)
		}
	}
	switch notificationType {
	case models.NotificationTypeLike, models.NotificationTypeRepost, models.NotificationTypeFollow, models.NotificationTypeMention, models.NotificationTypeCommunity:
	
	default:
		return nil, fmt.Errorf("invalid notification type: %s", notificationType)
	}
	if threadID != nil && *threadID != "" {
		if _, err := uuid.Parse(*threadID); err != nil {
			return nil, fmt.Errorf("invalid ThreadID format: %w", err)
		}
	}
	if communityID != nil && *communityID != "" {
		if _, err := uuid.Parse(*communityID); err != nil {
			return nil, fmt.Errorf("invalid CommunityID format: %w", err)
		}
	}

	notification := &models.Notification{
		ReceiverID:  receiverID,
		SenderID:    senderID,
		Type:        notificationType,
		Message:     message,
		ThreadID:    threadID,
		CommunityID: communityID,
		IsRead:      false,
	}

	err := s.notificationRepo.CreateNotification(ctx, notification)
	if err != nil {
		s.logger.Error("Failed to create notification via repository", zap.Error(err))
		return nil, fmt.Errorf("failed to save notification: %w", err)
	}
	s.logger.Info("Notification saved to DB", zap.String("notificationID", notification.ID))

	return notification, nil 
}

func (s *NotificationService) GetNotificationsForUser(ctx context.Context, receiverID string) ([]models.NotificationWithSender, error) {
	s.logger.Debug("Service: Getting notifications for user", zap.String("receiverID", receiverID))

	if _, err := uuid.Parse(receiverID); err != nil {
		return nil, fmt.Errorf("invalid ReceiverID format: %w", err)
	}

	dbNotifications, err := s.notificationRepo.FindNotificationsByReceiverID(ctx, receiverID)
	if err != nil {
		if err != gorm.ErrRecordNotFound {
			s.logger.Error("Failed to get notifications from repository", zap.Error(err), zap.String("receiverID", receiverID))
			return nil, fmt.Errorf("failed to retrieve notifications: %w", err)
		}
		s.logger.Debug("No notifications found for user in repository", zap.String("receiverID", receiverID))
		return []models.NotificationWithSender{}, nil 
	}

	senderIDsMap := make(map[string]struct{})
	for _, notif := range dbNotifications {
		if notif.SenderID != "" {
			senderIDsMap[notif.SenderID] = struct{}{}
		}
	}
	uniqueSenderIDs := make([]string, 0, len(senderIDsMap))
	for id := range senderIDsMap {
		uniqueSenderIDs = append(uniqueSenderIDs, id)
	}

	senderSummariesMap := make(map[string]*models.UserSummary)
	if len(uniqueSenderIDs) > 0 {
		fetchedSummaries, err := s.userClient.GetUsersSummary(ctx, uniqueSenderIDs)
		if err != nil {
			s.logger.Error("Failed to get sender summaries from user client", zap.Error(err), zap.Strings("senderIDs", uniqueSenderIDs))
		} else {
			for _, summary := range fetchedSummaries {
				if summary != nil { 
					senderSummariesMap[summary.Id] = &models.UserSummary{ 
						ID:              summary.Id,
						Name:            summary.Name,
						Username:        summary.Username,
						ProfileImageURL: summary.ProfileImageUrl,
						IsVerified:      summary.IsVerified,
					}
				}
			}
		}
	}

	result := make([]models.NotificationWithSender, len(dbNotifications))
	for i, notif := range dbNotifications {
		result[i] = models.NotificationWithSender{
			Notification: *notif,
			Sender:       senderSummariesMap[notif.SenderID],
		}
	}

	s.logger.Debug("Successfully retrieved notifications and sender summaries", zap.String("receiverID", receiverID), zap.Int("count", len(result)))
	return result, nil
}