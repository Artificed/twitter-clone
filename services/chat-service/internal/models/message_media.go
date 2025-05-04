package models

import (
	"time"
)

type MediaType string

const (
	MediaTypeImage MediaType = "Image"
	MediaTypeGIF   MediaType = "GIF"
	MediaTypeVideo MediaType = "Video"
)

type MessageMedia struct {
	ID         string    `gorm:"type:char(36);primaryKey"`
	MessageID  string    `gorm:"type:char(36);index"`
	MediaType  MediaType `gorm:"type:varchar(10)"` 
	MediaURL   string    `gorm:"type:varchar(255)"`
	UploadedAt time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
