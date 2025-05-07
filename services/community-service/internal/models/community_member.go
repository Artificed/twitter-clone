package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CommunityMember struct {
	ID          uuid.UUID `json:"id" gorm:"primary_key;type:uuid;"`
	CommunityID uuid.UUID `json:"community_id" gorm:"type:uuid"`
	UserID      uuid.UUID `json:"user_id" gorm:"type:uuid"`
	Role        string    `json:"role" gorm:"type:varchar(255)"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (cm *CommunityMember) BeforeCreate(tx *gorm.DB) (err error) {
	if cm.ID == uuid.Nil {
		cm.ID = uuid.New()
	}
	return
}
