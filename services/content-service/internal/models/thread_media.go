package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MediaType string

const (
	Image MediaType = "Image"
	GIF   MediaType = "GIF"
	Video MediaType = "Video"
)

type ThreadMedia struct {
	ID         uuid.UUID `json:"id" gorm:"primary_key;type:uuid;"`
	ThreadID   uuid.UUID `json:"thread_id" gorm:"type:uuid"`
	MediaType  MediaType `json:"media_type" gorm:"type:varchar(20)"`
	MediaURL   string    `json:"media_url" gorm:"type:varchar(255)"`
	UploadedAt time.Time `json:"uploaded_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// --- Relationship ---
	Thread Thread `gorm:"foreignKey:ThreadID"`
}

func (media *ThreadMedia) BeforeCreate(tx *gorm.DB) (err error) {
	if media.ID == uuid.Nil {
		media.ID = uuid.New()
	}
	return
}
