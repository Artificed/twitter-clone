package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SecurityQuestion struct {
	ID        string    `json:"id" gorm:"primary_key;type:uuid;"`
	UserID    string    `json:"user_id"`
	Question  string    `json:"question"`
	Answer    string    `json:"answer"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (sq *SecurityQuestion) BeforeCreate(tx *gorm.DB) (err error) {
	sq.ID = uuid.New().String()
	return
}
