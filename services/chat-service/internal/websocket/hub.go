// File: services/chat-service/internal/websocket/hub.go
package websocket

import (
	"context"       // Add context
	"encoding/json" // Add json
	"fmt"

	// Add fmt
	"sync"
	"time" // Add time

	userClient "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/client/user" // Import models for message types
	dbModels "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/models"        // Alias DB models
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/repositories"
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
}

// clientMessage wraps a message received from a client.
type clientMessage struct {
	client  *Client
	message []byte
}

// NewHub creates a new Hub instance.
// Modify to accept repositories.
func NewHub(usrClient userClient.Client, chatRepo repositories.ChatRepository, msgRepo repositories.MessageRepository) *Hub {
	logger := logging.GetLogger().Named("WebSocketHub")
	return &Hub{
		process:     make(chan *clientMessage, 256), // Buffered channel for processing
		Register:    make(chan *Client),
		Unregister:  make(chan *Client),
		clients:     make(map[string]map[*Client]bool), // Initialize map
		logger:      logger,
		userClient:  usrClient,
		chatRepo:    chatRepo, // Store chat repo
		messageRepo: msgRepo,  // Store message repo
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
			h.processMessage(cm.client, cm.message)

			// Add a default case or timeout if needed, but usually the select blocks
		}
	}
}

// registerClient adds a client to the hub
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

	// TODO: Maybe send initial state or confirmation to the client?
}

// unregisterClient removes a client from the hub
func (h *Hub) unregisterClient(client *Client) {
	h.clientsMutex.Lock()
	defer h.clientsMutex.Unlock()

	userID := client.UserID
	if userClients, ok := h.clients[userID]; ok {
		if _, clientExists := userClients[client]; clientExists {
			delete(userClients, client)
			close(client.Send) // Close the send channel for this specific client
			h.logger.Info("Client unregistered", zap.String("userID", userID), zap.String("remoteAddr", client.Conn.RemoteAddr().String()))

			// If this was the last connection for the user, remove the user entry
			if len(userClients) == 0 {
				delete(h.clients, userID)
				h.logger.Debug("Last connection for user closed, removing user entry", zap.String("userID", userID))
				// TODO: Broadcast presence update if implementing presence?
			}
		}
	}
}

