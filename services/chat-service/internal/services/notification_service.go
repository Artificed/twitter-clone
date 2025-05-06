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

// NotificationService handles business logic related to notifications.
type NotificationService struct {
	notificationRepo repositories.NotificationRepository
	userClient       userClient.Client
	// hub              *websocket.Hub // Removed Hub dependency
	logger *zap.Logger
}

// NewNotificationService creates a new NotificationService.
func NewNotificationService(
	repo repositories.NotificationRepository,
	usrClient userClient.Client,
	// hub *websocket.Hub, // Removed Hub dependency
) *NotificationService {
	return &NotificationService{
		notificationRepo: repo,
		userClient:       usrClient,
		// hub:              hub, // Removed Hub dependency
		logger: logging.GetLogger().Named("NotificationService"),
	}
}

// CreateNotification validates and creates a notification in the DB.
// Renamed from CreateAndBroadcastNotification.
func (s *NotificationService) CreateNotification(ctx context.Context, receiverID, senderID string, notificationType models.NotificationType, message, threadID, communityID *string) (*models.Notification, error) {
	s.logger.Debug("Service: Creating notification",
		zap.String("receiverID", receiverID),
		zap.String("senderID", senderID),
		zap.String("type", string(notificationType)),
	)

	// --- Validation ---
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
		// Valid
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
	// --- End Validation ---

	notification := &models.Notification{
		ReceiverID:  receiverID,
		SenderID:    senderID,
		Type:        notificationType,
		Message:     message,
		ThreadID:    threadID,
		CommunityID: communityID,
		IsRead:      false,
	}

	// Create in DB via repository
	err := s.notificationRepo.CreateNotification(ctx, notification)
	if err != nil {
		s.logger.Error("Failed to create notification via repository", zap.Error(err))
		return nil, fmt.Errorf("failed to save notification: %w", err)
	}
	s.logger.Info("Notification saved to DB", zap.String("notificationID", notification.ID))

	// Removed broadcast call from service
	// go s.hub.BroadcastNewNotification(context.Background(), notification)

	return notification, nil // Return the created notification
}

// GetNotificationsForUser retrieves notifications for a user, including sender details.
// (This method remains largely the same as it doesn't involve broadcasting)
func (s *NotificationService) GetNotificationsForUser(ctx context.Context, receiverID string) ([]models.NotificationWithSender, error) {
	s.logger.Debug("Service: Getting notifications for user", zap.String("receiverID", receiverID))

	// Validate receiverID
	if _, err := uuid.Parse(receiverID); err != nil {
		return nil, fmt.Errorf("invalid ReceiverID format: %w", err)
	}

	// Fetch from repository
	dbNotifications, err := s.notificationRepo.FindNotificationsByReceiverID(ctx, receiverID)
	if err != nil {
		// Don't treat 'record not found' as fatal, return empty list
		if err != gorm.ErrRecordNotFound {
			s.logger.Error("Failed to get notifications from repository", zap.Error(err), zap.String("receiverID", receiverID))
			return nil, fmt.Errorf("failed to retrieve notifications: %w", err)
		}
		s.logger.Debug("No notifications found for user in repository", zap.String("receiverID", receiverID))
		return []models.NotificationWithSender{}, nil // Return empty slice, not nil error
	}

	// --- Fetch Sender Summaries ---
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
			// Proceed without summaries, log error
		} else {
			for _, summary := range fetchedSummaries {
				if summary != nil { // Check if summary is not nil
					senderSummariesMap[summary.Id] = &models.UserSummary{ // Use websocket.UserSummary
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

	// --- Construct Result DTOs ---
	result := make([]models.NotificationWithSender, len(dbNotifications))
	for i, notif := range dbNotifications {
		result[i] = models.NotificationWithSender{
			Notification: *notif,
			Sender:       senderSummariesMap[notif.SenderID], // Will be nil if senderID is empty or fetch failed
		}
	}

	s.logger.Debug("Successfully retrieved notifications and sender summaries", zap.String("receiverID", receiverID), zap.Int("count", len(result)))
	return result, nil
}

// Add other notification-related business logic methods here if needed
// e.g., MarkAsRead, MarkAllAsRead, DeleteNotification etc.
