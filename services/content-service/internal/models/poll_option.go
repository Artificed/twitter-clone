package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PollOption struct {
	ID         uuid.UUID `json:"id" gorm:"primary_key;type:uuid;"`
	PollID     uuid.UUID `json:"poll_id" gorm:"type:uuid;index"`
	OptionText string    `json:"option_text" gorm:"type:varchar(255)"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// --- Relationships ---
	Poll  Poll       `gorm:"foreignKey:PollID"`
	Votes []PollVote `gorm:"foreignKey:OptionID"`
}

func (po *PollOption) BeforeCreate(tx *gorm.DB) (err error) {
	if po.ID == uuid.Nil {
		po.ID = uuid.New()
	}
	return
}
