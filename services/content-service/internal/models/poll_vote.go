package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PollVote struct {
	ID        uuid.UUID `json:"id" gorm:"primary_key;type:uuid;"`
	UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;index"`
	PollID    uuid.UUID `json:"poll_id" gorm:"type:uuid;index"`
	OptionID  uuid.UUID `json:"option_id" gorm:"type:uuid;index"`
	VotedAt   time.Time `json:"voted_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// --- Relationships ---
	// User User `gorm:"foreignKey:UserID"` // BelongsTo User (User model is in user-service)
	Poll   Poll       `gorm:"foreignKey:PollID"`
	Option PollOption `gorm:"foreignKey:OptionID"`
}

func (pv *PollVote) BeforeCreate(tx *gorm.DB) (err error) {
	if pv.ID == uuid.Nil {
		pv.ID = uuid.New()
	}
	pv.VotedAt = time.Now()
	return
}
