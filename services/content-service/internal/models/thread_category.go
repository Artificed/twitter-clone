package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ThreadCategory struct {
	ID           uuid.UUID `json:"id" gorm:"primary_key;type:uuid;"`
	CategoryName string    `json:"category_name" gorm:"type:varchar(255);uniqueIndex"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// --- Relationship ---
	Threads []*Thread `gorm:"many2many:thread_category_mappings;joinForeignKey:CategoryID;joinReferences:ThreadID"`
}

func (category *ThreadCategory) BeforeCreate(tx *gorm.DB) (err error) {
	if category.ID == uuid.Nil {
		category.ID = uuid.New()
	}
	return
}