// processMessage handles incoming messages from clients
func (h *Hub) processMessage(client *Client, messageData []byte) {
	baseMsg, err := Unmarshal(messageData) // Use the Unmarshal helper from websocket_messages.go
	if err != nil {
		h.logger.Error("Failed to unmarshal base message", zap.Error(err), zap.String("userID", client.UserID))
		h.sendError(client, "Invalid message format", 0, "")
		return
	}

	h.logger.Debug("Processing message", zap.String("type", baseMsg.Type), zap.String("userID", client.UserID))

	// Create a context for downstream calls (repositories, gRPC)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second) // Example timeout
	defer cancel()

	// Handle message based on type
	switch baseMsg.Type {
	case MessageTypeSendMessage:
		var payload SendMessagePayload
		if err := json.Unmarshal(baseMsg.Payload, &payload); err != nil {
			h.logger.Error("Failed to unmarshal SEND_MESSAGE payload", zap.Error(err), zap.String("userID", client.UserID))
			h.sendError(client, "Invalid SEND_MESSAGE payload", 0, baseMsg.Type)
			return
		}
		h.handleSendMessage(ctx, client, payload)

	case MessageTypeGetMessages:
		var payload GetMessagesPayload
		if err := json.Unmarshal(baseMsg.Payload, &payload); err != nil {
			h.logger.Error("Failed to unmarshal GET_MESSAGES payload", zap.Error(err), zap.String("userID", client.UserID))
			h.sendError(client, "Invalid GET_MESSAGES payload", 0, baseMsg.Type)
			return
		}
		h.handleGetMessages(ctx, client, payload)

	case MessageTypeStartChat:
		var payload StartChatPayload
		if err := json.Unmarshal(baseMsg.Payload, &payload); err != nil {
			h.logger.Error("Failed to unmarshal START_CHAT payload", zap.Error(err), zap.String("userID", client.UserID))
			h.sendError(client, "Invalid START_CHAT payload", 0, baseMsg.Type)
			return
		}
		h.handleStartChat(ctx, client, payload)

	case MessageTypeUnsendMessage:
		var payload UnsendMessagePayload
		if err := json.Unmarshal(baseMsg.Payload, &payload); err != nil {
			h.logger.Error("Failed to unmarshal UNSEND_MESSAGE payload", zap.Error(err), zap.String("userID", client.UserID))
			h.sendError(client, "Invalid UNSEND_MESSAGE payload", 0, baseMsg.Type)
			return
		}
		h.handleUnsendMessage(ctx, client, payload)

	// Add case for GET_CHATS
	case MessageTypeGetChats:
		// Although GET_CHATS might not have a payload currently, handle it for future-proofing
		// var payload GetChatsPayload // Assuming an empty payload struct exists or is not needed
		// if err := json.Unmarshal(baseMsg.Payload, &payload); err != nil {
		// 	h.logger.Error("Failed to unmarshal GET_CHATS payload", zap.Error(err), zap.String("userID", client.UserID))
		// 	h.sendError(client, "Invalid GET_CHATS payload", 0, baseMsg.Type)
		// 	return
		// }
		h.handleGetChats(ctx, client)

	// Add cases for other message types (e.g., typing indicators) later

	default:
		h.logger.Warn("Received unknown message type", zap.String("type", baseMsg.Type), zap.String("userID", client.UserID))
		h.sendError(client, "Unknown message type", 0, baseMsg.Type)
	}
}

// --- Message Handler Implementations (Placeholders/Basic Logic) ---

