package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CommunityCategoryMapping struct {
	ID          uuid.UUID `json:"id" gorm:"primary_key;type:uuid;"`
	CommunityID uuid.UUID `json:"community_id" gorm:"type:uuid;index:idx_community_category,unique"`
	CategoryID  uuid.UUID `json:"category_id" gorm:"type:uuid;index:idx_community_category,unique"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Community Community         `gorm:"foreignKey:CommunityID"`
	Category  CommunityCategory `gorm:"foreignKey:CategoryID"`
}

func (chc *CommunityCategoryMapping) BeforeCreate(tx *gorm.DB) (err error) {
	if chc.ID == uuid.Nil {
		chc.ID = uuid.New()
	}
	return
}
