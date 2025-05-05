package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/db"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ChatRepository defines the interface for chat and participant data operations.
type ChatRepository interface {
	CreateChat(ctx context.Context, chat *models.Chat, participantIDs []string) (*models.Chat, error)
	FindChatByID(ctx context.Context, chatID string) (*models.Chat, error)
	FindChatsByUserID(ctx context.Context, userID string) ([]*models.Chat, error)
	FindPrivateChatByParticipants(ctx context.Context, userID1, userID2 string) (*models.Chat, error)
	AddParticipant(ctx context.Context, chatID, userID string) error
	RemoveParticipant(ctx context.Context, chatID, userID string) error
	IsUserParticipant(ctx context.Context, chatID, userID string) (bool, error)
	GetChatParticipants(ctx context.Context, chatID string) ([]*models.ChatParticipant, error)
	UpdateLastMessageTimestamp(ctx context.Context, chatID string, timestamp time.Time) error
	DeleteChat(ctx context.Context, chatID, userID string) error // New: Delete chat method
}

// gormChatRepository implements ChatRepository using GORM.
type gormChatRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewChatRepository creates a new GORM chat repository.
func NewChatRepository() ChatRepository {
	return &gormChatRepository{
		db:     db.GetDB(), // Assumes db.GetDB() returns the initialized *gorm.DB
		logger: logging.GetLogger().Named("ChatRepository"),
	}
}

// CreateChat creates a new chat and adds initial participants within a transaction.
func (r *gormChatRepository) CreateChat(ctx context.Context, chat *models.Chat, participantIDs []string) (*models.Chat, error) {
	r.logger.Debug("Creating chat", zap.Bool("isGroup", chat.IsGroup), zap.Int("participantCount", len(participantIDs)))

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Create the chat record
		if err := tx.Create(chat).Error; err != nil {
			r.logger.Error("Failed to create chat record", zap.Error(err))
			return fmt.Errorf("failed to create chat: %w", err)
		}
		r.logger.Debug("Chat record created", zap.String("chatID", chat.ID))

		// 2. Create participant records
		if len(participantIDs) > 0 {
			participants := make([]models.ChatParticipant, len(participantIDs))
			for i, userIDStr := range participantIDs {
				_, parseErr := uuid.Parse(userIDStr)
				if parseErr != nil {
					r.logger.Error("Invalid participant UUID", zap.String("userID", userIDStr), zap.Error(parseErr))
					return fmt.Errorf("invalid participant ID format '%s': %w", userIDStr, parseErr)
				}
				participants[i] = models.ChatParticipant{
					ChatID: chat.ID,
					UserID: userIDStr,
				}
			}

			if err := tx.Create(&participants).Error; err != nil {
				r.logger.Error("Failed to create chat participants", zap.Error(err), zap.String("chatID", chat.ID))
				return fmt.Errorf("failed to add participants: %w", err)
			}
			r.logger.Debug("Chat participants created", zap.String("chatID", chat.ID), zap.Int("count", len(participants)))
		}
		return nil // Commit transaction
	})

	if err != nil {
		return nil, err // Return error from transaction
	}

	// Optionally preload participants after creation if needed immediately
	// r.db.WithContext(ctx).Preload("Participants").First(chat, chat.ID)

	r.logger.Info("Chat created successfully", zap.String("chatID", chat.ID))
	return chat, nil
}

// FindChatByID finds a chat by its ID, preloading participants and last message.
func (r *gormChatRepository) FindChatByID(ctx context.Context, chatID string) (*models.Chat, error) {
	var chat models.Chat
	// Preload Participants and optionally the last Message (if needed often)
	// Ordering messages by CreatedAt DESC and limiting to 1 can get the last message
	err := r.db.WithContext(ctx).
		Preload("Participants").
		// Preload("Messages", func(db *gorm.DB) *gorm.DB {
		// 	return db.Order("created_at DESC").Limit(1) // Example: preload last message
		// }).
		Where("id = ?", chatID).
		First(&chat).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			r.logger.Warn("Chat not found by ID", zap.String("chatID", chatID))
			return nil, err // Return specific error or nil, depending on desired behavior
		}
		r.logger.Error("Error finding chat by ID", zap.String("chatID", chatID), zap.Error(err))
		return nil, fmt.Errorf("failed to find chat: %w", err)
	}
	return &chat, nil
}

