package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CommunityJoinRequest struct {
	ID          uuid.UUID `json:"id" gorm:"primary_key;type:uuid;"`
	CommunityID uuid.UUID `json:"community_id" gorm:"type:uuid"`
	UserID      uuid.UUID `json:"user_id" gorm:"type:uuid"`
	Status      string    `json:"status" gorm:"type:varchar(255)"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (cjr *CommunityJoinRequest) BeforeCreate(tx *gorm.DB) (err error) {
	if cjr.ID == uuid.Nil {
		cjr.ID = uuid.New()
	}
	if cjr.Status == "" {
		cjr.Status = "Pending" // Default status to Pending if not set
	}
	return
}
