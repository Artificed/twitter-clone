package models

import (
	"time"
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
