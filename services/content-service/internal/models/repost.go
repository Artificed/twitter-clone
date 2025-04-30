package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repost struct {
	ID        uuid.UUID `json:"id" gorm:"primary_key;type:uuid;"`
	UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;index"` // Assuming User model is in another service
	ThreadID  uuid.UUID `json:"thread_id" gorm:"type:uuid;index"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// --- Relationships ---
	// User User `gorm:"foreignKey:UserID"` // BelongsTo User (User model is likely in user-service)
	Thread Thread `gorm:"foreignKey:ThreadID"` // BelongsTo Thread
}

func (r *Repost) BeforeCreate(tx *gorm.DB) (err error) {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return
}