// FindChatsByUserID finds all chats a user is a participant in.
func (r *gormChatRepository) FindChatsByUserID(ctx context.Context, userID string) ([]*models.Chat, error) {
	var chats []*models.Chat
	err := r.db.WithContext(ctx).
		Joins("JOIN chat_participants cp ON cp.chat_id = chats.id").
		Where("cp.user_id = ?", userID).
		Order("chats.last_message_at DESC NULLS LAST").
		Preload("Participants").
		Find(&chats).Error

	if err != nil {
		r.logger.Error("Error finding chats by user ID", zap.String("userID", userID), zap.Error(err))
		return nil, fmt.Errorf("failed to find user's chats: %w", err)
	}
	r.logger.Debug("Found chats for user", zap.String("userID", userID), zap.Int("count", len(chats)))
	return chats, nil
}

// FindPrivateChatByParticipants finds a non-group chat containing exactly the two specified users.
func (r *gormChatRepository) FindPrivateChatByParticipants(ctx context.Context, userID1, userID2 string) (*models.Chat, error) {
	var chat models.Chat
	// This query is a bit complex:
	// 1. Find chats that are NOT group chats (is_group = false).
	// 2. Find chats where user1 is a participant.
	// 3. Find chats where user2 is a participant.
	// 4. Ensure the chat has exactly 2 participants (using a subquery or join count).
	err := r.db.WithContext(ctx).
		Joins("JOIN chat_participants p1 ON p1.chat_id = chats.id AND p1.user_id = ?", userID1).
		Joins("JOIN chat_participants p2 ON p2.chat_id = chats.id AND p2.user_id = ?", userID2).
		Joins("JOIN (SELECT chat_id, COUNT(*) as participant_count FROM chat_participants GROUP BY chat_id) pc ON pc.chat_id = chats.id").
		Where("chats.is_group = ? AND pc.participant_count = ?", false, 2).
		Preload("Participants"). // Preload participants
		First(&chat).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			r.logger.Debug("Private chat between users not found", zap.String("user1", userID1), zap.String("user2", userID2))
			return nil, nil // Return nil, nil specifically for "not found" in this case
		}
		r.logger.Error("Error finding private chat by participants", zap.String("user1", userID1), zap.String("user2", userID2), zap.Error(err))
		return nil, fmt.Errorf("failed to find private chat: %w", err)
	}
	r.logger.Debug("Found existing private chat", zap.String("chatID", chat.ID), zap.String("user1", userID1), zap.String("user2", userID2))
	return &chat, nil
}

// AddParticipant adds a user to a chat if they are not already a participant.
func (r *gormChatRepository) AddParticipant(ctx context.Context, chatID, userID string) error {
	chatUUID, err := uuid.Parse(chatID)
	if err != nil {
		return fmt.Errorf("invalid chat ID format: %w", err)
	}
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID format: %w", err)
	}

	participant := models.ChatParticipant{
		ChatID: chatUUID.String(),
		UserID: userUUID.String(),
	}

	// Use FirstOrCreate to avoid adding duplicates and handle potential race conditions.
	result := r.db.WithContext(ctx).FirstOrCreate(&participant, participant)
	if result.Error != nil {
		r.logger.Error("Failed to add participant", zap.String("chatID", chatID), zap.String("userID", userID), zap.Error(result.Error))
		return fmt.Errorf("failed to add participant: %w", result.Error)
	}

	if result.RowsAffected > 0 {
		r.logger.Info("Participant added", zap.String("chatID", chatID), zap.String("userID", userID))
	} else {
		r.logger.Debug("Participant already exists", zap.String("chatID", chatID), zap.String("userID", userID))
	}
	return nil
}

// RemoveParticipant removes a user from a chat.
func (r *gormChatRepository) RemoveParticipant(ctx context.Context, chatID, userID string) error {
	result := r.db.WithContext(ctx).
		Where("chat_id = ? AND user_id = ?", chatID, userID).
		Delete(&models.ChatParticipant{})

	if result.Error != nil {
		r.logger.Error("Failed to remove participant", zap.String("chatID", chatID), zap.String("userID", userID), zap.Error(result.Error))
		return fmt.Errorf("failed to remove participant: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		r.logger.Warn("Attempted to remove non-existent participant", zap.String("chatID", chatID), zap.String("userID", userID))
		// Consider returning an error if the participant must exist to be removed
		// return fmt.Errorf("participant not found")
	} else {
		r.logger.Info("Participant removed", zap.String("chatID", chatID), zap.String("userID", userID))
	}
	return nil
}

// IsUserParticipant checks if a user is a participant in a specific chat.
func (r *gormChatRepository) IsUserParticipant(ctx context.Context, chatID, userID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.ChatParticipant{}).
		Where("chat_id = ? AND user_id = ?", chatID, userID).
		Count(&count).Error

	if err != nil {
		r.logger.Error("Error checking participant status", zap.String("chatID", chatID), zap.String("userID", userID), zap.Error(err))
		return false, fmt.Errorf("failed to check participant status: %w", err)
	}

	return count > 0, nil
}

