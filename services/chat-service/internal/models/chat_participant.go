package models

import (
	"time"
)

type ChatParticipant struct {
	ID        string    `gorm:"type:char(36);primaryKey" json:"id"`
	ChatID    string    `gorm:"type:char(36);index" json:"chat_id"`
	UserID    string    `gorm:"type:char(36);index" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
