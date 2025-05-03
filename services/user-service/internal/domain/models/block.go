package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Block struct {
	ID            uuid.UUID `json:"id" gorm:"primary_key;type:uuid;"`
	BlockedUserID uuid.UUID `json:"blocked_user_id" gorm:"type:uuid;index"` 
	BlockerID     uuid.UUID `json:"blocker_id" gorm:"type:uuid;index"`     
	CreatedAt     time.Time `json:"created_at"`               
	UpdatedAt     time.Time `json:"updated_at"`          

	BlockedUser User `gorm:"foreignKey:BlockedUserID"`
	Blocker     User `gorm:"foreignKey:BlockerID"`
}

func (block *Block) BeforeCreate(tx *gorm.DB) (err error) {
	if block.ID == uuid.Nil {
		block.ID = uuid.New()
	}
	return
}
