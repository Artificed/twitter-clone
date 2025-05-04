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
	MessageTypeGetChats      = "GET_CHATS" // New: Request user's chat list

	// Server -> Client
	MessageTypeNewMessage    = "NEW_MESSAGE"
	MessageTypeMessages      = "MESSAGES"
	MessageTypeMessageUnsent = "MESSAGE_UNSENT"
	MessageTypeChatCreated   = "CHAT_CREATED"
	MessageTypeError         = "ERROR"
	MessageTypeUserInfo      = "USER_INFO"
	MessageTypeChatsList     = "CHATS_LIST" // New: Response with user's chat list
)

// --- Base Message Structure ---

type BaseMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// --- Client -> Server Payloads ---

type SendMessagePayload struct {
	ChatID  string `json:"chatId"`            // Target chat ID
	Content string `json:"content,omitempty"` // Text content (optional if media exists)
	// Media   []MediaUploadInfo `json:"media,omitempty"` // Info about media to be uploaded (handled separately?)
	// For simplicity, assume media URLs are included directly or handled via separate HTTP upload first.
	// If media is uploaded first, include URLs/IDs here.
	ClientMessageID string `json:"clientMessageId,omitempty"` // Optional client-generated ID for tracking
}

// GetMessagesPayload is the payload for requesting older messages.
type GetMessagesPayload struct {
	ChatID string     `json:"chatId"`
	Before *time.Time `json:"before,omitempty"` // Timestamp cursor (exclusive)
	Limit  int        `json:"limit,omitempty"`  // Default limit can be set server-side
}

// UnsendMessagePayload is the payload for unsending a message.
type UnsendMessagePayload struct {
	MessageID string `json:"messageId"`
	ChatID    string `json:"chatId"` // Include ChatID for context/validation
}

// StartChatPayload is the payload for initiating a new chat.
type StartChatPayload struct {
	ParticipantIDs []string `json:"participantIds"`      // List of user IDs to include
	IsGroup        bool     `json:"isGroup,omitempty"`   // Defaults to false (private chat)
	GroupName      string   `json:"groupName,omitempty"` // Required if isGroup is true
	// GroupImageURL string   `json:"groupImageUrl,omitempty"` // Optional group image
}

// GetChatsPayload (Client -> Server) - Empty for now, could add pagination later
type GetChatsPayload struct{}

// --- Server -> Client Payloads ---

// NewMessagePayload is the payload for broadcasting a new message.
// Uses the Message model directly, potentially adding sender info.
type NewMessagePayload struct {
	models.Message              // Embed the core DB message model
	Sender         *UserSummary `json:"sender,omitempty"` // Include basic sender info
}

// MessagesPayload is the payload for sending a batch of older messages.
type MessagesPayload struct {
	ChatID   string              `json:"chatId"`
	Messages []NewMessagePayload `json:"messages"` // Use NewMessagePayload to include sender info
	HasMore  bool                `json:"hasMore"`  // Indicate if more older messages are available
}

// MessageUnsentPayload notifies clients that a message was unsent.
type MessageUnsentPayload struct {
	MessageID string `json:"messageId"`
	ChatID    string `json:"chatId"`
	UserID    string `json:"userId"` // User who unsent the message
}

// ChatCreatedPayload confirms chat creation or provides info about an existing one.
type ChatCreatedPayload struct {
	models.Chat                 // Embed the core DB chat model
	Participants []*UserSummary `json:"participants,omitempty"` // Include basic participant info
}

// ChatsListPayload (Server -> Client)
type ChatsListPayload struct {
	Chats []ChatSummary `json:"chats"`
}

// ChatSummary represents the data sent for each chat in the list
type ChatSummary struct {
	ID                   string        `json:"id"`
	IsGroup              bool          `json:"isGroup"`
	GroupName            *string       `json:"groupName,omitempty"`
	GroupImageURL        *string       `json:"groupImageURL,omitempty"`
	LastMessageTimestamp *time.Time    `json:"lastMessageTimestamp,omitempty"`
	CreatedAt            time.Time     `json:"createdAt"`
	UpdatedAt            time.Time     `json:"updatedAt"`
	Participants         []UserSummary `json:"participants"`
	// LastMessageSnippet *string       `json:"lastMessageSnippet,omitempty"` // Optional: Add later
}

// ErrorPayload sends error details to the client.
type ErrorPayload struct {
	Code    int    `json:"code,omitempty"` // Optional error code (e.g., HTTP status equivalent)
	Message string `json:"message"`
	RefType string `json:"refType,omitempty"` // Original message type that caused the error
}

// UserSummary contains basic user info needed by the chat frontend.
// This should match the structure returned by the user-service GetUsersSummary RPC.
type UserSummary struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Username        string `json:"username"`
	ProfileImageURL string `json:"profileImageUrl"`
	IsVerified      bool   `json:"isVerified"`
}

// UserInfoPayload sends summaries of users relevant to a chat.
type UserInfoPayload struct {
	ChatID string        `json:"chatId"`
	Users  []UserSummary `json:"users"`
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
