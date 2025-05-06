package models

import "time"

type NotificationType string

const (
	NotificationTypeLike      NotificationType = "Like"
	NotificationTypeRepost    NotificationType = "Repost"
	NotificationTypeFollow    NotificationType = "Follow"
	NotificationTypeMention   NotificationType = "Mention"
	NotificationTypeCommunity NotificationType = "Community"
)

type NotificationMessage struct {
	NotificationID   string           `json:"notification_id"`
	ReceiverID       string           `json:"receiver_id"`
	ReceiverEmail    string           `json:"receiver_email"`
	ReceiverName     string           `json:"receiver_name"`
	SenderID         string           `json:"sender_id"`
	SenderName       string           `json:"sender_name"`
	SenderUsername   string           `json:"sender_username"`
	SenderProfileURL string           `json:"sender_profile_url"`
	NotificationType NotificationType `json:"notification_type"`
	Message          *string          `json:"message,omitempty"`
	ThreadID         *string          `json:"thread_id,omitempty"`
	CommunityID      *string          `json:"community_id,omitempty"`
	Timestamp        time.Time        `json:"timestamp"`
}
