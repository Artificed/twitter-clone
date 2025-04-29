package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)
type PollReplyPermission int

type Poll struct {
	ID       uuid.UUID `json:"id" gorm:"primary_key;type:uuid;"`
	ThreadID uuid.UUID `json:"thread_id" gorm:"type:uuid;uniqueIndex"`
	EndsAt   time.Time `json:"ends_at"`
	ReplyPermission ReplyPermission `json:"reply_permission" gorm:"type:varchar(20)"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	// --- Relationships ---
	Thread  Thread       `gorm:"foreignKey:ThreadID"`
	Options []PollOption `gorm:"foreignKey:PollID"`
	Votes   []PollVote   `gorm:"foreignKey:PollID"`
}

func (p *Poll) BeforeCreate(tx *gorm.DB) (err error) {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return
}
