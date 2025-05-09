package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repost struct {
	ID        uuid.UUID `json:"id" gorm:"primary_key;type:uuid;"`
	UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;index"` 
	ThreadID  uuid.UUID `json:"thread_id" gorm:"type:uuid;index"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// --- Relationships ---
	Thread Thread `gorm:"foreignKey:ThreadID"` 
}

func (r *Repost) BeforeCreate(tx *gorm.DB) (err error) {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return
}