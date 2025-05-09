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

type MessageRepository interface {
	SaveMessage(ctx context.Context, message *models.Message) (*models.Message, error)
	GetMessagesByChatID(ctx context.Context, chatID string, limit int, before *time.Time) ([]*models.Message, error)
	FindMessageByID(ctx context.Context, messageID string) (*models.Message, error)
	UnsendMessage(ctx context.Context, messageID, senderID string) error
}

type gormMessageRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewMessageRepository() MessageRepository {
	return &gormMessageRepository{
		db:     db.GetDB(),
		logger: logging.GetLogger().Named("MessageRepository"),
	}
}

func (r *gormMessageRepository) SaveMessage(ctx context.Context, message *models.Message) (*models.Message, error) {
	r.logger.Debug("Saving message",
		zap.String("chatID", message.ChatID),
		zap.String("senderID", message.SenderID),
		zap.Stringp("mediaType", (*string)(message.MediaType)),
	)

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(message).Error; err != nil {
			r.logger.Error("Failed to save message record", zap.Error(err))
			return fmt.Errorf("failed to save message: %w", err)
		}
		r.logger.Debug("Message record saved", zap.String("messageID", message.ID))
		return nil
	})

	if err != nil {
		return nil, err
	}

	r.logger.Info("Message saved successfully", zap.String("messageID", message.ID))
	return message, nil
}

func (r *gormMessageRepository) GetMessagesByChatID(ctx context.Context, chatID string, limit int, before *time.Time) ([]*models.Message, error) {
	var messages []*models.Message
	query := r.db.WithContext(ctx).
		Where("chat_id = ?", chatID).
		Order("created_at DESC").
		Limit(limit)

	if before != nil {
		query = query.Where("created_at < ?", *before)
	}

	err := query.Find(&messages).Error
	if err != nil {
		r.logger.Error("Error getting messages by chat ID", zap.String("chatID", chatID), zap.Error(err))
		return nil, fmt.Errorf("failed to get messages: %w", err)
	}

	r.logger.Debug("Retrieved messages for chat", zap.String("chatID", chatID), zap.Int("count", len(messages)), zap.Any("before", before))
	return messages, nil
}

func (r *gormMessageRepository) FindMessageByID(ctx context.Context, messageID string) (*models.Message, error) {
	var message models.Message
	err := r.db.WithContext(ctx).
		Where("id = ?", messageID).
		First(&message).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			r.logger.Warn("Message not found by ID", zap.String("messageID", messageID))
			return nil, err
		}
		r.logger.Error("Error finding message by ID", zap.String("messageID", messageID), zap.Error(err))
		return nil, fmt.Errorf("failed to find message: %w", err)
	}
	return &message, nil
}

func (r *gormMessageRepository) UnsendMessage(ctx context.Context, messageID, senderID string) error {
	r.logger.Debug("Attempting to unsend message", zap.String("messageID", messageID), zap.String("senderID", senderID))

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var message models.Message
		if err := tx.Unscoped().
			Where("id = ? AND sender_id = ? AND unsent_at IS NULL", messageID, senderID).
			First(&message).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				r.logger.Warn("Unsend failed: Message not found, already unsent/deleted, or sender mismatch", zap.String("messageID", messageID), zap.String("senderID", senderID))
				var exists int64
				tx.Unscoped().Model(&models.Message{}).Where("id = ?", messageID).Count(&exists)
				if exists == 0 {
					return fmt.Errorf("message not found")
				}
				var actualSender models.Message
				tx.Unscoped().Model(&models.Message{}).Select("sender_id").Where("id = ?", messageID).First(&actualSender)
				if actualSender.SenderID != senderID {
					return fmt.Errorf("permission denied: sender mismatch")
				}
				return fmt.Errorf("message already unsent or deleted")
			}
			r.logger.Error("Unsend failed: Error finding message", zap.String("messageID", messageID), zap.Error(err))
			return fmt.Errorf("failed to find message to unsend: %w", err)
		}

		now := time.Now().UTC()
		result := tx.Model(&message).Updates(map[string]interface{}{"unsent_at": &now})
		if result.Error != nil {
			r.logger.Error("Unsend failed: Error updating message", zap.String("messageID", messageID), zap.Error(result.Error))
			return fmt.Errorf("failed to update message as unsent: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			r.logger.Warn("Unsend failed: No rows affected during update", zap.String("messageID", messageID))
			return fmt.Errorf("failed to unsend message, record might have changed")
		}

		return nil
	})

	if err != nil {
		return err
	}

	r.logger.Info("Message unsent successfully", zap.String("messageID", messageID), zap.String("senderID", senderID))
	return nil
}
