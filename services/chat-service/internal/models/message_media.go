package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MediaType string

const (
	MediaTypeImage MediaType = "Image"
	MediaTypeGIF   MediaType = "GIF"
	MediaTypeVideo MediaType = "Video"
)

type MessageMedia struct {
	ID         string    `gorm:"type:char(36);primaryKey" json:"id"`
	MessageID  string    `gorm:"type:char(36);index" json:"message_id"`
	MediaType  MediaType `gorm:"type:varchar(10)" json:"media_type"`
	MediaURL   string    `gorm:"type:varchar(255)" json:"media_url"`
	UploadedAt time.Time `json:"uploaded_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (c *MessageMedia) BeforeCreate(tx *gorm.DB) (err error) {
    if c.ID == "" {
        c.ID = uuid.NewString()
    }
    return nil
}
