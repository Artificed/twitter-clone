package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Message struct {
	ID        string         `gorm:"type:char(36);primaryKey" json:"id"`
	ChatID    string         `gorm:"type:char(36);index" json:"chat_id"`
	SenderID  string         `gorm:"type:char(36);index" json:"sender_id"`
	Content   string         `gorm:"type:varchar(255)" json:"content"`
	UnsentAt  *time.Time     `gorm:"index" json:"unsent_at,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	Media     []MessageMedia `gorm:"foreignKey:MessageID" json:"media"`
}

func (c *Message) BeforeCreate(tx *gorm.DB) (err error) {
    if c.ID == "" {
        c.ID = uuid.NewString()
    }
    return nil
}