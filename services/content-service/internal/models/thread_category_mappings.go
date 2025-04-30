package models

import (
	"time"

	"github.com/google/uuid"
)

type ThreadCategoryMapping struct {
	ThreadID   uuid.UUID `json:"thread_id" gorm:"type:uuid;primaryKey"`
	CategoryID uuid.UUID `json:"category_id" gorm:"type:uuid;primaryKey;column:category_id"`
	CreatedAt  time.Time `json:"created_at"`

	Thread   Thread         `gorm:"foreignKey:ThreadID"`
	Category ThreadCategory `gorm:"foreignKey:CategoryID"`
}