func (h *Hub) handleSendMessage(ctx context.Context, sender *Client, payload SendMessagePayload) {
	h.logger.Info("Handling SEND_MESSAGE", zap.String("chatID", payload.ChatID), zap.String("senderID", sender.UserID))

	// --- Validation ---
	chatIDUUID, err := uuid.Parse(payload.ChatID)
	if err != nil {
		h.logger.Error("Invalid ChatID format", zap.String("chatID", payload.ChatID), zap.Error(err))
		h.sendError(sender, "Invalid chat ID format", 0, MessageTypeSendMessage)
		return
	}
	senderIDUUID, err := uuid.Parse(sender.UserID)
	if err != nil {
		// This should ideally not happen if UserID on client is always valid
		h.logger.Error("Invalid SenderID format on client struct", zap.String("senderID", sender.UserID), zap.Error(err))
		h.sendError(sender, "Internal server error: invalid user ID", 0, MessageTypeSendMessage)
		return
	}

	// Check if sender is a participant
	isParticipant, err := h.chatRepo.IsUserParticipant(ctx, payload.ChatID, sender.UserID)
	if err != nil {
		h.logger.Error("Failed to check participant status", zap.Error(err), zap.String("chatID", payload.ChatID), zap.String("userID", sender.UserID))
		h.sendError(sender, "Failed to validate chat participation", 0, MessageTypeSendMessage)
		return
	}
	if !isParticipant {
		h.logger.Warn("User attempted to send message to chat they are not part of", zap.String("chatID", payload.ChatID), zap.String("userID", sender.UserID))
		h.sendError(sender, "You are not a participant in this chat", 0, MessageTypeSendMessage)
		return
	}

	// TODO: Optional - Check for blocks between sender and recipients later if needed.

	// --- Create and Save Message ---
	newMessage := &dbModels.Message{
		// ID will be generated by GORM
		ChatID:   chatIDUUID.String(),
		SenderID: senderIDUUID.String(),
		Content:  payload.Content,
		// Media: // Handle media later if needed
	}

	// Save the message (media handling would be part of this if implemented)
	savedMessage, err := h.messageRepo.SaveMessage(ctx, newMessage, nil) // Pass nil for media for now
	if err != nil {
		h.logger.Error("Failed to save message", zap.Error(err), zap.String("chatID", payload.ChatID), zap.String("senderID", sender.UserID))
		h.sendError(sender, "Failed to save message", 0, MessageTypeSendMessage)
		return
	}
	h.logger.Debug("Message saved successfully", zap.String("messageID", savedMessage.ID))

	// Update chat's last message timestamp (best effort, log error if fails)
	go func() {
		// Use a background context for this non-critical update
		bgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := h.chatRepo.UpdateLastMessageTimestamp(bgCtx, payload.ChatID, savedMessage.CreatedAt)
		if err != nil {
			h.logger.Error("Failed to update chat last message timestamp", zap.Error(err), zap.String("chatID", payload.ChatID))
		}
	}()

	// --- Prepare Broadcast Payload ---

	// Get sender summary
	senderSummaries, err := h.userClient.GetUsersSummary(ctx, []string{sender.UserID})
	if err != nil {
		h.logger.Error("Failed to get sender summary for broadcast", zap.Error(err), zap.String("senderID", sender.UserID))
		// Proceed without sender info? Or send error? Let's proceed without for now.
		// h.sendError(sender, "Failed to retrieve sender details", 0, MessageTypeSendMessage)
		// return
	}

	var senderSummary *UserSummary
	if len(senderSummaries) > 0 {
		// Convert from userClient.UserSummary to websocket.UserSummary
		s := senderSummaries[0]
		senderSummary = &UserSummary{
			ID:              s.Id, // Assuming userClient returns string ID
			Name:            s.Name,
			Username:        s.Username,
			ProfileImageURL: s.ProfileImageUrl,
			IsVerified:      s.IsVerified,
		}
	} else {
		h.logger.Warn("Sender summary not found, message will lack sender details", zap.String("senderID", sender.UserID))
	}

	// Construct the payload to broadcast
	broadcastPayload := NewMessagePayload{
		Message: *savedMessage, // Embed the saved DB message model
		Sender:  senderSummary, // Attach the sender summary
	}

	// --- Broadcast ---
	h.broadcastToChat(ctx, payload.ChatID, MessageTypeNewMessage, broadcastPayload)

	// Optional: Send confirmation back to sender? Usually not needed as they see the broadcast.
}

