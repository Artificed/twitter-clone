// File: services/chat-service/internal/websocket/hub.go
package websocket

import (
	"context"       // Add context
	"encoding/json" // Add json
	"fmt"

	// Add fmt
	"sync"
	"time" // Add time

	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/api"
	userClient "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/client/user" // Import models for message types
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/dto"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/services" // Import services
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"github.com/google/uuid" // Add uuid
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Hub maintains the set of active clients and broadcasts messages to the
// clients.
type Hub struct {
	// Registered clients. Maps client pointer to boolean (true).
	// Use a map from UserID to a set of clients for targeted messaging.
	clients map[string]map[*Client]bool // Map UserID -> Set of *Client

	// Mutex to protect concurrent access to the clients map
	clientsMutex sync.RWMutex

	// Inbound messages from the clients for processing.
	process chan *clientMessage // Channel for messages needing processing

	// Register requests from the clients.
	Register chan *Client

	// Unregister requests from clients.
	Unregister chan *Client

	// Logger instance
	logger *zap.Logger

	// User Service Client
	userClient userClient.Client

	// Chat Repository
	chatRepo repositories.ChatRepository // Add chat repo

	// Message Repository
	messageRepo repositories.MessageRepository // Add message repo

	// Notification Repository
	notificationRepo repositories.NotificationRepository // Add notification repo

	// Notification Service
	notificationService *services.NotificationService // Add NotificationService dependency
}

// clientMessage wraps a message received from a client.
type clientMessage struct {
	client  *Client
	message []byte
}

// NewHub creates a new Hub instance.
// Modify to accept repositories.
func NewHub(usrClient userClient.Client, chatRepo repositories.ChatRepository, msgRepo repositories.MessageRepository, notifRepo repositories.NotificationRepository, notifService *services.NotificationService) *Hub { // Added notifRepo
	logger := logging.GetLogger().Named("WebSocketHub")
	return &Hub{
		process:             make(chan *clientMessage, 256), // Buffered channel for processing
		Register:            make(chan *Client),
		Unregister:          make(chan *Client),
		clients:             make(map[string]map[*Client]bool), // Initialize map
		logger:              logger,
		userClient:          usrClient,
		chatRepo:            chatRepo,     // Store chat repo
		messageRepo:         msgRepo,      // Store message repo
		notificationRepo:    notifRepo,    // Store notification repo
		notificationService: notifService, // Store service
	}
}

func (h *Hub) Run() {
	h.logger.Info("Hub started running")
	for {
		select {
		case client := <-h.Register:
			h.registerClient(client)

		case client := <-h.Unregister:
			h.unregisterClient(client)

		case cm := <-h.process:
			// Process message in a separate goroutine to avoid blocking the hub loop
			go h.processMessage(cm.client, cm.message)

			// Add a default case or timeout if needed, but usually the select blocks
		}
	}
}

func (h *Hub) registerClient(client *Client) {
	h.clientsMutex.Lock()
	defer h.clientsMutex.Unlock()

	userID := client.UserID
	if _, ok := h.clients[userID]; !ok {
		h.clients[userID] = make(map[*Client]bool)
		h.logger.Debug("First connection for user, creating client set", zap.String("userID", userID))
	}
	h.clients[userID][client] = true
	h.logger.Info("Client registered", zap.String("userID", userID), zap.String("remoteAddr", client.Conn.RemoteAddr().String()), zap.Int("totalConnsForUser", len(h.clients[userID])))
}

func (h *Hub) unregisterClient(client *Client) {
	h.clientsMutex.Lock()
	defer h.clientsMutex.Unlock()

	userID := client.UserID
	if userClients, ok := h.clients[userID]; ok {
		if _, clientExists := userClients[client]; clientExists {
			delete(userClients, client)
			close(client.Send)
			h.logger.Info("Client unregistered", zap.String("userID", userID), zap.String("remoteAddr", client.Conn.RemoteAddr().String()))

			if len(userClients) == 0 {
				delete(h.clients, userID)
				h.logger.Debug("Last connection for user closed, removing user entry", zap.String("userID", userID))
			}
		}
	}
}

func (h *Hub) processMessage(client *Client, messageData []byte) {
	baseMsg, err := models.Unmarshal(messageData) // Use the Unmarshal helper from websocket_messages.go
	if err != nil {
		h.logger.Error("Failed to unmarshal base message", zap.Error(err), zap.String("userID", client.UserID))
		h.sendError(client, "Invalid message format", 0, "")
		return
	}

	h.logger.Debug("Processing message", zap.String("type", baseMsg.Type), zap.String("userID", client.UserID))

	// Create a context for downstream calls (repositories, gRPC)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Handle message based on type
	switch baseMsg.Type {
	case models.MessageTypeSendMessage:
		var payload models.SendMessagePayload
		if err := json.Unmarshal(baseMsg.Payload, &payload); err != nil {
			h.logger.Error("Failed to unmarshal SEND_MESSAGE payload", zap.Error(err), zap.String("userID", client.UserID))
			h.sendError(client, "Invalid SEND_MESSAGE payload", 0, models.MessageTypeSendMessage)
			return
		}
		h.handleSendMessage(ctx, client, payload)

	case models.MessageTypeGetMessages:
		var payload models.GetMessagesPayload
		if err := json.Unmarshal(baseMsg.Payload, &payload); err != nil {
			h.logger.Error("Failed to unmarshal GET_MESSAGES payload", zap.Error(err), zap.String("userID", client.UserID))
			h.sendError(client, "Invalid GET_MESSAGES payload", 0, models.MessageTypeGetMessages)
			return
		}
		h.handleGetMessages(ctx, client, payload)

	case models.MessageTypeStartChat:
		var payload models.StartChatPayload
		if err := json.Unmarshal(baseMsg.Payload, &payload); err != nil {
			h.logger.Error("Failed to unmarshal START_CHAT payload", zap.Error(err), zap.String("userID", client.UserID))
			h.sendError(client, "Invalid START_CHAT payload", 0, models.MessageTypeStartChat)
			return
		}
		h.handleStartChat(ctx, client, payload)

	case models.MessageTypeUnsendMessage:
		var payload models.UnsendMessagePayload
		if err := json.Unmarshal(baseMsg.Payload, &payload); err != nil {
			h.logger.Error("Failed to unmarshal UNSEND_MESSAGE payload", zap.Error(err), zap.String("userID", client.UserID))
			h.sendError(client, "Invalid UNSEND_MESSAGE payload", 0, models.MessageTypeUnsendMessage)
			return
		}
		h.handleUnsendMessage(ctx, client, payload)

	case models.MessageTypeGetChats:
		h.handleGetChats(ctx, client)

	case models.MessageTypeDeleteChat:
		var payload models.DeleteChatPayload
		if err := json.Unmarshal(baseMsg.Payload, &payload); err != nil {
			h.logger.Error("Failed to unmarshal DELETE_CHAT payload", zap.Error(err), zap.String("userID", client.UserID))
			h.sendError(client, "Invalid DELETE_CHAT payload", 0, models.MessageTypeDeleteChat)
			return
		}
		h.handleDeleteChat(ctx, client, payload)

	case models.MessageTypeAddParticipant:
		var payload models.AddParticipantPayload
		if err := json.Unmarshal(baseMsg.Payload, &payload); err != nil {
			h.logger.Error("Failed to unmarshal ADD_PARTICIPANT payload", zap.Error(err), zap.String("userID", client.UserID))
			h.sendError(client, "Invalid ADD_PARTICIPANT payload", 0, models.MessageTypeAddParticipant)
			return
		}
		h.handleAddParticipant(ctx, client, payload)

	case models.MessageTypeRemoveParticipant:
		var payload models.RemoveParticipantPayload
		if err := json.Unmarshal(baseMsg.Payload, &payload); err != nil {
			h.logger.Error("Failed to unmarshal REMOVE_PARTICIPANT payload", zap.Error(err), zap.String("userID", client.UserID))
			h.sendError(client, "Invalid REMOVE_PARTICIPANT payload", 0, models.MessageTypeRemoveParticipant)
			return
		}
		h.handleRemoveParticipant(ctx, client, payload)

	// --- Add Notification Handling ---
	case models.MessageTypeGetNotifications:
		var payload models.GetNotificationsPayload // Currently empty, but unmarshal anyway
		if err := json.Unmarshal(baseMsg.Payload, &payload); err != nil {
			h.logger.Error("Failed to unmarshal GET_NOTIFICATIONS payload", zap.Error(err), zap.String("userID", client.UserID))
			h.sendError(client, "Invalid payload format", 0, models.MessageTypeGetNotifications)
			return
		}
		h.handleGetNotifications(ctx, client, payload)
	// --- End Notification Handling ---

	default:
		h.logger.Warn("Received unknown message type", zap.String("type", baseMsg.Type), zap.String("userID", client.UserID))
		h.sendError(client, "Unknown message type", 0, baseMsg.Type)
	}
}

func (h *Hub) handleSendMessage(ctx context.Context, sender *Client, payload models.SendMessagePayload) {
	h.logger.Info("Handling SEND_MESSAGE", zap.String("chatID", payload.ChatID), zap.String("senderID", sender.UserID), zap.String("content", payload.Content)) // Log content

	// 1. Validate IDs
	// No need to parse UUIDs here if repository/DB handles string IDs
	if payload.ChatID == "" || sender.UserID == "" {
		h.logger.Error("Invalid ChatID or SenderID", zap.String("chatID", payload.ChatID), zap.String("senderID", sender.UserID))
		h.sendError(sender, "Invalid chat or user ID", 0, models.MessageTypeSendMessage)
		return
	}

	// 2. Validate Content
	if payload.Content == "" {
		h.logger.Warn("Attempted to send empty message", zap.String("chatID", payload.ChatID), zap.String("senderID", sender.UserID))
		h.sendError(sender, "Cannot send an empty message", 0, models.MessageTypeSendMessage)
		return
	}

	sentimentRequest := dto.SentimentRequest{Text: payload.Content}
	sentimentResponse, err := api.SendSentimentRequest(sentimentRequest)
	// Check for errors from the API call first
	if err != nil {
		h.logger.Error("Failed to send sentiment request", zap.Error(err), zap.String("chatID", payload.ChatID), zap.String("senderID", sender.UserID))
		// Decide if this should be a user-facing error or just prevent sending
		// Sending a generic error for now.
		h.sendError(sender, "Failed to process message sentiment", 0, models.MessageTypeSendMessage)
		return
	}
	// Also check if the response object itself is nil, even if error is nil (defensive programming)
	if sentimentResponse == nil {
		h.logger.Error("Sentiment request returned nil response without error", zap.String("chatID", payload.ChatID), zap.String("senderID", sender.UserID))
		h.sendError(sender, "Failed to process message sentiment (nil response)", 0, models.MessageTypeSendMessage)
		return
	}

	// Now it's safe to access sentimentResponse fields
	if sentimentResponse.PredictedCategoryCode == -1 {
		h.logger.Warn("Attempted to send negative message", zap.String("chatID", payload.ChatID), zap.String("senderID", sender.UserID))
		h.sendError(sender, "The message you sent is negative/harmful!", 0, models.MessageTypeSendMessage)
		return
	}

	// 3. Check Participation
	isParticipant, err := h.chatRepo.IsUserParticipant(ctx, payload.ChatID, sender.UserID)
	if err != nil {
		h.logger.Error("Failed to check participant status", zap.Error(err), zap.String("chatID", payload.ChatID), zap.String("userID", sender.UserID))
		h.sendError(sender, "Failed to validate chat participation", 0, models.MessageTypeSendMessage)
		return
	}
	if !isParticipant {
		h.logger.Warn("User attempted to send message to chat they are not part of", zap.String("chatID", payload.ChatID), zap.String("userID", sender.UserID))
		h.sendError(sender, "You are not a participant in this chat", 0, models.MessageTypeSendMessage)
		return
	}

	// 4. Create Message Model for DB (Text Message)
	// Use the updated models.Message struct
	newMessage := &models.Message{
		// ID will be set by BeforeCreate hook or DB
		ChatID:   payload.ChatID,
		SenderID: sender.UserID,
		Content:  &payload.Content, // Content is a pointer in the model
		// MediaURL and MediaType will be nil for text messages
	}

	// 5. Save Message to Repository
	savedMessage, err := h.messageRepo.SaveMessage(ctx, newMessage)
	if err != nil {
		h.logger.Error("Failed to save message", zap.Error(err), zap.String("chatID", payload.ChatID), zap.String("senderID", sender.UserID))
		h.sendError(sender, "Failed to save message", 0, models.MessageTypeSendMessage)
		return
	}
	h.logger.Debug("Message saved successfully", zap.String("messageID", savedMessage.ID))

	// 6. Update Chat's Last Message Timestamp (async)
	go func() {
		// Create a background context with timeout for the async task
		bgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := h.chatRepo.UpdateLastMessageTimestamp(bgCtx, payload.ChatID, savedMessage.CreatedAt)
		if err != nil {
			// Log error but don't block/fail the main flow
			h.logger.Error("Failed to update chat last message timestamp", zap.Error(err), zap.String("chatID", payload.ChatID))
		} else {
			h.logger.Debug("Updated chat last message timestamp", zap.String("chatID", payload.ChatID))
		}
	}()

	// 7. Get Sender Summary for Broadcast
	// Use the injected userClient
	senderSummaries, err := h.userClient.GetUsersSummary(ctx, []string{sender.UserID})
	if err != nil {
		// Log error but proceed, broadcast payload will just lack sender details
		h.logger.Error("Failed to get sender summary for broadcast", zap.Error(err), zap.String("senderID", sender.UserID))
	}

	var senderSummary *models.UserSummary

	if len(senderSummaries) > 0 {
		s := senderSummaries[0]
		senderSummary = &models.UserSummary{
			ID:              s.Id,
			Name:            s.Name,
			Username:        s.Username,
			ProfileImageURL: s.ProfileImageUrl,
			IsVerified:      s.IsVerified,
		}
	} else {
		h.logger.Warn("Sender summary not found, message will lack sender details", zap.String("senderID", sender.UserID))
		senderSummary = &models.UserSummary{ID: sender.UserID, Username: "Unknown"}
	}

	// 8. Construct Broadcast Payload using the helper function
	// This now correctly handles nil Content/MediaURL/MediaType based on the model
	broadcastPayload := models.NewMessagePayload{
		Message: *savedMessage,
		Sender:  senderSummary,
	}

	// 9. Broadcast to Chat Room
	h.broadcastToChat(ctx, payload.ChatID, models.MessageTypeNewMessage, broadcastPayload)

	h.logger.Info("Successfully processed and broadcast SEND_MESSAGE", zap.String("messageID", savedMessage.ID), zap.String("chatID", payload.ChatID))
}

func (h *Hub) handleGetMessages(ctx context.Context, client *Client, payload models.GetMessagesPayload) {
	h.logger.Info("Handling GET_MESSAGES", zap.String("chatID", payload.ChatID), zap.String("userID", client.UserID), zap.Timep("before", payload.Before))

	if _, err := uuid.Parse(payload.ChatID); err != nil {
		h.logger.Error("Invalid ChatID format", zap.String("chatID", payload.ChatID), zap.Error(err))
		h.sendError(client, "Invalid chat ID format", 0, models.MessageTypeGetMessages)
		return
	}

	// Check if client is a participant
	isParticipant, err := h.chatRepo.IsUserParticipant(ctx, payload.ChatID, client.UserID)
	if err != nil {
		h.logger.Error("Failed to check participant status for GET_MESSAGES", zap.Error(err), zap.String("chatID", payload.ChatID), zap.String("userID", client.UserID))
		h.sendError(client, "Failed to validate chat participation", 0, models.MessageTypeGetMessages)
		return
	}
	if !isParticipant {
		h.logger.Warn("User attempted GET_MESSAGES for chat they are not part of", zap.String("chatID", payload.ChatID), zap.String("userID", client.UserID))
		h.sendError(client, "You are not a participant in this chat", 0, models.MessageTypeGetMessages)
		return
	}

	// --- Fetch Messages ---
	limit := payload.Limit
	if limit <= 0 || limit > 100 { // Set default and max limit
		limit = 50
	}

	dbMessages, err := h.messageRepo.GetMessagesByChatID(ctx, payload.ChatID, limit, payload.Before)
	if err != nil {
		// Don't treat 'record not found' as a fatal error for fetching messages, just return empty list.
		// if err != gorm.ErrRecordNotFound { // Uncomment if gorm is imported
		h.logger.Error("Failed to get messages from repository", zap.Error(err), zap.String("chatID", payload.ChatID), zap.String("userID", client.UserID))
		h.sendError(client, "Failed to retrieve messages", 0, models.MessageTypeGetMessages)
		return
		// }
		// If record not found, dbMessages will be empty, which is fine.
	}
	h.logger.Debug("Fetched messages from DB", zap.Int("count", len(dbMessages)), zap.String("chatID", payload.ChatID))

	// --- Fetch Sender Summaries ---
	senderIDsMap := make(map[string]struct{}) // Use map as a set for unique IDs
	for _, msg := range dbMessages {
		senderIDsMap[msg.SenderID] = struct{}{}
	}
	uniqueSenderIDs := make([]string, 0, len(senderIDsMap))
	for id := range senderIDsMap {
		uniqueSenderIDs = append(uniqueSenderIDs, id)
	}

	senderSummariesMap := make(map[string]*models.UserSummary)
	if len(uniqueSenderIDs) > 0 {
		fetchedSummaries, err := h.userClient.GetUsersSummary(ctx, uniqueSenderIDs)
		if err != nil {
			// Log error but proceed, messages will lack sender info
			h.logger.Error("Failed to get sender summaries for GET_MESSAGES", zap.Error(err), zap.Strings("senderIDs", uniqueSenderIDs))
		} else {
			for _, s := range fetchedSummaries {
				senderSummariesMap[s.Id] = &models.UserSummary{
					ID:              s.Id,
					Name:            s.Name,
					Username:        s.Username,
					ProfileImageURL: s.ProfileImageUrl,
					IsVerified:      s.IsVerified,
				}
			}
		}
	}

	// --- Construct Payload ---
	messagesPayload := make([]models.NewMessagePayload, len(dbMessages))
	for i, msg := range dbMessages {
		messagesPayload[i] = models.NewMessagePayload{
			Message: *msg,
			Sender:  senderSummariesMap[msg.SenderID], // Get summary from map, will be nil if fetch failed or user not found
		}
	}

	// Determine if more messages might exist
	hasMore := len(dbMessages) == limit

	responsePayload := models.MessagesPayload{
		ChatID:   payload.ChatID,
		Messages: messagesPayload,
		HasMore:  hasMore,
	}

	// --- Send Response ---
	h.sendToClient(client, models.MessageTypeMessages, responsePayload)
	h.logger.Debug("Sent MESSAGES payload to client", zap.String("chatID", payload.ChatID), zap.String("userID", client.UserID), zap.Int("messageCount", len(messagesPayload)), zap.Bool("hasMore", hasMore))
}

func (h *Hub) handleStartChat(ctx context.Context, initiator *Client, payload models.StartChatPayload) {
	initiatorID := initiator.UserID
	h.logger.Info("Handling START_CHAT", zap.Strings("participantIDs", payload.ParticipantIDs), zap.Bool("isGroup", payload.IsGroup), zap.String("initiatorID", initiatorID))

	// --- Validation ---
	if len(payload.ParticipantIDs) < 1 { // Need at least the initiator
		h.sendError(initiator, "At least one participant ID is required", 0, models.MessageTypeStartChat)
		return
	}
	if payload.IsGroup && len(payload.ParticipantIDs) < 2 { // Groups need at least 2 people
		h.sendError(initiator, "Group chats require at least two participants", 0, models.MessageTypeStartChat)
		return
	}
	if !payload.IsGroup && len(payload.ParticipantIDs) != 2 {
		h.sendError(initiator, "Private chats must have exactly two participants", 0, models.MessageTypeStartChat)
		return
	}
	if payload.IsGroup && payload.GroupName == "" {
		h.sendError(initiator, "Group name is required for group chats", 0, models.MessageTypeStartChat)
		return
	}

	// Ensure initiator is included and validate all IDs
	initiatorIncluded := false
	participantUUIDs := make([]uuid.UUID, len(payload.ParticipantIDs))
	uniqueIDs := make(map[string]struct{}) // Check for duplicates
	for i, idStr := range payload.ParticipantIDs {
		if _, exists := uniqueIDs[idStr]; exists {
			h.sendError(initiator, fmt.Sprintf("Duplicate participant ID found: %s", idStr), 0, models.MessageTypeStartChat)
			return
		}
		uniqueIDs[idStr] = struct{}{}

		parsedID, err := uuid.Parse(idStr)
		if err != nil {
			h.logger.Error("Invalid participant UUID format", zap.String("participantID", idStr), zap.Error(err))
			h.sendError(initiator, fmt.Sprintf("Invalid participant ID format: %s", idStr), 0, models.MessageTypeStartChat)
			return
		}
		participantUUIDs[i] = parsedID
		if idStr == initiatorID {
			initiatorIncluded = true
		}
	}

	if !initiatorIncluded {
		h.sendError(initiator, "Initiator must be included in the participant list", 0, models.MessageTypeStartChat)
		return
	}

	// --- Find or Create Chat ---
	var chat *models.Chat
	var err error

	if !payload.IsGroup && len(participantUUIDs) == 2 {
		// Try to find existing private chat
		chat, err = h.chatRepo.FindPrivateChatByParticipants(ctx, participantUUIDs[0].String(), participantUUIDs[1].String())
		if err != nil && err != gorm.ErrRecordNotFound { // Handle actual errors
			h.logger.Error("Error finding private chat", zap.Error(err), zap.Strings("participantIDs", payload.ParticipantIDs))
			h.sendError(initiator, "Failed to check for existing chat", 0, models.MessageTypeStartChat)
			return
		}
		if chat != nil {
			h.logger.Info("Found existing private chat", zap.String("chatID", chat.ID))
			// Proceed to fetch summaries and send response
		} else {
			h.logger.Info("No existing private chat found, creating new one", zap.Strings("participantIDs", payload.ParticipantIDs))
			// Fall through to create chat logic
			err = nil // Reset error as ErrChatNotFound is expected here
		}
	}

	// Create chat if it's a group or a new private chat
	if chat == nil {
		chatToCreate := &models.Chat{
			IsGroup:       payload.IsGroup,
			GroupName:     payload.GroupName,
			GroupImageURL: "https://nhtfogyygmdmovhpbnta.supabase.co/storage/v1/object/public/tpa-web-files/banners/default-profile.png",
		}
		chat, err = h.chatRepo.CreateChat(ctx, chatToCreate, payload.ParticipantIDs)
		if err != nil {
			h.logger.Error("Failed to create chat", zap.Error(err), zap.Strings("participantIDs", payload.ParticipantIDs), zap.Bool("isGroup", payload.IsGroup))
			h.sendError(initiator, "Failed to create chat", 0, models.MessageTypeStartChat)
			return
		}
		h.logger.Info("Chat created successfully", zap.String("chatID", chat.ID), zap.Bool("isGroup", chat.IsGroup))
	}

	// --- Fetch Participant Summaries ---
	participantSummariesMap := make(map[string]*models.UserSummary)
	fetchedSummaries, err := h.userClient.GetUsersSummary(ctx, payload.ParticipantIDs) // Use original string IDs
	if err != nil {
		// Log error but proceed, chat exists, payload will lack summaries
		h.logger.Error("Failed to get participant summaries for START_CHAT response", zap.Error(err), zap.Strings("participantIDs", payload.ParticipantIDs))
	} else {
		for _, s := range fetchedSummaries {
			participantSummariesMap[s.Id] = &models.UserSummary{
				ID:              s.Id,
				Name:            s.Name,
				Username:        s.Username,
				ProfileImageURL: s.ProfileImageUrl,
				IsVerified:      s.IsVerified,
			}
		}
	}

	participantSummariesSlice := make([]*models.UserSummary, 0, len(participantSummariesMap))
	for _, summary := range participantSummariesMap {
		participantSummariesSlice = append(participantSummariesSlice, summary)
	}

	responsePayload := models.ChatCreatedPayload{
		Chat:         *chat,
		Participants: participantSummariesSlice,
	}

	h.broadcastToChat(ctx, chat.ID, models.MessageTypeChatCreated, responsePayload)
	h.logger.Debug("Broadcasted CHAT_CREATED payload to participants", zap.String("chatID", chat.ID), zap.String("initiatorID", initiatorID))
}

func (h *Hub) handleUnsendMessage(ctx context.Context, client *Client, payload models.UnsendMessagePayload) {
	userID := client.UserID
	h.logger.Info("Handling UNSEND_MESSAGE", zap.String("messageID", payload.MessageID), zap.String("chatID", payload.ChatID), zap.String("userID", userID))

	// --- Validation ---
	if _, err := uuid.Parse(payload.MessageID); err != nil {
		h.logger.Error("Invalid MessageID format for UNSEND_MESSAGE", zap.String("messageID", payload.MessageID), zap.Error(err))
		h.sendError(client, "Invalid message ID format", 0, models.MessageTypeUnsendMessage)
		return
	}
	if _, err := uuid.Parse(payload.ChatID); err != nil {
		h.logger.Error("Invalid ChatID format for UNSEND_MESSAGE", zap.String("chatID", payload.ChatID), zap.Error(err))
		h.sendError(client, "Invalid chat ID format", 0, models.MessageTypeUnsendMessage)
		return
	}

	// --- Attempt Unsend Operation ---
	err := h.messageRepo.UnsendMessage(ctx, payload.MessageID, userID)
	if err != nil {
		h.logger.Error("Failed to unsend message", zap.Error(err), zap.String("messageID", payload.MessageID), zap.String("userID", userID))

		h.sendError(client, fmt.Sprintf("Failed to unsend message: %v", err), 0, models.MessageTypeUnsendMessage)
		return
	}

	h.logger.Info("Message unsent successfully in DB", zap.String("messageID", payload.MessageID), zap.String("userID", userID))

	// --- Construct Broadcast Payload ---
	broadcastPayload := models.MessageUnsentPayload{
		MessageID: payload.MessageID,
		ChatID:    payload.ChatID,
		UserID:    userID, // User who unsent the message
	}

	// --- Broadcast ---
	h.broadcastToChat(ctx, payload.ChatID, models.MessageTypeMessageUnsent, broadcastPayload)
	h.logger.Debug("Broadcasted MESSAGE_UNSENT", zap.String("messageID", payload.MessageID), zap.String("chatID", payload.ChatID))

	// No direct confirmation needed for the sender, they receive the broadcast like everyone else.
}

// Add handler function for GetChats
func (h *Hub) handleGetChats(ctx context.Context, client *Client) {
	userID := client.UserID
	h.logger.Info("Handling GET_CHATS", zap.String("userID", userID))

	chats, err := h.chatRepo.FindChatsByUserID(ctx, userID)
	if err != nil {
		h.logger.Error("Failed to find chats by user ID in handleGetChats", zap.Error(err), zap.String("userID", userID))
		h.sendError(client, "Failed to retrieve your chats", 500, models.MessageTypeGetChats)
		return
	}

	chatSummaries := make([]models.ChatSummary, 0, len(chats))
	allParticipantIDs := make(map[string]struct{})
	participantsByChatID := make(map[string][]*models.ChatParticipant)

	for _, chat := range chats {
		participants, err := h.chatRepo.GetChatParticipants(ctx, chat.ID)
		if err != nil {
			h.logger.Error("Error fetching participants for chat in handleGetChats", zap.String("chatID", chat.ID), zap.Error(err), zap.String("userID", userID))
			participants = []*models.ChatParticipant{}
		}
		participantsByChatID[chat.ID] = participants
		for _, p := range participants {
			if p.UserID != "" {
				allParticipantIDs[p.UserID] = struct{}{}
			}
		}
	}

	participantIDSlice := make([]string, 0, len(allParticipantIDs))
	for id := range allParticipantIDs {
		participantIDSlice = append(participantIDSlice, id)
	}

	userSummariesMap := make(map[string]*models.UserSummary)
	if len(participantIDSlice) > 0 {
		fetchedSummaries, err := h.userClient.GetUsersSummary(ctx, participantIDSlice)
		if err != nil {
			h.logger.Error("Failed to get user summaries in handleGetChats", zap.Error(err), zap.Strings("userIDs", participantIDSlice))
		} else {
			for _, s := range fetchedSummaries {
				userSummariesMap[s.Id] = &models.UserSummary{
					ID:              s.Id,
					Name:            s.Name,
					Username:        s.Username,
					ProfileImageURL: s.ProfileImageUrl,
					IsVerified:      s.IsVerified,
				}
			}
		}
	}

	for _, chat := range chats {
		chatParticipants := participantsByChatID[chat.ID]
		participantSummaries := make([]models.UserSummary, 0, len(chatParticipants))
		for _, p := range chatParticipants {
			if p.UserID == "" {
				continue
			}
			if summary, ok := userSummariesMap[p.UserID]; ok && summary != nil {
				participantSummaries = append(participantSummaries, *summary)
			}
		}

		stringPtr := func(s string) *string {
			if s == "" {
				return nil
			}
			return &s
		}

		// Helper function to get pointer to time or nil if zero
		timePtr := func(t time.Time) *time.Time {
			if t.IsZero() {
				return nil
			}
			return &t
		}

		summary := models.ChatSummary{
			ID:                   chat.ID,
			IsGroup:              chat.IsGroup,
			GroupName:            stringPtr(chat.GroupName),
			GroupImageURL:        stringPtr(chat.GroupImageURL),
			LastMessageTimestamp: timePtr(chat.LastMessageAt),
			CreatedAt:            chat.CreatedAt,
			UpdatedAt:            chat.UpdatedAt,
			Participants:         participantSummaries,
		}
		chatSummaries = append(chatSummaries, summary)
	}

	responsePayload := models.ChatsListPayload{
		Chats: chatSummaries,
	}

	h.sendToClient(client, models.MessageTypeChatsList, responsePayload)
	h.logger.Info("Sent CHATS_LIST to client", zap.String("userID", userID), zap.Int("chatCount", len(chatSummaries)))
}

func (h *Hub) handleDeleteChat(ctx context.Context, client *Client, payload models.DeleteChatPayload) {
	userID := client.UserID
	chatID := payload.ChatID
	h.logger.Info("Handling DELETE_CHAT", zap.String("chatID", chatID), zap.String("userID", userID))

	if _, err := uuid.Parse(chatID); err != nil {
		h.logger.Error("Invalid ChatID format for DELETE_CHAT", zap.String("chatID", chatID), zap.Error(err))
		h.sendError(client, "Invalid chat ID format", 0, models.MessageTypeDeleteChat)
		return
	}

	participantsBeforeDelete, err := h.chatRepo.GetChatParticipants(ctx, chatID)
	if err != nil {
		h.logger.Error("Failed to get participants before delete, broadcast might be incomplete", zap.Error(err), zap.String("chatID", chatID), zap.String("userID", userID))
	}

	err = h.chatRepo.DeleteChat(ctx, chatID, userID)
	if err != nil {
		h.logger.Error("Failed to delete chat", zap.Error(err), zap.String("chatID", chatID), zap.String("userID", userID))
		h.sendError(client, fmt.Sprintf("Failed to delete chat: %v", err), 0, models.MessageTypeDeleteChat)
		return
	}

	h.logger.Info("Chat deleted successfully in DB", zap.String("chatID", chatID), zap.String("userID", userID))

	broadcastPayload := models.ChatDeletedPayload{
		ChatID: chatID,
		UserID: userID,
	}

	if len(participantsBeforeDelete) > 0 {
		participantIDs := make([]string, len(participantsBeforeDelete))
		for i, p := range participantsBeforeDelete {
			participantIDs[i] = p.UserID
		}
		h.broadcastToUserList(participantIDs, models.MessageTypeChatDeleted, broadcastPayload)
		h.logger.Debug("Broadcasted CHAT_DELETED to former participants", zap.String("chatID", chatID), zap.Int("participantCount", len(participantIDs)))
	} else {
		h.logger.Warn("No participants found before deletion (or fetch failed), skipping CHAT_DELETED broadcast", zap.String("chatID", chatID))
	}
}

func (h *Hub) handleGetNotifications(ctx context.Context, client *Client, payload models.GetNotificationsPayload) {
	userID := client.UserID
	h.logger.Info("Handling GET_NOTIFICATIONS", zap.String("userID", userID))

	// Use the NotificationService to get data (already includes sender info)
	notificationsWithSenders, err := h.notificationService.GetNotificationsForUser(ctx, userID)
	if err != nil {
		// Service layer handles gorm.ErrRecordNotFound, returns empty slice
		h.logger.Error("Failed to get notifications via service", zap.Error(err), zap.String("userID", userID))
		h.sendError(client, "Failed to retrieve notifications", 0, models.MessageTypeGetNotifications)
		return
	}
	h.logger.Debug("Fetched notifications via service", zap.Int("count", len(notificationsWithSenders)), zap.String("userID", userID))

	// Construct Payload (Service already returned the correct structure)
	responsePayload := models.NotificationsListPayload{
		Notifications: notificationsWithSenders,
		// HasMore: false, // Add if pagination is implemented
	}

	// --- Send Response ---
	h.sendToClient(client, models.MessageTypeNotificationsList, responsePayload)
	h.logger.Debug("Sent NOTIFICATIONS_LIST payload to client", zap.String("userID", userID), zap.Int("notificationCount", len(notificationsWithSenders)))
}

func (h *Hub) BroadcastNewNotification(ctx context.Context, notification *models.Notification) {
    receiverID := notification.ReceiverID
    senderID := notification.SenderID

    h.logger.Info("Broadcasting new notification via Hub method",
        zap.String("notificationID", notification.ID),
        zap.String("receiverID", receiverID),
        zap.String("senderID", senderID),
        zap.String("type", string(notification.Type)))

    // --- Fetch Sender Summary (for WebSocket broadcast) ---
    var senderSummary *models.UserSummary
    var senderName, senderUsername, senderProfileURL string // Variables for email queue
    if senderID != "" {
        summaries, err := h.userClient.GetUsersSummary(ctx, []string{senderID})
        if err != nil || len(summaries) == 0 {
            h.logger.Warn("Failed to get sender summary for notification broadcast, creating placeholder", zap.Error(err), zap.String("senderID", senderID))
            senderSummary = &models.UserSummary{ID: senderID, Username: "Unknown"}
            senderName = "Unknown User"
            senderUsername = "Unknown"
            // senderProfileURL remains empty or use a default
        } else {
            s := summaries[0]
            senderSummary = &models.UserSummary{
                ID:              s.Id,
                Name:            s.Name,
                Username:        s.Username,
                ProfileImageURL: s.ProfileImageUrl,
                IsVerified:      s.IsVerified,
            }
            // Store details for email queue
            senderName = s.Name
            senderUsername = s.Username
            senderProfileURL = s.ProfileImageUrl
        }
    } else {
        h.logger.Debug("No sender ID for this notification type, sender summary will be nil", zap.String("notificationID", notification.ID), zap.String("type", string(notification.Type)))
        senderName = "System"
        senderUsername = "System"
    }

    // --- Prepare WebSocket Payload ---
    // Ensure this uses the correct payload struct name from models/websocket_messages.go
    // Assuming it's RealtimeNotificationPayload based on previous context
    broadcastPayload := models.NewNotificationPayload{
        Notification: *notification,
        Sender:       senderSummary,
    }

    // --- Broadcast via WebSocket ---
    h.broadcastToUserList([]string{receiverID}, models.MessageTypeNewNotification, broadcastPayload)

    // --- Queue Notification for Email (Run Asynchronously) ---
    go func() {
        // Use a background context with timeout for fetching receiver details and queueing
        emailCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
        defer cancel()

        // Fetch Receiver Details (Email, Name)
        receiverSummaries, err := h.userClient.GetUsersSummary(emailCtx, []string{receiverID}) // Assuming GetUsersSummary includes email
        if err != nil || len(receiverSummaries) == 0 {
            h.logger.Error("Failed to get receiver summary for email notification queueing", zap.Error(err), zap.String("receiverID", receiverID), zap.String("notificationID", notification.ID))
            return // Cannot proceed without receiver email
        }
        receiver := receiverSummaries[0]
        receiverEmail := receiver.Email 
        receiverName := receiver.Name

        if receiverEmail == "" {
            h.logger.Error("Receiver email is empty, cannot queue email notification", zap.String("receiverID", receiverID), zap.String("notificationID", notification.ID))
            return
        }

        // Call the email queueing service function
        err = services.SendNotificationToEmailQueue(
            notification,
            receiverEmail,
            receiverName,
            senderName,
            senderUsername,
            senderProfileURL,
        )
        if err != nil {
            // Log the error, but the WebSocket broadcast already happened.
            h.logger.Error("Failed to queue notification for email", zap.Error(err), zap.String("notificationID", notification.ID), zap.String("receiverEmail", receiverEmail))
        } else {
            h.logger.Info("Successfully queued notification for email", zap.String("notificationID", notification.ID), zap.String("receiverEmail", receiverEmail))
        }
    }()

    h.logger.Debug("BroadcastNewNotification finished (WebSocket broadcast sent, email queueing initiated)", zap.String("notificationID", notification.ID), zap.String("receiverID", receiverID))
}

func (h *Hub) sendToClient(client *Client, messageType string, payload interface{}) {
	msgBytes, err := models.Marshal(messageType, payload)
	if err != nil {
		h.logger.Error("Failed to marshal message for client", zap.Error(err), zap.String("type", messageType), zap.String("userID", client.UserID))
		return
	}

	select {
	case client.Send <- msgBytes:
		h.logger.Debug("Sent message to client", zap.String("type", messageType), zap.String("userID", client.UserID))
	default:
		h.logger.Warn("Client send channel full, message dropped", zap.String("type", messageType), zap.String("userID", client.UserID), zap.String("remoteAddr", client.Conn.RemoteAddr().String()))
	}
}

// broadcastToChat sends a message to all connected clients of participants in a chat.
func (h *Hub) broadcastToChat(ctx context.Context, chatID string, messageType string, payload interface{}) {
	// 1. Get participant user IDs for the chatID
	participants, err := h.chatRepo.GetChatParticipants(ctx, chatID)
	if err != nil {
		h.logger.Error("Failed to get participants for broadcast", zap.Error(err), zap.String("chatID", chatID), zap.String("type", messageType))
		return
	}
	if len(participants) == 0 {
		h.logger.Warn("No participants found for chat, skipping broadcast", zap.String("chatID", chatID), zap.String("type", messageType))
		return
	}

	participantIDs := make([]string, len(participants))
	for i, p := range participants {
		participantIDs[i] = p.UserID
	}

	// 2. Marshal the message ONCE.
	marshaledMsg, err := models.Marshal(messageType, payload)
	if err != nil {
		h.logger.Error("Failed to marshal message for broadcast", zap.Error(err), zap.String("chatID", chatID), zap.String("type", messageType))
		return
	}

	// 3. Acquire read lock
	h.clientsMutex.RLock()
	defer h.clientsMutex.RUnlock()

	sentToCount := 0
	// 4. Iterate through the participant user IDs.
	for _, userID := range participantIDs {
		// 5. For each participant ID, check if they are in h.clients.
		if userClients, ok := h.clients[userID]; ok {
			// 6. If yes, iterate through their set of connections.
			for client := range userClients {
				// 7. Send the marshaled message non-blockingly.
				select {
				case client.Send <- marshaledMsg:
					sentToCount++
					// Message queued for sending
				default:
					// Client's buffer is full, likely slow or disconnected.
					// Log it, but don't block the broadcast for others.
					// The writePump will handle cleanup for this client.
					h.logger.Warn("Client send channel full during broadcast, message dropped for this client",
						zap.String("type", messageType),
						zap.String("userID", client.UserID),
						zap.String("remoteAddr", client.Conn.RemoteAddr().String()),
						zap.String("chatID", chatID))
				}
			}
		}
	}
	h.logger.Debug("Broadcast finished", zap.String("chatID", chatID), zap.String("type", messageType), zap.Int("participants", len(participantIDs)), zap.Int("sentToConnections", sentToCount))
}

func (h *Hub) BroadcastNewMessage(ctx context.Context, savedMessage *models.Message, senderSummary *models.UserSummary) {
	chatID := savedMessage.ChatID
	h.logger.Info("Broadcasting new message via Hub method", zap.String("messageID", savedMessage.ID), zap.String("chatID", chatID))

	if senderSummary == nil {
		h.logger.Warn("Sender summary is nil for BroadcastNewMessage, creating placeholder", zap.String("senderID", savedMessage.SenderID))
		senderSummary = &models.UserSummary{ID: savedMessage.SenderID, Username: "Unknown"}
	}

	broadcastPayload := models.NewMessagePayload{
		Message: *savedMessage,
		Sender:  senderSummary,
	}

	h.broadcastToChat(ctx, chatID, models.MessageTypeNewMessage, broadcastPayload)
	h.logger.Debug("BroadcastNewMessage finished", zap.String("messageID", savedMessage.ID), zap.String("chatID", chatID))
}

func (h *Hub) handleAddParticipant(ctx context.Context, actor *Client, payload models.AddParticipantPayload) {
	actorID := actor.UserID
	chatID := payload.ChatID
	userIDToAdd := payload.UserID
	h.logger.Info("Handling ADD_PARTICIPANT", zap.String("chatID", chatID), zap.String("userIDToAdd", userIDToAdd), zap.String("actorID", actorID))

	// --- Validation ---
	if _, err := uuid.Parse(chatID); err != nil {
		h.sendError(actor, "Invalid chat ID format", 0, models.MessageTypeAddParticipant)
		return
	}
	if _, err := uuid.Parse(userIDToAdd); err != nil {
		h.sendError(actor, "Invalid user ID format for user to add", 0, models.MessageTypeAddParticipant)
		return
	}
	if actorID == userIDToAdd {
		h.sendError(actor, "Cannot add yourself to a chat", 0, models.MessageTypeAddParticipant)
		return
	}

	// Check if actor is a participant (required to add others)
	isActorParticipant, err := h.chatRepo.IsUserParticipant(ctx, chatID, actorID)
	if err != nil {
		h.logger.Error("Failed to check actor participant status for ADD_PARTICIPANT", zap.Error(err), zap.String("chatID", chatID), zap.String("actorID", actorID))
		h.sendError(actor, "Failed to validate your participation", 0, models.MessageTypeAddParticipant)
		return
	}
	if !isActorParticipant {
		h.logger.Warn("Non-participant attempted ADD_PARTICIPANT", zap.String("chatID", chatID), zap.String("actorID", actorID))
		h.sendError(actor, "You must be a participant to add others", 0, models.MessageTypeAddParticipant)
		return
	}

	err = h.chatRepo.AddParticipant(ctx, chatID, userIDToAdd)
	if err != nil {
		h.logger.Error("Failed to add participant via repository", zap.Error(err), zap.String("chatID", chatID), zap.String("userIDToAdd", userIDToAdd))
		// Check for specific errors if needed (e.g., already exists)
		h.sendError(actor, fmt.Sprintf("Failed to add participant: %v", err), 0, models.MessageTypeAddParticipant)
		return
	}

	h.logger.Info("Participant added successfully via repo", zap.String("chatID", chatID), zap.String("userIDToAdd", userIDToAdd), zap.String("actorID", actorID))

	idsToFetch := []string{userIDToAdd, actorID}
	summaries, err := h.userClient.GetUsersSummary(ctx, idsToFetch)
	if err != nil {
		h.logger.Error("Failed to get user summaries for PARTICIPANT_ADDED broadcast", zap.Error(err), zap.Strings("userIDs", idsToFetch))
	}

	var addedUserSummary *models.UserSummary
	var actorSummary *models.UserSummary
	for _, s := range summaries {
		summary := &models.UserSummary{
			ID:              s.Id,
			Name:            s.Name,
			Username:        s.Username,
			ProfileImageURL: s.ProfileImageUrl,
			IsVerified:      s.IsVerified,
		}
		if s.Id == userIDToAdd {
			addedUserSummary = summary
		}
		if s.Id == actorID {
			actorSummary = summary
		}
	}
	if addedUserSummary == nil {
		h.logger.Warn("Summary for added user not found", zap.String("userID", userIDToAdd))
	}
	if actorSummary == nil {
		h.logger.Warn("Summary for actor not found", zap.String("userID", actorID))
	}

	// --- Construct Broadcast Payload ---
	broadcastPayload := models.ParticipantAddedPayload{
		ChatID: chatID,
		User:   addedUserSummary,
		Actor:  actorSummary,
	}

	// --- Broadcast ---
	// Broadcast to all current participants *including* the newly added one
	h.broadcastToChat(ctx, chatID, models.MessageTypeParticipantAdded, broadcastPayload)
	h.logger.Debug("Broadcasted PARTICIPANT_ADDED", zap.String("chatID", chatID), zap.String("addedUserID", userIDToAdd), zap.String("actorID", actorID))

	// No direct confirmation needed for the actor, they receive the broadcast.
}

func (h *Hub) handleRemoveParticipant(ctx context.Context, actor *Client, payload models.RemoveParticipantPayload) {
	actorID := actor.UserID
	chatID := payload.ChatID
	userIDToRemove := payload.UserID
	h.logger.Info("Handling REMOVE_PARTICIPANT", zap.String("chatID", chatID), zap.String("userIDToRemove", userIDToRemove), zap.String("actorID", actorID))

	if _, err := uuid.Parse(chatID); err != nil {
		h.sendError(actor, "Invalid chat ID format", 0, models.MessageTypeRemoveParticipant)
		return
	}
	if _, err := uuid.Parse(userIDToRemove); err != nil {
		h.sendError(actor, "Invalid user ID format for user to remove", 0, models.MessageTypeRemoveParticipant)
		return
	}

	isActorParticipant, err := h.chatRepo.IsUserParticipant(ctx, chatID, actorID)
	if err != nil {
		h.logger.Error("Failed to check actor participant status for REMOVE_PARTICIPANT", zap.Error(err), zap.String("chatID", chatID), zap.String("actorID", actorID))
		h.sendError(actor, "Failed to validate your participation", 0, models.MessageTypeRemoveParticipant)
		return
	}
	if !isActorParticipant {
		h.logger.Warn("Non-participant attempted REMOVE_PARTICIPANT", zap.String("chatID", chatID), zap.String("actorID", actorID))
		h.sendError(actor, "You must be a participant to remove others", 0, models.MessageTypeRemoveParticipant)
		return
	}

	participantsBeforeRemove, err := h.chatRepo.GetChatParticipants(ctx, chatID)
	if err != nil {
		h.logger.Error("Failed to get participants before removal", zap.Error(err), zap.String("chatID", chatID))
	}

	err = h.chatRepo.RemoveParticipant(ctx, chatID, userIDToRemove)
	if err != nil {
		h.logger.Error("Failed to remove participant via repository", zap.Error(err), zap.String("chatID", chatID), zap.String("userIDToRemove", userIDToRemove))
		h.sendError(actor, fmt.Sprintf("Failed to remove participant: %v", err), 0, models.MessageTypeRemoveParticipant)
		return
	}

	h.logger.Info("Participant removed successfully via repo", zap.String("chatID", chatID), zap.String("userIDToRemove", userIDToRemove), zap.String("actorID", actorID))

	// --- Fetch Actor Summary for Broadcast ---
	summaries, err := h.userClient.GetUsersSummary(ctx, []string{actorID})
	var actorSummary *models.UserSummary
	if err != nil || len(summaries) == 0 {
		h.logger.Error("Failed to get actor summary for PARTICIPANT_REMOVED broadcast", zap.Error(err), zap.String("actorID", actorID))
	} else {
		s := summaries[0]
		actorSummary = &models.UserSummary{
			ID:              s.Id,
			Name:            s.Name,
			Username:        s.Username,
			ProfileImageURL: s.ProfileImageUrl,
			IsVerified:      s.IsVerified,
		}
	}

	// --- Construct Broadcast Payload ---
	broadcastPayload := models.ParticipantRemovedPayload{
		ChatID: chatID,
		UserID: userIDToRemove, // ID of the user who was removed
		Actor:  actorSummary,
	}

	// --- Broadcast ---
	// Broadcast to the participants who were present *before* the removal.
	// This ensures the removed user gets the notification.
	if len(participantsBeforeRemove) > 0 {
		participantIDsBeforeRemove := make([]string, len(participantsBeforeRemove))
		for i, p := range participantsBeforeRemove {
			participantIDsBeforeRemove[i] = p.UserID
		}
		h.broadcastToUserList(participantIDsBeforeRemove, models.MessageTypeParticipantRemoved, broadcastPayload)
		h.logger.Debug("Broadcasted PARTICIPANT_REMOVED", zap.String("chatID", chatID), zap.String("removedUserID", userIDToRemove), zap.String("actorID", actorID), zap.Int("broadcastTargets", len(participantIDsBeforeRemove)))
	} else {
		h.logger.Warn("No participants found before removal (or fetch failed), skipping PARTICIPANT_REMOVED broadcast", zap.String("chatID", chatID))
	}

	// No direct confirmation needed for the actor, they receive the broadcast.
}

func (h *Hub) broadcastToUserList(userIDs []string, messageType string, payload interface{}) {
	if len(userIDs) == 0 {
		h.logger.Debug("broadcastToUserList called with empty user list, skipping", zap.String("type", messageType))
		return
	}

	marshaledMsg, err := models.Marshal(messageType, payload)
	if err != nil {
		h.logger.Error("Failed to marshal message for user list broadcast", zap.Error(err), zap.String("type", messageType))
		return
	}

	h.clientsMutex.RLock()
	defer h.clientsMutex.RUnlock()

	sentToCount := 0
	for _, userID := range userIDs {
		if userClients, ok := h.clients[userID]; ok {
			for client := range userClients {
				select {
				case client.Send <- marshaledMsg:
					sentToCount++
				default:
					h.logger.Warn("Client send channel full during user list broadcast, message dropped for this client",
						zap.String("type", messageType),
						zap.String("userID", client.UserID),
						zap.String("remoteAddr", client.Conn.RemoteAddr().String()))
				}
			}
		}
	}
	h.logger.Debug("User list broadcast finished", zap.String("type", messageType), zap.Int("targetUsers", len(userIDs)), zap.Int("sentToConnections", sentToCount))
}

func (h *Hub) sendError(client *Client, message string, code int, refType string) {
	errPayload := models.ErrorPayload{
		Message: message,
		Code:    code,
		RefType: refType,
	}
	h.sendToClient(client, models.MessageTypeError, errPayload)
}
