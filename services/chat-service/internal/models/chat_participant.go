package models

import (
	"time"
)

type ChatParticipant struct {
	ID        string `gorm:"type:char(36);primaryKey"`
	ChatID    string `gorm:"type:char(36);index"`
	UserID    string `gorm:"type:char(36);index"` 
	CreatedAt time.Time
	UpdatedAt time.Time
}
