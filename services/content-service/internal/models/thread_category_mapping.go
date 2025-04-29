package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ThreadCategoryMapping struct {
	ID         uuid.UUID `json:"id" gorm:"primary_key;type:uuid;"`
	ThreadID   uuid.UUID `json:"thread_id" gorm:"type:uuid;index"`
	CategoryID uuid.UUID `json:"category_id" gorm:"type:uuid;index"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// --- Relationships ---
	Thread   Thread         `gorm:"foreignKey:ThreadID"`
	Category ThreadCategory `gorm:"foreignKey:CategoryID"`
}

func (tcm *ThreadCategoryMapping) BeforeCreate(tx *gorm.DB) (err error) {
	if tcm.ID == uuid.Nil {
		tcm.ID = uuid.New()
	}
	return
}
