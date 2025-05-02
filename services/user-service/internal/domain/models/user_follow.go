package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserFollow struct {
	ID string `json:"id" gorm:"primary_key;type:uuid;"`
	UserID string `json:"user_id" gorm:"type:uuid;"`
	FollowerID string    `json:"follower_id" gorm:"type:uuid;"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (uf *UserFollow) BeforeCreate(tx *gorm.DB) (err error) {
	uf.ID = uuid.New().String()
	return
}