// GetChatParticipants retrieves all participants for a given chat.
func (r *gormChatRepository) GetChatParticipants(ctx context.Context, chatID string) ([]*models.ChatParticipant, error) {
	var participants []*models.ChatParticipant
	err := r.db.WithContext(ctx).
		Where("chat_id = ?", chatID).
		Find(&participants).Error

	if err != nil {
		r.logger.Error("Error getting chat participants", zap.String("chatID", chatID), zap.Error(err))
		return nil, fmt.Errorf("failed to get chat participants: %w", err)
	}
	return participants, nil
}

// UpdateLastMessageTimestamp updates the last_message_at field for a chat.
func (r *gormChatRepository) UpdateLastMessageTimestamp(ctx context.Context, chatID string, timestamp time.Time) error {
	result := r.db.WithContext(ctx).Model(&models.Chat{}).
		Where("id = ?", chatID).
		Update("last_message_at", timestamp)

	if result.Error != nil {
		r.logger.Error("Failed to update chat last_message_at", zap.String("chatID", chatID), zap.Error(result.Error))
		return fmt.Errorf("failed to update last message timestamp: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		r.logger.Warn("Chat not found when updating last_message_at", zap.String("chatID", chatID))
		// Consider returning gorm.ErrRecordNotFound or a custom error
	}
	return nil
}

func (r *gormChatRepository) DeleteChat(ctx context.Context, chatID, userID string) error {
	r.logger.Info("Attempting to delete chat", zap.String("chatID", chatID), zap.String("userID", userID))

	// Validate UUIDs
	if _, err := uuid.Parse(chatID); err != nil {
		return fmt.Errorf("invalid chat ID format: %w", err)
	}
	if _, err := uuid.Parse(userID); err != nil {
		return fmt.Errorf("invalid user ID format: %w", err)
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var participant models.ChatParticipant
		err := tx.Where("chat_id = ? AND user_id = ?", chatID, userID).First(&participant).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				r.logger.Warn("User not participant or chat not found, cannot delete", zap.String("chatID", chatID), zap.String("userID", userID))
				return fmt.Errorf("user is not a participant or chat does not exist") // Return a specific error
			}
			r.logger.Error("Failed to verify participant status before delete", zap.Error(err), zap.String("chatID", chatID), zap.String("userID", userID))
			return fmt.Errorf("failed to verify participation: %w", err)
		}

		if err := tx.Where("chat_id = ?", chatID).Delete(&models.Message{}).Error; err != nil {
			r.logger.Error("Failed to delete messages for chat", zap.Error(err), zap.String("chatID", chatID))
			return fmt.Errorf("failed to delete messages: %w", err)
		}
		r.logger.Debug("Deleted messages for chat", zap.String("chatID", chatID))

		// 3. Delete associated participants
		if err := tx.Where("chat_id = ?", chatID).Delete(&models.ChatParticipant{}).Error; err != nil {
			r.logger.Error("Failed to delete participants for chat", zap.Error(err), zap.String("chatID", chatID))
			return fmt.Errorf("failed to delete participants: %w", err)
		}
		r.logger.Debug("Deleted participants for chat", zap.String("chatID", chatID))

		// 4. Delete the chat itself
		result := tx.Where("id = ?", chatID).Delete(&models.Chat{})
		if result.Error != nil {
			r.logger.Error("Failed to delete chat record", zap.Error(result.Error), zap.String("chatID", chatID))
			return fmt.Errorf("failed to delete chat: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			r.logger.Warn("Chat record not found during deletion, though participant existed", zap.String("chatID", chatID))
			return fmt.Errorf("chat record not found during deletion")
		}
		r.logger.Debug("Deleted chat record", zap.String("chatID", chatID))

		return nil
	})

	if err != nil {
		return err 
	}

	r.logger.Info("Chat deleted successfully", zap.String("chatID", chatID), zap.String("userID", userID))
	return nil
}
