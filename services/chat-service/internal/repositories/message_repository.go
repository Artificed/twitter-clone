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
	// SaveMessage saves a new message. It expects MediaURL and MediaType to be set on the message struct if applicable.
	SaveMessage(ctx context.Context, message *models.Message) (*models.Message, error)
	GetMessagesByChatID(ctx context.Context, chatID string, limit int, before *time.Time) ([]*models.Message, error)
	FindMessageByID(ctx context.Context, messageID string) (*models.Message, error)
	UnsendMessage(ctx context.Context, messageID, senderID string) error
	// DeleteMessageForUser(ctx context.Context, messageID, userID string) error // For future "delete for me"
}

// gormMessageRepository implements MessageRepository using GORM.
type gormMessageRepository struct {
	db     *gorm.DB
	logger *zap.Logger
	// chatRepo ChatRepository // Inject if needed for updating chat last message timestamp
}

// NewMessageRepository creates a new GORM message repository.
func NewMessageRepository() MessageRepository {
	return &gormMessageRepository{
		db:     db.GetDB(), // Assumes db.GetDB() returns the initialized GORM DB instance
		logger: logging.GetLogger().Named("MessageRepository"),
	}
}

// SaveMessage saves a new message. MediaURL and MediaType are saved directly.
// It does NOT update the chat's LastMessageAt; that should be handled by the service layer.
func (r *gormMessageRepository) SaveMessage(ctx context.Context, message *models.Message) (*models.Message, error) {
	r.logger.Debug("Saving message",
		zap.String("chatID", message.ChatID),
		zap.String("senderID", message.SenderID),
		zap.Stringp("mediaType", (*string)(message.MediaType)), // Log media type if present,
	)

	// Use a transaction for potential future extensions, though simple create might not strictly need it.
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Save the message record (including MediaURL and MediaType if set)
		if err := tx.Create(message).Error; err != nil {
			r.logger.Error("Failed to save message record", zap.Error(err))
			return fmt.Errorf("failed to save message: %w", err)
		}
		r.logger.Debug("Message record saved", zap.String("messageID", message.ID))

		// --- Removed separate media saving logic ---

		return nil // Commit transaction
	})

	if err != nil {
		return nil, err // Return error from transaction
	}

	// --- Removed media preloading logic ---
	// MediaURL and MediaType are already part of the message struct.

	r.logger.Info("Message saved successfully", zap.String("messageID", message.ID))
	return message, nil
}

// GetMessagesByChatID retrieves messages for a chat, ordered by creation time descending, with pagination.
// Uses cursor-based pagination (before timestamp). MediaURL/MediaType are selected directly.
func (r *gormMessageRepository) GetMessagesByChatID(ctx context.Context, chatID string, limit int, before *time.Time) ([]*models.Message, error) {
	var messages []*models.Message
	query := r.db.WithContext(ctx).
		Where("chat_id = ?", chatID).
		Order("created_at DESC"). // Get newest first
		Limit(limit)
		// --- Removed Preload("Media") ---

	// If 'before' cursor is provided, fetch messages created before that time
	if before != nil {
		query = query.Where("created_at < ?", *before)
	}

	// Fetch messages including MediaURL and MediaType columns
	err := query.Find(&messages).Error
	if err != nil {
		r.logger.Error("Error getting messages by chat ID", zap.String("chatID", chatID), zap.Error(err))
		return nil, fmt.Errorf("failed to get messages: %w", err)
	}

	// Decision: Let the client/frontend reverse if needed. API returns newest first for pagination.

	r.logger.Debug("Retrieved messages for chat", zap.String("chatID", chatID), zap.Int("count", len(messages)), zap.Any("before", before))
	return messages, nil
}

// FindMessageByID finds a single message by its ID. MediaURL/MediaType are selected directly.
func (r *gormMessageRepository) FindMessageByID(ctx context.Context, messageID string) (*models.Message, error) {
	var message models.Message
	err := r.db.WithContext(ctx).
		// --- Removed Preload("Media") ---
		Where("id = ?", messageID).
		First(&message).Error // Fetches all columns including MediaURL/MediaType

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
		// Also check DeletedAt using GORM's soft delete feature awareness
		if err := tx.Unscoped(). // Use Unscoped to potentially find soft-deleted messages if needed, though unsending a deleted one is odd. Adjust if needed.
						Where("id = ? AND sender_id = ? AND unsent_at IS NULL", messageID, senderID).
						First(&message).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				r.logger.Warn("Unsend failed: Message not found, already unsent/deleted, or sender mismatch", zap.String("messageID", messageID), zap.String("senderID", senderID))
				// Check if it exists at all (including soft-deleted)
				var exists int64
				tx.Unscoped().Model(&models.Message{}).Where("id = ?", messageID).Count(&exists)
				if exists == 0 {
					return fmt.Errorf("message not found")
				}
				// Check if sender matches
				var actualSender models.Message
				tx.Unscoped().Model(&models.Message{}).Select("sender_id").Where("id = ?", messageID).First(&actualSender)
				if actualSender.SenderID != senderID {
					return fmt.Errorf("permission denied: sender mismatch")
				}
				// Otherwise, it must be already unsent or soft-deleted
				return fmt.Errorf("message already unsent or deleted")

			}
			r.logger.Error("Unsend failed: Error finding message", zap.String("messageID", messageID), zap.Error(err))
			return fmt.Errorf("failed to find message to unsend: %w", err)
		}

		// Update the UnsentAt timestamp
		now := time.Now().UTC() // Use UTC
		// Use Updates to only update specified fields and respect hooks/timestamps
		result := tx.Model(&message).Updates(map[string]interface{}{"unsent_at": &now})
		if result.Error != nil {
			r.logger.Error("Unsend failed: Error updating message", zap.String("messageID", messageID), zap.Error(result.Error))
			return fmt.Errorf("failed to update message as unsent: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			// Should not happen if First found the record, but good practice
			r.logger.Warn("Unsend failed: No rows affected during update", zap.String("messageID", messageID))
			return fmt.Errorf("failed to unsend message, record might have changed")
		}

		return nil // Commit transaction
	})

	if err != nil {
		return err // Return error from transaction
	}

	r.logger.Info("Message unsent successfully", zap.String("messageID", messageID), zap.String("senderID", senderID))
	return nil
}
