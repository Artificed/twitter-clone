package websocket

import (
	"encoding/json"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/models"
)

// Message types constants
const (
	// Client -> Server
	MessageTypeSendMessage   = "SEND_MESSAGE"
	MessageTypeGetMessages   = "GET_MESSAGES"
	MessageTypeStartChat     = "START_CHAT"
	MessageTypeUnsendMessage = "UNSEND_MESSAGE"
	MessageTypeGetChats      = "GET_CHATS"   // New: Request user's chat list
	MessageTypeDeleteChat    = "DELETE_CHAT" // New: Request to delete a chat

	// Server -> Client
	MessageTypeNewMessage    = "NEW_MESSAGE"
	MessageTypeMessages      = "MESSAGES"
	MessageTypeMessageUnsent = "MESSAGE_UNSENT"
	MessageTypeChatCreated   = "CHAT_CREATED"
	MessageTypeError         = "ERROR"
	MessageTypeUserInfo      = "USER_INFO"
	MessageTypeChatsList     = "CHATS_LIST"   // New: Response with user's chat list
	MessageTypeChatDeleted   = "CHAT_DELETED" // New: Notification that a chat was deleted
)

// --- Base Message Structure ---

type BaseMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// --- Client -> Server Payloads ---

type SendMessagePayload struct {
	ChatID          string `json:"chat_id"`                     // Target chat ID
	Content         string `json:"content,omitempty"`           // Text content (optional if media exists)
	ClientMessageID string `json:"client_message_id,omitempty"` // Optional client-generated ID for tracking
}

type GetMessagesPayload struct {
	ChatID string     `json:"chat_id"`          // Chat ID to fetch messages for
	Before *time.Time `json:"before,omitempty"` // Timestamp cursor (exclusive)
	Limit  int        `json:"limit,omitempty"`  // Default limit can be set server-side
}

type UnsendMessagePayload struct {
	MessageID string `json:"message_id"` // Message to unsend
	ChatID    string `json:"chat_id"`    // Include ChatID for context/validation
}

type StartChatPayload struct {
	ParticipantIDs []string `json:"participant_ids"`      // List of user IDs to include
	IsGroup        bool     `json:"is_group,omitempty"`   // Defaults to false (private chat)
	GroupName      string   `json:"group_name,omitempty"` // Required if isGroup is true
	// GroupImageURL string   `json:"group_image_url,omitempty"` // Optional group image
}

// GetChatsPayload (Client -> Server) - Empty for now, could add pagination later
type GetChatsPayload struct{}

// DeleteChatPayload (Client -> Server)
type DeleteChatPayload struct {
	ChatID string `json:"chat_id"` // ID of the chat to delete
}

// --- Server -> Client Payloads ---

// NewMessagePayload is the payload for broadcasting a new message.
// Uses the Message model directly, potentially adding sender info.
type NewMessagePayload struct {
	models.Message              // Embed the core DB message model
	Sender         *UserSummary `json:"sender,omitempty"` // Include basic sender info
}

// MessagesPayload is the payload for sending a batch of older messages.
type MessagesPayload struct {
	ChatID   string              `json:"chat_id"`  // Chat ID
	Messages []NewMessagePayload `json:"messages"` // Use NewMessagePayload to include sender info
	HasMore  bool                `json:"has_more"` // Indicate if more older messages are available
}

// MessageUnsentPayload notifies clients that a message was unsent.
type MessageUnsentPayload struct {
	MessageID string `json:"message_id"` // Unsent message ID
	ChatID    string `json:"chat_id"`    // Chat where it was unsent
	UserID    string `json:"user_id"`    // User who unsent the message
}

// ChatCreatedPayload confirms chat creation or provides info about an existing one.
type ChatCreatedPayload struct {
	models.Chat                 // Embed the core DB chat model
	Participants []*UserSummary `json:"participants,omitempty"` // Include basic participant info
}

// ChatDeletedPayload notifies clients that a chat was deleted.
type ChatDeletedPayload struct {
	ChatID string `json:"chat_id"` // ID of the deleted chat
	UserID string `json:"user_id"` // ID of the user who initiated the deletion
}

// ChatsListPayload (Server -> Client)
type ChatsListPayload struct {
	Chats []ChatSummary `json:"chats"` // List of chat summaries
}

// ChatSummary represents the data sent for each chat in the list
type ChatSummary struct {
	ID                   string        `json:"id"`
	IsGroup              bool          `json:"is_group"`
	GroupName            *string       `json:"group_name,omitempty"`
	GroupImageURL        *string       `json:"group_image_url,omitempty"`
	LastMessageTimestamp *time.Time    `json:"last_message_timestamp,omitempty"`
	CreatedAt            time.Time     `json:"created_at"`
	UpdatedAt            time.Time     `json:"updated_at"`
	Participants         []UserSummary `json:"participants"`
	// LastMessageSnippet *string       `json:"last_message_snippet,omitempty"` // Optional: Add later
}

// ErrorPayload sends error details to the client.
type ErrorPayload struct {
	Code    int    `json:"code,omitempty"`     // Optional error code (e.g., HTTP status equivalent)
	Message string `json:"message"`            // Error message
	RefType string `json:"ref_type,omitempty"` // Original message type that caused the error
}

// UserSummary contains basic user info needed by the chat frontend.
// This should match the structure returned by the user-service GetUsersSummary RPC.
type UserSummary struct {
	ID              string `json:"id"`                // User ID
	Name            string `json:"name"`              // Full name
	Username        string `json:"username"`          // Username/handle
	ProfileImageURL string `json:"profile_image_url"` // Avatar/profile picture
	IsVerified      bool   `json:"is_verified"`       // Verification status
}

// UserInfoPayload sends summaries of users relevant to a chat.
type UserInfoPayload struct {
	ChatID string        `json:"chat_id"` // Chat for which user info is relevant
	Users  []UserSummary `json:"users"`   // List of users
}

// --- Helper Functions ---

// Marshal encodes a message type and payload into a JSON byte slice.
func Marshal(messageType string, payload interface{}) ([]byte, error) {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	msg := BaseMessage{
		Type:    messageType,
		Payload: payloadBytes,
	}
	return json.Marshal(msg)
}

// Unmarshal decodes a JSON byte slice into a BaseMessage.
// Further unmarshalling of the Payload is needed based on the Type.
func Unmarshal(data []byte) (*BaseMessage, error) {
	var msg BaseMessage
	err := json.Unmarshal(data, &msg)
	if err != nil {
		return nil, err
	}
	return &msg, nil
}
