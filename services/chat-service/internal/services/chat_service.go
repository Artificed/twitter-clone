package services

import (
	"context"
	"fmt"

	user "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
    "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/websocket"
	"go.uber.org/zap"
)

type ChatService struct {
	chatRepo    repositories.ChatRepository
	messageRepo repositories.MessageRepository
	userClient  user.UserServiceClient
	logger      *zap.Logger
}

func NewChatService(chatRepo repositories.ChatRepository, messageRepo repositories.MessageRepository, userClient user.UserServiceClient) *ChatService {
	logger := logging.GetLogger().Named("ChatService")
	return &ChatService{
		chatRepo:    chatRepo,
		messageRepo: messageRepo,
		userClient:  userClient,
		logger:      logger,
	}
}

func (s *ChatService) GetUserChats(ctx context.Context, userID string) ([]websocket.ChatSummary, error) {
	s.logger.Debug("GetUserChats called", zap.String("userID", userID))

	// 1. Get basic chat info from repository using the existing method
	chats, err := s.chatRepo.FindChatsByUserID(ctx, userID)
	if err != nil {
		s.logger.Error("Error finding chats for user", zap.String("userID", userID), zap.Error(err))
		return nil, fmt.Errorf("failed to retrieve chats: %w", err)
	}

	if len(chats) == 0 {
		s.logger.Debug("No chats found for user", zap.String("userID", userID))
		return []websocket.ChatSummary{}, nil // Return empty list, not an error
	}

	s.logger.Debug("Found chats for user", zap.Int("count", len(chats)), zap.String("userID", userID))

	// 2. Prepare to fetch participants and user summaries
	chatSummaries := make([]websocket.ChatSummary, 0, len(chats))
	allParticipantIDs := make(map[string]struct{}) // Use a map to collect unique participant IDs across all chats

	// Temporary map to hold participants per chat ID (using string IDs now)
	participantsByChatID := make(map[string][]*models.ChatParticipant)

	// 3. Fetch participants for each chat using the existing repo method
	for _, chat := range chats {
		// Use GetChatParticipants which you already have in the repo interface
		participants, err := s.chatRepo.GetChatParticipants(ctx, chat.ID)
		if err != nil {
			s.logger.Error("Error fetching participants for chat", zap.String("chatID", chat.ID), zap.Error(err), zap.String("userID", userID))
			// Decide whether to skip chat or continue without participants
			participants = []*models.ChatParticipant{} // Use empty list if fetch fails
			// continue // Or skip this chat entirely
		}
		participantsByChatID[chat.ID] = participants
		for _, p := range participants {
			// Ensure participant UserID is not empty before adding
			if p.UserID != "" {
				allParticipantIDs[p.UserID] = struct{}{}
			} else {
				s.logger.Warn("Found participant with empty UserID", zap.String("chatID", chat.ID), zap.String("participantRecordID", p.ID))
			}
		}
	}

	// Convert map keys to slice for gRPC request
	participantIDSlice := make([]string, 0, len(allParticipantIDs))
	for id := range allParticipantIDs {
		participantIDSlice = append(participantIDSlice, id)
	}

	// 4. Fetch user summaries from User Service via gRPC
	var userSummariesMap map[string]*user.UserSummary // Map UserID -> UserSummary proto
	if len(participantIDSlice) > 0 {
		s.logger.Debug("Requesting user summaries from User Service", zap.Int("count", len(participantIDSlice)), zap.String("requestingUserID", userID))
		summaryReq := &user.GetUsersSummaryRequest{UserIds: participantIDSlice}
		summaryResp, err := s.userClient.GetUsersSummary(ctx, summaryReq)
		if err != nil {
			s.logger.Error("Error fetching user summaries from User Service", zap.Error(err), zap.String("requestingUserID", userID))
			// Handle error: return error, or return chats without participant names?
			// Log error and continue, participants might be empty/incomplete in response.
			userSummariesMap = make(map[string]*user.UserSummary) // Initialize empty map on error
		} else {
			s.logger.Debug("Received user summaries from User Service", zap.Int("count", len(summaryResp.GetUsers())), zap.String("requestingUserID", userID))
			userSummariesMap = make(map[string]*user.UserSummary, len(summaryResp.GetUsers()))
			for _, u := range summaryResp.GetUsers() {
				if u != nil { // Check if summary is not nil
					userSummariesMap[u.Id] = u
				}
			}
		}
	} else {
		s.logger.Debug("No participant IDs found across chats, skipping User Service call", zap.String("requestingUserID", userID))
		userSummariesMap = make(map[string]*user.UserSummary) // Initialize empty map if no participants
	}

	// 5. Assemble the final ChatSummary list
	for _, chat := range chats {
		chatParticipants := participantsByChatID[chat.ID] // Get participants fetched earlier
		participantSummaries := make([]websocket.UserSummary, 0, len(chatParticipants))

		for _, p := range chatParticipants {
			if p.UserID == "" {
				continue // Skip participants with empty IDs
			}
			userIDStr := p.UserID
			if summaryProto, ok := userSummariesMap[userIDStr]; ok && summaryProto != nil {
				participantSummaries = append(participantSummaries, websocket.UserSummary{
					ID:              summaryProto.Id,
					Name:            summaryProto.Name,
					Username:        summaryProto.Username,
					ProfileImageURL: summaryProto.ProfileImageUrl,
					IsVerified:      summaryProto.IsVerified,
				})
			} else {
				s.logger.Warn("User summary not found for participant", zap.String("participantID", userIDStr), zap.String("chatID", chat.ID), zap.String("requestingUserID", userID))
			}
		}

		summary := websocket.ChatSummary{
			ID:                   chat.ID,
			IsGroup:              chat.IsGroupChat, 
			GroupName:            &chat.ChatName,
			GroupImageURL:        &chat.ChatImageURL,
			LastMessageTimestamp: &chat.LastMessageAt, 
			CreatedAt:            chat.CreatedAt,
			UpdatedAt:            chat.UpdatedAt,
			Participants:         participantSummaries,
		}
		chatSummaries = append(chatSummaries, summary)
	}

	s.logger.Info("Successfully assembled chat summaries", zap.Int("count", len(chatSummaries)), zap.String("userID", userID))
	return chatSummaries, nil
}

func (s *ChatService) GetChatParticipants(ctx context.Context, chatID string) ([]*models.ChatParticipant, error) {
	s.logger.Debug("GetChatParticipants service method called", zap.String("chatID", chatID))
	participants, err := s.chatRepo.GetChatParticipants(ctx, chatID)
	if err != nil {
		s.logger.Error("Error getting chat participants from repository", zap.String("chatID", chatID), zap.Error(err))
		return nil, fmt.Errorf("failed to get participants for chat %s: %w", chatID, err)
	}
	return participants, nil
}