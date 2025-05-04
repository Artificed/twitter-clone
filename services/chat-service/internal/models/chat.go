package models

import (
	"time"
)

type Chat struct {
	ID            string    `gorm:"type:char(36);primaryKey"`
	IsGroupChat   bool      `gorm:"default:false"`
	ChatName      string    `gorm:"type:varchar(255)"`
	ChatImageURL  string    `gorm:"type:varchar(255)"`
	LastMessageAt time.Time `gorm:"index"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Participants  []ChatParticipant `gorm:"foreignKey:ChatID"`
	Messages      []Message         `gorm:"foreignKey:ChatID"`
}
