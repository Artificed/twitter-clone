package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ThreadHashtag struct {
	ID        uuid.UUID `json:"id" gorm:"primary_key;type:uuid;"`
	ThreadID  uuid.UUID `json:"thread_id" gorm:"type:uuid;index"`
	HashtagID uuid.UUID `json:"hashtag_id" gorm:"type:uuid;index"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// --- Relationships ---
	Thread  Thread  `gorm:"foreignKey:ThreadID"`
	Hashtag Hashtag `gorm:"foreignKey:HashtagID"`
}

func (th *ThreadHashtag) BeforeCreate(tx *gorm.DB) (err error) {
	if th.ID == uuid.Nil {
		th.ID = uuid.New()
	}
	return
}
