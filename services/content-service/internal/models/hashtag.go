package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Hashtag struct {
	ID        uuid.UUID `json:"id" gorm:"primary_key;type:uuid;"`
	Text      string    `json:"text" gorm:"type:varchar(255);uniqueIndex"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Threads []*Thread `gorm:"many2many:thread_hashtags;"`
}

func (h *Hashtag) BeforeCreate(tx *gorm.DB) (err error) {
	if h.ID == uuid.Nil {
		h.ID = uuid.New()
	}
	return
}