func (h *Hub) handleGetMessages(ctx context.Context, client *Client, payload GetMessagesPayload) {
	h.logger.Info("Handling GET_MESSAGES", zap.String("chatID", payload.ChatID), zap.String("userID", client.UserID), zap.Timep("before", payload.Before))

	// --- Validation ---
	if _, err := uuid.Parse(payload.ChatID); err != nil {
		h.logger.Error("Invalid ChatID format", zap.String("chatID", payload.ChatID), zap.Error(err))
		h.sendError(client, "Invalid chat ID format", 0, MessageTypeGetMessages)
		return
	}

	// Check if client is a participant
	isParticipant, err := h.chatRepo.IsUserParticipant(ctx, payload.ChatID, client.UserID)
	if err != nil {
		h.logger.Error("Failed to check participant status for GET_MESSAGES", zap.Error(err), zap.String("chatID", payload.ChatID), zap.String("userID", client.UserID))
		h.sendError(client, "Failed to validate chat participation", 0, MessageTypeGetMessages)
		return
	}
	if !isParticipant {
		h.logger.Warn("User attempted GET_MESSAGES for chat they are not part of", zap.String("chatID", payload.ChatID), zap.String("userID", client.UserID))
		h.sendError(client, "You are not a participant in this chat", 0, MessageTypeGetMessages)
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
		h.sendError(client, "Failed to retrieve messages", 0, MessageTypeGetMessages)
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

	senderSummariesMap := make(map[string]*UserSummary)
	if len(uniqueSenderIDs) > 0 {
		fetchedSummaries, err := h.userClient.GetUsersSummary(ctx, uniqueSenderIDs)
		if err != nil {
			// Log error but proceed, messages will lack sender info
			h.logger.Error("Failed to get sender summaries for GET_MESSAGES", zap.Error(err), zap.Strings("senderIDs", uniqueSenderIDs))
		} else {
			for _, s := range fetchedSummaries {
				senderSummariesMap[s.Id] = &UserSummary{ // Convert from userClient.UserSummary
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
	messagesPayload := make([]NewMessagePayload, len(dbMessages))
	for i, msg := range dbMessages {
		messagesPayload[i] = NewMessagePayload{
			Message: *msg,
			Sender:  senderSummariesMap[msg.SenderID], // Get summary from map, will be nil if fetch failed or user not found
		}
	}

	// Determine if more messages might exist
	hasMore := len(dbMessages) == limit

	responsePayload := MessagesPayload{
		ChatID:   payload.ChatID,
		Messages: messagesPayload,
		HasMore:  hasMore,
	}

	// --- Send Response ---
	h.sendToClient(client, MessageTypeMessages, responsePayload)
	h.logger.Debug("Sent MESSAGES payload to client", zap.String("chatID", payload.ChatID), zap.String("userID", client.UserID), zap.Int("messageCount", len(messagesPayload)), zap.Bool("hasMore", hasMore))
}

func (h *Hub) handleStartChat(ctx context.Context, initiator *Client, payload StartChatPayload) {
	initiatorID := initiator.UserID
	h.logger.Info("Handling START_CHAT", zap.Strings("participantIDs", payload.ParticipantIDs), zap.Bool("isGroup", payload.IsGroup), zap.String("initiatorID", initiatorID))

	// --- Validation ---
	if len(payload.ParticipantIDs) < 1 { // Need at least the initiator
		h.sendError(initiator, "At least one participant ID is required", 0, MessageTypeStartChat)
		return
	}
	if payload.IsGroup && len(payload.ParticipantIDs) < 2 { // Groups need at least 2 people
		h.sendError(initiator, "Group chats require at least two participants", 0, MessageTypeStartChat)
		return
	}
	if !payload.IsGroup && len(payload.ParticipantIDs) != 2 {
		h.sendError(initiator, "Private chats must have exactly two participants", 0, MessageTypeStartChat)
		return
	}
	if payload.IsGroup && payload.GroupName == "" {
		h.sendError(initiator, "Group name is required for group chats", 0, MessageTypeStartChat)
		return
	}

	// Ensure initiator is included and validate all IDs
	initiatorIncluded := false
	participantUUIDs := make([]uuid.UUID, len(payload.ParticipantIDs))
	uniqueIDs := make(map[string]struct{}) // Check for duplicates
	for i, idStr := range payload.ParticipantIDs {
		if _, exists := uniqueIDs[idStr]; exists {
			h.sendError(initiator, fmt.Sprintf("Duplicate participant ID found: %s", idStr), 0, MessageTypeStartChat)
			return
		}
		uniqueIDs[idStr] = struct{}{}

		parsedID, err := uuid.Parse(idStr)
		if err != nil {
			h.logger.Error("Invalid participant UUID format", zap.String("participantID", idStr), zap.Error(err))
			h.sendError(initiator, fmt.Sprintf("Invalid participant ID format: %s", idStr), 0, MessageTypeStartChat)
			return
		}
		participantUUIDs[i] = parsedID
		if idStr == initiatorID {
			initiatorIncluded = true
		}
	}

	if !initiatorIncluded {
		h.sendError(initiator, "Initiator must be included in the participant list", 0, MessageTypeStartChat)
		return
	}

	// --- Find or Create Chat ---
	var chat *dbModels.Chat
	var err error

	if !payload.IsGroup && len(participantUUIDs) == 2 {
		// Try to find existing private chat
		chat, err = h.chatRepo.FindPrivateChatByParticipants(ctx, participantUUIDs[0].String(), participantUUIDs[1].String())
		if err != nil && err != gorm.ErrRecordNotFound { // Handle actual errors
			h.logger.Error("Error finding private chat", zap.Error(err), zap.Strings("participantIDs", payload.ParticipantIDs))
			h.sendError(initiator, "Failed to check for existing chat", 0, MessageTypeStartChat)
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
		chatToCreate := &dbModels.Chat{
			IsGroupChat: payload.IsGroup,
			ChatName:    payload.GroupName, // Will be empty for private chats
			// GroupImageURL: payload.GroupImageURL, // Add if implemented
			// CreatedBy: // Could store initiator ID here if needed
		}
		chat, err = h.chatRepo.CreateChat(ctx, chatToCreate, payload.ParticipantIDs)
		if err != nil {
			h.logger.Error("Failed to create chat", zap.Error(err), zap.Strings("participantIDs", payload.ParticipantIDs), zap.Bool("isGroup", payload.IsGroup))
			h.sendError(initiator, "Failed to create chat", 0, MessageTypeStartChat)
			return
		}
		h.logger.Info("Chat created successfully", zap.String("chatID", chat.ID), zap.Bool("isGroup", chat.IsGroupChat))
	}

	// --- Fetch Participant Summaries ---
	participantSummariesMap := make(map[string]*UserSummary)
	fetchedSummaries, err := h.userClient.GetUsersSummary(ctx, payload.ParticipantIDs) // Use original string IDs
	if err != nil {
		// Log error but proceed, chat exists, payload will lack summaries
		h.logger.Error("Failed to get participant summaries for START_CHAT response", zap.Error(err), zap.Strings("participantIDs", payload.ParticipantIDs))
	} else {
		for _, s := range fetchedSummaries {
			participantSummariesMap[s.Id] = &UserSummary{ // Convert from userClient.UserSummary
				ID:              s.Id,
				Name:            s.Name,
				Username:        s.Username,
				ProfileImageURL: s.ProfileImageUrl,
				IsVerified:      s.IsVerified,
			}
		}
	}

	// Convert map to slice for payload
	participantSummariesSlice := make([]*UserSummary, 0, len(participantSummariesMap))
	for _, summary := range participantSummariesMap {
		participantSummariesSlice = append(participantSummariesSlice, summary)
	}

	// --- Construct and Send Response ---
	responsePayload := ChatCreatedPayload{
		Chat:         *chat, // Embed the created/found DB chat model
		Participants: participantSummariesSlice,
	}

	h.sendToClient(initiator, MessageTypeChatCreated, responsePayload)
	h.logger.Debug("Sent CHAT_CREATED payload to initiator", zap.String("chatID", chat.ID), zap.String("initiatorID", initiatorID))

	// Optional: Notify other participants they were added?
	// Could involve sending a specific notification or just relying on them seeing the chat in their list later.
	// For now, only notify the initiator.
}

func (h *Hub) handleUnsendMessage(ctx context.Context, client *Client, payload UnsendMessagePayload) {
	userID := client.UserID
	h.logger.Info("Handling UNSEND_MESSAGE", zap.String("messageID", payload.MessageID), zap.String("chatID", payload.ChatID), zap.String("userID", userID))

	// --- Validation ---
	if _, err := uuid.Parse(payload.MessageID); err != nil {
		h.logger.Error("Invalid MessageID format for UNSEND_MESSAGE", zap.String("messageID", payload.MessageID), zap.Error(err))
		h.sendError(client, "Invalid message ID format", 0, MessageTypeUnsendMessage)
		return
	}
	if _, err := uuid.Parse(payload.ChatID); err != nil {
		h.logger.Error("Invalid ChatID format for UNSEND_MESSAGE", zap.String("chatID", payload.ChatID), zap.Error(err))
		h.sendError(client, "Invalid chat ID format", 0, MessageTypeUnsendMessage)
		return
	}
	// No need to check participant status here, UnsendMessage repo method handles ownership check.

	// --- Attempt Unsend Operation ---
	err := h.messageRepo.UnsendMessage(ctx, payload.MessageID, userID)
	if err != nil {
		h.logger.Error("Failed to unsend message", zap.Error(err), zap.String("messageID", payload.MessageID), zap.String("userID", userID))

		// Check for specific errors from the repository if defined (e.g., ErrMessageNotFound, ErrPermissionDenied, ErrUnsendTimeLimitExceeded)
		// Example:
		// if errors.Is(err, repositories.ErrPermissionDenied) {
		//     h.sendError(client, "You can only unsend your own messages.", 0, MessageTypeUnsendMessage)
		// } else if errors.Is(err, repositories.ErrUnsendTimeLimitExceeded) {
		//     h.sendError(client, "Time limit for unsending message exceeded.", 0, MessageTypeUnsendMessage)
		// } else {
		//     h.sendError(client, "Failed to unsend message.", 0, MessageTypeUnsendMessage)
		// }
		// For now, send a generic error:
		h.sendError(client, fmt.Sprintf("Failed to unsend message: %v", err), 0, MessageTypeUnsendMessage)
		return
	}

	h.logger.Info("Message unsent successfully in DB", zap.String("messageID", payload.MessageID), zap.String("userID", userID))

	// --- Construct Broadcast Payload ---
	broadcastPayload := MessageUnsentPayload{
		MessageID: payload.MessageID,
		ChatID:    payload.ChatID,
		UserID:    userID, // User who unsent the message
	}

	// --- Broadcast ---
	h.broadcastToChat(ctx, payload.ChatID, MessageTypeMessageUnsent, broadcastPayload)
	h.logger.Debug("Broadcasted MESSAGE_UNSENT", zap.String("messageID", payload.MessageID), zap.String("chatID", payload.ChatID))

	// No direct confirmation needed for the sender, they receive the broadcast like everyone else.
}

// Add handler function for GetChats
func (h *Hub) handleGetChats(ctx context.Context, client *Client) {
	userID := client.UserID
	h.logger.Info("Handling GET_CHATS", zap.String("userID", userID))

	// 1. Call the ChatService to get the user's chat summaries
	// NOTE: This assumes ChatService is correctly injected into the Hub.
	// If not, you'll need to modify NewHub and the Hub struct.
	// We also need to ensure the ChatService instance is available (e.g., h.chatService)
	// Let's assume h.chatService exists and has the GetUserChats method.

	// Check if chatService is available (replace with actual service field name if different)
	// if h.chatService == nil { // This check depends on how ChatService is integrated
	// 	h.logger.Error("ChatService not available in Hub", zap.String("userID", userID))
	// 	h.sendError(client, "Internal server error: cannot process chat request", 500, MessageTypeGetChats)
	// 	return
	// }

	// TODO: Replace h.chatService with the actual field name if different
	// chatSummaries, err := h.chatService.GetUserChats(ctx, userID)
	// TEMP: Using chatRepo directly for now, assuming GetUserChats is not yet on a service layer accessible here.
	// THIS NEEDS TO BE REPLACED WITH A CALL TO THE ACTUAL CHAT SERVICE METHOD
	// For now, let's simulate fetching from repo and user service directly (less ideal)

	// --- Start Temporary/Placeholder Logic (Replace with ChatService call) ---
	chats, err := h.chatRepo.FindChatsByUserID(ctx, userID)
	if err != nil {
		h.logger.Error("Failed to find chats by user ID in handleGetChats", zap.Error(err), zap.String("userID", userID))
		h.sendError(client, "Failed to retrieve your chats", 500, MessageTypeGetChats)
		return
	}

	chatSummaries := make([]ChatSummary, 0, len(chats))
	allParticipantIDs := make(map[string]struct{}) // Use a map to collect unique participant IDs
	participantsByChatID := make(map[string][]*dbModels.ChatParticipant)

	for _, chat := range chats {
		participants, err := h.chatRepo.GetChatParticipants(ctx, chat.ID)
		if err != nil {
			h.logger.Error("Error fetching participants for chat in handleGetChats", zap.String("chatID", chat.ID), zap.Error(err), zap.String("userID", userID))
			participants = []*dbModels.ChatParticipant{} // Use empty list on error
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

	userSummariesMap := make(map[string]*UserSummary)
	if len(participantIDSlice) > 0 {
		// Use h.userClient (assuming it's the correct client interface)
		fetchedSummaries, err := h.userClient.GetUsersSummary(ctx, participantIDSlice)
		if err != nil {
			h.logger.Error("Failed to get user summaries in handleGetChats", zap.Error(err), zap.Strings("userIDs", participantIDSlice))
			// Proceed without summaries
		} else {
			for _, s := range fetchedSummaries {
				userSummariesMap[s.Id] = &UserSummary{ // Convert from userClient.UserSummary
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
		participantSummaries := make([]UserSummary, 0, len(chatParticipants))
		for _, p := range chatParticipants {
			if p.UserID == "" {
				continue
			}
			if summary, ok := userSummariesMap[p.UserID]; ok && summary != nil {
				participantSummaries = append(participantSummaries, *summary)
			}
		}

		// Helper function to get pointer to string or nil if empty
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

		summary := ChatSummary{
			ID:                   chat.ID,
			IsGroup:              chat.IsGroupChat,
			GroupName:            stringPtr(chat.ChatName),  
			GroupImageURL:        stringPtr(chat.ChatImageURL), 
			LastMessageTimestamp: timePtr(chat.LastMessageAt),
			CreatedAt:            chat.CreatedAt,
			UpdatedAt:            chat.UpdatedAt,
			Participants:         participantSummaries,
		}
		chatSummaries = append(chatSummaries, summary)
	}
	// --- End Temporary/Placeholder Logic ---

	// 2. Construct the response payload
	responsePayload := ChatsListPayload{
		Chats: chatSummaries,
	}

	// 3. Send the response back to the requesting client
	h.sendToClient(client, MessageTypeChatsList, responsePayload)
	h.logger.Info("Sent CHATS_LIST to client", zap.String("userID", userID), zap.Int("chatCount", len(chatSummaries)))
}

// --- Helper Methods for Sending ---

// sendToClient sends a message to a specific client.
func (h *Hub) sendToClient(client *Client, messageType string, payload interface{}) {
	msgBytes, err := Marshal(messageType, payload)
	if err != nil {
		h.logger.Error("Failed to marshal message for client", zap.Error(err), zap.String("type", messageType), zap.String("userID", client.UserID))
		return
	}

	// Use a select with a default to prevent blocking if the send channel is full
	select {
	case client.Send <- msgBytes:
		h.logger.Debug("Sent message to client", zap.String("type", messageType), zap.String("userID", client.UserID))
	default:
		// This indicates the client's send buffer is full, potentially disconnected or slow.
		// The writePump will handle closing the connection eventually.
		h.logger.Warn("Client send channel full, message dropped", zap.String("type", messageType), zap.String("userID", client.UserID), zap.String("remoteAddr", client.Conn.RemoteAddr().String()))
		// Optionally, trigger unregister immediately, but writePump handles it too.
		// go func() { h.Unregister <- client }()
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
	marshaledMsg, err := Marshal(messageType, payload)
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

// sendError sends a structured error message back to the client.
func (h *Hub) sendError(client *Client, message string, code int, refType string) {
	errPayload := ErrorPayload{
		Message: message,
		Code:    code,
		RefType: refType,
	}
	h.sendToClient(client, MessageTypeError, errPayload)
}
