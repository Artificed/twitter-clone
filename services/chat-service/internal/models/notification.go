package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type NotificationType string

const (
	NotificationTypeLike            NotificationType = "Like"
	NotificationTypeRepost          NotificationType = "Repost"
	NotificationTypeFollow          NotificationType = "Follow"
	NotificationTypeMention         NotificationType = "Mention"
	NotificationTypeCommunity NotificationType = "Community"
)

type Notification struct {
	ID           string           `gorm:"type:char(36);primaryKey" json:"id"`
	ReceiverID   string           `gorm:"type:char(36);index;not null" json:"receiver_id"`
	SenderID     string           `gorm:"type:char(36);index;not null" json:"sender_id"`  
	Type         NotificationType `gorm:"type:varchar(50);index;not null" json:"type"`
	Message      *string          `gorm:"type:varchar(255)" json:"message,omitempty"`  
	ThreadID     *string          `gorm:"type:char(36);index" json:"thread_id,omitempty"` 
	CommunityID  *string          `gorm:"type:char(36);index" json:"community_id,omitempty"`
	IsRead       bool             `gorm:"default:false;index" json:"is_read"` 
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
}

func (n *Notification) BeforeCreate(tx *gorm.DB) (err error) {
	if n.ID == "" {
		n.ID = uuid.NewString()
	}
	return nil
}