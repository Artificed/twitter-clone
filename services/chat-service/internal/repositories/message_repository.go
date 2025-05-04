package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/db"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// MessageRepository defines the interface for message data operations.
type MessageRepository interface {
	SaveMessage(ctx context.Context, message *models.Message, media []*models.MessageMedia) (*models.Message, error)
	GetMessagesByChatID(ctx context.Context, chatID string, limit int, before *time.Time) ([]*models.Message, error)
	FindMessageByID(ctx context.Context, messageID string) (*models.Message, error)
	UnsendMessage(ctx context.Context, messageID, senderID string) error
	// DeleteMessageForUser(ctx context.Context, messageID, userID string) error // For future "delete for me"
}

// gormMessageRepository implements MessageRepository using GORM.
type gormMessageRepository struct {
	db     *gorm.DB
	logger *zap.Logger
	// We might need ChatRepository here if SaveMessage updates Chat directly,
	// but it's better to do that in the service layer to keep repos focused.
	// chatRepo ChatRepository
}

// NewMessageRepository creates a new GORM message repository.
func NewMessageRepository() MessageRepository {
	return &gormMessageRepository{
		db:     db.GetDB(),
		logger: logging.GetLogger().Named("MessageRepository"),
		// chatRepo: chatRepo, // Inject if needed
	}
}

// SaveMessage saves a new message and its associated media within a transaction.
// It does NOT update the chat's LastMessageAt; that should be handled by the service layer.
func (r *gormMessageRepository) SaveMessage(ctx context.Context, message *models.Message, media []*models.MessageMedia) (*models.Message, error) {
	r.logger.Debug("Saving message", zap.String("chatID", message.ChatID), zap.String("senderID", message.SenderID))

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Save the message record
		if err := tx.Create(message).Error; err != nil {
			r.logger.Error("Failed to save message record", zap.Error(err))
			return fmt.Errorf("failed to save message: %w", err)
		}
		r.logger.Debug("Message record saved", zap.String("messageID", message.ID))

		// 2. Save associated media, linking them to the message ID
		if len(media) > 0 {
			for i := range media {
				media[i].MessageID = message.ID // Ensure media is linked to the message
			}
			if err := tx.Create(&media).Error; err != nil {
				r.logger.Error("Failed to save message media", zap.Error(err), zap.String("messageID", message.ID))
				return fmt.Errorf("failed to save message media: %w", err)
			}
			r.logger.Debug("Message media saved", zap.String("messageID", message.ID), zap.Int("mediaCount", len(media)))
		}

		return nil // Commit transaction
	})

	if err != nil {
		return nil, err // Return error from transaction
	}

	// Preload media after successful save to return the complete message object
	if len(media) > 0 {
		err = r.db.WithContext(ctx).Model(message).Association("Media").Find(&message.Media)
		if err != nil {
			// Log the error but don't fail the whole operation, message is saved.
			r.logger.Error("Failed to preload media after saving message", zap.Error(err), zap.String("messageID", message.ID))
		}
	}

	r.logger.Info("Message saved successfully", zap.String("messageID", message.ID))
	return message, nil
}

// GetMessagesByChatID retrieves messages for a chat, ordered by creation time descending, with pagination.
// Uses cursor-based pagination (before timestamp).
func (r *gormMessageRepository) GetMessagesByChatID(ctx context.Context, chatID string, limit int, before *time.Time) ([]*models.Message, error) {
	var messages []*models.Message
	query := r.db.WithContext(ctx).
		Where("chat_id = ?", chatID).
		Order("created_at DESC"). // Get newest first
		Limit(limit).
		Preload("Media") // Preload associated media

	// If 'before' cursor is provided, fetch messages created before that time
	if before != nil {
		query = query.Where("created_at < ?", *before)
	}

	err := query.Find(&messages).Error
	if err != nil {
		r.logger.Error("Error getting messages by chat ID", zap.String("chatID", chatID), zap.Error(err))
		return nil, fmt.Errorf("failed to get messages: %w", err)
	}

	// Reverse the slice because we fetched newest first, but want to display oldest first in the batch
	// for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
	// 	messages[i], messages[j] = messages[j], messages[i]
	// }
	// --> Decision: Let the client/frontend reverse if needed. API returns newest first for pagination.

	r.logger.Debug("Retrieved messages for chat", zap.String("chatID", chatID), zap.Int("count", len(messages)), zap.Any("before", before))
	return messages, nil
}

// FindMessageByID finds a single message by its ID, preloading media.
func (r *gormMessageRepository) FindMessageByID(ctx context.Context, messageID string) (*models.Message, error) {
	var message models.Message
	err := r.db.WithContext(ctx).
		Preload("Media").
		Where("id = ?", messageID).
		First(&message).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			r.logger.Warn("Message not found by ID", zap.String("messageID", messageID))
			return nil, err // Return specific error
		}
		r.logger.Error("Error finding message by ID", zap.String("messageID", messageID), zap.Error(err))
		return nil, fmt.Errorf("failed to find message: %w", err)
	}
	return &message, nil
}

// UnsendMessage marks a message as unsent by setting the UnsentAt timestamp.
// It only allows the original sender to unsend the message.
func (r *gormMessageRepository) UnsendMessage(ctx context.Context, messageID, senderID string) error {
	r.logger.Debug("Attempting to unsend message", zap.String("messageID", messageID), zap.String("senderID", senderID))

	// Use a transaction to ensure atomicity (find and update)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var message models.Message
		// Find the message by ID and ensure it belongs to the sender and is not already unsent
		if err := tx.Where("id = ? AND sender_id = ? AND unsent_at IS NULL", messageID, senderID).First(&message).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				r.logger.Warn("Unsend failed: Message not found, already unsent, or sender mismatch", zap.String("messageID", messageID), zap.String("senderID", senderID))
				// Check if it exists at all to give a more specific error
				var exists int64
				tx.Model(&models.Message{}).Where("id = ?", messageID).Count(&exists)
				if exists == 0 {
					return fmt.Errorf("message not found")
				}
				// Check if sender matches
				var actualSender models.Message
				tx.Model(&models.Message{}).Select("sender_id").Where("id = ?", messageID).First(&actualSender)
				if actualSender.SenderID != senderID {
					return fmt.Errorf("permission denied: sender mismatch")
				}
				// Otherwise, it must be already unsent
				return fmt.Errorf("message already unsent or cannot be unsent")

			}
			r.logger.Error("Unsend failed: Error finding message", zap.String("messageID", messageID), zap.Error(err))
			return fmt.Errorf("failed to find message to unsend: %w", err)
		}

		// Check if the message is within the allowed time window (e.g., 1 minute) - Optional: Service layer might be better
		// if time.Since(message.CreatedAt) > time.Minute {
		// 	return fmt.Errorf("too late to unsend message")
		// }

		// Update the UnsentAt timestamp
		now := time.Now()
		if err := tx.Model(&message).Update("unsent_at", &now).Error; err != nil {
			r.logger.Error("Unsend failed: Error updating message", zap.String("messageID", messageID), zap.Error(err))
			return fmt.Errorf("failed to update message as unsent: %w", err)
		}

		return nil // Commit transaction
	})

	if err != nil {
		return err // Return error from transaction
	}

	r.logger.Info("Message unsent successfully", zap.String("messageID", messageID), zap.String("senderID", senderID))
	return nil
}
