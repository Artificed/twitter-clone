package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ChatParticipant struct {
	ID        string    `gorm:"type:char(36);primaryKey" json:"id"`
	ChatID    string    `gorm:"type:char(36);index" json:"chat_id"`
	UserID    string    `gorm:"type:char(36);index" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (c *ChatParticipant) BeforeCreate(tx *gorm.DB) (err error) {
    if c.ID == "" {
        c.ID = uuid.NewString()
    }
    return nil
}