package models

import (
	"time"
)

type Message struct {
	ID        string     `gorm:"type:char(36);primaryKey"`
	ChatID    string     `gorm:"type:char(36);index"`
	SenderID  string     `gorm:"type:char(36);index"`
	Content   string     `gorm:"type:varchar(255)"`
	UnsentAt  *time.Time `gorm:"index"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Media     []MessageMedia `gorm:"foreignKey:MessageID"`
}
