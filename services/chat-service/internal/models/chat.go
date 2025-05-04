package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Chat struct {
	ID            string            `gorm:"type:char(36);primaryKey" json:"id"`
	IsGroup       bool              `gorm:"default:false" json:"is_group"`
	GroupName     string            `gorm:"type:varchar(255)" json:"group_name,omitempty"`
	GroupImageURL string            `gorm:"type:varchar(255)" json:"group_image_url,omitempty"`
	LastMessageAt time.Time         `gorm:"index" json:"last_message_at"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	Participants  []ChatParticipant `gorm:"foreignKey:ChatID" json:"participants"`
	Messages      []Message         `gorm:"foreignKey:ChatID" json:"messages"`
}

func (c *Chat) BeforeCreate(tx *gorm.DB) (err error) {
    if c.ID == "" {
        c.ID = uuid.NewString()
    }
    return nil
}