package models

import (
	"encoding/json"
	"time"
)

const (
	// Client -> Server
	MessageTypeSendMessage   = "SEND_MESSAGE"
	MessageTypeGetMessages   = "GET_MESSAGES"
	MessageTypeStartChat     = "START_CHAT"
	MessageTypeUnsendMessage = "UNSEND_MESSAGE"
	MessageTypeGetChats      = "GET_CHATS"
	MessageTypeDeleteChat    = "DELETE_CHAT"

	// Server -> Client
	MessageTypeNewMessage         = "NEW_MESSAGE"
	MessageTypeMessages           = "MESSAGES"
	MessageTypeMessageUnsent      = "MESSAGE_UNSENT"
	MessageTypeChatCreated        = "CHAT_CREATED"
	MessageTypeError              = "ERROR"
	MessageTypeUserInfo           = "USER_INFO"
	MessageTypeChatsList          = "CHATS_LIST"
	MessageTypeChatDeleted        = "CHAT_DELETED"
	MessageTypeAddParticipant     = "ADD_PARTICIPANT"
	MessageTypeRemoveParticipant  = "REMOVE_PARTICIPANT"
	MessageTypeParticipantAdded   = "PARTICIPANT_ADDED"
	MessageTypeParticipantRemoved = "PARTICIPANT_REMOVED"

	// Notifications
	MessageTypeNewNotification   = "NEW_NOTIFICATION"
	MessageTypeGetNotifications  = "GET_NOTIFICATIONS"
	MessageTypeNotificationsList = "NOTIFICATIONS_LIST"
)

type BaseMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type SendMessagePayload struct {
	ChatID          string `json:"chat_id"`
	Content         string `json:"content,omitempty"`
	ClientMessageID string `json:"client_message_id,omitempty"`
}

type GetMessagesPayload struct {
	ChatID string     `json:"chat_id"`
	Before *time.Time `json:"before,omitempty"`
	Limit  int        `json:"limit,omitempty"`
}

type UnsendMessagePayload struct {
	MessageID string `json:"message_id"`
	ChatID    string `json:"chat_id"`
}

type StartChatPayload struct {
	ParticipantIDs []string `json:"participant_ids"`
	IsGroup        bool     `json:"is_group,omitempty"`
	GroupName      string   `json:"group_name,omitempty"`
}

type GetChatsPayload struct{}

type DeleteChatPayload struct {
	ChatID string `json:"chat_id"`
}

type NewMessagePayload struct {
	Message
	Sender *UserSummary `json:"sender,omitempty"`
}

type MessagesPayload struct {
	ChatID   string              `json:"chat_id"`
	Messages []NewMessagePayload `json:"messages"`
	HasMore  bool                `json:"has_more"`
}

type MessageUnsentPayload struct {
	MessageID string `json:"message_id"`
	ChatID    string `json:"chat_id"`
	UserID    string `json:"user_id"`
}

type ChatCreatedPayload struct {
	Chat
	Participants []*UserSummary `json:"participants,omitempty"`
}

type ChatDeletedPayload struct {
	ChatID string `json:"chat_id"`
	UserID string `json:"user_id"`
}

type ChatsListPayload struct {
	Chats []ChatSummary `json:"chats"`
}

type ChatSummary struct {
	ID                   string        `json:"id"`
	IsGroup              bool          `json:"is_group"`
	GroupName            *string       `json:"group_name,omitempty"`
	GroupImageURL        *string       `json:"group_image_url,omitempty"`
	LastMessageTimestamp *time.Time    `json:"last_message_timestamp,omitempty"`
	CreatedAt            time.Time     `json:"created_at"`
	UpdatedAt            time.Time     `json:"updated_at"`
	Participants         []UserSummary `json:"participants"`
}

type ErrorPayload struct {
	Code    int    `json:"code,omitempty"`
	Message string `json:"message"`
	RefType string `json:"ref_type,omitempty"`
}

type UserSummary struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Username        string `json:"username"`
	ProfileImageURL string `json:"profile_image_url"`
	IsVerified      bool   `json:"is_verified"`
}

type UserInfoPayload struct {
	ChatID string        `json:"chat_id"`
	Users  []UserSummary `json:"users"`
}

type AddParticipantPayload struct {
	ChatID string `json:"chat_id"`
	UserID string `json:"user_id"`
}

type ParticipantAddedPayload struct {
	ChatID string       `json:"chat_id"`
	User   *UserSummary `json:"user"`
	Actor  *UserSummary `json:"actor"`
}

type RemoveParticipantPayload struct {
	ChatID string `json:"chat_id"`
	UserID string `json:"user_id"`
}

type ParticipantRemovedPayload struct {
	ChatID string       `json:"chat_id"`
	UserID string       `json:"user_id"`
	Actor  *UserSummary `json:"actor"`
}

type GetNotificationsPayload struct{}

type NotificationWithSender struct {
    Notification
    Sender *UserSummary `json:"sender,omitempty"`
}

type NotificationsListPayload struct {
    Notifications []NotificationWithSender `json:"notifications"`
}

type NewNotificationPayload struct {
    Notification
    Sender *UserSummary `json:"sender,omitempty"`
}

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

func Unmarshal(data []byte) (*BaseMessage, error) {
	var msg BaseMessage
	err := json.Unmarshal(data, &msg)
	if err != nil {
		return nil, err
	}
	return &msg, nil
}
